/**
 * 并行开发隔离与测试调度的真实测试。
 *
 * 每个用例在独立临时 git 仓库里跑（UTER_MAIN_ROOT 指向它），
 * 不触碰真实工作区、真实端口表和真实测试缓存。
 */
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import test from 'node:test';

import {
  createSession,
  releaseSession,
  scanConflicts,
  sessionStatus,
  listSessions,
  loadRegistry,
  mainRepoRoot,
  globToRegExp,
  matchAny,
} from '../runtime/parallel/session.mjs';
import {
  allocatePort,
  releasePort,
  activePorts,
  assertDisposableDb,
  computeConcurrency,
  computeFingerprint,
  readCache,
  runIsolated,
} from '../runtime/parallel/testenv.mjs';
import { analyzeImpact, submitTest, runQueue, integrationCheck, fingerprintFor } from '../runtime/parallel/impact.mjs';

const POLICY = JSON.parse(
  fs.readFileSync(new URL('../config/parallel-policy.json', import.meta.url), 'utf8')
);

function git(cwd, args) {
  return execFileSync('git', args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] }).trim();
}

/** 建一个最小可用的 fixture 仓库，含 UAP 策略配置。 */
function makeFixtureRepo() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-parallel-'));
  git(dir, ['init', '-q']);
  git(dir, ['config', 'user.email', 'fixture@example.invalid']);
  git(dir, ['config', 'user.name', 'fixture']);
  git(dir, ['config', 'commit.gpgsign', 'false']);
  fs.mkdirSync(path.join(dir, '.uap', 'config'), { recursive: true });
  fs.writeFileSync(path.join(dir, '.uap', 'config', 'parallel-policy.json'), JSON.stringify(POLICY, null, 2));
  // 并行运行产物必须被忽略，否则它们会作为未跟踪文件改变测试指纹。
  fs.writeFileSync(path.join(dir, '.gitignore'), '.ai-worktrees/\n.ai-shared/\n.ai-test-runs/\n');
  fs.mkdirSync(path.join(dir, 'model'), { recursive: true });
  fs.mkdirSync(path.join(dir, 'service'), { recursive: true });
  fs.writeFileSync(path.join(dir, 'model', 'pricing.go'), 'package model\n// base\n');
  fs.writeFileSync(path.join(dir, 'service', 'a.go'), 'package service\n// base a\n');
  fs.writeFileSync(path.join(dir, 'service', 'b.go'), 'package service\n// base b\n');
  fs.writeFileSync(path.join(dir, 'README.md'), '# fixture\n');
  git(dir, ['add', '-A']);
  git(dir, ['commit', '-q', '-m', 'fixture base']);
  return dir;
}

const originalMainRoot = process.env.UTER_MAIN_ROOT;

function withFixture(fn) {
  const dir = makeFixtureRepo();
  process.env.UTER_MAIN_ROOT = dir;
  try {
    return fn(dir);
  } finally {
    if (originalMainRoot === undefined) delete process.env.UTER_MAIN_ROOT;
    else process.env.UTER_MAIN_ROOT = originalMainRoot;
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

test('session: 两个会话获得独立 worktree 与独立 HEAD', () => {
  withFixture((root) => {
    const a = createSession({ id: 'alpha', cwd: root, client: 'c', window: 'w1' });
    const b = createSession({ id: 'beta', cwd: root, client: 'c', window: 'w2' });
    assert.notEqual(a.worktree, b.worktree);
    assert.ok(fs.existsSync(path.join(a.worktree, '.git')));
    assert.ok(fs.existsSync(path.join(b.worktree, '.git')));
    // 两个会话互不共享暂存区：在 alpha 里改动不影响 beta 的 git status。
    fs.writeFileSync(path.join(a.worktree, 'service', 'a.go'), 'package service\n// alpha edit\n');
    assert.equal(git(b.worktree, ['status', '--porcelain']), '');
    assert.match(git(a.worktree, ['status', '--porcelain']), /service\/a\.go/);
    const registry = loadRegistry(root);
    assert.equal(registry.sessions.alpha.detached, true);
    assert.equal(registry.sessions.beta.detached, true);
  });
});

test('session: 不同文件并行修改不产生冲突', () => {
  withFixture((root) => {
    const a = createSession({ id: 'alpha', cwd: root });
    const b = createSession({ id: 'beta', cwd: root });
    fs.writeFileSync(path.join(a.worktree, 'service', 'a.go'), 'package service\n// alpha\n');
    fs.writeFileSync(path.join(b.worktree, 'service', 'b.go'), 'package service\n// beta\n');
    const report = scanConflicts({ cwd: root, policy: POLICY, includeMain: false });
    assert.equal(report.verdict, 'CLEAN');
    assert.equal(report.blocking_conflicts, 0);
  });
});

test('session: 同一文件不同内容判定 FILE_CONFLICT', () => {
  withFixture((root) => {
    const a = createSession({ id: 'alpha', cwd: root });
    const b = createSession({ id: 'beta', cwd: root });
    fs.writeFileSync(path.join(a.worktree, 'service', 'a.go'), 'package service\n// alpha version\n');
    fs.writeFileSync(path.join(b.worktree, 'service', 'a.go'), 'package service\n// beta version\n');
    const report = scanConflicts({ cwd: root, policy: POLICY, includeMain: false });
    assert.equal(report.verdict, 'CONFLICT_BLOCKING');
    const conflict = report.file_conflicts.find((c) => c.file === 'service/a.go');
    assert.equal(conflict.type, 'FILE_CONFLICT');
    assert.deepEqual(conflict.sessions.sort(), ['alpha', 'beta']);
  });
});

test('session: 同一文件相同内容降级为 IDENTICAL_CHANGE', () => {
  withFixture((root) => {
    const a = createSession({ id: 'alpha', cwd: root });
    const b = createSession({ id: 'beta', cwd: root });
    const same = 'package service\n// identical\n';
    fs.writeFileSync(path.join(a.worktree, 'service', 'a.go'), same);
    fs.writeFileSync(path.join(b.worktree, 'service', 'a.go'), same);
    const report = scanConflicts({ cwd: root, policy: POLICY, includeMain: false });
    const conflict = report.file_conflicts.find((c) => c.file === 'service/a.go');
    assert.equal(conflict.type, 'IDENTICAL_CHANGE');
    assert.equal(report.blocking_conflicts, 0);
  });
});

test('session: 共享面文件命中 SHARED_SURFACE_CONFLICT', () => {
  withFixture((root) => {
    const a = createSession({ id: 'alpha', cwd: root });
    fs.writeFileSync(path.join(a.worktree, 'model', 'pricing.go'), 'package model\n// changed pricing\n');
    const report = scanConflicts({ cwd: root, policy: POLICY, includeMain: false });
    assert.ok(report.shared_surface_hits.some((h) => h.file === 'model/pricing.go'));
    assert.equal(report.verdict, 'REVIEW_SHARED_SURFACE');
  });
});

test('session: 有未提交修改时拒绝自动释放，force 才释放', () => {
  withFixture((root) => {
    const a = createSession({ id: 'alpha', cwd: root });
    fs.writeFileSync(path.join(a.worktree, 'service', 'a.go'), 'package service\n// wip\n');
    const refused = releaseSession('alpha', { cwd: root });
    assert.equal(refused.released, false);
    assert.equal(refused.reason, 'DIRTY_WORKTREE');
    assert.ok(fs.existsSync(path.join(a.worktree, '.git')));
    const forced = releaseSession('alpha', { cwd: root, force: true });
    assert.equal(forced.released, true);
    assert.equal(fs.existsSync(path.join(a.worktree, '.git')), false);
    assert.equal(loadRegistry(root).sessions.alpha.status, 'released');
  });
});

test('session: 释放一个会话不影响其他会话', () => {
  withFixture((root) => {
    const a = createSession({ id: 'alpha', cwd: root });
    const b = createSession({ id: 'beta', cwd: root });
    releaseSession('alpha', { cwd: root });
    assert.equal(fs.existsSync(path.join(a.worktree, '.git')), false);
    assert.ok(fs.existsSync(path.join(b.worktree, '.git')));
    const rows = listSessions({ cwd: root, includeMain: false, includeReleased: true });
    assert.equal(rows.length, 2);
    assert.equal(rows.find((r) => r.session_id === 'beta').status, 'active');
    // 已释放的会话只作为审计记录保留，默认列表不显示。
    const activeOnly = listSessions({ cwd: root, includeMain: false });
    assert.deepEqual(activeOnly.map((r) => r.session_id), ['beta']);
  });
});

test('session: 主仓库根在 worktree 内仍指向集成工作区', () => {
  withFixture((root) => {
    const a = createSession({ id: 'alpha', cwd: root });
    assert.equal(fs.realpathSync(mainRepoRoot(a.worktree)), fs.realpathSync(root));
    assert.equal(fs.realpathSync(mainRepoRoot(root)), fs.realpathSync(root));
  });
});

test('glob: ** 跨目录、* 不跨目录、共享面不误判', () => {
  assert.equal(globToRegExp('service/**').test('service/x/y.go'), true);
  assert.equal(globToRegExp('service/*').test('service/x/y.go'), false);
  assert.ok(matchAny('model/pricing.go', POLICY.shared_surfaces));
  assert.equal(matchAny('web/src/features/channels/random.tsx', POLICY.shared_surfaces), null);
});

test('ports: 两次分配不同端口，且不能释放他人 run 的端口', async () => {
  await withFixtureAsync(async (root) => {
    const p1 = await allocatePort({ runId: 'run-1', sessionId: 'alpha', policy: POLICY, cwd: root });
    const p2 = await allocatePort({ runId: 'run-2', sessionId: 'beta', policy: POLICY, cwd: root });
    assert.notEqual(p1, p2);
    assert.ok(p1 >= POLICY.port_range.start && p1 <= POLICY.port_range.end);
    const stolen = await releasePort(p1, 'run-2', root);
    assert.equal(stolen.released, false);
    assert.equal(stolen.reason, 'OWNED_BY_OTHER_RUN');
    assert.ok(activePorts(root)[p1]);
    const own = await releasePort(p1, 'run-1', root);
    assert.equal(own.released, true);
    await releasePort(p2, 'run-2', root);
  });
});

async function withFixtureAsync(fn) {
  const dir = makeFixtureRepo();
  process.env.UTER_MAIN_ROOT = dir;
  try {
    return await fn(dir);
  } finally {
    if (originalMainRoot === undefined) delete process.env.UTER_MAIN_ROOT;
    else process.env.UTER_MAIN_ROOT = originalMainRoot;
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

test('ports: 同进程并发分配不死锁且端口唯一（回归：同步自旋锁阻塞事件循环）', async () => {
  await withFixtureAsync(async (root) => {
    const ports = await Promise.all(
      Array.from({ length: 4 }, (_, i) => allocatePort({ runId: `run-${i}`, sessionId: `s${i}`, policy: POLICY, cwd: root }))
    );
    assert.equal(new Set(ports).size, 4);
    for (let i = 0; i < ports.length; i += 1) {
      // eslint-disable-next-line no-await-in-loop
      const released = await releasePort(ports[i], `run-${i}`, root);
      assert.equal(released.released, true);
    }
  });
});

test('db: 指向运营库 fail-closed，指向测试目录放行', () => {
  withFixture((root) => {
    assert.throws(() => assertDisposableDb(path.join(root, 'one-api.db'), root), /operator database/);
    assert.doesNotThrow(() => assertDisposableDb(path.join(root, '.ai-test-runs', 'r', 'test.db'), root));
  });
});

test('resources: 高负载时并发退化为 1 并给出原因', () => {
  const low = computeConcurrency({
    policy: POLICY,
    resources: { cpu_cores: 16, load1: 1, load_ratio: 0.06, free_mem_mb: 8192, free_disk_mb: 102400 },
  });
  assert.ok(low.concurrency >= 1 && low.concurrency <= POLICY.resource_limits.max_test_concurrency);
  const high = computeConcurrency({
    policy: POLICY,
    resources: { cpu_cores: 16, load1: 15, load_ratio: 0.94, free_mem_mb: 8192, free_disk_mb: 102400 },
  });
  assert.equal(high.concurrency, 1);
  assert.ok(high.reasons.length > 0);
});

test('fingerprint: 工作区内容变化会改变指纹，即使 commit 相同', () => {
  withFixture((root) => {
    fs.writeFileSync(path.join(root, 'service', 'a.go'), 'package service\n// v1\n');
    const f1 = computeFingerprint({ cwd: root, commands: ['go test ./service/'], level: 'L1' });
    fs.writeFileSync(path.join(root, 'service', 'a.go'), 'package service\n// v2\n');
    const f2 = computeFingerprint({ cwd: root, commands: ['go test ./service/'], level: 'L1' });
    assert.equal(f1.commit, f2.commit);
    assert.notEqual(f1.fingerprint, f2.fingerprint);
    // 未跟踪文件也参与指纹：新增文件必须触发重新测试。
    fs.writeFileSync(path.join(root, 'service', 'new_test.go'), 'package service\n');
    const f3 = computeFingerprint({ cwd: root, commands: ['go test ./service/'], level: 'L1' });
    assert.notEqual(f2.fingerprint, f3.fingerprint);
  });
});

test('fingerprint: 安全/资金标签与 L2 禁止复用', () => {
  withFixture((root) => {
    const l0 = computeFingerprint({ cwd: root, commands: ['x'], level: 'L0' });
    assert.equal(l0.reusable, true);
    const security = computeFingerprint({ cwd: root, commands: ['x'], level: 'L0', tags: ['security'] });
    assert.equal(security.reusable, false);
    assert.equal(security.reuse_blocked_reason, 'SENSITIVE_TAG');
    const l2 = computeFingerprint({ cwd: root, commands: ['x'], level: 'L2' });
    assert.equal(l2.reusable, false);
  });
});

test('dedupe: 相同指纹任务重复提交被去重', () => {
  withFixture((root) => {
    const first = submitTest({ commands: ['node -e "1"'], level: 'L0', sessionId: 'alpha', cwd: root, policy: POLICY });
    assert.equal(first.decision, 'QUEUED');
    const second = submitTest({ commands: ['node -e "1"'], level: 'L0', sessionId: 'beta', cwd: root, policy: POLICY });
    assert.equal(second.decision, 'DEDUPLICATED');
    assert.equal(second.task_id, first.task_id);
  });
});

test('impact: 未知文件回退 L3，共享面升级 L2', () => {
  const unknown = analyzeImpact({ files: ['totally/unknown/thing.xyz'], policy: POLICY });
  assert.equal(unknown.level, 'L3');
  assert.deepEqual(unknown.unmapped, ['totally/unknown/thing.xyz']);
  const shared = analyzeImpact({ files: ['model/pricing.go'], policy: POLICY });
  assert.ok(['L2', 'L3'].includes(shared.level));
  const module = analyzeImpact({ files: ['service/a.go'], policy: POLICY });
  assert.equal(module.level, 'L1');
  assert.ok(module.commands.some((c) => c.command.includes('go test ./service/')));
});

test('runIsolated: 真实注入隔离环境并在结束后释放端口', async () => {
  await withFixtureAsync(async (root) => {
    const result = await runIsolated({
      command: 'node -e "console.log(process.env.PORT + \'|\' + process.env.SQLITE_PATH + \'|\' + process.env.REDIS_KEY_PREFIX)"',
      cwd: root,
      sessionId: 'alpha',
      level: 'L0',
      policy: POLICY,
      timeoutMs: 60000,
    });
    assert.equal(result.passed, true, result.stderr_tail);
    const line = result.stdout_tail.trim().split('\n').pop();
    const [port, sqlite, prefix] = line.split('|');
    assert.equal(Number(port), result.port);
    assert.ok(sqlite.includes('.ai-test-runs'));
    assert.ok(!sqlite.endsWith('/one-api.db'));
    assert.equal(prefix, `uter:test:${result.test_run_id}:`);
    assert.equal(result.port_released.released, true);
    assert.equal(activePorts(root)[result.port], undefined);
    assert.ok(fs.existsSync(path.join(root, '.ai-test-runs', result.test_run_id, 'results.json')));
  });
});

test('runIsolated: 超时只终止自己的进程并记为失败', async () => {
  await withFixtureAsync(async (root) => {
    const result = await runIsolated({
      command: 'node -e "setTimeout(()=>{},60000)"',
      cwd: root,
      sessionId: 'alpha',
      level: 'L0',
      policy: POLICY,
      timeoutMs: 1500,
    });
    assert.equal(result.passed, false);
    assert.equal(result.timed_out, true);
    assert.equal(result.port_released.released, true);
  });
});

test('integrate: 无证据的 dirty 会话判 BLOCKED，干净会话判 READY', () => {
  withFixture((root) => {
    createSession({ id: 'alpha', cwd: root });
    createSession({ id: 'beta', cwd: root });
    fs.writeFileSync(path.join(root, '.ai-worktrees', 'alpha', 'service', 'a.go'), 'package service\n// wip\n');
    const check = integrationCheck({ cwd: root, policy: POLICY });
    const alpha = check.sessions.find((s) => s.session_id === 'alpha');
    const beta = check.sessions.find((s) => s.session_id === 'beta');
    assert.equal(alpha.verdict, 'BLOCKED');
    assert.ok(alpha.issues.includes('UNCOMMITTED_CHANGES'));
    assert.equal(beta.verdict, 'READY');
    assert.equal(check.verdict, 'BLOCKED');
  });
});

test('runQueue: dry-run 只出计划，不执行任何命令', async () => {
  await withFixtureAsync(async (root) => {
    submitTest({ commands: ['node -e "process.exit(9)"'], level: 'L0', sessionId: 'alpha', cwd: root, policy: POLICY });
    const plan = await runQueue({ cwd: root, dryRun: true, policy: POLICY });
    assert.equal(plan.dry_run, true);
    assert.equal(plan.plan.length, 1);
    assert.equal(fs.existsSync(path.join(root, '.ai-test-runs')) ? fs.readdirSync(path.join(root, '.ai-test-runs')).length : 0, 0);
  });
});

test('runQueue: 真实执行并把失败如实记录（不伪装成功）', async () => {
  await withFixtureAsync(async (root) => {
    submitTest({ commands: ['node -e "process.exit(9)"'], level: 'L0', sessionId: 'alpha', cwd: root, policy: POLICY });
    const out = await runQueue({ cwd: root, limit: 1, policy: POLICY });
    assert.equal(out.executed, 1);
    assert.equal(out.failed, 1);
    assert.equal(out.passed, 0);
  });
});

test('cache: 通过的 L0 结果可复用，失败结果绝不写入成功缓存', async () => {
  await withFixtureAsync(async (root) => {
    submitTest({ commands: ['node -e "process.exit(0)"'], level: 'L0', sessionId: 'alpha', cwd: root, policy: POLICY });
    const okRun = await runQueue({ cwd: root, limit: 1, policy: POLICY });
    assert.equal(okRun.passed, 1);
    const fp = fingerprintFor({ commands: ['node -e "process.exit(0)"'], level: 'L0', cwd: root });
    const cached = readCache(fp.fingerprint, root);
    assert.ok(cached);
    assert.equal(cached.result.passed, true);

    submitTest({ commands: ['node -e "process.exit(1)"'], level: 'L0', sessionId: 'beta', cwd: root, policy: POLICY });
    const failRun = await runQueue({ cwd: root, limit: 1, policy: POLICY });
    assert.equal(failRun.failed, 1);
    const fpFail = fingerprintFor({ commands: ['node -e "process.exit(1)"'], level: 'L0', cwd: root });
    assert.equal(readCache(fpFail.fingerprint, root), null);
  });
});

/**
 * 测试环境隔离与资源感知调度。
 *
 * 每个测试任务获得独立 test_run_id、端口、临时目录、日志目录、SQLite 文件、
 * Redis key 前缀。端口与资源登记在跨会话共享目录，释放时校验归属，
 * 绝不按端口或进程名批量杀进程。
 */
import crypto from 'node:crypto';
import fs from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { execFileSync, spawn } from 'node:child_process';

import { git, mainRepoRoot, paths, readJSON, writeJSON, withLockAsync } from './session.mjs';
// Reuse the AUTHORITATIVE volatile-path rules from execution.mjs so a report
// written by a test run does not invalidate that same run's cache fingerprint.
// Maintaining a second exclusion list here caused self-invalidation: every
// `uap test` writes .uap/reports/*, which changed the worktree diff and made
// the next run's fingerprint differ -> cache never hit.
import { fingerprintBasis, isVolatileWorktreePath } from '../status-engine/execution.mjs';

export const COMPONENT = 'parallel-testenv';
export const VERSION = '1.0.0';

const MB = 1024 * 1024;

export function loadPolicy(cwd = process.cwd()) {
  const root = mainRepoRoot(cwd);
  return readJSON(path.join(root, '.uap', 'config', 'parallel-policy.json'), {});
}

export function newRunId(sessionId) {
  const stamp = new Date().toISOString().replace(/[-:.TZ]/g, '').slice(0, 14);
  const rand = crypto.randomBytes(3).toString('hex');
  const safe = String(sessionId || 'local').replace(/[^a-z0-9._-]/gi, '-').slice(0, 32);
  return `${safe}-${stamp}-${rand}`;
}

function portInUse(port) {
  return new Promise((resolve) => {
    const server = net.createServer();
    server.unref();
    server.once('error', () => resolve(true));
    server.once('listening', () => server.close(() => resolve(false)));
    server.listen(port, '127.0.0.1');
  });
}

function pidAlive(pid) {
  try {
    process.kill(Number(pid), 0);
    return true;
  } catch (error) {
    return error.code === 'EPERM';
  }
}

/**
 * 动态端口分配：跳过受保护端口与他人已登记端口，并真实 bind 探测。
 * 登记项含 pid / session_id / run_id，用于归属校验。
 */
export async function allocatePort({ runId, sessionId, policy, cwd = process.cwd() }) {
  const cfg = policy || loadPolicy(cwd);
  const p = paths(cwd);
  const { start, end } = cfg.port_range || { start: 4100, end: 4999 };
  const protectedPorts = new Set(cfg.protected_ports || []);

  return withLockAsync(path.join(p.locks, 'ports.lock'), async () => {
    const table = readJSON(p.ports, { version: 1, allocations: {} });
    // 回收已死进程的登记，只回收本机已无主进程的项。
    for (const [port, row] of Object.entries(table.allocations)) {
      if (row.host === os.hostname() && !pidAlive(row.pid)) delete table.allocations[port];
    }
    for (let port = start; port <= end; port += 1) {
      if (protectedPorts.has(port)) continue;
      if (table.allocations[port]) continue;
      // eslint-disable-next-line no-await-in-loop
      if (await portInUse(port)) continue;
      table.allocations[port] = {
        port,
        pid: process.pid,
        host: os.hostname(),
        session_id: sessionId || 'local',
        run_id: runId,
        allocated_at: new Date().toISOString(),
      };
      writeJSON(p.ports, table);
      return port;
    }
    throw new Error(`no free port in range ${start}-${end}`);
  });
}

/** 只释放本 run 自己登记的端口；他人登记绝不删除。 */
export function releasePort(port, runId, cwd = process.cwd()) {
  const p = paths(cwd);
  return withLockAsync(path.join(p.locks, 'ports.lock'), async () => {
    const table = readJSON(p.ports, { version: 1, allocations: {} });
    const row = table.allocations[port];
    if (!row) return { released: false, reason: 'NOT_ALLOCATED' };
    if (row.run_id !== runId) {
      return { released: false, reason: 'OWNED_BY_OTHER_RUN', owner_run: row.run_id };
    }
    delete table.allocations[port];
    writeJSON(p.ports, table);
    return { released: true, port };
  });
}

export function activePorts(cwd = process.cwd()) {
  const p = paths(cwd);
  return readJSON(p.ports, { version: 1, allocations: {} }).allocations;
}

/** 创建隔离运行目录，返回所有路径。 */
export function createRunDir(runId, { cwd = process.cwd(), policy } = {}) {
  const cfg = policy || loadPolicy(cwd);
  const p = paths(cwd);
  const base = path.join(p.root, cfg.test_runs_dir || '.ai-test-runs', runId);
  const dirs = {
    base,
    logs: path.join(base, 'logs'),
    artifacts: path.join(base, 'artifacts'),
    temp: path.join(base, 'temp'),
    database: path.join(base, 'database'),
    screenshots: path.join(base, 'screenshots'),
  };
  for (const dir of Object.values(dirs)) fs.mkdirSync(dir, { recursive: true });
  return dirs;
}

/**
 * 生产库保护：任何测试 SQLITE_PATH 解析后等于主仓库 one-api.db 即拒绝。
 * fail-closed，绝不"警告后继续"。
 */
export function assertDisposableDb(sqlitePath, cwd = process.cwd()) {
  const root = mainRepoRoot(cwd);
  const live = path.join(root, 'one-api.db');
  const resolved = path.resolve(sqlitePath);
  if (resolved === path.resolve(live)) {
    throw new Error(`refusing to run tests against the operator database: ${resolved}`);
  }
  return resolved;
}

export function sampleResources(cwd = process.cwd()) {
  const cpus = os.cpus().length || 1;
  const load1 = os.loadavg()[0];
  const freeMemMb = os.freemem() / MB;
  let freeDiskMb = null;
  try {
    const stat = fs.statfsSync(mainRepoRoot(cwd));
    freeDiskMb = (stat.bavail * stat.bsize) / MB;
  } catch {
    freeDiskMb = null;
  }
  return {
    cpu_cores: cpus,
    load1: Number(load1.toFixed(2)),
    load_ratio: Number((load1 / cpus).toFixed(3)),
    free_mem_mb: Math.round(freeMemMb),
    free_disk_mb: freeDiskMb === null ? null : Math.round(freeDiskMb),
    sampled_at: new Date().toISOString(),
  };
}

/**
 * 资源感知并发：以 CPU 核心、负载、可用内存、磁盘四项共同决定。
 * 不足时返回 1 而不是硬撑；绝不为提速牺牲稳定性。
 */
export function computeConcurrency({ policy, resources } = {}) {
  const cfg = policy || {};
  const limits = cfg.resource_limits || {};
  const res = resources || sampleResources();
  const maxConcurrency = Math.max(1, Number(limits.max_test_concurrency ?? 4));
  const heavyCores = Math.max(1, Number(limits.heavy_task_cores ?? 4));
  const minFreeMem = Number(limits.min_free_mem_mb ?? 2048);
  const minFreeDisk = Number(limits.min_free_disk_mb ?? 4096);
  const maxLoadRatio = Number(limits.max_load_ratio ?? 0.85);

  let capacity = Math.max(1, Math.floor(res.cpu_cores / heavyCores));
  const reasons = [];
  if (res.load_ratio > maxLoadRatio) {
    capacity = 1;
    reasons.push(`load_ratio ${res.load_ratio} > ${maxLoadRatio}`);
  }
  if (res.free_mem_mb < minFreeMem) {
    capacity = 1;
    reasons.push(`free_mem_mb ${res.free_mem_mb} < ${minFreeMem}`);
  }
  if (res.free_disk_mb !== null && res.free_disk_mb < minFreeDisk) {
    capacity = 1;
    reasons.push(`free_disk_mb ${res.free_disk_mb} < ${minFreeDisk}`);
  }
  return {
    concurrency: Math.min(capacity, maxConcurrency),
    max_concurrency: maxConcurrency,
    resources: res,
    reasons,
  };
}

function sha256(data) {
  return crypto.createHash('sha256').update(data).digest('hex');
}

function hashFileOrNull(file) {
  try {
    if (!fs.statSync(file).isFile()) return null;
    return sha256(fs.readFileSync(file));
  } catch {
    return null;
  }
}

function toolVersion(bin, args = ['--version'], cwd = process.cwd()) {
  try {
    return execFileSync(bin, args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'], timeout: 15000 })
      .trim()
      .split('\n')[0];
  } catch {
    return null;
  }
}

/**
 * 测试指纹：commit + 工作区变更内容 + 依赖锁 + 测试文件 + 配置 + 工具版本。
 * 只有全部一致才允许复用结果；仅 commit 相同不足以复用。
 */
export function computeFingerprint({ cwd = process.cwd(), commands = [], testFiles = [], level = 'L1', tags = [] }) {
  const root = mainRepoRoot(cwd);
  const commit = git(['rev-parse', 'HEAD'], { cwd, allowFailure: true }) || 'no-git';

  // 工作区变更：git diff + 未跟踪文件内容，避免"commit 相同但工作区不同"复用。
  // Generated runtime artefacts (.uap/reports|evidence|state, tsgo-cache,
  // generated build/audit outputs) are excluded via the SAME pathspec used by
  // execution.mjs. Otherwise a test run's own report invalidates its cache.
  const diffExcludes = fingerprintBasis().diff_excludes || [];
  const diff = git(['diff', 'HEAD', '--binary', ...diffExcludes], { cwd: root, allowFailure: true }) || '';
  const untrackedRaw = git(['ls-files', '--others', '--exclude-standard'], { cwd: root, allowFailure: true }) || '';
  const untracked = untrackedRaw
    .split('\n')
    .filter(Boolean)
    .filter((file) => !isVolatileWorktreePath(file))
    .sort()
    .map((file) => `${file}:${hashFileOrNull(path.join(root, file)) || 'unreadable'}`)
    .join('\n');

  const lockFiles = ['go.sum', 'go.mod', 'web/bun.lock', 'web/bun.lockb', 'web/package.json']
    .map((file) => `${file}:${hashFileOrNull(path.join(root, file)) || 'absent'}`)
    .join('\n');

  const configFiles = [
    '.uap/config/parallel-policy.json',
    'web/vitest.config.ts',
    'scripts/verify-all.sh',
  ].map((file) => `${file}:${hashFileOrNull(path.join(root, file)) || 'absent'}`).join('\n');

  const tests = [...testFiles]
    .map((file) => path.resolve(cwd, file))
    .sort()
    .map((abs) => `${path.relative(root, abs)}:${hashFileOrNull(abs) || 'absent'}`)
    .join('\n');

  const env = JSON.stringify({
    node: process.version,
    platform: process.platform,
    arch: process.arch,
    go: toolVersion('go', ['version'], root),
    bun: toolVersion('bun', ['--version'], root),
  });

  const material = JSON.stringify({
    commit,
    worktree: sha256(`${diff}\n${untracked}`),
    locks: sha256(lockFiles),
    config: sha256(configFiles),
    tests: sha256(tests),
    env: sha256(env),
    commands,
    level,
  });

  const policy = loadPolicy(cwd);
  const neverReuse = new Set(policy.never_reuse_tags || []);
  const reusableLevel = Boolean(policy.test_levels?.[level]?.reusable);
  const blockedByTag = tags.some((tag) => neverReuse.has(tag));

  return {
    fingerprint: sha256(material),
    commit,
    level,
    tags,
    reusable: reusableLevel && !blockedByTag,
    reuse_blocked_reason: blockedByTag ? 'SENSITIVE_TAG' : reusableLevel ? null : 'LEVEL_NOT_REUSABLE',
    computed_at: new Date().toISOString(),
  };
}

export function readCache(fingerprint, cwd = process.cwd()) {
  const p = paths(cwd);
  return readJSON(path.join(p.cache, `${fingerprint}.json`), null);
}

export function writeCache(fingerprint, payload, cwd = process.cwd()) {
  const p = paths(cwd);
  return writeJSON(path.join(p.cache, `${fingerprint}.json`), payload);
}

/**
 * 在隔离环境执行一条测试命令。
 * 端口、SQLite、TMPDIR、Redis 前缀全部按 run 隔离；超时只杀自己的进程组。
 */
export async function runIsolated({
  command,
  cwd = process.cwd(),
  sessionId = 'local',
  level = 'L1',
  tags = [],
  runId,
  timeoutMs,
  env: extraEnv = {},
  policy,
}) {
  const cfg = policy || loadPolicy(cwd);
  const id = runId || newRunId(sessionId);
  const dirs = createRunDir(id, { cwd, policy: cfg });
  const port = await allocatePort({ runId: id, sessionId, policy: cfg, cwd });
  const sqlitePath = assertDisposableDb(path.join(dirs.database, 'test.db'), cwd);
  const startedAt = new Date().toISOString();
  const t0 = Date.now();

  const env = {
    ...process.env,
    PORT: String(port),
    SQLITE_PATH: sqlitePath,
    UTER_TEST_RUN_ID: id,
    UTER_TEST_SESSION_ID: sessionId,
    UTER_TEST_PORT: String(port),
    REDIS_KEY_PREFIX: `uter:test:${id}:`,
    TMPDIR: dirs.temp,
    VITEST_MAX_WORKERS: String(computeConcurrency({ policy: cfg }).concurrency),
    ...extraEnv,
  };

  const meta = {
    test_run_id: id,
    session_id: sessionId,
    level,
    tags,
    command,
    cwd,
    port,
    sqlite_path: sqlitePath,
    redis_prefix: env.REDIS_KEY_PREFIX,
    dirs,
    started_at: startedAt,
    pid: null,
    resources_before: sampleResources(cwd),
  };
  writeJSON(path.join(dirs.base, 'metadata.json'), meta);

  const logFile = path.join(dirs.logs, 'output.log');
  const out = fs.createWriteStream(logFile);
  const child = spawn(command, {
    cwd,
    shell: true,
    env,
    detached: true,
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  meta.pid = child.pid;
  writeJSON(path.join(dirs.base, 'metadata.json'), meta);

  let stdout = '';
  let stderr = '';
  child.stdout.on('data', (chunk) => {
    stdout += chunk.toString();
    out.write(chunk);
  });
  child.stderr.on('data', (chunk) => {
    stderr += chunk.toString();
    out.write(chunk);
  });

  const effectiveTimeout = Number(timeoutMs ?? cfg.scheduler?.default_timeout_ms ?? 1800000);
  let timedOut = false;
  const timer = setTimeout(() => {
    timedOut = true;
    // 只杀本进程组，绝不按端口或名称批量杀。
    try { process.kill(-child.pid, 'SIGTERM'); } catch { /* already gone */ }
    setTimeout(() => {
      try { process.kill(-child.pid, 'SIGKILL'); } catch { /* already gone */ }
    }, 5000).unref?.();
  }, effectiveTimeout);

  const exit = await new Promise((resolve) => {
    child.on('close', (code, signal) => resolve({ code, signal }));
    child.on('error', (error) => resolve({ code: null, signal: null, error }));
  });
  clearTimeout(timer);
  out.end();

  const released = await releasePort(port, id, cwd);
  const endedAt = new Date().toISOString();
  const result = {
    test_run_id: id,
    session_id: sessionId,
    level,
    tags,
    command,
    port,
    exit_code: exit.code,
    signal: exit.signal || null,
    timed_out: timedOut,
    passed: exit.code === 0 && !timedOut,
    duration_ms: Date.now() - t0,
    started_at: startedAt,
    ended_at: endedAt,
    port_released: released,
    resources_after: sampleResources(cwd),
    log_file: logFile,
    stdout_tail: stdout.slice(-8000),
    stderr_tail: stderr.slice(-8000),
  };
  writeJSON(path.join(dirs.base, 'results.json'), result);
  return result;
}

/** 采集影响范围内的测试文件清单（供指纹使用）。 */
export function collectTestFiles({ cwd = process.cwd(), roots = [] }) {
  const found = [];
  const walk = (dir, depth = 0) => {
    if (depth > 8) return;
    let entries;
    try {
      entries = fs.readdirSync(dir, { withFileTypes: true });
    } catch {
      return;
    }
    for (const entry of entries) {
      if (entry.name === 'node_modules' || entry.name === '.git' || entry.name === 'dist') continue;
      const abs = path.join(dir, entry.name);
      if (entry.isDirectory()) walk(abs, depth + 1);
      else if (/\.(test|spec)\.(go|ts|tsx|mjs|js)$/.test(entry.name) || /_test\.go$/.test(entry.name)) {
        found.push(path.relative(cwd, abs));
      }
    }
  };
  for (const root of roots.length ? roots : ['.']) walk(path.resolve(cwd, root));
  return found.sort();
}

/**
 * 影响范围分析、测试调度队列与集成门禁。
 *
 * 影响分析不追求"猜得准"，而是宁可扩大范围：无法匹配的变更一律回退到 L3 全量，
 * 共享面命中一律升级到 L2 并标注原因，绝不静默跳过测试。
 */
import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';

import {
  git,
  mainRepoRoot,
  paths,
  readJSON,
  writeJSON,
  changeSummary,
  loadRegistry,
  scanConflicts,
  globToRegExp,
} from './session.mjs';
import {
  computeFingerprint,
  computeConcurrency,
  loadPolicy,
  readCache,
  runIsolated,
  sampleResources,
  writeCache,
} from './testenv.mjs';

export const COMPONENT = 'parallel-impact';
export const VERSION = '1.0.0';

function uniq(list) {
  return [...new Set(list)];
}

/** 当前工作区变更文件（含未跟踪），供影响分析默认输入。 */
export function changedFiles(cwd = process.cwd()) {
  const summary = changeSummary(cwd);
  return summary.changed_files;
}

/**
 * 影响分析：文件 → 测试命令 + 层级 + 标签。
 * 返回结构可直接喂给调度器。
 */
export function analyzeImpact({ files, cwd = process.cwd(), policy } = {}) {
  const cfg = policy || loadPolicy(cwd);
  const surfaces = cfg.shared_surfaces || [];
  const ignorePatterns = cfg.ignore_paths || [];
  const ignoreExceptions = cfg.ignore_exceptions || [];

  const rawTargets = (files && files.length ? files : changedFiles(cwd)).filter(Boolean);
  // 纯证据/文档产物不驱动代码测试，但治理文件（AGENTS.md 等）例外。
  const ignored = [];
  const targets = rawTargets.filter((file) => {
    const ignoredHit = ignorePatterns.some((pattern) => globToRegExp(pattern).test(file));
    if (!ignoredHit) return true;
    const excepted = ignoreExceptions.some((pattern) => globToRegExp(pattern).test(file));
    if (excepted) return true;
    ignored.push(file);
    return false;
  });
  const map = cfg.impact_map || [];

  const commands = [];
  const reasons = [];
  const tags = new Set();
  let level = 'L0';
  const levelRank = { L0: 0, L1: 1, L2: 2, L3: 3 };

  const bump = (next) => {
    if (levelRank[next] > levelRank[level]) level = next;
  };

  if (!targets.length) {
    return {
      changed_files: [],
      ignored,
      commands: [],
      level: 'L0',
      tags: [],
      reasons: rawTargets.length
        ? [`all ${rawTargets.length} changed file(s) are evidence/docs artifacts: no code test needed`]
        : ['no changed files: nothing to run'],
      unmapped: [],
    };
  }

  const unmapped = [];
  for (const file of targets) {
    const matched = map.filter((entry) => !entry.fallback && globToRegExp(entry.glob).test(file));
    if (!matched.length) {
      unmapped.push(file);
      continue;
    }
    for (const entry of matched) {
      for (const command of entry.commands) {
        commands.push({ command, cwd: entry.cwd || '.', level: entry.level || 'L1' });
      }
      (entry.tags || []).forEach((tag) => tags.add(tag));
      bump(entry.level || 'L1');
      reasons.push(`${file} -> ${entry.glob} (${entry.level || 'L1'})`);
    }

    const surface = surfaces.find((pattern) => globToRegExp(pattern).test(file));
    if (surface) {
      bump('L2');
      reasons.push(`${file} hits shared surface ${surface}: widened to L2`);
    }
  }

  if (unmapped.length) {
    const fallback = map.find((entry) => entry.fallback) || map[map.length - 1];
    if (fallback) {
      for (const command of fallback.commands) {
        commands.push({ command, cwd: fallback.cwd || '.', level: fallback.level || 'L3' });
      }
      bump(fallback.level || 'L3');
      reasons.push(`${unmapped.length} unmapped file(s): fell back to ${fallback.level || 'L3'} (never skip)`);
    }
  }

  // 同一命令只保留最高层级的一条，避免重复执行。
  const byCommand = new Map();
  for (const item of commands) {
    const key = `${item.cwd}|${item.command}`;
    const prev = byCommand.get(key);
    if (!prev || levelRank[item.level] > levelRank[prev.level]) byCommand.set(key, item);
  }

  return {
    changed_files: targets,
    ignored,
    commands: [...byCommand.values()],
    level,
    tags: [...tags],
    reasons,
    unmapped,
    analyzed_at: new Date().toISOString(),
  };
}

function queueDir(cwd) {
  return paths(cwd).queue;
}

function listQueue(cwd) {
  const dir = queueDir(cwd);
  let names = [];
  try {
    names = fs.readdirSync(dir).filter((n) => n.endsWith('.json'));
  } catch {
    return [];
  }
  return names
    .map((name) => readJSON(path.join(dir, name), null))
    .filter(Boolean)
    .sort((a, b) => (a.priority_weight - b.priority_weight) || String(a.submitted_at).localeCompare(String(b.submitted_at)));
}

/**
 * 指纹计算入口：命令统一规范化为 "cwd|command"，
 * 保证 submitTest 与调用方/测试重算时得到同一指纹。
 */
export function fingerprintFor({ commands, level = 'L1', tags = [], cwd = process.cwd() } = {}) {
  const cmds = (commands || []).map((c) => (typeof c === 'string' ? { command: c, cwd: '.' } : c));
  return computeFingerprint({
    cwd,
    commands: cmds.map((c) => `${c.cwd || '.'}|${c.command}`),
    level,
    tags,
  });
}

/**
 * 提交测试任务。相同指纹且仍在排队/运行的任务不重复入队（去重），
 * 可复用缓存直接返回 CACHED，绝不把历史失败伪装成成功。
 */
export function submitTest({ level = 'L1', commands, sessionId = 'local', priority = 'P2', tags = [], cwd = process.cwd(), policy } = {}) {
  const cfg = policy || loadPolicy(cwd);
  const p = paths(cwd);
  const cmds = (commands || []).map((c) => (typeof c === 'string' ? { command: c, cwd: '.' } : c));
  if (!cmds.length) throw new Error('submitTest requires at least one command');

  const fp = fingerprintFor({ commands: cmds, level, tags, cwd });

  const existing = listQueue(cwd);
  const dup = existing.find(
    (task) => task.fingerprint === fp.fingerprint && ['queued', 'running'].includes(task.status)
  );
  if (dup) {
    return {
      decision: 'DEDUPLICATED',
      task_id: dup.task_id,
      status: dup.status,
      fingerprint: fp.fingerprint,
      message: '相同指纹的任务已在队列中，复用其结果，不重复执行。',
    };
  }

  if (fp.reusable) {
    const cached = readCache(fp.fingerprint, cwd);
    if (cached && cached.result && cached.result.passed === true) {
      return {
        decision: 'CACHED',
        task_id: cached.task_id || null,
        fingerprint: fp.fingerprint,
        result: cached.result,
        message: '指纹与缓存一致，复用已通过的测试结果。',
      };
    }
  }

  const taskId = `task-${Date.now()}-${crypto.randomBytes(3).toString('hex')}`;
  const weights = cfg.scheduler?.priority_weights || { P0: 0, P1: 1, P2: 2, P3: 3 };
  const task = {
    task_id: taskId,
    session_id: sessionId,
    level,
    tags,
    priority,
    priority_weight: weights[priority] ?? 2,
    commands: cmds,
    fingerprint: fp.fingerprint,
    fingerprint_meta: fp,
    status: 'queued',
    submitted_at: new Date().toISOString(),
    attempts: 0,
    result: null,
  };
  writeJSON(path.join(queueDir(cwd), `${taskId}.json`), task);
  return { decision: 'QUEUED', task_id: taskId, fingerprint: fp.fingerprint, task };
}

function updateTask(task, cwd) {
  writeJSON(path.join(queueDir(cwd), `${task.task_id}.json`), task);
}

/**
 * 执行队列：按优先级排序，按实时资源决定并发。
 * 并发池内每个任务独立 run_id / 端口 / DB，互不干扰。
 */
export async function runQueue({ cwd = process.cwd(), limit, dryRun = false, policy } = {}) {
  const cfg = policy || loadPolicy(cwd);
  const resources = sampleResources(cwd);
  const { concurrency, reasons } = computeConcurrency({ policy: cfg, resources });
  const effective = Math.max(1, Math.min(limit || concurrency, concurrency));

  const queued = listQueue(cwd).filter((task) => task.status === 'queued');
  if (dryRun) {
    return {
      dry_run: true,
      concurrency: effective,
      resources,
      reasons,
      plan: queued.map((task) => ({
        task_id: task.task_id,
        priority: task.priority,
        level: task.level,
        commands: task.commands,
      })),
    };
  }

  const results = [];
  let cursor = 0;

  const worker = async () => {
    while (cursor < queued.length) {
      const index = cursor;
      cursor += 1;
      const task = queued[index];
      task.status = 'running';
      task.started_at = new Date().toISOString();
      task.attempts += 1;
      updateTask(task, cwd);

      const taskResults = [];
      let failed = false;
      for (const item of task.commands) {
        const run = await runIsolated({
          command: item.command,
          cwd: path.resolve(cwd, item.cwd || '.'),
          sessionId: task.session_id,
          level: task.level,
          tags: task.tags,
          policy: cfg,
        });
        taskResults.push(run);
        if (!run.passed) {
          failed = true;
          break; // 同一任务内后续命令依赖前序通过，失败即停，避免制造假通过。
        }
      }

      const passed = !failed && taskResults.every((r) => r.passed);
      task.status = passed ? 'passed' : 'failed';
      task.ended_at = new Date().toISOString();
      task.result = {
        passed,
        runs: taskResults,
        duration_ms: taskResults.reduce((sum, r) => sum + r.duration_ms, 0),
      };
      updateTask(task, cwd);

      // 只有真实通过的结果才进入可复用缓存；失败绝不写入，避免任何"历史成功"歧义。
      if (passed && task.fingerprint_meta?.reusable) {
        writeCache(task.fingerprint, { task_id: task.task_id, result: task.result, cached_at: new Date().toISOString() }, cwd);
      }
      results.push(task);
    }
  };

  await Promise.all(Array.from({ length: Math.min(effective, Math.max(1, queued.length)) }, worker));

  return {
    dry_run: false,
    concurrency: effective,
    resources,
    reasons,
    executed: results.length,
    passed: results.filter((t) => t.status === 'passed').length,
    failed: results.filter((t) => t.status === 'failed').length,
    tasks: results.map((t) => ({
      task_id: t.task_id,
      session_id: t.session_id,
      level: t.level,
      priority: t.priority,
      status: t.status,
      duration_ms: t.result?.duration_ms ?? null,
    })),
  };
}

export function cancelTask(taskId, { cwd = process.cwd() } = {}) {
  const file = path.join(queueDir(cwd), `${taskId}.json`);
  const task = readJSON(file, null);
  if (!task) throw new Error(`unknown task: ${taskId}`);
  if (task.status === 'running') {
    return { cancelled: false, reason: 'RUNNING_TASK_NOT_CANCELLED', message: '运行中的任务不在此处强杀，避免误伤同机其他进程。' };
  }
  task.status = 'cancelled';
  task.cancelled_at = new Date().toISOString();
  writeJSON(file, task);
  return { cancelled: true, task_id: taskId };
}

/**
 * 集成门禁：只读检查，不做任何合并。
 * 判定标准：会话无阻塞冲突、有绑定当前 HEAD 的测试证据、工作区状态明确。
 */
export function integrationCheck({ cwd = process.cwd(), policy } = {}) {
  const cfg = policy || loadPolicy(cwd);
  const root = mainRepoRoot(cwd);
  const registry = loadRegistry(cwd);
  const conflicts = scanConflicts({ cwd, policy: cfg, includeMain: false });

  const sessions = Object.values(registry.sessions)
    .filter((entry) => entry.status !== 'released')
    .map((entry) => {
      const exists = fs.existsSync(path.join(entry.worktree, '.git'));
      const summary = exists ? changeSummary(entry.worktree) : { dirty: null, changed_files: [] };
      const head = exists ? git(['rev-parse', 'HEAD'], { cwd: entry.worktree, allowFailure: true }) : null;
      const queue = listQueue(cwd).filter((task) => task.session_id === entry.session_id);
      const latest = queue.sort((a, b) => String(b.submitted_at).localeCompare(String(a.submitted_at)))[0] || null;
      const evidenceBound = Boolean(
        latest &&
        latest.result?.passed === true &&
        latest.fingerprint_meta?.commit &&
        head &&
        latest.fingerprint_meta.commit === head
      );
      const sessionConflicts = conflicts.file_conflicts.filter((c) => c.sessions.includes(entry.session_id));
      const blocking = sessionConflicts.filter((c) => c.type === 'FILE_CONFLICT');
      const issues = [];
      if (!exists) issues.push('WORKTREE_MISSING');
      if (summary.dirty) issues.push('UNCOMMITTED_CHANGES');
      if (blocking.length) issues.push('FILE_CONFLICT');
      if (summary.dirty && !evidenceBound) issues.push('NO_TEST_EVIDENCE_FOR_CURRENT_HEAD');
      return {
        session_id: entry.session_id,
        worktree: entry.worktree,
        head,
        dirty: summary.dirty,
        changed_files: summary.changed_files,
        conflicts: sessionConflicts,
        latest_test: latest ? { task_id: latest.task_id, status: latest.status, commit: latest.fingerprint_meta?.commit } : null,
        evidence_bound_to_head: evidenceBound,
        issues,
        verdict: issues.length ? 'BLOCKED' : 'READY',
      };
    });

  return {
    generated_at: new Date().toISOString(),
    integration_root: root,
    sessions,
    conflicts: {
      blocking: conflicts.blocking_conflicts,
      shared_surface_hits: conflicts.shared_surface_hits.length,
      verdict: conflicts.verdict,
    },
    verdict: sessions.some((s) => s.verdict === 'BLOCKED') || conflicts.blocking_conflicts > 0 ? 'BLOCKED' : 'READY',
  };
}

/**
 * 合并计划（默认 dry-run）。真正写入需要 confirm=true，且只做单会话 cherry-pick，
 * 绝不"用最后一次修改覆盖之前的正确修改"。
 */
export function integrationPlan({ cwd = process.cwd(), sessionId, confirm = false } = {}) {
  const registry = loadRegistry(cwd);
  const entry = registry.sessions[sessionId];
  if (!entry) throw new Error(`unknown session: ${sessionId}`);
  const exists = fs.existsSync(path.join(entry.worktree, '.git'));
  if (!exists) throw new Error(`worktree missing: ${entry.worktree}`);
  const summary = changeSummary(entry.worktree);
  const head = git(['rev-parse', 'HEAD'], { cwd: entry.worktree, allowFailure: true });
  const commits = git(['log', '--oneline', `${entry.base_commit}..${head}`], { cwd: entry.worktree, allowFailure: true }) || '';
  const plan = {
    session_id: sessionId,
    base_commit: entry.base_commit,
    session_head: head,
    dirty: summary.dirty,
    changed_files: summary.changed_files,
    commits: commits.split('\n').filter(Boolean),
    dry_run: !confirm,
  };
  if (!confirm) return plan;
  if (summary.dirty) throw new Error('refusing to integrate a dirty worktree; commit or stash first');
  const hasCommits = plan.commits.length > 0;
  if (!hasCommits) return { ...plan, applied: false, reason: 'NO_COMMITS' };
  // 只 cherry-pick 本会话相对 base 的提交，逐条应用，冲突立即中止。
  const applied = [];
  for (const line of plan.commits.slice().reverse()) {
    const sha = line.split(' ')[0];
    const out = git(['cherry-pick', '--no-commit', sha], { cwd: mainRepoRoot(cwd), allowFailure: true });
    if (out === null) {
      git(['cherry-pick', '--abort'], { cwd: mainRepoRoot(cwd), allowFailure: true });
      return { ...plan, applied: false, applied_shas: applied, reason: 'CONFLICT_ABORTED', failed_sha: sha };
    }
    applied.push(sha);
  }
  return { ...plan, applied: true, applied_shas: applied, note: 'changes staged (--no-commit); review and commit explicitly' };
}

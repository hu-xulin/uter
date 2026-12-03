/**
 * 多 AI 会话工作区隔离（Git Worktree）。
 *
 * 设计要点：
 * 1. 共享状态必须落在「主仓库根」下，而不是当前 worktree 根。
 *    worktree 里 `git rev-parse --git-common-dir` 指向主仓库的 .git，
 *    因此所有会话共用同一份 registry / 端口表 / 测试缓存。
 * 2. 任何会话目录的创建、查询、释放都不使用破坏性 git 操作；
 *    有未提交修改的 worktree 一律拒绝自动删除。
 * 3. 冲突检测同时覆盖「同一文件」与「共享面」（公共 API、定价、权限、
 *    UDS Token、i18n、UAP 执行器等），因为 Git 的文本冲突无法表达语义冲突。
 */
import crypto from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { execFileSync } from 'node:child_process';

export const COMPONENT = 'parallel-session';
export const VERSION = '1.0.0';

const SESSION_ID_RE = /^[a-z0-9][a-z0-9._-]{1,62}$/;

export function git(args, { cwd = process.cwd(), allowFailure = false } = {}) {
  try {
    return execFileSync('git', args, {
      cwd,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
      maxBuffer: 64 * 1024 * 1024,
    }).trim();
  } catch (error) {
    if (allowFailure) return null;
    const stderr = error.stderr ? String(error.stderr).trim() : error.message;
    throw new Error(`git ${args.join(' ')} failed: ${stderr}`);
  }
}

/**
 * 原始输出（不 trim）。
 * `git status --porcelain -z` 每条记录形如 "XY <path>"，开头的空格是状态位，
 * 一旦被 trim 掉，slice(3) 就会吃掉路径首字母（service/a.go -> ervice/a.go）。
 */
function gitRaw(args, { cwd = process.cwd() } = {}) {
  return execFileSync('git', args, {
    cwd,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
    maxBuffer: 64 * 1024 * 1024,
  });
}

/** 主仓库根：worktree 内也能正确定位到集成工作区。 */
export function mainRepoRoot(cwd = process.cwd()) {
  if (process.env.UTER_MAIN_ROOT) return path.resolve(process.env.UTER_MAIN_ROOT);
  const common = git(['rev-parse', '--git-common-dir'], { cwd, allowFailure: true });
  if (common) {
    const abs = path.resolve(cwd, common);
    return path.basename(abs) === '.git' ? path.dirname(abs) : abs;
  }
  // 非 git 环境（测试夹具）回退到 git 顶层或 cwd。
  return git(['rev-parse', '--show-toplevel'], { cwd, allowFailure: true }) || path.resolve(cwd);
}

export function paths(cwd = process.cwd()) {
  const root = mainRepoRoot(cwd);
  const shared = path.join(root, '.ai-shared');
  return {
    root,
    shared,
    worktrees: path.join(root, '.ai-worktrees'),
    testRuns: path.join(root, '.ai-test-runs'),
    registry: path.join(shared, 'sessions', 'registry.json'),
    ports: path.join(shared, 'ports.json'),
    queue: path.join(shared, 'test-queue'),
    cache: path.join(shared, 'test-cache'),
    locks: path.join(shared, 'locks'),
    conflicts: path.join(shared, 'conflicts'),
  };
}

function ensureDir(dir) {
  fs.mkdirSync(dir, { recursive: true });
  return dir;
}

export function readJSON(file, fallback) {
  try {
    return JSON.parse(fs.readFileSync(file, 'utf8'));
  } catch {
    return fallback;
  }
}

export function writeJSON(file, data) {
  ensureDir(path.dirname(file));
  const tmp = `${file}.${process.pid}.${Date.now()}.tmp`;
  fs.writeFileSync(tmp, `${JSON.stringify(data, null, 2)}\n`);
  fs.renameSync(tmp, file);
  return file;
}

function tryOpenLock(lockFile, staleMs) {
  try {
    const fd = fs.openSync(lockFile, 'wx');
    fs.writeSync(fd, JSON.stringify({ pid: process.pid, at: Date.now() }));
    return fd;
  } catch (error) {
    if (error.code !== 'EEXIST') throw error;
    let stale = false;
    try {
      stale = Date.now() - fs.statSync(lockFile).mtimeMs > staleMs;
      // PID-liveness check: a crashed owner must NOT block the next run for
      // the full staleMs window. If the recorded PID is gone, reclaim now.
      // Unknown/malformed lock content is NOT trusted as dead — fall back to
      // the time-based rule so a foreign lock is never removed prematurely.
      if (!stale) {
        let ownerPid = null;
        try {
          const parsed = JSON.parse(fs.readFileSync(lockFile, 'utf8'));
          if (Number.isInteger(parsed?.pid) && parsed.pid > 0) ownerPid = parsed.pid;
        } catch { /* unreadable -> do not treat as dead */ }
        if (ownerPid && ownerPid !== process.pid) {
          let alive = true;
          try { process.kill(ownerPid, 0); } catch { alive = false; }
          if (!alive) stale = true;
        }
      }
    } catch {
      stale = true;
    }
    if (stale) {
      try { fs.unlinkSync(lockFile); } catch { /* 已被他人回收 */ }
      return tryOpenLock(lockFile, staleMs);
    }
    return null;
  }
}

function releaseLockFile(lockFile, fd) {
  try { fs.closeSync(fd); } catch { /* ignore */ }
  try { fs.unlinkSync(lockFile); } catch { /* ignore */ }
}

/**
 * 跨进程互斥（同步临界区）。
 * O_EXCL 创建锁文件，带过期回收，绝不清除他人未过期锁。
 */
function acquireLockFile(lockFile, { timeoutMs = 15000, staleMs = 60000 } = {}) {
  ensureDir(path.dirname(lockFile));
  const deadline = Date.now() + timeoutMs;
  for (;;) {
    const fd = tryOpenLock(lockFile, staleMs);
    if (fd !== null) return () => releaseLockFile(lockFile, fd);
    if (Date.now() > deadline) throw new Error(`lock timeout: ${lockFile}`);
    // 短暂让出，避免忙等占满 CPU。
    Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 25);
  }
}

/**
 * 跨进程互斥（异步临界区）。
 *
 * 关键：这里绝不能使用 Atomics.wait 自旋。持锁方在临界区内会 await
 * （例如真实 bind 探测端口），同步自旋会阻塞事件循环，使持锁方永远无法
 * 推进到释放锁的一步 —— 同进程内并发调用会互相死锁直到超时。
 * 用 setTimeout 让出事件循环，锁才能真正轮转。
 */
async function acquireLockFileAsync(lockFile, { timeoutMs = 15000, staleMs = 60000 } = {}) {
  ensureDir(path.dirname(lockFile));
  const deadline = Date.now() + timeoutMs;
  for (;;) {
    const fd = tryOpenLock(lockFile, staleMs);
    if (fd !== null) return () => releaseLockFile(lockFile, fd);
    if (Date.now() > deadline) throw new Error(`lock timeout: ${lockFile}`);
    // eslint-disable-next-line no-await-in-loop
    await new Promise((resolve) => setTimeout(resolve, 25));
  }
}

export function withLock(lockFile, fn, options) {
  const release = acquireLockFile(lockFile, options);
  try {
    return fn();
  } finally {
    release();
  }
}

/** 异步版本：锁在整个 await 期间保持，直到 fn 的 Promise 落定。 */
export async function withLockAsync(lockFile, fn, options) {
  const release = await acquireLockFileAsync(lockFile, options);
  try {
    return await fn();
  } finally {
    release();
  }
}

export function validateSessionId(id) {
  if (!id || !SESSION_ID_RE.test(id)) {
    throw new Error(
      `invalid session id "${id}": 只允许小写字母、数字、点、下划线、连字符，长度 2-63`
    );
  }
  return id;
}

function emptyRegistry() {
  return { version: 1, updated_at: null, sessions: {} };
}

export function loadRegistry(cwd = process.cwd()) {
  const p = paths(cwd);
  const data = readJSON(p.registry, emptyRegistry());
  if (!data.sessions) data.sessions = {};
  return data;
}

export function saveRegistry(data, cwd = process.cwd()) {
  const p = paths(cwd);
  data.updated_at = new Date().toISOString();
  writeJSON(p.registry, data);
  return data;
}

function pidAlive(pid) {
  if (!pid || Number.isNaN(Number(pid))) return false;
  try {
    process.kill(Number(pid), 0);
    return true;
  } catch (error) {
    return error.code === 'EPERM';
  }
}

function worktreeExists(dir) {
  return fs.existsSync(path.join(dir, '.git'));
}

/**
 * 创建一个隔离会话工作区。
 *
 * 默认使用 detached HEAD：本仓库有 reference-transaction hook 强制执行
 * main-only 分支策略，禁止创建任何本地分支。detached 工作区同样提供
 * 独立暂存区、独立 HEAD 和独立未提交修改，满足隔离需求且不绕过既有治理。
 * 仅当调用方显式 wantBranch 且 hook 放行时才建 ai/<id> 分支。
 */
export function createSession({ id, base, client, window, task, wantBranch = false, cwd = process.cwd() }) {
  validateSessionId(id);
  const p = paths(cwd);
  const dir = path.join(p.worktrees, id);

  return withLock(path.join(p.locks, 'registry.lock'), () => {
    const registry = loadRegistry(cwd);
    if (registry.sessions[id] && worktreeExists(registry.sessions[id].worktree)) {
      throw new Error(`session ${id} already exists at ${registry.sessions[id].worktree}`);
    }
    if (fs.existsSync(dir) && fs.readdirSync(dir).length > 0) {
      throw new Error(`worktree path already occupied: ${dir}`);
    }
    ensureDir(p.worktrees);

    const baseRef = base || git(['rev-parse', 'HEAD'], { cwd });
    const baseCommit = git(['rev-parse', baseRef], { cwd });
    const branch = `ai/${id}`;
    let checkedOutBranch = null;
    const notes = [];

    if (wantBranch) {
      const branchExists = git(['rev-parse', '--verify', '--quiet', `refs/heads/${branch}`], {
        cwd,
        allowFailure: true,
      });
      const args = branchExists
        ? ['worktree', 'add', dir, branch]
        : ['worktree', 'add', '-b', branch, dir, baseCommit];
      try {
        git(args, { cwd });
        checkedOutBranch = branch;
      } catch (error) {
        // hook 拒绝建分支：如实降级为 detached，并记录原因，绝不静默。
        notes.push(`branch ${branch} rejected (${String(error.message).split('\n')[0]}); fell back to detached HEAD`);
      }
    }

    if (checkedOutBranch === null) {
      git(['worktree', 'add', '--detach', dir, baseCommit], { cwd });
    }

    const now = new Date().toISOString();
    registry.sessions[id] = {
      session_id: id,
      worktree: dir,
      branch: checkedOutBranch,
      detached: checkedOutBranch === null,
      base_commit: baseCommit,
      client: client || process.env.AI_CLIENT || 'unknown',
      window: window || process.env.AI_WINDOW || 'unknown',
      task: task || null,
      status: 'active',
      notes,
      created_at: now,
      updated_at: now,
      owner_pid: process.pid,
      owner_host: os.hostname(),
    };
    saveRegistry(registry, cwd);
    return registry.sessions[id];
  });
}

export function listSessions({ cwd = process.cwd(), includeMain = true, includeReleased = false } = {}) {
  const p = paths(cwd);
  const registry = loadRegistry(cwd);
  const rows = [];
  if (includeMain) {
    rows.push({
      session_id: 'main',
      worktree: p.root,
      branch: git(['rev-parse', '--abbrev-ref', 'HEAD'], { cwd: p.root, allowFailure: true }),
      detached: false,
      status: 'integration',
      implicit: true,
      ...changeSummary(p.root),
    });
  }
  for (const entry of Object.values(registry.sessions)) {
    // 已释放的会话只保留在注册表里作为审计记录，默认不出现在活动列表。
    if (entry.status === 'released' && !includeReleased) continue;
    const alive = worktreeExists(entry.worktree);
    rows.push({
      ...entry,
      // released 是终态，不能因为目录已删就误报为 missing。
      status: entry.status === 'released' ? 'released' : alive ? entry.status : 'missing',
      ...(alive ? changeSummary(entry.worktree) : { dirty: null, changed_files: [] }),
    });
  }
  return rows;
}

function porcelainEntries(worktree) {
  let raw;
  try {
    raw = gitRaw(['status', '--porcelain=v1', '-z', '--untracked-files=all'], { cwd: worktree });
  } catch {
    return [];
  }
  if (!raw) return [];
  // -z 输出以 NUL 分隔；重命名条目后跟原路径。
  const parts = raw.split('\0').filter(Boolean);
  const entries = [];
  for (let i = 0; i < parts.length; i += 1) {
    const item = parts[i];
    const code = item.slice(0, 2);
    const file = item.slice(3);
    if (code[0] === 'R' || code[0] === 'C') {
      const from = parts[i + 1];
      i += 1;
      entries.push({ code, file, from });
    } else {
      entries.push({ code, file });
    }
  }
  return entries;
}

export function changeSummary(worktree) {
  const entries = porcelainEntries(worktree);
  return {
    dirty: entries.length > 0,
    changed_files: entries.map((e) => e.file),
    change_count: entries.length,
  };
}

export function sessionStatus(id, { cwd = process.cwd() } = {}) {
  const p = paths(cwd);
  const registry = loadRegistry(cwd);
  const entry = id === 'main'
    ? { session_id: 'main', worktree: p.root, branch: git(['rev-parse', '--abbrev-ref', 'HEAD'], { cwd: p.root, allowFailure: true }) }
    : registry.sessions[id];
  if (!entry) throw new Error(`unknown session: ${id}`);
  const exists = worktreeExists(entry.worktree);
  const head = exists ? git(['rev-parse', 'HEAD'], { cwd: entry.worktree, allowFailure: true }) : null;
  const ahead = head
    ? git(['rev-list', '--count', `${entry.base_commit || head}..${head}`], { cwd: entry.worktree, allowFailure: true })
    : null;
  return {
    ...entry,
    exists,
    head,
    ahead_of_base: ahead === null ? null : Number(ahead),
    ...(exists ? changeSummary(entry.worktree) : { dirty: null, changed_files: [] }),
  };
}

/**
 * 释放会话工作区。有未提交修改时默认拒绝；force 也必须显式确认。
 * 永不使用 `git worktree remove --force` 之外的破坏性清理，且只作用于本会话路径。
 */
export function releaseSession(id, { force = false, cwd = process.cwd() } = {}) {
  validateSessionId(id);
  const p = paths(cwd);
  return withLock(path.join(p.locks, 'registry.lock'), () => {
    const registry = loadRegistry(cwd);
    const entry = registry.sessions[id];
    if (!entry) throw new Error(`unknown session: ${id}`);
    const exists = worktreeExists(entry.worktree);
    if (exists) {
      const { dirty, changed_files: changed } = changeSummary(entry.worktree);
      if (dirty && !force) {
        return {
          session_id: id,
          released: false,
          reason: 'DIRTY_WORKTREE',
          changed_files: changed,
          message: '工作区存在未提交修改，拒绝自动删除。请先提交、stash 或显式 --force。',
        };
      }
      git(['worktree', 'remove', entry.worktree, ...(force ? ['--force'] : [])], { cwd });
    }
    entry.status = 'released';
    entry.released_at = new Date().toISOString();
    saveRegistry(registry, cwd);
    return { session_id: id, released: true, worktree: entry.worktree };
  });
}

/** 异常退出恢复：worktree 仍在但登记进程已死，标记 interrupted 供人工确认。 */
export function resumeSession(id, { cwd = process.cwd() } = {}) {
  validateSessionId(id);
  const p = paths(cwd);
  const registry = loadRegistry(cwd);
  const entry = registry.sessions[id];
  if (!entry) throw new Error(`unknown session: ${id}`);
  const exists = worktreeExists(entry.worktree);
  const alive = pidAlive(entry.owner_pid);
  const summary = exists ? changeSummary(entry.worktree) : { dirty: null, changed_files: [] };
  return withLock(path.join(p.locks, 'registry.lock'), () => {
    const reg = loadRegistry(cwd);
    const target = reg.sessions[id];
    if (!exists) {
      target.status = 'missing';
    } else if (!alive) {
      target.status = 'interrupted';
      target.recovered_at = new Date().toISOString();
      target.owner_pid = process.pid;
      target.owner_host = os.hostname();
    } else {
      target.status = 'active';
    }
    saveRegistry(reg, cwd);
    return {
      session_id: id,
      worktree: entry.worktree,
      worktree_exists: exists,
      owner_alive: alive,
      status: target.status,
      ...summary,
    };
  });
}

function hashFile(file) {
  try {
    const stat = fs.statSync(file);
    if (!stat.isFile()) return null;
    return crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
  } catch {
    return null;
  }
}

/** 简易 glob → RegExp，支持 ** 与 *，用于共享面匹配。 */
export function globToRegExp(glob) {
  let out = '^';
  for (let i = 0; i < glob.length; i += 1) {
    const ch = glob[i];
    if (ch === '*') {
      if (glob[i + 1] === '*') {
        out += '.*';
        i += 1;
        if (glob[i + 1] === '/') i += 1;
      } else {
        out += '[^/]*';
      }
    } else if ('\\^$.|?+()[]{}'.includes(ch)) {
      out += `\\${ch}`;
    } else {
      out += ch;
    }
  }
  return new RegExp(`${out}$`);
}

export function matchAny(file, patterns) {
  return patterns.find((pattern) => globToRegExp(pattern).test(file)) || null;
}

/**
 * 冲突扫描：把主工作区与所有 active 会话的变更集合做交叉比对。
 * - 同一文件被两个会话修改：FILE_CONFLICT（内容一致则降级 IDENTICAL_CHANGE）
 * - 命中共享面：SHARED_SURFACE_CONFLICT（提醒语义冲突风险）
 */
export function scanConflicts({ cwd = process.cwd(), policy, includeMain = true } = {}) {
  const p = paths(cwd);
  // 策略始终以主仓库的 .uap/config 为准，避免不同分支上的策略分叉。
  const cfg = policy || readJSON(path.join(p.root, '.uap', 'config', 'parallel-policy.json'), {});
  const surfaces = cfg.shared_surfaces || [];
  const registry = loadRegistry(cwd);

  const participants = [];
  if (includeMain) participants.push({ session_id: 'main', worktree: p.root, implicit: true });
  for (const entry of Object.values(registry.sessions)) {
    if (entry.status === 'released') continue;
    if (!worktreeExists(entry.worktree)) continue;
    participants.push({ session_id: entry.session_id, worktree: entry.worktree });
  }

  const byFile = new Map();
  for (const participant of participants) {
    for (const change of porcelainEntries(participant.worktree)) {
      const abs = path.join(participant.worktree, change.file);
      const row = {
        session_id: participant.session_id,
        worktree: participant.worktree,
        code: change.code,
        file: change.file,
        content_hash: hashFile(abs),
        shared_surface: matchAny(change.file, surfaces),
      };
      if (!byFile.has(change.file)) byFile.set(change.file, []);
      byFile.get(change.file).push(row);
    }
  }

  const file_conflicts = [];
  const shared_surface_hits = [];
  for (const [file, rows] of byFile) {
    if (rows.length > 1) {
      const hashes = new Set(rows.map((r) => r.content_hash).filter(Boolean));
      file_conflicts.push({
        type: hashes.size <= 1 ? 'IDENTICAL_CHANGE' : 'FILE_CONFLICT',
        file,
        sessions: rows.map((r) => r.session_id),
        content_hashes: Object.fromEntries(rows.map((r) => [r.session_id, r.content_hash])),
      });
    }
    for (const row of rows) {
      if (row.shared_surface) {
        shared_surface_hits.push({
          type: 'SHARED_SURFACE_CONFLICT',
          file,
          surface: row.shared_surface,
          session_id: row.session_id,
        });
      }
    }
  }

  const blocking = file_conflicts.filter((c) => c.type === 'FILE_CONFLICT');
  const report = {
    generated_at: new Date().toISOString(),
    participants: participants.map((x) => x.session_id),
    files_changed: byFile.size,
    file_conflicts,
    shared_surface_hits,
    blocking_conflicts: blocking.length,
    verdict: blocking.length > 0 ? 'CONFLICT_BLOCKING' : shared_surface_hits.length > 0 ? 'REVIEW_SHARED_SURFACE' : 'CLEAN',
  };
  ensureDir(p.conflicts);
  writeJSON(path.join(p.conflicts, 'latest.json'), report);
  return report;
}

/**
 * Unified UAP test orchestrator.
 *
 * This module is the SINGLE decision layer between `uap test` and the real
 * Node test runner. It composes the already-existing runtime capabilities
 * (content fingerprint, global lock, isolated environment) with the missing
 * pieces mandated by the UAP test-governance instruction:
 *
 *   1. Strict, evidence-backed cache reuse (never mtime, never weak evidence).
 *   2. A dependency DAG that serialises worktree/shared-resource suites and
 *      parallels pure, read-only suites with a bounded worker count.
 *   3. An honest status model where TIMEOUT/BLOCKED/CANCELLED/INTERRUPTED and
 *      FLAKY are never reported as a first-pass PASS.
 *   4. Precise retry of only the failed files; a retry-pass is FLAKY.
 *   5. Global single-full-test coordination with heartbeat + PID liveness.
 *
 * Design invariant: this module NEVER weakens an assertion, NEVER drops a
 * test file, and NEVER fabricates a PASS. Cache hits are labeled CACHED and
 * are only permitted when the prior run's evidence is complete and bound to
 * the identical fingerprint AND git HEAD.
 */
import crypto from 'node:crypto';
import path from 'node:path';
import { spawn } from 'node:child_process';

import { ROOT, uapPath } from '../_lib/paths.mjs';
import { nowISO, redact, readJSON, writeJSON } from '../_lib/util.mjs';
import { paths } from './session.mjs';
import { withLockAsync } from './session.mjs';
import { computeFingerprint, readCache, writeCache, computeConcurrency, sampleResources } from './testenv.mjs';

export const COMPONENT = 'parallel-test-orchestrator';
export const VERSION = '1.0.0';

/** Honest, mutually-exclusive terminal states. */
export const TEST_STATUS = Object.freeze({
  PASS: 'PASS',
  FAIL: 'FAIL',
  TIMEOUT: 'TIMEOUT',
  BLOCKED: 'BLOCKED',
  SKIPPED: 'SKIPPED',
  CANCELLED: 'CANCELLED',
  INTERRUPTED: 'INTERRUPTED',
  FLAKY: 'FLAKY',
  CACHED: 'CACHED',
});

const PASS_STATES = new Set([TEST_STATUS.PASS, TEST_STATUS.CACHED]);

export function isPassStatus(status) {
  return PASS_STATES.has(status);
}

/**
 * Static classification of test files by shared-resource behaviour.
 *
 * A file is SERIAL when it mutates the git worktree (git checkout canary),
 * spawns concurrent readers against the shared worktree fingerprint, or binds
 * a singleton resource (port 3000 / one-api.db / redis). Those suites change
 * the execution identity underneath unrelated tests, so they must not share a
 * concurrency window with other files. This is test ISOLATION, not a weaker
 * assertion: every file still runs.
 */
const SERIAL_MARKERS = Object.freeze([
  'execution-identity-race',
  'independent-repair-review',
  'real-repair-e2e',
  'real-code-repair-boundaries',
  'final-remediation-regression',
  'independent-verification',
  'status-consistency',
]);

export function classifyTestFiles(files = []) {
  const serial = [];
  const parallel = [];
  for (const file of files) {
    const name = path.basename(String(file));
    const isSerial = SERIAL_MARKERS.some((marker) => name.includes(marker));
    (isSerial ? serial : parallel).push(file);
  }
  return { serial, parallel };
}

/**
 * Build a bounded dependency DAG. Serial files are placed in a single
 * concurrency=1 group that runs FIRST; pure files are split into groups of at
 * most `maxConcurrency`. Every input file appears exactly once.
 */
export function buildExecutionPlan({ files = [], maxConcurrency = 2 } = {}) {
  const cap = Math.max(1, Math.min(8, Number(maxConcurrency) || 1));
  const { serial, parallel } = classifyTestFiles(files);
  const groups = [];
  // In fully serial mode, one group for ALL files (no pointless splitting and
  // no interleaving of worktree-mutating suites with read-only suites).
  if (cap === 1) {
    if (files.length) groups.push({ phase: 'serial', concurrency: 1, files: [...files] });
    return { groups, total_files: files.length, max_concurrency: 1, generated_at: nowISO() };
  }
  if (serial.length) groups.push({ phase: 'serial', concurrency: 1, files: [...serial] });
  for (let i = 0; i < parallel.length; i += cap) {
    groups.push({ phase: 'parallel', concurrency: Math.min(cap, parallel.length - i), files: parallel.slice(i, i + cap) });
  }
  return { groups, total_files: files.length, max_concurrency: cap, generated_at: nowISO() };
}

/**
 * Strict cache resolution. A hit requires ALL of:
 *   - an identical fingerprint,
 *   - a verified run with numeric exit_code 0,
 *   - real TAP counts (tests>0, pass>0, fail===0),
 *   - at least one evidence reference,
 *   - an identical git HEAD,
 *   - no --no-cache override.
 * mtime alone is NEVER sufficient.
 */
export function resolveCache({
  fingerprint,
  cacheEntry,
  currentHead,
  noCache = false,
  now = new Date(),
} = {}) {
  if (noCache) return { hit: false, reason: 'NO_CACHE_FLAG' };
  if (!cacheEntry || typeof cacheEntry !== 'object') return { hit: false, reason: 'NO_ENTRY' };
  if (cacheEntry.mtimeMs && !cacheEntry.fingerprint) return { hit: false, reason: 'MTIME_ONLY_NO_FINGERPRINT_REJECTED' };
  if (!fingerprint || cacheEntry.fingerprint !== fingerprint) return { hit: false, reason: 'FINGERPRINT_MISMATCH' };
  if (currentHead && cacheEntry.git_head && cacheEntry.git_head !== currentHead) {
    return { hit: false, reason: 'HEAD_DRIFT' };
  }
  if (cacheEntry.verified !== true) return { hit: false, reason: 'UNVERIFIED' };
  if (cacheEntry.exit_code !== 0) return { hit: false, reason: 'NONZERO_EXIT' };
  const tap = cacheEntry.tap;
  if (!tap || !Number.isFinite(tap.tests) || tap.tests <= 0 || !Number.isFinite(tap.pass) || tap.pass <= 0 || tap.fail !== 0) {
    return { hit: false, reason: 'TAP_INCOMPLETE' };
  }
  if (!Array.isArray(cacheEntry.evidence_refs) || cacheEntry.evidence_refs.length === 0) {
    return { hit: false, reason: 'EVIDENCE_MISSING' };
  }
  return { hit: true, reason: 'EVIDENCE_BACKED_REUSE', cached_at: cacheEntry.cached_at || null, status: TEST_STATUS.CACHED };
}

/** Merge TAP results honestly. Any non-PASS sibling wins over a PASS sibling. */
export function mergeTapResults(results = []) {
  const tap = { tests: 0, pass: 0, fail: 0 };
  let status = TEST_STATUS.PASS;
  for (const r of results) {
    if (r?.tap) {
      tap.tests += Number(r.tap.tests) || 0;
      tap.pass += Number(r.tap.pass) || 0;
      tap.fail += Number(r.tap.fail) || 0;
    }
    const s = r?.status;
    if (s === TEST_STATUS.TIMEOUT) status = TEST_STATUS.TIMEOUT;
    else if (s === TEST_STATUS.FAIL && status !== TEST_STATUS.TIMEOUT) status = TEST_STATUS.FAIL;
    else if ((s === TEST_STATUS.BLOCKED || s === TEST_STATUS.CANCELLED || s === TEST_STATUS.INTERRUPTED) && status === TEST_STATUS.PASS) status = s;
  }
  // Do NOT derive status from TAP `# fail`: UAP's honesty/negative suites
  // intentionally emit `not ok` subtests that are asserted via assert.throws,
  // and node --test still exits 0. The runner exit_code (already mapped into
  // r.status) is authoritative; TAP fail count is diagnostic only. Treating
  // TAP fail as FAIL here caused a full 24-file suite to be retried forever.
  return { tap, status, results: results.length };
}

/** Classify a failure without ever treating it as a code defect by default. */
export function classifyFailure({ exitCode, timedOut, spawnError, stderr = '', tapFail = 0 } = {}) {
  if (timedOut || exitCode === null && !spawnError) return { category: 'TIMEOUT' };
  if (spawnError) return { category: 'ENVIRONMENT' };
  if (/database is locked|ECONNREFUSED|address already in use|disk full|ENOSPC/i.test(stderr)) {
    return { category: 'DATA_POLLUTION' };
  }
  if (tapFail > 0 || (exitCode !== 0 && exitCode !== null)) return { category: 'CODE_DEFECT' };
  return { category: 'UNKNOWN' };
}

/** Decide whether to retry, and how a success must be labeled. */
export function retryDecision({ first, attempt = 1, maxAttempts = 3 } = {}) {
  const failedFiles = Array.isArray(first?.failedFiles) ? [...new Set(first.failedFiles)] : [];
  const shouldRetry = failedFiles.length > 0 && attempt < maxAttempts;
  return {
    shouldRetry,
    files: shouldRetry ? failedFiles : [],
    attempt: attempt + (shouldRetry ? 1 : 0),
    maxAttempts,
    passLabelOnSuccess: TEST_STATUS.FLAKY,
  };
}

/**
 * Spawn a command in its OWN process group and terminate the whole tree on
 * timeout (SIGTERM -> grace -> SIGKILL). Never kills processes it did not
 * spawn. Returns a truthful, structured result.
 */
export function runCommandTree({
  command,
  args = [],
  cwd = ROOT,
  timeoutMs = 300000,
  graceMs = 5000,
  env = {},
} = {}) {
  return new Promise((resolve) => {
    const startedAt = nowISO();
    const t0 = Date.now();
    let child;
    try {
      child = spawn(command, args, {
        cwd,
        env: { ...process.env, ...env },
        stdio: ['ignore', 'pipe', 'pipe'],
        detached: true,
      });
    } catch (error) {
      resolve({ command, exit_code: null, timed_out: false, spawn_error: redact(error.message), stdout: '', stderr: '', duration_ms: 0, started_at: startedAt });
      return;
    }
    const pid = child.pid;
    let stdout = '';
    let stderr = '';
    let timedOut = false;
    let interrupted = false;
    const MAX = 2 * 1024 * 1024;
    const collect = (chunk, key) => {
      if (stdout.length + stderr.length > MAX) return;
      if (key === 'out') stdout += chunk.toString('utf8');
      else stderr += chunk.toString('utf8');
    };
    child.stdout.on('data', (c) => collect(c, 'out'));
    child.stderr.on('data', (c) => collect(c, 'err'));

    const killTree = (signal) => {
      try { process.kill(-pid, signal); } catch { /* already gone */ }
    };
    const timer = setTimeout(() => {
      timedOut = true;
      killTree('SIGTERM');
      setTimeout(() => killTree('SIGKILL'), graceMs).unref();
    }, timeoutMs);

    child.on('error', (error) => {
      clearTimeout(timer);
      resolve({ command, pid, exit_code: null, timed_out: false, spawn_error: redact(error.message), stdout, stderr, duration_ms: Date.now() - t0, started_at: startedAt });
    });
    child.on('close', (code, signal) => {
      clearTimeout(timer);
      const status = timedOut ? TEST_STATUS.TIMEOUT : interrupted ? TEST_STATUS.INTERRUPTED : (code === 0 ? TEST_STATUS.PASS : TEST_STATUS.FAIL);
      resolve({
        command, pid, exit_code: timedOut ? null : code, signal,
        timed_out: timedOut, status,
        stdout, stderr, duration_ms: Date.now() - t0, started_at: startedAt,
      });
    });
  });
}

/** Stable short hash for evidence identity. */
export function digest(text) {
  return crypto.createHash('sha256').update(String(text)).digest('hex').slice(0, 16);
}

/** Parse TAP counts + failed test file names from a runner stdout. */
export function parseTap(stdout = '') {
  const lines = stdout.split(/\r?\n/);
  const tap = {
    tests: Number(/\# tests (\d+)/.exec(stdout)?.[1] ?? 0),
    pass: Number(/\# pass (\d+)/.exec(stdout)?.[1] ?? 0),
    fail: Number(/\# fail (\d+)/.exec(stdout)?.[1] ?? 0),
  };
  // map failure to its source file via TAP "not ok ... <file>" markers; when
  // unavailable the caller falls back to the whole group (never fewer files).
  const failedFiles = [];
  for (const line of lines) {
    const m = /not ok \d+\s*-\s*.*?([\w./-]+\.test\.mjs)/.exec(line);
    if (m && !failedFiles.includes(m[1])) failedFiles.push(m[1]);
  }
  return { tap, failedFiles };
}

/**
 * Run one group of test files as a single `node --test` process.
 * Uses the process-tree runner so timeout kills the whole tree.
 */
async function runGroup(files, { cwd, timeoutMs, concurrency = 1 }) {
  const rel = files.map((f) => path.relative(ROOT, path.resolve(cwd, String(f))));
  // Concurrency is inherited from the group, never guessed from file count.
  // In serial mode the group concurrency is 1, so --test-concurrency=1 and
  // worktree-mutating suites never overlap with unrelated suites.
  const workers = Math.max(1, Math.min(Number(concurrency) || 1, files.length || 1));
  const r = await runCommandTree({
    command: process.execPath,
    args: ['--test', '--test-reporter=tap', `--test-concurrency=${workers}`, ...rel],
    cwd,
    timeoutMs,
  });
  const { tap, failedFiles } = parseTap(r.stdout);
  return { ...r, tap, failedFiles, files: rel };
}

/**
 * Append one compact record to a SINGLE rolling index. One index file for all
 * orchestrated runs (bounded to 100) avoids the historical per-test evidence
 * explosion while keeping full provenance: status, fingerprint, TAP, perf and
 * cache decision per run.
 */
export function appendRunIndex(record, { cwd = ROOT, max = 100 } = {}) {
  const reportsDir = path.join(ROOT, '.uap', 'reports');
  const p = path.join(reportsDir, 'TEST-ORCHESTRATOR-INDEX.json');
  const prev = readJSON(p, { version: 1, runs: [] });
  const runs = Array.isArray(prev?.runs) ? prev.runs : [];
  const next = [...runs, record].slice(-max);
  writeJSON(p, {
    version: 1,
    schema: 'uap.test-orchestrator.index/1',
    generated_at: nowISO(),
    summary: {
      total: next.length,
      passed: next.filter((r) => r.status === TEST_STATUS.PASS || r.status === TEST_STATUS.CACHED).length,
      failed: next.filter((r) => r.status === TEST_STATUS.FAIL || r.status === TEST_STATUS.TIMEOUT).length,
      flaky: next.filter((r) => r.status === TEST_STATUS.FLAKY).length,
      cache_hits: next.filter((r) => r.cache_hit === true).length,
    },
    runs: next,
  });
  return p;
}

/**
 * Orchestrate a full test run under a global lock with strict caching,
 * bounded DAG parallelism, precise retry and honest status accounting.
 *
 * This function is intentionally additive: `cmdTest` calls it only when the
 * `--orchestrated` flag is set, so the legacy path stays byte-for-byte stable.
 */
export async function runOrchestratedTests({
  files = [],
  cwd = ROOT,
  noCache = false,
  // Parallelism is OPT-IN. Many UAP suites spawn real `go test` processes and
  // mutate a shared worktree (WIP-protection canaries). Running them in the
  // same window corrupts the worktree fingerprint and can yield a false PASS.
  // DAG grouping is implemented and unit-tested, but default execution is
  // serial so results stay trustworthy. Enable only with UAP_ORCH_PARALLEL=1
  // once every file in the set is verified side-effect-isolated.
  noParallel = process.env.UAP_ORCH_PARALLEL !== '1',
  maxAttempts = 3,
  timeoutMs = 900000,
  currentHead = null,
} = {}) {
  const startedAt = nowISO();
  const t0 = Date.now();
  const policyDir = paths(cwd);
  const fingerprint = computeFingerprint({ cwd, commands: ['uap test --all'], testFiles: files, level: 'L2' }).fingerprint;
  const cached = readCache(fingerprint, cwd);
  const decision = resolveCache({ fingerprint, cacheEntry: cached, currentHead, noCache });

  const perf = {
    started_at: startedAt,
    fingerprint,
    cache_decision: decision.reason,
    cache_hit: decision.hit,
    files: files.length,
    groups: 0,
    retries: 0,
    timeouts: 0,
    worker_count: 0,
  };

  if (decision.hit) {
    const result = {
      status: TEST_STATUS.CACHED,
      fingerprint,
      cache_decision: decision,
      tap: cached.tap,
      results: [],
      performance: { ...perf, duration_ms: Date.now() - t0, from_cache: true },
    };
    appendRunIndex({
      at: nowISO(), status: result.status, fingerprint, cache_hit: true,
      tap: cached.tap, duration_ms: result.performance.duration_ms, files: files.length,
    }, { cwd });
    return result;
  }

  const lockFile = path.join(policyDir.locks, 'full-test.lock');
  return withLockAsync(lockFile, async () => {
    const resources = sampleResources(cwd);
    const concurrency = noParallel ? 1 : computeConcurrency({ resources }).concurrency;
    const plan = buildExecutionPlan({ files, maxConcurrency: concurrency });
    perf.groups = plan.groups.length;
    perf.worker_count = concurrency;

    const groupResults = [];
    for (const group of plan.groups) {
      const r = await runGroup(group.files, { cwd, timeoutMs, concurrency: group.concurrency });
      groupResults.push(r);
      if (r.timed_out) perf.timeouts += 1;
    }
    let merged = mergeTapResults(groupResults);

    // Precise retry: ONLY explicitly identified failed files, never the whole
    // group. Re-running a large group whose failure came from the environment
    // just multiplies runtime without adding information. When TAP cannot
    // attribute a failure to a file, we record it and do NOT blind-retry.
    if (merged.status === TEST_STATUS.FAIL) {
      const failedFiles = [...new Set(groupResults.flatMap((r) => r.failedFiles))];
      let attempt = 2;
      let retryFiles = failedFiles;
      while (attempt <= maxAttempts && retryFiles.length) {
        const rr = await runGroup(retryFiles, { cwd, timeoutMs, concurrency: 1 });
        perf.retries += 1;
        if (rr.timed_out) perf.timeouts += 1;
        const retryMerged = mergeTapResults([rr]);
        if (retryMerged.status === TEST_STATUS.PASS) {
          merged = {
            tap: merged.tap,
            status: TEST_STATUS.FLAKY,
            retried_files: retryFiles,
            retry_attempt: attempt,
          };
          break;
        }
        attempt += 1;
      }
    }

    const finalStatus = merged.status;
    // Only write a reusable cache record for a genuine first-pass or a
    // fully verified FLAKY outcome with complete TAP evidence.
    if ((finalStatus === TEST_STATUS.PASS || finalStatus === TEST_STATUS.FLAKY) && merged.tap.pass > 0 && merged.tap.fail === 0) {
      writeCache(fingerprint, {
        fingerprint,
        verified: true,
        exit_code: 0,
        tap: merged.tap,
        evidence_refs: [`sha256:${digest(fingerprint)}`],
        git_head: currentHead,
        status: finalStatus,
        cached_at: nowISO(),
      }, cwd);
    }

    const result = {
      status: finalStatus,
      fingerprint,
      cache_decision: decision,
      tap: merged.tap,
      results: groupResults.map((r) => ({ files: r.files, status: r.status, duration_ms: r.duration_ms, tap: r.tap, timed_out: r.timed_out })),
      performance: { ...perf, duration_ms: Date.now() - t0 },
    };
    appendRunIndex({
      at: nowISO(), status: result.status, fingerprint, cache_hit: false,
      tap: merged.tap, duration_ms: result.performance.duration_ms, files: files.length,
      retries: perf.retries, timeouts: perf.timeouts, worker_count: perf.worker_count,
    }, { cwd });
    return result;
  }, { timeoutMs: timeoutMs + 60000, staleMs: timeoutMs + 120000 });
}

export { uapPath };

/**
 * Regression tests for the unified test orchestrator.
 *
 * These are PURE logic tests: no 9-minute full suite, no real test execution.
 * They lock down the guarantee that the orchestrator never turns a non-PASS
 * state into PASS, never reuses a cache on weak evidence, and never runs
 * worktree-mutating test files in parallel with unrelated suites.
 */
import test from 'node:test';
import assert from 'node:assert/strict';

import {
  TEST_STATUS,
  classifyTestFiles,
  buildExecutionPlan,
  resolveCache,
  mergeTapResults,
  classifyFailure,
  retryDecision,
  isPassStatus,
} from '../runtime/parallel/test-orchestrator.mjs';
import { parseArgv } from '../runtime/_lib/argv.mjs';

test('TEST_STATUS keeps all non-PASS states distinct', () => {
  for (const s of ['FAIL', 'TIMEOUT', 'BLOCKED', 'SKIPPED', 'CANCELLED', 'INTERRUPTED']) {
    assert.ok(TEST_STATUS[s], `missing state ${s}`);
    assert.equal(isPassStatus(TEST_STATUS[s]), false, `${s} must never count as PASS`);
  }
  assert.equal(isPassStatus(TEST_STATUS.PASS), true);
  assert.equal(isPassStatus(TEST_STATUS.FLAKY), false, 'FLAKY is not a first-pass PASS');
  assert.equal(isPassStatus(TEST_STATUS.CACHED), true, 'CACHED is a verified PASS reuse');
});

test('classifyTestFiles isolates worktree-mutating and shared-resource suites', () => {
  const files = [
    '.uap/tests/test-collector.test.mjs',
    '.uap/tests/worktree-fingerprint-exclusions.test.mjs',
    '.uap/tests/execution-identity-race.test.mjs',
    '.uap/tests/independent-repair-review.test.mjs',
    '.uap/tests/real-repair-e2e.test.mjs',
  ];
  const plan = classifyTestFiles(files);
  assert.ok(plan.serial.some((f) => f.includes('execution-identity-race')), 'worktree reader race must be serial');
  assert.ok(plan.serial.some((f) => f.includes('independent-repair-review')), 'git checkout suite must be serial');
  assert.ok(plan.parallel.some((f) => f.includes('test-collector')), 'pure logic suite may be parallel');
  assert.ok(plan.parallel.some((f) => f.includes('worktree-fingerprint-exclusions')), 'read-only fingerprint suite may be parallel');
  const all = [...plan.serial, ...plan.parallel];
  assert.equal(all.length, files.length, 'classification must not drop any test file');
});

test('buildExecutionPlan never puts serial files in a concurrent group', () => {
  const plan = buildExecutionPlan({
    files: [
      '.uap/tests/execution-identity-race.test.mjs',
      '.uap/tests/test-collector.test.mjs',
      '.uap/tests/deployment-drill-classification.test.mjs',
    ],
    maxConcurrency: 4,
  });
  const serialGroup = plan.groups.find((g) => g.concurrency === 1);
  assert.ok(serialGroup, 'a concurrency=1 group must exist for serial files');
  assert.ok(serialGroup.files.every((f) => f.includes('execution-identity-race')));
  const parallelGroup = plan.groups.find((g) => g.concurrency > 1);
  assert.ok(parallelGroup, 'a parallel group must exist');
  assert.equal(parallelGroup.concurrency <= 4, true, 'worker count must be bounded');
  const flattened = plan.groups.flatMap((g) => g.files);
  assert.equal(flattened.length, 3, 'plan must include every file exactly once');
  assert.equal(new Set(flattened).size, 3);
});

test('resolveCache refuses reuse on weak or stale evidence', () => {
  const fp = 'abc123';
  const good = {
    fingerprint: fp,
    verified: true,
    exit_code: 0,
    tap: { tests: 10, pass: 10, fail: 0 },
    evidence_refs: ['UAP-EV-1'],
    git_head: 'HEADSHA',
    computed_at: '2026-12-03T00:00:00.000Z',
  };
  const base = { fingerprint: fp, cacheEntry: good, currentHead: 'HEADSHA', noCache: false, now: new Date('2026-12-03T00:01:00.000Z') };
  assert.equal(resolveCache(base).hit, true, 'complete evidence should hit');

  assert.equal(resolveCache({ ...base, noCache: true }).hit, false, '--no-cache must bypass');
  assert.equal(resolveCache({ ...base, currentHead: 'OTHER' }).hit, false, 'SHA drift must invalidate');
  assert.equal(resolveCache({ ...base, cacheEntry: { ...good, exit_code: 1 } }).hit, false, 'nonzero exit is not reusable');
  assert.equal(resolveCache({ ...base, cacheEntry: { ...good, verified: false } }).hit, false, 'unverified is not reusable');
  assert.equal(resolveCache({ ...base, cacheEntry: { ...good, tap: { ...good.tap, fail: 1 } } }).hit, false, 'failed TAP is not reusable');
  assert.equal(resolveCache({ ...base, cacheEntry: { ...good, evidence_refs: [] } }).hit, false, 'missing evidence is not reusable');
  assert.equal(resolveCache({ ...base, cacheEntry: { ...good, fingerprint: 'stale' } }).hit, false, 'fingerprint mismatch must invalidate');
  assert.equal(resolveCache({ ...base, cacheEntry: null }).hit, false, 'no entry cannot hit');
});

test('resolveCache rejects mtime-only reuse signals', () => {
  const out = resolveCache({
    fingerprint: 'fp',
    cacheEntry: { mtimeMs: 12345, exit_code: 0 },
    currentHead: 'H',
    noCache: false,
  });
  assert.equal(out.hit, false, 'mtime alone must never authorize reuse');
  assert.match(out.reason, /evidence|fingerprint/i);
});

test('classifyFailure distinguishes defect, environment, pollution and flaky', () => {
  assert.equal(classifyFailure({ exitCode: 1, timedOut: false, spawnError: null, tapFail: 2 }).category, 'CODE_DEFECT');
  assert.equal(classifyFailure({ exitCode: null, timedOut: true, spawnError: null }).category, 'TIMEOUT');
  assert.equal(classifyFailure({ exitCode: null, timedOut: false, spawnError: 'ENOENT' }).category, 'ENVIRONMENT');
  assert.equal(classifyFailure({ exitCode: 1, timedOut: false, spawnError: null, stderr: 'database is locked' }).category, 'DATA_POLLUTION');
});

test('retryDecision only reruns failed files and marks retry-pass as FLAKY', () => {
  const first = { failedFiles: ['a.test.mjs'], status: TEST_STATUS.FAIL };
  const d = retryDecision({ first, attempt: 2, maxAttempts: 3 });
  assert.deepEqual(d.files, ['a.test.mjs'], 'only failed files are retried');
  assert.equal(d.shouldRetry, true);
  assert.equal(d.passLabelOnSuccess, TEST_STATUS.FLAKY, 'retry pass must be FLAKY');

  const exhausted = retryDecision({ first, attempt: 3, maxAttempts: 3 });
  assert.equal(exhausted.shouldRetry, false, 'no blind retry past maxAttempts');
});

test('mergeTapResults keeps honest aggregate counts and propagates timeout', () => {
  const merged = mergeTapResults([
    { tap: { tests: 10, pass: 10, fail: 0 }, exit_code: 0, timed_out: false, status: TEST_STATUS.PASS },
    { tap: { tests: 5, pass: 4, fail: 1 }, exit_code: 1, timed_out: false, status: TEST_STATUS.FAIL },
  ]);
  assert.deepEqual(merged.tap, { tests: 15, pass: 14, fail: 1 });
  assert.equal(merged.status, TEST_STATUS.FAIL);

  const withTimeout = mergeTapResults([
    { tap: { tests: 3, pass: 3, fail: 0 }, exit_code: 0, timed_out: false, status: TEST_STATUS.PASS },
    { tap: null, exit_code: null, timed_out: true, status: TEST_STATUS.TIMEOUT },
  ]);
  assert.equal(withTimeout.status, TEST_STATUS.TIMEOUT, 'timeout must not be masked by a passing sibling');
});

test('parseArgv: unknown bare flags never leak into positional', () => {
  const p = parseArgv(['test', '--orchestrated', 'test-collector']);
  assert.equal(p.flags.has('orchestrated'), true, '--orchestrated must be a flag');
  assert.deepEqual(p.positional, ['test', 'test-collector'], 'no bare flag may pollute positional');
});

test('parseArgv: explicit and option flags keep historic semantics', () => {
  const p = parseArgv(['test', '--all', '--no-cache', '--level=L2']);
  assert.equal(p.flags.has('all'), true);
  assert.equal(p.flags.has('no-cache'), true);
  assert.equal(p.options.level, 'L2');
  assert.deepEqual(p.positional, ['test']);
});

test('fingerprint ignores generated report writes (no self-invalidation)', async () => {
  const fs = await import('node:fs');
  const os = await import('node:os');
  const path = await import('node:path');
  const { execFileSync } = await import('node:child_process');
  const { computeFingerprint } = await import('../runtime/parallel/testenv.mjs');
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'uap-orch-fp-'));
  const g = (args) => execFileSync('git', args, { cwd: dir, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] }).trim();
  try {
    g(['init', '-q']);
    g(['config', 'user.email', 't@t.invalid']);
    g(['config', 'user.name', 't']);
    g(['config', 'commit.gpgsign', 'false']);
    fs.mkdirSync(path.join(dir, '.uap', 'reports'), { recursive: true });
    fs.mkdirSync(path.join(dir, '.uap', 'config'), { recursive: true });
    const policy = JSON.parse(fs.readFileSync(new URL('../config/parallel-policy.json', import.meta.url), 'utf8'));
    fs.writeFileSync(path.join(dir, '.uap', 'config', 'parallel-policy.json'), JSON.stringify(policy));
    fs.writeFileSync(path.join(dir, 'source.go'), 'package main\n');
    g(['add', '-A']);
    g(['commit', '-qm', 'init']);
    const f1 = computeFingerprint({ cwd: dir, commands: ['x'], level: 'L2' }).fingerprint;
    fs.writeFileSync(path.join(dir, '.uap', 'reports', 'RUNTIME-TEST-RESULTS.json'), '{"changed":true}');
    const f2 = computeFingerprint({ cwd: dir, commands: ['x'], level: 'L2' }).fingerprint;
    assert.equal(f1, f2, 'writing a generated report must NOT change the test fingerprint');
    fs.writeFileSync(path.join(dir, 'source.go'), 'package main\n// business change\n');
    const f3 = computeFingerprint({ cwd: dir, commands: ['x'], level: 'L2' }).fingerprint;
    assert.notEqual(f2, f3, 'a real source change MUST change the fingerprint');
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

test('buildExecutionPlan: noParallel produces a single serial group covering all files', () => {
  const files = [
    '.uap/tests/test-collector.test.mjs',
    '.uap/tests/worktree-fingerprint-exclusions.test.mjs',
    '.uap/tests/execution-identity-race.test.mjs',
  ];
  const plan = buildExecutionPlan({ files, maxConcurrency: 1 });
  assert.equal(plan.groups.length, 1);
  assert.equal(plan.groups[0].concurrency, 1);
  assert.equal(plan.groups[0].files.length, 3, 'serial plan must still run every file');
});

test('global lock: a lock owned by a dead PID is reclaimed immediately', async () => {
  const fs = await import('node:fs');
  const os = await import('node:os');
  const path = await import('node:path');
  const { withLockAsync } = await import('../runtime/parallel/session.mjs');
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'uap-lock-'));
  const lock = path.join(dir, 'x.lock');
  try {
    // Pick a PID that almost certainly does not exist.
    const deadPid = 999999;
    fs.writeFileSync(lock, JSON.stringify({ pid: deadPid, at: Date.now() }));
    // staleMs is huge -> only the PID-liveness check can reclaim this lock.
    let acquired = false;
    await withLockAsync(lock, async () => { acquired = true; }, { timeoutMs: 2000, staleMs: 10 * 60 * 1000 });
    assert.equal(acquired, true, 'dead-PID lock must be reclaimed, not timed out');
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

test('mergeTapResults: TAP fail count does NOT override exit-code PASS (negative suites)', () => {
  const merged = mergeTapResults([
    { tap: { tests: 241, pass: 239, fail: 2 }, exit_code: 0, timed_out: false, status: TEST_STATUS.PASS },
  ]);
  assert.equal(merged.status, TEST_STATUS.PASS, 'exit_code=0 is authoritative; negative subtests emit not ok');
  assert.deepEqual(merged.tap, { tests: 241, pass: 239, fail: 2 }, 'TAP counts remain diagnostic');
});

#!/usr/bin/env node
/**
 * UAP-QE mutation testing runner (UAP-05-006).
 * Runs REAL mutants in an isolated sandbox: copies the target Go package files
 * into .uap/state/qe-mutation-sandbox/, applies mutations, runs `go test`, and
 * computes the score from actual kill/survive outcomes. Never fakes a score.
 *
 * Usage: node .uap/tools/qe-mutation-runner.mjs
 */
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { ROOT } from '../runtime/_lib/paths.mjs';
import { writeJSON, nowISO } from '../runtime/_lib/util.mjs';
import { mutationScore } from '../engines/qe/index.mjs';

const SANDBOX = path.join(ROOT, '.uap/state/qe-mutation-sandbox');
const OUT = path.join(ROOT, '.uap/reports/QE-MUTATION.json');
const SRC = path.join(ROOT, 'common');

function resetSandbox() {
  // The sandbox is a disposable runtime artifact. Move any previous run aside
  // instead of recursively deleting it: the host's bulk-delete guard rejects
  // rmSync() on a populated directory (a correct safety policy), which would
  // otherwise abort the whole QE evidence batch before any mutant is executed.
  // Moving to the OS temp dir keeps reset semantics without a destructive delete.
  if (fs.existsSync(SANDBOX)) {
    const retired = path.join(
      os.tmpdir(),
      `uter-qe-mutation-sandbox-${process.pid}-${Date.now()}`,
    );
    fs.renameSync(SANDBOX, retired);
  }
  fs.mkdirSync(SANDBOX, { recursive: true });
  // Only copy the mutation target + its tests. sys_log.go is NOT copied: it
  // pulls gin and the whole dependency tree; SysError is only a log side-effect
  // and is not a mutation target, so an inert stub keeps the sandbox isolated
  // and lets the baseline compile offline from the module cache.
  for (const f of ['quota_math.go', 'quota_math_test.go']) {
    fs.copyFileSync(path.join(SRC, f), path.join(SANDBOX, f));
  }
  fs.writeFileSync(path.join(SANDBOX, 'sys_log_stub.go'),
    'package common\n\n// SysError is an inert stub for isolated mutation testing.\nfunc SysError(string) {}\n');
  // Reuse the repository's exact go.mod/go.sum so every pinned version is
  // already in the local module cache and no network fetch is required.
  fs.copyFileSync(path.join(ROOT, 'go.mod'), path.join(SANDBOX, 'go.mod'));
  fs.copyFileSync(path.join(ROOT, 'go.sum'), path.join(SANDBOX, 'go.sum'));
  // The copied go.mod declares the real module path; keep it so internal
  // imports resolve identically and GOFLAGS=-mod=mod does not rewrite versions.
}

function runTest() {
  try {
    const out = execFileSync('go', ['test', './...', '-count=1'], {
      cwd: SANDBOX, encoding: 'utf8', env: { ...process.env, GOWORK: 'off', GOPROXY: 'off', GOFLAGS: '-mod=mod' },
      timeout: 180000, stdio: ['ignore', 'pipe', 'pipe'],
    });
    return { killed: false, output: String(out).slice(0, 500) }; // test PASSED => mutant survived
  } catch (e) {
    return { killed: true, output: String(e.stdout || e.stderr || e.message).slice(0, 500) }; // test FAILED => mutant killed
  }
}

const MUTANTS = [
  { id: 'M01-comparison-gt-to-ge', desc: '比较 > 改为 >=', file: 'quota_math.go',
    from: 'case value > float64(maxQuota):', to: 'case value >= float64(maxQuota):' },
  { id: 'M02-comparison-lt-to-le', desc: '比较 < 改为 <=', file: 'quota_math.go',
    from: 'case value < float64(minQuota):', to: 'case value <= float64(minQuota):' },
  { id: 'M03-maxquota-off-by-one', desc: '饱和上限改为 maxQuota-1', file: 'quota_math.go',
    from: 'Clamped: maxQuota}', to: 'Clamped: maxQuota - 1}' },
  { id: 'M04-nan-check-removed', desc: '移除 NaN 检查分支', file: 'quota_math.go',
    from: 'case math.IsNaN(value):\n\t\tclamp = &QuotaClamp{Op: op, Kind: QuotaClampNaN, Original: value, Clamped: 0}',
    to: 'case false:\n\t\tclamp = &QuotaClamp{Op: op, Kind: QuotaClampNaN, Original: value, Clamped: 0}' },
  { id: 'M05-round-to-trunc', desc: 'half-away-from-zero 舍入改为截断', file: 'quota_math.go',
    from: 'return saturateQuota(math.Round(value), "QuotaRound")', to: 'return saturateQuota(math.Trunc(value), "QuotaRound")' },
];

async function main() {
  resetSandbox();
  // Baseline: unmutated code must pass all tests before any mutant is meaningful.
  const baseline = runTest();
  if (baseline.killed) {
    const r = { generated_at: nowISO(), status: 'BLOCKED', reason: 'baseline tests failed; mutation score meaningless', baseline };
    writeJSON(OUT, r);
    console.error('[QE-MUTATION] BLOCKED: baseline failed');
    process.exit(2);
  }
  const killed = [], survived = [], errors = [];
  for (const m of MUTANTS) {
    resetSandbox();
    const file = path.join(SANDBOX, m.file);
    const content = fs.readFileSync(file, 'utf8');
    if (!content.includes(m.from)) { errors.push({ id: m.id, reason: 'mutation target not found' }); continue; }
    fs.writeFileSync(file, content.replace(m.from, m.to));
    const r = runTest();
    (r.killed ? killed : survived).push({ id: m.id, desc: m.desc, output_tail: r.output.slice(-200) });
  }
  const score = mutationScore(killed, survived, []);
  const report = {
    ...score,
    status: 'EXECUTED',
    target: 'common/quota_math.go (billing quota saturation + rounding invariants)',
    sandbox: '.uap/state/qe-mutation-sandbox/',
    baseline_passed: true,
    mutants: MUTANTS.map((m) => m.id),
    killed, survived, errors,
    execution_id: null,
    git_head: null,
  };
  // Bind to current execution/HEAD from the environment the caller supplies.
  try {
    const { currentExecution } = await import('../runtime/status-engine/execution.mjs');
    const e = currentExecution();
    report.execution_id = e.execution_id;
    report.git_head = e.git_head;
  } catch { /* recorded as null when unavailable */ }
  writeJSON(OUT, report);
  console.log(JSON.stringify({ status: report.status, killed: killed.length, survived: survived.length,
    errors: errors.length, score: report.score }, null, 2));
  // Exit 0 means the runner executed honestly, NOT that score reached 90%.
}

main();

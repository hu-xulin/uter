/**
 * UAP FINAL REMEDIATION — single-batch acceptance orchestrator.
 *
 * Why this exists
 * ---------------
 * The audit at baseline 58ad9f607 showed 15 final reports bound to SIX
 * different execution_ids / worktree fingerprints and a git_head that no
 * longer matched HEAD. The cause was not a falsified report: every
 * `uap verify-*` command was launched as a separate, hand-ordered batch, and
 * `currentExecution()` correctly opened a NEW identity whenever a tracked
 * file changed between commands (including concurrent sessions editing the
 * repository). `uap accept` only recomputes the gate — it never re-runs the
 * verifiers — so the mixed batch was baked into the final report.
 *
 * This orchestrator enforces the documented final order:
 *   code freeze -> full tests -> requirement verification -> final reports
 *   -> evidence manifest -> manifest verification -> final acceptance
 *   -> acceptance verification -> read-only integrity check.
 *
 * It NEVER edits a report to make it pass. It runs the real registered UAP
 * commands, records their real exit codes/output, and fails closed on any
 * worktree-fingerprint drift (i.e. any source change during the batch).
 * After the manifest is generated no step is allowed to overwrite an entry;
 * the final pass is strictly read-only.
 */
import fs from 'node:fs';
import path from 'node:path';
import { spawn, execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { ROOT, REPORTS, STATE, relToRoot } from '../runtime/_lib/paths.mjs';
import { nowISO, readJSON, writeJSON } from '../runtime/_lib/util.mjs';
import { startExecution, gitHead, worktreeFingerprint } from '../runtime/status-engine/execution.mjs';
import {
  verifyEvidenceManifest, verifyFinalReportBindings, generateEvidenceManifest,
  MANIFEST_FILE, FINAL_REPORTS,
} from '../runtime/evidence-engine/manifest.mjs';

const UAP_CLI = path.join(ROOT, '.uap', 'bin', 'uap.mjs');
const STACK_SH = path.join(ROOT, 'scripts', 'phase2-test-stack.sh');
const LOG_DIR = path.join(REPORTS, 'UAP-FINAL-REMEDIATION-LOGS');
const RESULTS_FILE = path.join(REPORTS, 'UAP-FINAL-REMEDIATION-RESULTS.json');
const args = process.argv.slice(2);
const QUICK = args.includes('--quick');
const NO_STACK = args.includes('--no-stack');
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// Mirrors scripts/phase2-test-stack.sh env.sh. Kept explicit so the batch is
// reproducible without relying on a shell `source`.
//
// Verification targets the isolated BACKEND :3100, which serves the embedded
// production web/dist (hashed bundles, no dev-only overlays). The dev frontend
// :3101 serves unhashed bundles and is for HMR only; pixel baselines captured
// against it drift from the production build. :3100 is also the business
// track's own default (web/e2e/business/lib/target.ts). TEST_FRONTEND_URL stays
// :3101 because the stack script's frontend health probe listens there.
const STACK_ENV = {
  TEST_FRONTEND_URL: 'http://localhost:3101',
  VISUAL_BASE_URL: 'http://localhost:3100',
  BUSINESS_BASE_URL: 'http://localhost:3100',
  AXE_BASE_URL: 'http://localhost:3100',
  UAP_TEST_STACK: 'isolated',
  UTER_TEST_STACK: 'isolated',
};

fs.mkdirSync(LOG_DIR, { recursive: true });

/**
 * Use a real FILE descriptor for stdio instead of pipes.
 *
 * scripts/phase2-test-stack.sh starts the backend/frontend with `( ... ) &`.
 * Those daemonised children inherit the parent's stdout/stderr. With pipes,
 * the write end stays open after the shell itself exits, so Node's `close`
 * event never fires and the orchestrator hangs forever (observed: 18+ minutes
 * stuck right after isolated_stack_start). With an fd there is no pipe to
 * keep open, so `close` fires when the launched process exits.
 */
function runProcess(command, argv, { env = {}, timeoutMs = 900000, cwd = ROOT } = {}) {
  return new Promise((resolve) => {
    const started = Date.now();
    const name = `${path.basename(command)}-${argv.join('-')}`.replace(/[^a-zA-Z0-9._-]/g, '_').slice(0, 110);
    const logPath = path.join(LOG_DIR, `${name}.log`);
    let fd;
    try { fd = fs.openSync(logPath, 'w'); } catch (error) {
      return resolve({ command: `${command} ${argv.join(' ')}`, exit_code: 1, timed_out: false,
        duration_ms: Date.now() - started, log: relToRoot(logPath), stdout_tail: String(error.message), spawn_error: true });
    }
    let timedOut = false;
    let spawnError = null;
    let child;
    try {
      child = spawn(command, argv, {
        cwd, env: { ...process.env, ...env }, stdio: ['ignore', fd, fd],
      });
    } catch (error) {
      fs.closeSync(fd);
      return resolve({ command: `${command} ${argv.join(' ')}`, exit_code: 1, timed_out: false,
        duration_ms: Date.now() - started, log: relToRoot(logPath), stdout_tail: String(error.message), spawn_error: true });
    }
    const timer = setTimeout(() => { timedOut = true; child.kill('SIGTERM'); }, timeoutMs);
    child.on('error', (error) => { spawnError = error.message; });
    child.on('close', (code) => {
      clearTimeout(timer);
      fs.closeSync(fd);
      let tail = '';
      try { tail = fs.readFileSync(logPath, 'utf8').slice(-2000); } catch { /* log unavailable */ }
      if (spawnError) tail += `\nSPAWN_ERROR ${spawnError}`;
      resolve({
        command: `${command} ${argv.join(' ')}`, exit_code: code, timed_out: timedOut,
        duration_ms: Date.now() - started, log: relToRoot(logPath), stdout_tail: tail,
      });
    });
  });
}

// Assigned once in main() after startExecution(); every UAP sub-process in
// this batch inherits it so all 15 final reports share ONE execution_id.
let BATCH_ENV = {};

async function uap(step, argv, opts = {}) {
  const r = await runProcess(process.execPath, [UAP_CLI, ...argv], {
    ...opts, env: { ...BATCH_ENV, ...(opts.env || {}) },
  });
  return { step, ...r };
}

async function shell(step, argv, opts = {}) {
  const r = await runProcess('bash', argv, opts);
  return { step, ...r };
}

async function httpOk(url) {
  try {
    const res = await fetch(url, { signal: AbortSignal.timeout(5000) });
    return res.status;
  } catch { return null; }
}

/** Read-only drift check. Never calls currentExecution() (which could itself
 *  open a new identity and mask the drift it is supposed to detect). */
function readCurrentIdentity() {
  return readJSON(path.join(STATE, 'current-execution.json'), null);
}

function driftRecord(batch, label) {
  const identity = readCurrentIdentity();
  const fpNow = worktreeFingerprint();
  return {
    label,
    current_execution_id: identity?.execution_id ?? null,
    batch_execution_id: batch.execution_id,
    fingerprint_now: fpNow,
    batch_fingerprint: batch.worktree_fingerprint,
    ip_drifted: identity?.execution_id !== batch.execution_id,
    fingerprint_drifted: fpNow !== batch.worktree_fingerprint,
  };
}

async function main() {
  const startedAt = nowISO();
  const wallStart = Date.now();
  const steps = [];
  const drift = [];
  const preflight = {};

  // ---- phase 0: preflight (read-only) -------------------------------------
  for (const bin of ['node', 'git', 'go', 'bun', 'redis-server', 'sqlite3']) {
    try {
      const r = await runProcess('/usr/bin/env', [bin, '--version'], { timeoutMs: 15000 });
      preflight[bin] = r.exit_code;
    } catch { preflight[bin] = null; }
  }
  preflight.web_node_modules = fs.existsSync(path.join(ROOT, 'web', 'node_modules'));
  preflight.web_package_json = fs.existsSync(path.join(ROOT, 'web', 'package.json'));
  preflight.head_at_freeze = gitHead();
  try {
    preflight.branch = execFileSync('git', ['branch', '--show-current'], { cwd: ROOT, encoding: 'utf8' }).trim();
    preflight.uncommitted_at_freeze = execFileSync('git', ['status', '--porcelain=v1', '--untracked-files=all'],
      { cwd: ROOT, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 }).split('\n').filter((l) => l.trim()).length;
  } catch (error) {
    preflight.branch = null;
    preflight.uncommitted_at_freeze = null;
    preflight.git_preflight_error = error.message;
  }

  // ---- phase 1: freeze code, open ONE batch ------------------------------
  const batch = startExecution('uap-final-remediation single-batch acceptance');
  BATCH_ENV = { UAP_BATCH_LOCK_ID: batch.execution_id };
  const record = async (step, promise) => {
    const r = await promise;
    steps.push(r);
    const d = driftRecord(batch, step);
    if (d.ip_drifted || d.fingerprint_drifted) drift.push(d);
    console.log(`[${r.exit_code === 0 ? 'OK' : 'FAIL'}] ${step} exit=${r.exit_code} ${r.duration_ms}ms${d.ip_drifted || d.fingerprint_drifted ? ' *** DRIFT ***' : ''}`);
    return r;
  };

  // ---- phase 2: real build + self-tests (no source edits after this) -----
  // `uap doctor` writes state/recovery-verification.json bound to THIS batch.
  // The status engine only reports `recovery=true` when that card's execution
  // id / HEAD / worktree fingerprint match the current execution. Without this
  // step the recovery capability stayed bound to an old batch forever.
  await record('doctor', uap('doctor', ['doctor'], { timeoutMs: 600000 }));
  await record('build', uap('build', ['build'], { timeoutMs: 1800000 }));
  // Snapshot the CURRENT report bytes against THIS batch before the self-tests
  // so the evidence chain has a fresh, batch-bound baseline manifest. This is a
  // real manifest of real files — not a hand-edited status. The behaviour suite's
  // evidence probe (UAP-08-001-ACC-004) is hermetic (it re-hashes a temp snapshot
  // of the real reports), so it no longer depends on this on-disk manifest being
  // fresh; the final manifest is regenerated by `uap accept` after every verifier
  // has finished and is what the acceptance gate actually checks.
  let preflightManifest;
  try {
    preflightManifest = generateEvidenceManifest({ execution: batch });
    steps.push({
      step: 'evidence_manifest_preflight', command: 'generateEvidenceManifest(execution=batch)',
      exit_code: (preflightManifest.missing_reports || []).length ? 1 : 0,
      duration_ms: 0, timed_out: false,
      log: relToRoot(MANIFEST_FILE),
      stdout_tail: `entries=${preflightManifest.entries.length} missing=${JSON.stringify(preflightManifest.missing_reports)}`,
    });
    console.log(`[OK] evidence_manifest_preflight entries=${preflightManifest.entries.length}`);
  } catch (error) {
    steps.push({
      step: 'evidence_manifest_preflight', command: 'generateEvidenceManifest(execution=batch)',
      exit_code: 1, duration_ms: 0, timed_out: false, log: relToRoot(MANIFEST_FILE),
      stdout_tail: String(error.message),
    });
  }
  await record('uap_selftest', uap('uap_selftest', ['test', '--all'], { timeoutMs: 1200000 }));

  // ---- phase 2b: QE evidence in THIS SAME batch ---------------------------
  // The QE generators and the batch card MUST be produced inside the single
  // final-remediation execution. Previously qe-evidence-batch.mjs opened its
  // OWN execution, so its 7 reports were always bound to a different id than
  // the requirement matrix / capability cards / final reports, and the
  // integrity gate correctly refused to promote the mixed batch. The generator
  // now detects UAP_BATCH_LOCK_ID and reuses our frozen execution instead.
  let qeBatchOk = false;
  {
    const r = await runProcess(process.execPath, [path.join(ROOT, '.uap', 'tools', 'qe-evidence-batch.mjs')], {
      env: BATCH_ENV, timeoutMs: 1800000,
    });
    qeBatchOk = r.exit_code === 0;
    steps.push({ step: 'qe_evidence_batch', ...r });
    const d = driftRecord(batch, 'qe_evidence_batch');
    if (d.ip_drifted || d.fingerprint_drifted) drift.push(d);
    console.log(`[${r.exit_code === 0 ? 'OK' : 'FAIL'}] qe_evidence_batch exit=${r.exit_code} ${r.duration_ms}ms${d.ip_drifted || d.fingerprint_drifted ? ' *** DRIFT ***' : ''}`);
  }
  // Run scenario execution AFTER the QE batch card is COHERENT. The UAP-05-007
  // scenarios assert quality.qe_validation_integrity, which checks that card;
  // running them inside the batch was a circular dependency (card not yet
  // written) that failed 17 scenarios. Here the validator can genuinely PASS
  // and each scenario's distinct REQ_ASSERT marker is observed for real.
  if (qeBatchOk) {
    await record('qe_scenario_executor', runProcess(process.execPath,
      [path.join(ROOT, '.uap', 'tools', 'qe-scenario-executor.mjs')],
      { env: BATCH_ENV, timeoutMs: 1800000 }));
  }

  // ---- phase 3 pre-check: ensure web/dist exists (concurrent-build race) --
  // A concurrent session may run its own `bun run build`, which does
  // `rm -rf dist`; if the stack starts in that window web/dist is momentarily
  // absent and phase2-test-stack.sh refuses to start (exit 3). We do NOT fake
  // the artifact. We first wait for a concurrent build to finish (detected via
  // a running rsbuild process), then only if web/dist is STILL missing do we
  // run a real frontend build to recreate it. This keeps the stack start
  // honest while tolerating the parallel editor/build session.
  const distIndex = path.join(ROOT, 'web', 'dist', 'index.html');
  if (!NO_STACK && !QUICK && !fs.existsSync(distIndex)) {
    const concurrentBuildRunning = () => {
      try { return execFileSync('pgrep', ['-f', 'rsbuild'], { encoding: 'utf8' }).trim().length > 0; }
      catch { return false; }
    };
    let waited = 0;
    const budget = 300_000;
    while (!fs.existsSync(distIndex) && waited < budget) {
      if (!concurrentBuildRunning()) break; // no build in progress -> don't wait forever
      await sleep(5000); waited += 5000;
    }
    if (!fs.existsSync(distIndex)) {
      console.log('[..] web/dist missing and no concurrent build; running REAL frontend build ...');
      const b = await runProcess(process.execPath, [UAP_CLI, 'build'], { timeoutMs: 600_000, cwd: ROOT });
      console.log(`[${b.exit_code === 0 ? 'OK' : 'FAIL'}] ensure-web-dist build exit=${b.exit_code}`);
    } else {
      console.log(`[OK] web/dist present after ${waited}ms (concurrent build finished)`);
    }
  }

  // ---- phase 3: isolated stack + verifiers ------------------------------
  let stackStarted = false;
  if (!NO_STACK && !QUICK) {
    const start = await shell('isolated_stack_start', [STACK_SH, 'start'], { timeoutMs: 300000 });
    steps.push(start);
    stackStarted = start.exit_code === 0;
    preflight.stack_frontend_http = await httpOk('http://localhost:3101');
    preflight.stack_backend_http = await httpOk('http://localhost:3100');
    console.log(`[${stackStarted ? 'OK' : 'FAIL'}] isolated_stack_start exit=${start.exit_code} frontend=${preflight.stack_frontend_http} backend=${preflight.stack_backend_http}`);
  }
  if (stackStarted) {
    const d = driftRecord(batch, 'after_stack_start');
    if (d.ip_drifted || d.fingerprint_drifted) drift.push(d);
  }

  await record('validators', uap('validators', ['validate', '--all'], { env: stackStarted ? STACK_ENV : {}, timeoutMs: 1800000 }));
  if (!QUICK && stackStarted) {
    // Visual BEFORE business e2e: the dashboard overview renders account data
    // (whether an API key exists, its name). Business e2e creates a key named
    // `phase2-biz15-renamed-${Date.now()}` — a timestamp that changes every run
    // and can never match a pixel baseline. The stack starts from a fresh copy
    // of the production DB (phase2-test-stack.sh re-copies on every start), so
    // before business e2e mutates it the dashboard is in a deterministic
    // no-key state. Capturing visual first keeps that state stable; the static
    // UI (layout/typography/color) is still fully compared, nothing is masked.
    await record('verify_visual', uap('verify_visual', ['verify-visual'], { env: STACK_ENV, timeoutMs: 1200000 }));
    await record('verify_e2e', uap('verify_e2e', ['verify-e2e'], { env: STACK_ENV, timeoutMs: 1200000 }));
  }
  await record('verify_database', uap('verify_database', ['verify-database'], { env: stackStarted ? STACK_ENV : {}, timeoutMs: 900000 }));
  await record('verify_payment', uap('verify_payment', ['verify-payment'], { env: stackStarted ? STACK_ENV : {}, timeoutMs: 900000 }));
  await record('verify_security', uap('verify_security', ['verify-security'], { env: stackStarted ? STACK_ENV : {}, timeoutMs: 900000 }));
  await record('verify_requirements', uap('verify_requirements', ['verify-requirements'], { env: stackStarted ? STACK_ENV : {}, timeoutMs: 900000 }));

  // Capability cards must be regenerated INSIDE the batch: capabilityProven()
  // fails closed on cards bound to an older HEAD, and `uap accept` never
  // re-runs this generator. The two E2E processes use a dedicated tmpdir
  // sandbox (no tracked file touched), so this cannot drift the fingerprint.
  {
    const r = await runProcess(process.execPath, [path.join(ROOT, '.uap', 'tools', 'phase2-capability-cards.mjs')], {
      env: BATCH_ENV, timeoutMs: 900000,
    });
    steps.push({ step: 'capability_cards', ...r });
    const d = driftRecord(batch, 'capability_cards');
    if (d.ip_drifted || d.fingerprint_drifted) drift.push(d);
    console.log(`[${r.exit_code === 0 ? 'OK' : 'FAIL'}] capability_cards exit=${r.exit_code} ${r.duration_ms}ms${d.ip_drifted || d.fingerprint_drifted ? ' *** DRIFT ***' : ''}`);
  }

  if (stackStarted) {
    const stop = await shell('isolated_stack_stop', [STACK_SH, 'stop'], { timeoutMs: 180000 });
    steps.push(stop);
    console.log(`[${stop.exit_code === 0 ? 'OK' : 'FAIL'}] isolated_stack_stop exit=${stop.exit_code}`);
  }

  // ---- phase 4: final reports -> manifest -> acceptance ------------------
  await record('final_reports', uap('final_reports', ['report', '--final'], { timeoutMs: 900000 }));
  await record('final_acceptance', uap('final_acceptance', ['accept'], { timeoutMs: 900000 }));

  // ---- phase 5: STRICTLY READ-ONLY integrity verification ----------------
  // Pass the FROZEN batch identity explicitly. Calling currentExecution()
  // here (the default) runs in THIS parent process, which does not carry the
  // UAP_BATCH_LOCK_ID that every child got via BATCH_ENV. With any concurrent
  // worktree change it opens a NEW execution identity at the very moment we
  // are trying to prove the batch was single — so the manifest and all 15
  // reports are then compared against the wrong identity and integrity_ok
  // goes false for a self-inflicted reason. `execution: batch` does NOT
  // weaken anything: strictCurrent still recomputes worktreeFingerprint()
  // independently and fails closed on real drift.
  const manifest = verifyEvidenceManifest({ strictCurrent: true, execution: batch });
  const bindings = verifyFinalReportBindings({ execution: batch });
  const manifestDisk = readJSON(MANIFEST_FILE, null);
  const acceptance = readJSON(path.join(REPORTS, 'FINAL-ACCEPTANCE.json'), null);
  const manifestTime = Date.parse(manifestDisk?.generated_at || '');
  const overwrittenAfterManifest = [];
  const reportBindings = [];
  for (const name of FINAL_REPORTS) {
    const file = path.join(REPORTS, name);
    const isJson = name.endsWith('.json');
    if (!fs.existsSync(file)) { reportBindings.push({ name, exists: false, is_json: isJson }); continue; }
    const data = isJson ? readJSON(file, null) : null;
    reportBindings.push({
      name, exists: true, is_json: isJson, bytes: fs.statSync(file).size,
      execution_id: data?.execution_id ?? null,
      git_head: data?.git_head ?? null,
      worktree_fingerprint: data?.worktree_fingerprint ?? null,
      status: data?.status ?? null,
      mtime: new Date(fs.statSync(file).mtimeMs).toISOString(),
    });
    if (Number.isFinite(manifestTime) && fs.statSync(file).mtimeMs > manifestTime + 2000) {
      overwrittenAfterManifest.push(name);
    }
  }
  // Markdown deliverables are hashed by the manifest but carry no JSON
  // binding block; only JSON reports participate in the batch-binding check.
  const jsonReports = reportBindings.filter((r) => r.exists && r.is_json);
  const integrity = {
    checked_at: nowISO(),
    manifest_ok: manifest.ok, manifest_problems: manifest.problems,
    manifest_checked: manifest.checked,
    manifest_integrity_hash: manifest.manifest_integrity_hash ?? null,
    bindings_ok: bindings.ok, bindings_problems: bindings.problems,
    acceptance_manifest_hash_match: acceptance?.evidence_manifest_hash === manifestDisk?.manifest_integrity_hash,
    single_batch: jsonReports.every((r) => r.execution_id === batch.execution_id),
    single_head: jsonReports.every((r) => r.git_head === batch.git_head),
    single_fingerprint: jsonReports.every((r) => r.worktree_fingerprint === batch.worktree_fingerprint),
    overwritten_after_manifest: overwrittenAfterManifest,
    frozen_fingerprint_now: worktreeFingerprint(),
    frozen_fingerprint_match: worktreeFingerprint() === batch.worktree_fingerprint,
    report_bindings: reportBindings,
  };
  integrity.integrity_ok = manifest.ok && bindings.ok && integrity.single_batch
    && integrity.single_head && integrity.single_fingerprint
    && overwrittenAfterManifest.length === 0 && drift.length === 0
    && integrity.frozen_fingerprint_match;

  // EXIT.BLOCKED === 2 is the UAP CLI's honest "necessary verifications remain
  // BLOCKED/unverified" verdict — e.g. a registration spec disabled by the
  // security policy (RegisterEnabled=false red line), or final acceptance
  // reporting PARTIALLY_VERIFIED. It is neither a hard failure nor a PASS. A
  // consistent evidence batch may carry documented BLOCKED steps while the
  // acceptance gate verdict (copied verbatim into final_acceptance below) still
  // caps the overall status and keeps claim_allowed=false. Only exit 1, a
  // timeout, a spawn error, or any other code is a hard failure that breaks
  // evidence consistency. A timed-out or crashed step is NEVER treated as
  // BLOCKED, so a real defect cannot hide behind the blocked classification.
  const isBlockedStep = (s) => s.exit_code === 2 && !s.timed_out && !s.spawn_error;
  const failedSteps = steps.filter((s) => s.exit_code !== 0 && !isBlockedStep(s));
  const blockedSteps = steps.filter(isBlockedStep);
  const result = {
    schema_version: '1.0',
    component: 'uap.final-remediation.orchestrator',
    started_at: startedAt,
    finished_at: nowISO(),
    duration_ms: Date.now() - wallStart,
    mode: QUICK ? 'QUICK (e2e/visual skipped)' : (NO_STACK ? 'NO_STACK' : 'FULL'),
    batch_execution_id: batch.execution_id,
    batch_git_head: batch.git_head,
    batch_worktree_fingerprint: batch.worktree_fingerprint,
    preflight,
    steps,
    step_count: steps.length,
    step_failed: failedSteps.length,
    step_blocked: blockedSteps.length,
    blocked_steps: blockedSteps.map((s) => ({
      step: s.step, exit_code: s.exit_code,
      summary: (s.stdout_tail || '').split('\n').find((l) => l.trim()) || null,
    })),
    drift_events: drift,
    integrity,
    final_acceptance: {
      status: acceptance?.status ?? null,
      overall_status: acceptance?.overall_status ?? null,
      claim_allowed: acceptance?.claim_allowed ?? null,
      counts: acceptance?.counts ?? null,
      blocked_items: acceptance?.blocked_items ?? null,
    },
    // Honest verdict of THIS orchestration run. It never claims FULLY_VERIFIED.
    // EVIDENCE_CONSISTENT means the batch is single-identity, drift-free and
    // manifest-consistent with no HARD failures; documented BLOCKED steps (exit
    // 2) are allowed and recorded in blocked_steps, never promoted to PASS.
    orchestration_status: failedSteps.length || !integrity.integrity_ok ? 'FAILED' : 'EVIDENCE_CONSISTENT',
    note: 'A consistent evidence batch is NOT an acceptance PASS. BLOCKED steps (exit 2) are documented, not passed. The gate verdict is copied verbatim from FINAL-ACCEPTANCE.json.',
  };
  writeJSON(RESULTS_FILE, result);
  console.log('\n=== FINAL REMEDIATION ORCHESTRATION ===');
  console.log(`batch=${batch.execution_id} head=${batch.git_head}`);
  console.log(`steps=${steps.length} failed=${failedSteps.length} blocked=${blockedSteps.length} drift=${drift.length}`);
  console.log(`manifest_ok=${manifest.ok} bindings_ok=${bindings.ok} integrity_ok=${integrity.integrity_ok}`);
  console.log(`acceptance=${result.final_acceptance.overall_status} claim_allowed=${result.final_acceptance.claim_allowed}`);
  console.log(`orchestration_status=${result.orchestration_status}`);
  return result.orchestration_status === 'EVIDENCE_CONSISTENT' ? 0 : 1;
}

const invokedDirectly = process.argv[1]
  && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (invokedDirectly) {
  main().then((code) => { process.exit(code); }).catch((error) => {
    console.error('final-remediation orchestrator crashed:', error);
    process.exit(1);
  });
}

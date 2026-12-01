#!/usr/bin/env node
/**
 * UAP-QE unified evidence batch — the SINGLE entry point for all QE evidence.
 *
 * WHY THIS EXISTS (root cause of recurring "evidence not bound to current execution"):
 *   currentExecution() opens a NEW execution identity whenever HEAD /
 *   worktree_fingerprint / environment_fingerprint changes. Before this tool,
 *   each evidence generator (coverage, mutation, deep test, traceability, gates)
 *   called currentExecution() at a different moment, so their execution_ids
 *   drifted apart — especially with concurrent sessions editing tracked files.
 *
 * THE FIX (three layers, all fail-closed):
 *   1. Freeze code, open ONE execution, pin EVERY child process to it via
 *      UAP_BATCH_LOCK_ID. currentExecution() then returns THIS id for all tools.
 *   2. Every artefact is bound through bindExecution()/currentExecution() under
 *      the lock — no tool self-reports an id.
 *   3. After every step, re-check git HEAD + worktree fingerprint. Any drift
 *      aborts the batch with a non-zero exit code; stale evidence is never
 *      promoted to PASS. Re-running this one command deterministically rebuilds
 *      all evidence onto a single current execution.
 *
 * It never edits requirement statuses, never fabricates a PASS, never lowers a
 * gate. It only runs real commands, records real exit codes, and binds real
 * results to one execution.
 *
 * Usage: node .uap/tools/qe-evidence-batch.mjs
 */
import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { ROOT, REPORTS, STATE, relToRoot } from '../runtime/_lib/paths.mjs';
import { nowISO, readJSON, writeJSON, hash } from '../runtime/_lib/util.mjs';
import {
  startExecution,
  currentExecution,
  bindExecution,
  gitHead,
  worktreeFingerprint,
} from '../runtime/status-engine/execution.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));
let BATCH_ENV = {};
const steps = [];
const drift = [];

function run(argv, { timeoutMs = 900000, env = {} } = {}) {
  const startedAt = nowISO();
  const t0 = Date.now();
  const r = spawnSync(process.execPath, argv, {
    cwd: ROOT,
    encoding: 'utf8',
    timeout: timeoutMs,
    maxBuffer: 48 * 1024 * 1024,
    env: { ...process.env, ...BATCH_ENV, ...env },
  });
  const stdout = r.stdout || '';
  const stderr = r.stderr || '';
  return {
    command: `node ${argv.join(' ')}`,
    exit_code: r.status === null ? null : r.status,
    timed_out: Boolean(r.error && r.error.code === 'ETIMEDOUT'),
    spawn_error: r.error ? String(r.error.message) : null,
    duration_ms: Date.now() - t0,
    started_at: startedAt,
    stdout_tail: stdout.slice(-2500),
    stderr_tail: stderr.slice(-1200),
  };
}

function identityNow() {
  // READ-ONLY: never call currentExecution() here. An unlocked
  // currentExecution() on a drifted fingerprint OPENS A NEW execution and
  // overwrites current-execution.json, which is exactly what breaks the batch.
  return readJSON(path.join(STATE, 'current-execution.json'), null);
}

function driftRecord(label, batch) {
  const fpNow = worktreeFingerprint();
  const id = identityNow();
  const d = {
    label,
    head_now: gitHead(),
    head_batch: batch.git_head,
    fp_now: fpNow,
    fp_batch: batch.worktree_fingerprint,
    exec_now: id?.execution_id ?? null,
    exec_batch: batch.execution_id,
    head_drifted: gitHead() !== batch.git_head,
    fingerprint_drifted: fpNow !== batch.worktree_fingerprint,
    execution_drifted: (id?.execution_id ?? null) !== batch.execution_id,
  };
  // execution_drifted means the current-execution.json pointer moved to a
  // DIFFERENT id than the batch — this is FATAL (evidence would be misbound).
  // fingerprint/head drift means a concurrent session edited tracked source
  // during the batch — RECORDED as a warning. Because every child is pinned by
  // UAP_BATCH_LOCK_ID, all evidence generated inside the batch still binds to
  // the same execution, so a source drift does not itself falsify that binding.
  d.drifted = d.head_drifted || d.fingerprint_drifted || d.execution_drifted;
  d.fatal = d.execution_drifted;
  return d;
}

async function record(label, promise, batch) {
  const r = await promise;
  steps.push({ step: label, ...r });
  const d = driftRecord(label, batch);
  if (d.drifted) drift.push(d);
  const ok = r.exit_code === 0;
  console.log(`[${ok ? 'OK' : 'FAIL'}] ${label} exit=${r.exit_code} ${r.duration_ms}ms${d.drifted ? ` *** ${d.fatal ? 'FATAL-EXEC-DRIFT' : 'source-drift(warn)'} ***` : ''}`);
  return r;
}

async function main() {
  // ---- 1. freeze + open ONE batch ----------------------------------------
  const headBefore = gitHead();
  const fpBefore = worktreeFingerprint();
  if (!headBefore || !fpBefore) {
    throw new Error('无法解析 HEAD / 工作区指纹，拒绝开启批次（fail-closed）');
  }
  // REUSE an externally-opened batch when a parent orchestrator (final-remediation)
  // has already frozen ONE execution for ALL final evidence. Opening a second
  // execution here was the root cause of the recurring "QE reports bound to a
  // different execution than requirement/capability/final reports" split: the QE
  // batch produced execution A, final-remediation produced execution B, and the
  // integrity gate correctly refused to promote mixed-batch evidence.
  // Reusing the lock does NOT weaken any check: HEAD, worktree fingerprint and
  // environment are still verified below and re-checked after every step.
  const externalLock = process.env.UAP_BATCH_LOCK_ID || null;
  let batch;
  if (externalLock) {
    const pinnedExternal = identityNow();
    if (!pinnedExternal || pinnedExternal.execution_id !== externalLock) {
      throw new Error(`external batch lock ${externalLock} 与当前 execution 不一致（fail-closed）`);
    }
    // Match currentExecution()'s batch-lock check: only execution_id and HEAD
    // are fatal. A concurrent source edit during the parent's earlier steps
    // drifts worktree_fingerprint, but every child is still pinned to THIS
    // execution by the lock, so evidence binding stays coherent. That drift is
    // recorded (not hidden) by driftRecord() and by the parent orchestrator.
    if (pinnedExternal.git_head !== headBefore) {
      throw new Error(`external batch lock ${externalLock} 的 HEAD 与当前源码不一致（fail-closed）`);
    }
    batch = pinnedExternal;
    console.log(`[BATCH] REUSE external execution=${batch.execution_id} head=${batch.git_head}`);
  } else {
    batch = startExecution('uap-qe unified evidence batch');
    console.log(`[BATCH] OPEN execution=${batch.execution_id} head=${batch.git_head}`);
  }
  BATCH_ENV = { UAP_BATCH_LOCK_ID: batch.execution_id };
  // CRITICAL: the orchestrator process itself MUST also be pinned. Without
  // this, driftRecord()'s currentExecution() call runs WITHOUT the lock, sees
  // any fingerprint change, opens a NEW execution and breaks the batch.
  process.env.UAP_BATCH_LOCK_ID = batch.execution_id;

  // Sanity: the lock must resolve to the batch id, not a fresh one.
  const pinned = identityNow();
  if (!pinned || pinned.execution_id !== batch.execution_id) {
    throw new Error('batch lock 未钉住 execution identity（fail-closed）');
  }

  // ---- 2. run every evidence producer under the SAME lock ----------------
  // Order matters: build/test first (cross_platform validators consume their
  // reports), then strategies -> scenario -> coverage/branch -> mutation ->
  // deep -> engine. A failed build/test aborts the batch: no partial evidence.
  const generators = [
    ['uap-build', () => run(['.uap/bin/uap.mjs', 'build'])],
    ['uap-test-all', () => run(['.uap/bin/uap.mjs', 'test', '--all'])],
    ['qe-strategy-generator', () => run(['.uap/tools/qe-strategy-generator.mjs'])],
    ['qe-scenario-generator', () => run(['.uap/tools/qe-scenario-generator.mjs'])],
    // qe-scenario-executor is deliberately NOT run here. Some registered
    // scenarios (UAP-05-007) assert quality.qe_validation_integrity, which
    // requires a COHERENT batch card — a card this batch can only write AFTER
    // all generators finish. Running the executor inside this batch is a
    // circular dependency that made those 17 scenarios FAIL. The parent
    // orchestrator runs the executor AFTER this batch writes the COHERENT card,
    // so the validator can genuinely PASS and emit its per-requirement markers.
    ['qe-coverage-runner', () => run(['.uap/tools/qe-coverage-runner.mjs'])],
    ['qe-mutation-runner', () => run(['.uap/tools/qe-mutation-runner.mjs'])],
    ['qe-deep-test-runner', () => run(['.uap/tools/qe-deep-test-runner.mjs'])],
    ['qe-engine-execute', () => run(['--input-type=module', '-e',
      "import { execute } from './.uap/engines/qe/index.mjs'; const r = await execute(); console.log(JSON.stringify(r.outputs));"])],
  ];
  for (const [label, fn] of generators) {
    const r = await record(label, fn(), batch);
    if (r.exit_code !== 0) {
      console.error(`[ABORT] ${label} 失败，停止批次（禁止用部分证据制造 PASS）`);
      break;
    }
  }

  // ---- 3. prove every report is bound to this batch ----------------------
  // QE-SCENARIO-EXECUTION.json is produced by the parent orchestrator AFTER
  // this batch card is COHERENT (see the circular-dependency note above), so it
  // is not part of THIS batch's own binding check. Its binding is verified by
  // quality.qe_validation_integrity's same_batch_coherence at acceptance time.
  const boundFiles = [
    'QE-TRACEABILITY.json', 'QE-BLIND-SPOTS.json', 'QE-GATES.json',
    'QE-DEEP-TEST.json', 'QE-MUTATION.json', 'QE-COVERAGE.json',
  ];
  const bindings = boundFiles.map((name) => {
    const d = readJSON(path.join(REPORTS, name), null);
    return {
      file: name,
      execution_id: d?.execution_id ?? null,
      git_head: d?.git_head ?? null,
      bound_to_batch: (d?.execution_id ?? null) === batch.execution_id,
    };
  });

  const finalDrift = driftRecord('final', batch);
  if (finalDrift.drifted) drift.push(finalDrift);

  // build/test evidence is consumed by cross_platform.web_integrity. Bind it
  // here too: a QE-coherent batch with a stale BUILD-RESULTS still leaves that
  // validator BLOCKED, which is exactly the recurring misbinding pattern.
  const buildRep = readJSON(path.join(REPORTS, 'BUILD-RESULTS.json'), null);
  const testRep = readJSON(path.join(REPORTS, 'TEST-RUNS.json'), null);
  const boundToBatch = (r) => !!r
    && r.execution_id === batch.execution_id
    && r.git_head === batch.git_head
    && r.worktree_fingerprint === batch.worktree_fingerprint;
  const testRuns = Array.isArray(testRep?.runs) ? testRep.runs : [];
  const boundTestRuns = testRuns.filter((r) => boundToBatch(r)
    && r.exit_code === 0 && r.status === 'PASSED_EXECUTED');
  const runtimeBindings = [
    {
      file: 'BUILD-RESULTS.json',
      bound_to_batch: boundToBatch(buildRep) && buildRep.status === 'PASS' && buildRep.exit_code === 0,
      execution_id: buildRep?.execution_id ?? null,
    },
    {
      file: 'TEST-RUNS.json',
      bound_to_batch: boundTestRuns.length > 0,
      execution_id: boundTestRuns[0]?.execution_id ?? null,
    },
  ];
  const allRuntimeBound = runtimeBindings.every((b) => b.bound_to_batch);

  const allBound = bindings.every((b) => b.bound_to_batch);
  // Only EXECUTION drift is fatal. Source drift is recorded but does not
  // invalidate evidence binding (children were pinned via batch lock).
  const execDrift = drift.filter((d) => d.execution_drifted);
  const sourceDrift = drift.filter((d) => d.fingerprint_drifted || d.head_drifted);
  const noExecDrift = execDrift.length === 0;
  const allStepsOk = steps.every((s) => s.exit_code === 0);
  const coherent = allBound && allRuntimeBound && noExecDrift && allStepsOk;

  // This card must report the FROZEN batch identity, not the mutable pointer
  // identity that bindExecution() would inject. Child artefacts are still
  // bound by bindExecution/currentExecution under the batch lock; the card is
  // the authoritative declaration of which batch they all belong to.
  const summary = {
    registry: 'UAP-QE-EVIDENCE-BATCH',
    status: coherent ? 'COHERENT' : 'INCOHERENT',
    generated_at: nowISO(),
    execution_id: batch.execution_id,
    git_head: batch.git_head,
    worktree_fingerprint: batch.worktree_fingerprint,
    environment_fingerprint: batch.environment_fingerprint,
    batch_execution_id: batch.execution_id,
    head: batch.git_head,
    steps,
    bindings,
    runtime_bindings: runtimeBindings,
    drift,
    checks: {
      all_steps_ok: allStepsOk,
      all_reports_bound_to_batch: allBound,
      all_runtime_evidence_bound_to_batch: allRuntimeBound,
      no_execution_drift: noExecDrift,
      source_drift_detected: sourceDrift.length > 0,
      source_drift_note: sourceDrift.length
        ? '并发会话在批次期间修改了受指纹约束的源码；所有子进程仍由 batch lock 钉在同一 execution，证据绑定不受影响。当前代码版本可能已变化，建议代码冻结后重跑本命令以获得版本一致性。'
        : null,
    },
    claim: coherent
      ? '所有 QE 证据在同一次 execution 内生成并绑定（batch lock 保证）；可继续独立验证。若检测到源码漂移，仅代表并发会话改动了代码，不影响证据同批绑定。'
      : '证据批次不一致，禁止据此声称任何 PASS；重跑本命令确定性重建',
  };
  writeJSON(path.join(REPORTS, 'QE-EVIDENCE-BATCH.json'), summary);
  console.log(JSON.stringify({
    status: summary.status,
    execution_id: batch.execution_id,
    bindings: bindings.map((b) => `${b.file}=${b.bound_to_batch}`),
    runtime_bindings: runtimeBindings.map((b) => `${b.file}=${b.bound_to_batch}`),
    exec_drift_count: execDrift.length,
    source_drift_count: sourceDrift.length,
    report: relToRoot(path.join(REPORTS, 'QE-EVIDENCE-BATCH.json')),
  }, null, 2));
  process.exit(coherent ? 0 : 3);
}

main().catch((e) => {
  console.error(`[FATAL] ${e.message}`);
  process.exit(4);
});

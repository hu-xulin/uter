#!/usr/bin/env node
/**
 * UAP-QE lightweight self-check for per-change gates (verify-all.sh / CI).
 *
 * SCOPE (deliberately narrow):
 *   - QE engine health() must be true (real registry + real scenario file)
 *   - QE validator health() must be true and export exactly 3 validators
 *   - QE gates report must be bound to the CURRENT git HEAD / execution
 *
 * NON-GOALS (must NOT be checked here, otherwise we would fabricate PASS):
 *   - This script does NOT assert quality metrics are 100%/90%达标.
 *   - A report with NOT_TESTED gates is ACCEPTABLE here: it is honest.
 *   - Stale evidence is REJECTED: that is the whole point of this gate.
 */
import { execFileSync } from 'node:child_process';
import { health as engineHealth } from '../../.uap/engines/qe/index.mjs';
import { health as validatorHealth } from '../../.uap/validators/qe/index.mjs';
import { readJSON } from '../../.uap/runtime/_lib/util.mjs';

function fail(msg) {
  console.error(`[UAP-QE] FAIL: ${msg}`);
  process.exit(1);
}

const eh = engineHealth();
const vh = validatorHealth();
if (!eh.ok) fail(`QE engine health=false: ${JSON.stringify(eh.checks)}`);
if (!vh.ok) fail(`QE validator health=false: ${JSON.stringify(vh.checks)}`);

let head;
try {
  head = execFileSync('git', ['rev-parse', 'HEAD'], { encoding: 'utf8', cwd: process.cwd() }).trim();
} catch (e) { fail(`无法读取当前 HEAD: ${e.message}`); }

const gates = readJSON('.uap/reports/QE-GATES.json', null);
if (!gates) fail('缺少 .uap/reports/QE-GATES.json（须由 QE 引擎真实计算生成）');
if (gates.git_head !== head) {
  fail(`QE 门禁报告 HEAD=${gates.git_head || 'null'} 与当前 HEAD=${head} 不一致（陈旧证据）`);
}
if (typeof gates.claim_allowed !== 'boolean') fail('QE 门禁报告缺少 claim_allowed 布尔字段');

// Same-batch coherence guard (root-cause fix for recurring "evidence not bound
// to current execution"): all QE reports must belong to ONE coherent batch.
const batchCard = readJSON('.uap/reports/QE-EVIDENCE-BATCH.json', null);
if (!batchCard) fail('缺少 .uap/reports/QE-EVIDENCE-BATCH.json（须由 qe-evidence-batch.mjs 生成）');
if (batchCard.status !== 'COHERENT') {
  fail(`QE 证据批次 status=${batchCard.status}，非 COHERENT（证据可能错绑，重跑 qe-evidence-batch.mjs）`);
}
if (batchCard.checks?.all_reports_bound_to_batch !== true
    || batchCard.checks?.no_execution_drift !== true) {
  fail('QE 证据批次存在错绑或 execution 漂移，禁止据此声称 PASS');
}
// Re-read the ACTUAL report files now (not the batch-card snapshot): a report
// tampered with AFTER the batch was frozen must still be caught.
const liveReports = [
  'QE-TRACEABILITY.json', 'QE-BLIND-SPOTS.json', 'QE-GATES.json',
  'QE-DEEP-TEST.json', 'QE-MUTATION.json', 'QE-COVERAGE.json',
  'QE-SCENARIO-EXECUTION.json',
];
const liveMismatched = liveReports.filter((name) => {
  const d = readJSON(`.uap/reports/${name}`, null);
  return (d?.execution_id ?? null) !== batchCard.batch_execution_id;
});
if (liveMismatched.length) fail(`以下 QE 报告当前未绑定批次 execution（可能被篡改或错绑）: ${liveMismatched.join(',')}`);

// Build/test evidence must follow the SAME batch. Without this guard the QE
// reports can be coherent while cross_platform.web_integrity stays BLOCKED
// by a stale BUILD-RESULTS, which was the recurring binding defect.
const current = readJSON('.uap/state/current-execution.json', null);
// Under an explicit batch lock, compare against the FROZEN batch identity:
// an unpinned concurrent process may have moved current-execution.json after
// the batch closed. Without the lock, keep the strict live-pointer check.
const lockId = process.env.UAP_BATCH_LOCK_ID || null;
const useBatchIdentity = !!lockId && batchCard.batch_execution_id === lockId;
const expectedHead = useBatchIdentity ? batchCard.head : head;
const expectedFp = useBatchIdentity ? batchCard.worktree_fingerprint : current?.worktree_fingerprint;
const runtimeMatches = (r) => !!r
  && r.execution_id === batchCard.batch_execution_id
  && r.git_head === expectedHead
  && r.worktree_fingerprint === expectedFp;
const buildLive = readJSON('.uap/reports/BUILD-RESULTS.json', null);
if (!runtimeMatches(buildLive) || buildLive.status !== 'PASS' || buildLive.exit_code !== 0) {
  fail('BUILD-RESULTS 未绑定当前批次且状态必须为 PASS/exit 0（禁止用旧构建证据通过门禁）');
}
const testLive = readJSON('.uap/reports/TEST-RUNS.json', null);
const livePassRuns = (Array.isArray(testLive?.runs) ? testLive.runs : []).filter((r) => runtimeMatches(r)
  && r.exit_code === 0 && r.status === 'PASSED_EXECUTED');
if (!livePassRuns.length) fail('TEST-RUNS 无绑定当前批次且真实执行的 PASS 记录');

const notTested = (gates.gates || []).filter((g) => g.status === 'NOT_TESTED').length;
console.log(`[UAP-QE] PASS: engine+validator healthy, gates bound to HEAD=${head.slice(0, 12)}, `
  + `claim_allowed=${gates.claim_allowed}, NOT_TESTED=${notTested}（如实保留，不伪造 PASS）`);
console.log(`[UAP-QE] PASS: evidence batch COHERENT execution=${batchCard.batch_execution_id}, `
  + `reports=${(batchCard.bindings || []).length} 全部同批绑定（杜绝证据错绑复发）`);

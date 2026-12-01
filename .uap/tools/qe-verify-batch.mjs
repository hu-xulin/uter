#!/usr/bin/env node
/**
 * Verify that all UAP-QE evidence is bound to ONE coherent execution batch.
 *
 * This is the READ-ONLY counterpart of qe-evidence-batch.mjs:
 *   1. reads QE-EVIDENCE-BATCH.json (the frozen batch id),
 *   2. pins THIS process to that id via UAP_BATCH_LOCK_ID,
 *   3. re-runs the three independent QE validators under the pin,
 *   4. writes the verdict to QE-BATCH-VERIFICATION.json.
 *
 * Exit 0 only when the batch is COHERENT and all three validators PASS.
 * A stale/misbound report makes this fail closed — never a manufactured PASS.
 *
 * Usage: node .uap/tools/qe-verify-batch.mjs
 */
import fs from 'node:fs';
import path from 'node:path';
import { REPORTS, STATE, relToRoot } from '../runtime/_lib/paths.mjs';
import { nowISO, readJSON, writeJSON } from '../runtime/_lib/util.mjs';

const BATCH = path.join(REPORTS, 'QE-EVIDENCE-BATCH.json');
const OUT = path.join(REPORTS, 'QE-BATCH-VERIFICATION.json');

async function main() {
  const batch = readJSON(BATCH, null);
  if (!batch?.batch_execution_id) {
    writeJSON(OUT, {
      status: 'BLOCKED', generated_at: nowISO(),
      reason: 'QE-EVIDENCE-BATCH.json 缺失或无 batch_execution_id；先运行 node .uap/tools/qe-evidence-batch.mjs',
    });
    console.error('[BLOCKED] 无证据批次，先运行 qe-evidence-batch.mjs');
    process.exit(2);
  }

  // Pin this verifier process to the exact batch so currentExecution() cannot
  // open a new identity and mislabel the evidence as stale.
  process.env.UAP_BATCH_LOCK_ID = batch.batch_execution_id;

  const { validators } = await import('../validators/qe/index.mjs');
  const results = [];
  for (const [id, fn] of Object.entries(validators)) {
    try {
      const r = await fn();
      results.push({ validator_id: id, status: r.status, summary: r.summary });
    } catch (e) {
      results.push({ validator_id: id, status: 'ERROR', summary: e.message });
    }
  }
  const allPass = results.length === 3 && results.every((r) => r.status === 'PASS');
  const coherent = batch.status === 'COHERENT'
    && batch.checks?.all_reports_bound_to_batch === true
    && batch.checks?.all_runtime_evidence_bound_to_batch === true
    && batch.checks?.no_execution_drift === true;
  const status = allPass && coherent ? 'COHERENT_VERIFIED' : 'INCOHERENT';

  const out = {
    registry: 'UAP-QE-BATCH-VERIFICATION',
    status,
    generated_at: nowISO(),
    batch_execution_id: batch.batch_execution_id,
    batch_status: batch.status,
    validators: results,
    checks: {
      batch_coherent: coherent,
      all_validators_pass: allPass,
    },
    claim: status === 'COHERENT_VERIFIED'
      ? '所有 QE 证据在同一 execution 内生成、独立验证通过；不再出现证据错绑'
      : '证据批次或独立验证未通过，禁止声称 PASS；重跑 qe-evidence-batch.mjs 后重试',
  };
  writeJSON(OUT, out);
  console.log(JSON.stringify({
    status, batch_execution_id: batch.batch_execution_id,
    validators: results.map((r) => `${r.validator_id}=${r.status}`),
    report: relToRoot(OUT),
  }, null, 2));
  process.exit(status === 'COHERENT_VERIFIED' ? 0 : 3);
}

main().catch((e) => { console.error(`[FATAL] ${e.message}`); process.exit(4); });

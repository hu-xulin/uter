#!/usr/bin/env node
/**
 * UAP-QE reproducible deep-test runner.
 *
 * Freezes the real high-risk test commands that were previously executed by
 * hand into a single reproducible entry point, so the unified evidence batch
 * can regenerate QE-DEEP-TEST.json on the SAME execution as all other evidence.
 *
 * Every command is executed for real; status is derived only from exit_code.
 * No fabricated PASS. Bound to currentExecution() (pinned by UAP_BATCH_LOCK_ID
 * when launched from qe-evidence-batch.mjs).
 */
import path from 'node:path';
import { REPORTS, relToRoot } from '../runtime/_lib/paths.mjs';
import { nowISO, writeJSON } from '../runtime/_lib/util.mjs';
import { runCommand } from '../runtime/_lib/proc.mjs';
import { currentExecution } from '../runtime/status-engine/execution.mjs';

const OUT = path.join(REPORTS, 'QE-DEEP-TEST.json');

// Real, high-risk test groups (payment idempotency/signature/4-state/snapshot,
// fault injection, price-display contract differential).
const TASKS = [
  {
    id: 'CRIT-01',
    command: 'go',
    args: ['test', './service/paymentsandbox/', '-count=1', '-v', '-run',
      'TestDuplicateNotificationIsIdempotent|TestSignatureVerificationRejectsTampered|TestOrderQueryFourState|TestRefundStatusIdempotent|TestAmountSnapshotMismatchRejected'],
    timeout_ms: 300000,
  },
  {
    id: 'CRIT-02',
    command: 'go',
    args: ['test', './service/paymentsandbox/', '-count=1', '-v', '-run', 'TestFaultInjections'],
    timeout_ms: 300000,
  },
  {
    id: 'HIGH-01',
    command: 'go',
    args: ['test', './model/', '-count=1', '-v', '-run',
      'TestPricingChannelViewsShareOnePriceContract|TestPricingTopLevelUsesBestConfiguredChannelPriceView|TestChannelPriceDisplayViewUsesStoredPerUnitFallback'],
    timeout_ms: 300000,
  },
];

async function main() {
  const results = [];
  for (const t of TASKS) {
    const r = await runCommand({
      command: t.command,
      args: t.args,
      timeoutMs: t.timeout_ms || 300000,
      env: {},
    });
    const executed = !r.spawn_error && !r.timed_out && r.exit_code !== null;
    const status = !executed ? 'BLOCKED' : r.exit_code === 0 ? 'PASS' : 'FAIL';
    results.push({
      id: t.id,
      command: `${t.command} ${t.args.join(' ')}`,
      exit_code: r.exit_code,
      timed_out: r.timed_out,
      spawn_error: r.spawn_error,
      duration_ms: r.duration_ms,
      status,
      stdout_summary: String(r.stdout || '').slice(0, 1500),
      stderr_summary: String(r.stderr || '').slice(0, 800),
      executable: true,
    });
  }
  const exec = currentExecution();
  const output = {
    generated_at: nowISO(),
    execution_id: exec.execution_id,
    git_head: exec.git_head,
    worktree_fingerprint: exec.worktree_fingerprint,
    results,
    summary: {
      total: results.length,
      pass: results.filter((r) => r.status === 'PASS').length,
      fail: results.filter((r) => r.status === 'FAIL').length,
      blocked: results.filter((r) => r.status === 'BLOCKED').length,
      not_tested: results.filter((r) => r.status === 'NOT_TESTED').length,
    },
    honesty: 'exit_code 0 + real execution required for PASS; bound to pinned batch execution',
  };
  writeJSON(OUT, output);
  console.log(JSON.stringify({
    status: output.summary,
    execution_id: output.execution_id,
    report: relToRoot(OUT),
  }, null, 2));
  process.exit(output.summary.fail > 0 || output.summary.blocked > 0 ? 1 : 0);
}

main().catch((e) => { console.error(`[FATAL] ${e.message}`); process.exit(4); });

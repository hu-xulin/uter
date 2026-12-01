/**
 * BUG-UAPQE-001 permanent regression test.
 * Root cause: blindSpotScan() called async traceabilityStats() without await,
 * so per_requirement was read from a Promise (undefined) and .filter() threw.
 * This test locks the async contract so the bug can never silently return.
 */
import test from 'node:test';
import assert from 'node:assert/strict';
import { blindSpotScan, traceabilityStats } from '../engines/qe/index.mjs';

test('BUG-UAPQE-001: traceabilityStats returns a Promise (async contract)', () => {
  const result = traceabilityStats();
  assert.ok(result && typeof result.then === 'function',
    'traceabilityStats() must be async; calling it without await was the root cause');
});

test('BUG-UAPQE-001: blindSpotScan returns a Promise (async contract)', () => {
  const result = blindSpotScan();
  assert.ok(result && typeof result.then === 'function',
    'blindSpotScan() must be async and await traceabilityStats()');
});

test('BUG-UAPQE-001: blindSpotScan resolves to a valid structured result', async () => {
  const result = await blindSpotScan();
  assert.ok(result && typeof result === 'object', 'must resolve to an object, not a Promise');
  assert.ok(Array.isArray(result.blind_spots), 'blind_spots must be an array');
  assert.ok(Array.isArray(result.insufficient_high_risk), 'insufficient_high_risk must be an array');
  assert.equal(typeof result.total, 'number', 'total must be a number');
});

test('BUG-UAPQE-001: no Cannot read properties of undefined (regression)', async () => {
  // Before the fix this threw TypeError on stats.per_requirement.filter.
  await assert.doesNotReject(
    () => blindSpotScan(),
    TypeError,
  );
});

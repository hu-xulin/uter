/**
 * UAP-05-003 regression: a spec may append REQ rows after its ACC rows, which
 * inserts the new REQ IDs before the existing ACC IDs. That is still an
 * audited extension, not a renumber. The guard must reject only real removals,
 * renames or reordering.
 */
import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { isStableIdExtension } from '../tools/requirement-matrix.mjs';

describe('requirement matrix stable ID extension', () => {
  const oldIds = ['UAP-01-001-REQ-001', 'UAP-01-001-ACC-001', 'UAP-01-002-REQ-001'];

  test('accepts new IDs appended at the tail', () => {
    assert.equal(isStableIdExtension(oldIds, [...oldIds, 'UAP-02-001-REQ-001']), true);
  });

  test('accepts new REQ IDs inserted before existing ACC IDs', () => {
    const next = [
      'UAP-01-001-REQ-001',
      'UAP-01-001-REQ-002',
      'UAP-01-001-ACC-001',
      'UAP-01-002-REQ-001',
      'UAP-01-001-ACC-002',
    ];
    assert.equal(isStableIdExtension(oldIds, next), true);
  });

  test('rejects removed, renamed or reordered IDs', () => {
    assert.equal(isStableIdExtension(oldIds, oldIds.slice(0, 2)), false);
    assert.equal(isStableIdExtension(oldIds, ['UAP-01-001-REQ-999', oldIds[1], oldIds[2], 'UAP-02-001-REQ-001']), false);
    assert.equal(isStableIdExtension(oldIds, [oldIds[1], oldIds[0], oldIds[2], 'UAP-02-001-REQ-001']), false);
  });
});

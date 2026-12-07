/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
import { describe, expect, it } from 'vitest'

import {
  BILLING_OVERALL_STATUS,
  UPSTREAM_EVIDENCE_LEVEL,
  evidenceLevelLabelKey,
  isOverallStatusPass,
  normalizeOverallStatus,
  provesActualCharge,
} from '../billing-overall-status'

describe('isOverallStatusPass', () => {
  it.each([
    [BILLING_OVERALL_STATUS.pass, true],
    [BILLING_OVERALL_STATUS.passNormalized, true],
    [BILLING_OVERALL_STATUS.costMismatch, false],
    [BILLING_OVERALL_STATUS.blocked, false],
    [BILLING_OVERALL_STATUS.pending, false],
    ['UNKNOWN', false],
    [undefined, false],
  ])('%s -> %s', (status, expected) => {
    expect(isOverallStatusPass(status)).toBe(expected)
  })
})

describe('normalizeOverallStatus', () => {
  it.each([
    ['pass', BILLING_OVERALL_STATUS.pass],
    [' COST_MISMATCH ', BILLING_OVERALL_STATUS.costMismatch],
    ['UNKNOWN', BILLING_OVERALL_STATUS.blocked],
    ['', BILLING_OVERALL_STATUS.blocked],
    [undefined, BILLING_OVERALL_STATUS.blocked],
  ])('%s -> %s', (raw, expected) => {
    expect(normalizeOverallStatus(raw)).toBe(expected)
  })
})

describe('evidence level', () => {
  it.each([
    [UPSTREAM_EVIDENCE_LEVEL.l1, true],
    [UPSTREAM_EVIDENCE_LEVEL.l2, false],
    [UPSTREAM_EVIDENCE_LEVEL.l3, false],
    [undefined, false],
  ])('%s proves actual charge -> %s', (level, expected) => {
    expect(provesActualCharge(level)).toBe(expected)
  })

  it('L3 label explicitly denies actual charge verification', () => {
    expect(evidenceLevelLabelKey(UPSTREAM_EVIDENCE_LEVEL.l3)).toContain(
      'not actual charge'
    )
    expect(evidenceLevelLabelKey(UPSTREAM_EVIDENCE_LEVEL.l2)).not.toContain(
      'actual charge verified'
    )
  })
})

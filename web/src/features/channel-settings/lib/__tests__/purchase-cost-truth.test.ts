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

import type { ChannelPurchaseTruthView } from '../../types'
import {
  describePurchaseTruth,
  hasPurchaseEvidence,
} from '../purchase-cost-truth'

const base: ChannelPurchaseTruthView = {
  status: 'UPSTREAM_CONFIRMED',
  status_label: '上游确认',
  eligible_for_profit: true,
  can_auto_update: true,
  legacy_unverified: false,
  evidence_id: 'e-1',
  evidence_hash: 'sha256:x',
}

describe('describePurchaseTruth', () => {
  it('absent truth has no badge', () => {
    expect(describePurchaseTruth(undefined)).toBeNull()
  })

  it('confirmed cost has no restriction and is not a warning', () => {
    const badge = describePurchaseTruth(base)
    expect(badge?.text).toBe('上游确认')
    expect(badge?.restriction).toBeNull()
    expect(badge?.warning).toBe(false)
  })

  it('estimate cost shows a visible text restriction and warning', () => {
    const badge = describePurchaseTruth({
      ...base,
      status: 'CALCULATED_ESTIMATE',
      status_label: '估算值（计算，禁止参与利润）',
      eligible_for_profit: false,
    })
    expect(badge?.text).toContain('估算值')
    expect(badge?.restriction).toContain('禁止参与利润')
    expect(badge?.warning).toBe(true)
  })

  it('legacy unverified cost is always a warning with a reason', () => {
    const badge = describePurchaseTruth({
      ...base,
      status: 'UNKNOWN',
      status_label: '待核验（历史成本，缺证据契约）',
      legacy_unverified: true,
      eligible_for_profit: false,
    })
    expect(badge?.warning).toBe(true)
    expect(badge?.text).toContain('待核验')
    expect(badge?.restriction).not.toBeNull()
  })
})

describe('hasPurchaseEvidence', () => {
  it('detects evidence references', () => {
    expect(hasPurchaseEvidence(base)).toBe(true)
    expect(
      hasPurchaseEvidence({
        ...base,
        evidence_id: '',
        evidence_hash: '',
        source_reference: '',
      })
    ).toBe(false)
    expect(hasPurchaseEvidence(undefined)).toBe(false)
  })
})

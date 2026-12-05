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
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const TEST_DIR = dirname(fileURLToPath(import.meta.url))
const HOOK = join(TEST_DIR, '../hooks/use-channel-mutate-form.ts')
const DRAWER = join(
  TEST_DIR,
  '../components/drawers/channel-mutate-drawer.tsx'
)

describe('editing a channel submits group and pricing as one operation', () => {
  const hook = readFileSync(HOOK, 'utf8')
  const drawer = readFileSync(DRAWER, 'utf8')

  it('carries the edited upstream billing group in the channel PUT', () => {
    expect(hook).toContain(
      'payload.upstream_billing_group = props.upstreamBillingGroup'
    )
    expect(drawer).toContain(
      'upstreamBillingGroupTouched: editingBillingGroupTouched.current'
    )
  })

  it('does not write the group in a second request after the channel save', () => {
    expect(drawer).not.toContain('setChannelUpstreamBillingGroup(')
  })

  it('waits for background price verification before reporting success', () => {
    expect(hook).toContain('waitForPricingVerification(')
    expect(hook).toContain('response.pricing_verification_pending')
  })
})

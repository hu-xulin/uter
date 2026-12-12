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
import { describe, expect, test } from 'vitest'

import {
  billingSourceSchema,
  overrideSchema,
} from '../lib/bailian-v2-config-schema'

// L0b credential-ref validation is tested across input source, value shape,
// field linkage, state flow and end-to-end parse. It mirrors the Go gate so a
// value-shaped secret never reaches the write endpoint from the UI either.
describe('L0b billing source form validation', () => {
  type RefCase = {
    name: string
    credentialRef: string
    enabled: boolean
    channelId: string
    wantOK: boolean
    wantMessage?: string
  }
  test.each<RefCase>([
    {
      name: 'empty ref rejected',
      credentialRef: '',
      enabled: true,
      channelId: '',
      wantOK: false,
      wantMessage: 'Bailian V2: ref required',
    },
    {
      name: 'lowercase ref rejected',
      credentialRef: 'bailian_ref',
      enabled: true,
      channelId: '',
      wantOK: false,
      wantMessage: 'Bailian V2: ref format',
    },
    {
      name: 'placeholder rejected',
      credentialRef: 'CHANGEME_REF',
      enabled: true,
      channelId: '',
      wantOK: false,
      wantMessage: 'Bailian V2: ref placeholder',
    },
    {
      name: 'hyphenated ref rejected',
      credentialRef: 'not-a-config-ref',
      enabled: true,
      channelId: '',
      wantOK: false,
      wantMessage: 'Bailian V2: ref format',
    },
    {
      name: 'valid ref enabled',
      credentialRef: 'BAILIAN_BILLING_REF',
      enabled: true,
      channelId: '42',
      wantOK: true,
    },
    {
      name: 'valid ref disabled',
      credentialRef: 'BAILIAN_BILLING_REF',
      enabled: false,
      channelId: '',
      wantOK: true,
    },
    {
      name: 'ref with digit valid',
      credentialRef: 'BAILIAN_BILLING_REF_2',
      enabled: true,
      channelId: '7',
      wantOK: true,
    },
    {
      name: 'non numeric channel rejected',
      credentialRef: 'BAILIAN_BILLING_REF',
      enabled: true,
      channelId: 'abc',
      wantOK: false,
      wantMessage: 'Bailian V2: channel id format',
    },
  ])('$name', (tc) => {
    const result = billingSourceSchema.safeParse({
      credentialRef: tc.credentialRef,
      enabled: tc.enabled,
      channelId: tc.channelId,
    })
    expect(result.success).toBe(tc.wantOK)
    if (!tc.wantOK && tc.wantMessage && !result.success) {
      expect(result.error.issues[0]?.message).toBe(tc.wantMessage)
    }
  })
})

// L4 override validation is tested across entry id shape, mode enum, value
// shape, state flow and end-to-end parse. Non-positive/non-numeric values are
// rejected; ABSOLUTE and MULTIPLIER both parse to exact values.
describe('L4 override form validation', () => {
  type OverrideCase = {
    name: string
    entryId: string
    mode: 'ABSOLUTE' | 'MULTIPLIER'
    value: string
    currency: string
    wantOK: boolean
    wantValue?: string
    wantMessage?: string
  }
  test.each<OverrideCase>([
    {
      name: 'empty entry rejected',
      entryId: '',
      mode: 'ABSOLUTE',
      value: '1',
      currency: 'USD',
      wantOK: false,
      wantMessage: 'Bailian V2: entry required',
    },
    {
      name: 'zero value rejected',
      entryId: 'e1',
      mode: 'ABSOLUTE',
      value: '0',
      currency: 'USD',
      wantOK: false,
      wantMessage: 'Bailian V2: value format',
    },
    {
      name: 'negative value rejected',
      entryId: 'e1',
      mode: 'MULTIPLIER',
      value: '-1',
      currency: 'USD',
      wantOK: false,
      wantMessage: 'Bailian V2: value format',
    },
    {
      name: 'non numeric rejected',
      entryId: 'e1',
      mode: 'ABSOLUTE',
      value: 'abc',
      currency: 'USD',
      wantOK: false,
      wantMessage: 'Bailian V2: value format',
    },
    {
      name: 'absolute valid',
      entryId: 'e1',
      mode: 'ABSOLUTE',
      value: '0.5',
      currency: 'USD',
      wantOK: true,
      wantValue: '0.5',
    },
    {
      name: 'multiplier valid',
      entryId: 'e2',
      mode: 'MULTIPLIER',
      value: '1.25',
      currency: 'CNY',
      wantOK: true,
      wantValue: '1.25',
    },
    {
      name: 'integer valid',
      entryId: 'e3',
      mode: 'MULTIPLIER',
      value: '2',
      currency: 'USD',
      wantOK: true,
      wantValue: '2',
    },
  ])('$name', (tc) => {
    const result = overrideSchema.safeParse({
      entryId: tc.entryId,
      mode: tc.mode,
      value: tc.value,
      currency: tc.currency,
    })
    expect(result.success).toBe(tc.wantOK)
    if (result.success && tc.wantValue) {
      expect(result.data.value).toBe(tc.wantValue)
    }
    if (!tc.wantOK && tc.wantMessage && !result.success) {
      expect(result.error.issues[0]?.message).toBe(tc.wantMessage)
    }
  })
})

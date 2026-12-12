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

// The legacy feature is still routed at /channels; both paths must agree.
import {
  CHANNEL_FORM_DEFAULT_VALUES as LEGACY_DEFAULTS,
  transformChannelToFormDefaults as legacyTransformDefaults,
  transformFormDataToUpdatePayload as legacyTransformUpdate,
} from '../../../channels/lib/channel-form'
import { channelSchema } from '../../types'
import {
  CHANNEL_FORM_DEFAULT_VALUES,
  channelFormSchema,
  transformChannelToFormDefaults,
  transformFormDataToCreatePayload,
  transformFormDataToUpdatePayload,
} from '../channel-form'

function makeEditingChannel() {
  const form = channelFormSchema.parse({
    ...CHANNEL_FORM_DEFAULT_VALUES,
    name: 'Key mode regression',
    type: 65,
    base_url: 'https://upstream.example.test',
    key: 'old-key',
    models: 'model-a',
  })
  const payload = transformFormDataToCreatePayload(form).channel
  return channelSchema.parse({
    ...payload,
    other: '',
    remark: '',
    id: 7,
    status: 1,
    created_time: 1,
    test_time: 0,
    response_time: 0,
    balance_updated_time: 0,
  })
}

describe('channel key update mode defaults to replace', () => {
  test('new channel form defaults to replace (both feature paths)', () => {
    expect(CHANNEL_FORM_DEFAULT_VALUES.key_mode).toBe('replace')
    expect(LEGACY_DEFAULTS.key_mode).toBe('replace')
  })

  test('editing an existing channel defaults to replace (both feature paths)', () => {
    const channel = makeEditingChannel()
    expect(transformChannelToFormDefaults(channel).key_mode).toBe('replace')
    expect(
      legacyTransformDefaults(
        channel as Parameters<typeof legacyTransformDefaults>[0]
      ).key_mode
    ).toBe('replace')
  })

  test('append mode remains a selectable value, not removed', () => {
    const parsed = channelFormSchema.parse({
      ...CHANNEL_FORM_DEFAULT_VALUES,
      name: 'append mode still valid',
      type: 65,
      key: 'key',
      models: 'model-a',
      key_mode: 'append',
    })
    expect(parsed.key_mode).toBe('append')
  })
})

describe('channel key payload preserves or replaces the saved key', () => {
  test('empty key is omitted from the update payload (keeps saved key)', () => {
    const values = { ...CHANNEL_FORM_DEFAULT_VALUES, key: '   ' }
    expect(transformFormDataToUpdatePayload(values, 7)).not.toHaveProperty(
      'key'
    )
    expect(
      legacyTransformUpdate(
        values as Parameters<typeof legacyTransformUpdate>[0],
        7
      )
    ).not.toHaveProperty('key')
  })

  test('a new key is written to the update payload (replaces saved key)', () => {
    const values = { ...CHANNEL_FORM_DEFAULT_VALUES, key: 'brand-new-key' }
    expect(transformFormDataToUpdatePayload(values, 7).key).toBe(
      'brand-new-key'
    )
    expect(
      legacyTransformUpdate(
        values as Parameters<typeof legacyTransformUpdate>[0],
        7
      ).key
    ).toBe('brand-new-key')
  })
})

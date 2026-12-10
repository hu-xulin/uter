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
import { expect, test } from 'vitest'

import { CHANNEL_TYPE_NEW_API } from '../../constants'
import {
  getChannelConfigurationState,
  getConnectionMissingFields,
} from '../channel-configuration'
import {
  CHANNEL_FORM_DEFAULT_VALUES,
  type ChannelFormValues,
} from '../channel-form'

type Case = {
  name: string
  type?: number
  patch: Partial<ChannelFormValues>
  isEditing: boolean
  managedCredentials: boolean
  expectedStatus: 'idle' | 'configured' | 'ready' | 'error'
  expectedMissing: string[]
}

// The wizard's connection step must react to each required field as it is
// filled, and name the fields still missing. Previously the indicator stayed
// "Incomplete" forever for a non-managed channel whose key was empty even
// after name/base_url were filled (schema has no key min(1), ready demanded it).
const cases: Case[] = [
  {
    name: 'empty non-managed channel lists every required field',
    type: CHANNEL_TYPE_NEW_API, // requires base_url per the submit schema
    patch: { name: '', group: [], key: '', base_url: '' },
    isEditing: false,
    managedCredentials: false,
    expectedStatus: 'idle',
    expectedMissing: ['Name', 'User Group', 'Key', 'Base URL'],
  },
  {
    name: 'name filled removes only Name from missing',
    type: CHANNEL_TYPE_NEW_API,
    patch: { name: 'demo', group: [], key: '', base_url: '' },
    isEditing: false,
    managedCredentials: false,
    expectedStatus: 'idle',
    expectedMissing: ['User Group', 'Key', 'Base URL'],
  },
  {
    name: 'managed channel needs only name and group',
    patch: { name: '', group: [], key: '', base_url: '' },
    isEditing: false,
    managedCredentials: true,
    expectedStatus: 'idle',
    expectedMissing: ['Name', 'User Group'],
  },
  {
    name: 'managed channel ready once name and group present',
    patch: { name: 'demo', group: ['default'], key: '', base_url: '' },
    isEditing: false,
    managedCredentials: true,
    expectedStatus: 'ready',
    expectedMissing: [],
  },
  {
    name: 'non-managed channel ready once all required fields present',
    patch: {
      name: 'demo',
      group: ['default'],
      key: 'sk-test',
      base_url: 'https://api.example.com',
    },
    isEditing: false,
    managedCredentials: false,
    expectedStatus: 'ready',
    expectedMissing: [],
  },
  {
    name: 'editing channel does not require key',
    patch: { name: 'demo', group: ['default'], key: '', base_url: '' },
    isEditing: true,
    managedCredentials: false,
    expectedStatus: 'ready',
    expectedMissing: [],
  },
]

test.each(cases)('$name', (c) => {
  const values = {
    ...CHANNEL_FORM_DEFAULT_VALUES,
    type: c.type ?? 1,
    ...c.patch,
  }
  expect(
    getConnectionMissingFields(values, c.isEditing, c.managedCredentials)
  ).toEqual(c.expectedMissing)
  const state = getChannelConfigurationState(values, {}, c.isEditing, {
    managedCredentials: c.managedCredentials,
  })
  expect(state.sections.connection).toBe(c.expectedStatus)
  expect(state.missing?.connection).toEqual(c.expectedMissing)
})

test('connection status advances on every keystroke, not only after submit', () => {
  const base = {
    ...CHANNEL_FORM_DEFAULT_VALUES,
    type: 1,
    key: '',
    base_url: '',
  }
  const empty = getChannelConfigurationState(base, {}, false, {
    managedCredentials: false,
  })
  const withName = getChannelConfigurationState(
    { ...base, name: 'demo' },
    {},
    false,
    { managedCredentials: false }
  )
  const withKey = getChannelConfigurationState(
    { ...base, name: 'demo', key: 'sk-test' },
    {},
    false,
    { managedCredentials: false }
  )
  expect(empty.sections.connection).toBe('idle')
  expect(withName.sections.connection).toBe('idle')
  expect(withName.missing?.connection).not.toContain('Name')
  expect(withKey.missing?.connection).not.toContain('Key')
})

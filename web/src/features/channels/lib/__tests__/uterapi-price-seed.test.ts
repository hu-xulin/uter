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

import { prepareUterAPIPriceSeed } from '../uterapi-price-seed'

describe('prepareUterAPIPriceSeed', () => {
  const unavailable: Array<{
    name: string
    channelId: number | null | undefined
    group: string
    models: string[]
  }> = [
    {
      name: 'missing channel',
      channelId: null,
      group: 'Codex Pro',
      models: ['a'],
    },
    { name: 'zero channel', channelId: 0, group: 'Codex Pro', models: ['a'] },
    { name: 'empty group', channelId: 12, group: '   ', models: ['a'] },
    { name: 'empty models', channelId: 12, group: 'Codex Pro', models: [] },
    {
      name: 'whitespace-only models',
      channelId: 12,
      group: 'Codex Pro',
      models: ['', '  ', '\t'],
    },
  ]

  it.each(unavailable)(
    'does not seed when $name',
    ({ channelId, group, models }) => {
      expect(prepareUterAPIPriceSeed(channelId, group, models)).toBeNull()
    }
  )

  it('normalizes and deduplicates models while preserving selection order', () => {
    const seed = prepareUterAPIPriceSeed(12, ' Codex Pro ', [
      ' gpt-5 ',
      'gpt-5',
      '',
      'claude-opus',
    ])
    expect(seed).not.toBeNull()
    expect(seed?.models).toEqual(['gpt-5', 'claude-opus'])
    expect(seed?.signature).toBe('12|Codex Pro|claude-opus|gpt-5')
  })

  it('does not reseed when the same models are reordered', () => {
    const before = prepareUterAPIPriceSeed(12, 'Codex Pro', ['a', 'b'])
    const after = prepareUterAPIPriceSeed(12, 'Codex Pro', ['b', 'a'])
    expect(before?.signature).toBe(after?.signature)
  })

  it.each([
    {
      name: 'a model is added',
      before: ['a'],
      after: ['a', 'b'],
    },
    {
      name: 'a model is removed',
      before: ['a', 'b'],
      after: ['a'],
    },
  ])('changes the signature when $name', ({ before, after }) => {
    const first = prepareUterAPIPriceSeed(12, 'Codex Pro', before)
    const second = prepareUterAPIPriceSeed(12, 'Codex Pro', after)
    expect(first?.signature).not.toBe(second?.signature)
  })

  it('changes the signature when the billing group changes', () => {
    const first = prepareUterAPIPriceSeed(12, 'Codex Pro', ['a'])
    const second = prepareUterAPIPriceSeed(12, 'Claude Pro', ['a'])
    expect(first?.signature).not.toBe(second?.signature)
  })
})

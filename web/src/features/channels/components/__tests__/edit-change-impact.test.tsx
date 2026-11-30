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
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, test, vi } from 'vitest'

import { deriveChangeImpacts } from '../../lib/edit-change-impact'
import { ChannelEditChangeSummary } from '../channel-edit-change-summary'

// Return the key verbatim (with minimal {{fields}} interpolation) so the
// assertions stay stable and do not depend on translation content.
vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, opts?: { fields?: string }) =>
      opts?.fields ? key.replace('{{fields}}', opts.fields) : key,
  }),
}))

afterEach(() => {
  cleanup()
})

describe('edit change impact derivation (Phase 5 §2.4)', () => {
  test('connection fields require re-verification and catalog re-sync', () => {
    const impacts = deriveChangeImpacts({ base_url: true, key: true })
    expect(impacts).toHaveLength(2)
    expect(impacts[0]).toMatchObject({
      field: 'base_url',
      labelKey: 'Base URL',
      targets: ['verify', 'sync'],
    })
    expect(impacts[1]).toMatchObject({
      field: 'key',
      labelKey: 'Credentials',
      targets: ['verify', 'sync'],
    })
  })

  test('model mapping change requires pricing re-check, not connection re-verification', () => {
    const impacts = deriveChangeImpacts({ model_mapping: true })
    expect(impacts).toHaveLength(1)
    expect(impacts[0]).toMatchObject({
      labelKey: 'Model Mapping',
      targets: ['pricing'],
    })
    expect(impacts[0].targets).not.toContain('verify')
  })

  test('settings change requires catalog and pricing re-sync', () => {
    const impacts = deriveChangeImpacts({ settings: true })
    expect(impacts).toEqual([
      { field: 'settings', labelKey: 'Settings', targets: ['sync', 'pricing'] },
    ])
  })

  test('model selection change only affects published model scope', () => {
    const impacts = deriveChangeImpacts({ models: true })
    expect(impacts).toEqual([
      { field: 'models', labelKey: 'Models', targets: ['models'] },
    ])
  })

  test('unrelated fields and empty input produce no impact (no unconditional warnings)', () => {
    expect(deriveChangeImpacts({})).toEqual([])
    expect(deriveChangeImpacts({ tag: true, remark: true })).toEqual([])
  })

  test('undefined dirtyFields is tolerated', () => {
    expect(deriveChangeImpacts(undefined)).toEqual([])
  })
})

describe('ChannelEditChangeSummary presentation (Phase 5 §2.5)', () => {
  test('renders changed-field summary only in editing mode', () => {
    render(
      <ChannelEditChangeSummary
        dirtyFields={{ base_url: true }}
        isEditing
      />
    )
    expect(screen.getByText(/Changed fields: Base URL/)).toBeTruthy()
    expect(screen.getByText(/Base URL.*Verify.*Sync/s)).toBeTruthy()
    expect(screen.getByRole('status')).toBeTruthy()
  })

  test('hidden while creating a new channel', () => {
    render(
      <ChannelEditChangeSummary
        dirtyFields={{ base_url: true }}
        isEditing={false}
      />
    )
    expect(screen.queryByText(/Changed fields/i)).toBeNull()
    expect(screen.queryByRole('status')).toBeNull()
  })

  test('hidden when editing but nothing changed', () => {
    render(
      <ChannelEditChangeSummary dirtyFields={{}} isEditing />
    )
    expect(screen.queryByText(/Changed fields/i)).toBeNull()
    expect(screen.queryByRole('status')).toBeNull()
  })
})

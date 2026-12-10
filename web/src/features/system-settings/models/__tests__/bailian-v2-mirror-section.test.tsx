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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { SettingsPageProvider } from '../../components/settings-page-context'
import { BailianV2MirrorSection } from '../bailian-v2-mirror-section'

const getMatrix = vi.fn()
const syncMirror = vi.fn()

vi.mock('@/features/channel-settings/lib/bailian-v2-mirror', () => ({
  getBailianV2Matrix: (...args: unknown[]) => getMatrix(...args),
  syncBailianV2Mirror: (...args: unknown[]) => syncMirror(...args),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params
        ? `${key}:${Object.values(params).join('/')}`
        : key,
  }),
}))

vi.mock('sonner', () => ({
  toast: { success: vi.fn(), error: vi.fn() },
}))

function renderSection() {
  const actionsContainer = document.createElement('div')
  const titleStatusContainer = document.createElement('div')
  document.body.append(actionsContainer, titleStatusContainer)

  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })

  render(
    <QueryClientProvider client={queryClient}>
      <SettingsPageProvider
        actionsContainer={actionsContainer}
        titleStatusContainer={titleStatusContainer}
      >
        <BailianV2MirrorSection />
      </SettingsPageProvider>
    </QueryClientProvider>
  )
}

describe('BailianV2MirrorSection settings skeleton', () => {
  beforeEach(() => {
    getMatrix.mockReset()
    syncMirror.mockReset()
  })

  afterEach(() => {
    cleanup()
    document.body.replaceChildren()
  })

  it('renders the shared loading state while the matrix is pending', () => {
    getMatrix.mockReturnValue(new Promise(() => {}))
    renderSection()

    expect(screen.getByText('Loading...')).toBeDefined()
    expect(
      screen.getByRole('button', { name: 'Bailian V2: sync now' })
    ).toBeDefined()
  })

  it('renders the shared error state with retry when the API rejects business failure', async () => {
    getMatrix.mockResolvedValue({ success: false, message: 'blocked' })
    renderSection()

    await waitFor(() =>
      expect(screen.getByText('Bailian V2: matrix unavailable')).toBeDefined()
    )
    expect(screen.getByRole('button', { name: 'Retry' })).toBeDefined()
  })

  it('renders the shared empty state when no published snapshot exists', async () => {
    getMatrix.mockResolvedValue({ success: true, rows: [], overrides: [] })
    renderSection()

    await waitFor(() =>
      expect(
        screen.getByText('Bailian V2: no published snapshot')
      ).toBeDefined()
    )
  })

  it('renders published rows and both config cards in the settings skeleton', async () => {
    getMatrix.mockResolvedValue({
      success: true,
      rows: [
        {
          specId: 's1',
          modelId: 'qwen3.7-plus',
          region: 'cn-beijing',
          scope: '中国内地',
          dimensions: { mode: 'thinking' },
          cells: [
            {
              entryId: 'e1',
              itemKey: 'input',
              cellState: 'VERIFIED',
              displayText: '2',
              amount: '2',
              currency: 'CNY',
              unit: 'TOKEN',
              displayNote: '',
              reference: '',
            },
          ],
        },
      ],
      overrides: [],
      l0b_enabled: true,
    })
    renderSection()

    await waitFor(() => expect(screen.getByText('qwen3.7-plus')).toBeDefined())
    expect(
      screen.getByText('Bailian V2: configure billing source')
    ).toBeDefined()
    expect(screen.getByText('Bailian V2: configure override')).toBeDefined()
    expect(screen.getByText('Bailian V2: billing source on')).toBeDefined()
  })

  // Regression: pagination is on the spec axis. `rows` are expanded display
  // cards (one spec -> several dimension rows), so the pager summary must use
  // the spec-unit offset/limit/total from the API, not rows.length. Otherwise
  // a 24-per-page request renders "1-45 of 826".
  it('reports the pager summary in spec units, not expanded row count', async () => {
    const rows = Array.from({ length: 45 }, (_, i) => ({
      specId: `s${i}`,
      modelId: `qwen-${i}`,
      region: 'cn-beijing',
      scope: 'default',
      dimensions: {},
      cells: [],
    }))
    getMatrix.mockResolvedValue({
      success: true,
      rows,
      overrides: [],
      total: 826,
      limit: 24,
      offset: 0,
    })
    renderSection()

    await waitFor(() =>
      expect(
        screen.getByText('Bailian V2: page summary:1/24/826')
      ).toBeDefined()
    )
  })
})

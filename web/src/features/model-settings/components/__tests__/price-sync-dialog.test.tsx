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
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'

import { PriceSyncDialog } from '../dialogs/price-sync-dialog'

vi.mock('@/features/system-settings/models/upstream-ratio-sync', () => ({
  UpstreamRatioSync: () => <div data-testid='fetch-prices-panel' />,
}))

vi.mock(
  '@/features/channel-settings/components/channel-pricing-panel',
  () => ({
    ChannelPricingPanel: ({ channelId }: { channelId: number }) => (
      <div data-testid='configure-prices-panel'>channel-{channelId}</div>
    ),
  })
)

vi.mock(
  '@/features/channel-settings/components/channel-pricing-schedule-section',
  () => ({
    ChannelPricingScheduleSection: ({ channelId }: { channelId: number }) => (
      <div data-testid='auto-update-panel'>channel-{channelId}</div>
    ),
  })
)

vi.mock('@/features/system-settings/api', () => ({
  getUpstreamChannels: vi.fn(),
}))

afterEach(() => {
  cleanup()
})

function renderDialog() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <PriceSyncDialog open onOpenChange={() => undefined} />
    </QueryClientProvider>
  )
}

test('同步定价对话框只显示全局价格基线同步，不再提供渠道级三个 tab', () => {
  renderDialog()

  expect(screen.getByTestId('fetch-prices-panel')).toBeVisible()
  expect(screen.queryByRole('tab')).toBeNull()
  expect(screen.queryByRole('combobox', { name: 'Channel' })).toBeNull()
  expect(screen.queryByTestId('configure-prices-panel')).toBeNull()
  expect(screen.queryByTestId('auto-update-panel')).toBeNull()
  expect(
    screen.getByText('Compare prices and choose a source for each model.')
  ).toBeVisible()
})

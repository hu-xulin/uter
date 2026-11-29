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
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { ChannelPricingPanel } from '../channel-pricing-panel'

const savedConfig = {
  basis: 'official',
  mode: 'multiply',
  value: '0.42',
  scope: 'models',
  prefixes: '',
  category: 'text',
  selected_models: ['gpt-4o'],
  filter_providers: '',
  filter_regions: '',
  filter_deployments: '',
  filter_sources: '',
  filter_modes: '',
  dimensions: ['input'],
  tier_rules_text: '',
  overwrite_manual: true,
  min_margin_percent: '15',
  protection_mode: 'partial',
  approval_note: '',
}

beforeEach(() => {
  vi.restoreAllMocks()
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.endsWith('/model_pricing/batch_config')) {
      return { data: { success: true, data: { config: savedConfig } } }
    }
    if (url.endsWith('/model_pricing/schedule')) {
      return {
        data: {
          success: true,
          data: { channel_id: 7, enabled: false, schedule: {} },
        },
      }
    }
    if (url.endsWith('/model_pricing/reviews')) {
      return { data: { success: true, data: { channel_id: 7, items: [] } } }
    }
    if (url.endsWith('/model_pricing/history')) {
      return { data: { success: true, data: { channel_id: 7, items: [] } } }
    }
    if (url.endsWith('/sync_capabilities')) {
      return {
        data: {
          success: true,
          data: {
            provider: {
              capabilities: {
                official_pricing: { status: 'SUPPORTED' },
                channel_pricing: { status: 'SUPPORTED' },
                token_pricing: { status: 'SUPPORTED' },
                image_pricing: { status: 'SUPPORTED' },
                video_pricing: { status: 'SUPPORTED' },
                audio_pricing: { status: 'SUPPORTED' },
                per_call_pricing: { status: 'SUPPORTED' },
                per_second_pricing: { status: 'SUPPORTED' },
                per_minute_pricing: { status: 'SUPPORTED' },
                deployment_pricing: { status: 'SUPPORTED' },
              },
              sync_frequency: '',
            },
          },
        },
      }
    }
    if (url.endsWith('/pricing_audit')) {
      return { data: { success: true, data: null } }
    }
    return { data: { success: true, data: { items: [] } } }
  })
})

function renderPanel() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <ChannelPricingPanel
        channelId={7}
        baseUrl='https://example.com'
        configureOnly
      />
    </QueryClientProvider>
  )
}

test('reopening a channel restores the saved batch-pricing value and scope', async () => {
  renderPanel()

  const valueInput = await screen.findByLabelText('Value')
  await waitFor(() => expect(valueInput).toHaveValue('0.42'))
  const scopeSelect = screen.getByLabelText('3. Scope')
  expect(scopeSelect).toHaveTextContent('Specific models')
  expect(screen.getByLabelText('Minimum margin')).toHaveValue('15')
})

test('editing a control auto-saves the rule without pressing Apply', async () => {
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: { id: 7, saved: true } },
  })
  const user = userEvent.setup()
  renderPanel()

  // Wait for hydration so the auto-save effect knows the current signature.
  const valueInput = await screen.findByLabelText('Value')
  await waitFor(() => expect(valueInput).toHaveValue('0.42'))
  put.mockClear()

  await user.clear(valueInput)
  await user.type(valueInput, '0.9')

  // No Apply click: the debounced auto-save must still persist the edit.
  await waitFor(
    () =>
      expect(put).toHaveBeenCalledWith(
        '/api/channel/7/model_pricing/batch_config',
        expect.objectContaining({ value: '0.9' }),
        expect.anything()
      ),
    { timeout: 3000 }
  )
})

test('applying a rule persists it so the next open can restore it', async () => {
  const post = vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        dry_run: false,
        updated: 1,
        items: [],
        skipped: [],
        basis: 'official',
        mode: 'multiply',
        value: 0.42,
      },
    },
  })
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: { id: 7, saved: true } },
  })
  renderPanel()

  const apply = await screen.findByRole('button', { name: 'Apply' })
  await waitFor(() => expect(apply).toBeEnabled())
  await apply.click()

  await waitFor(() =>
    expect(put).toHaveBeenCalledWith(
      '/api/channel/7/model_pricing/batch_config',
      expect.objectContaining({ value: '0.42', scope: 'models' }),
      expect.anything()
    )
  )
  expect(post).toHaveBeenCalledWith(
    '/api/channel/7/model_pricing/batch',
    expect.objectContaining({ value: 0.42 })
  )
})

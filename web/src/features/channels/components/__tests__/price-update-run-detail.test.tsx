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
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { PriceUpdateRunDetailPanel } from '../price-update-run-detail'

const run = {
  run_id: 'run-1',
  channel_id: 7,
  task_id: 'generic-upstream',
  status: 'AWAITING_APPROVAL',
  triggered_by: 'price-update-scheduler',
  trigger_reason: 'interval',
  config_hash: 'hash-1',
  failed_stage: '',
  error_code: '',
  error_message: '',
  attempt_count: 0,
  created_at: 1_700_000_000,
  updated_at: 1_700_000_010,
}

beforeEach(() => {
  vi.restoreAllMocks()
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url.endsWith('/model_pricing/runs')) {
      return { data: { success: true, data: { channel_id: 7, items: [run] } } }
    }
    if (url.includes('/price_update/runs/run-1')) {
      return {
        data: {
          success: true,
          data: {
            run,
            snapshot: { ...run, run_id: 'run-1', config_hash: 'hash-1' },
            changes: [
              {
                run_id: 'run-1',
                model_id: 'model-a',
                dimension: 'input',
                old_value: '1',
                new_value: '1.2',
                change_type: 'PRICE_INCREASED',
                change_ratio: '0.2',
              },
            ],
            evidence: [
              {
                model_id: 'model-a',
                dimension_key: 'dim-1',
                official_evidence_id: 'official-1',
                has_official_evidence: true,
                purchase_evidence_id: 'purchase-1',
                has_purchase_evidence: true,
                official_status: 'VERIFIED',
                purchase_status: 'CONFIRMED',
              },
            ],
            calculation: [
              {
                model_id: 'model-a',
                dimension_key: 'dim-1',
                official_input_usd: '1',
                channel_input_usd: '0.8',
                sale_input_usd: '0.9',
                purchase_input_usd: '0.7',
                rule_version: 'rule-1',
                pricing_version: 'v1',
              },
            ],
            impacted_models: ['model-a'],
            risks: ['PURCHASE_EVIDENCE_MISSING:model-b'],
          },
        },
      }
    }
    return { data: { success: true, data: null } }
  })
})

test('run detail renders persisted diff, evidence and calculation sections', async () => {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <PriceUpdateRunDetailPanel channelId={7} />
    </QueryClientProvider>,
  )

  await waitFor(() => {
    expect(screen.getByText(/PRICE_INCREASED/)).toBeTruthy()
  })
  expect(screen.getByText(/official-1/)).toBeTruthy()
  expect(screen.getByText(/purchase-1/)).toBeTruthy()
  expect(screen.getByText(/rule-1/)).toBeTruthy()
  expect(screen.getByText(/PURCHASE_EVIDENCE_MISSING:model-b/)).toBeTruthy()
})

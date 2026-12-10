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
import { api } from '@/lib/api'

/**
 * V2 mirror display cell. `cellState` drives the five-state rendering:
 * VERIFIED / FREE / NOT_CHARGED / NOT_AVAILABLE / REFERENCE.
 */
export type BailianV2DisplayCell = {
  entryId: string
  itemKey: string
  cellState: 'VERIFIED' | 'FREE' | 'NOT_CHARGED' | 'NOT_AVAILABLE' | 'REFERENCE'
  displayText: string
  amount: string
  currency: string
  unit: string
  displayNote: string
  reference: string
}

export type BailianV2DisplayRow = {
  specId: string
  modelId: string
  region: string
  scope: string
  dimensions: Record<string, string>
  cells: BailianV2DisplayCell[]
}

/** L4 override: a separate Uter price line, never a fallback to mirror price. */
export type BailianV2OverrideView = {
  entryId: string
  displayText: string
  mode: string
}

export type BailianV2MatrixResponse = {
  success: boolean
  message?: string
  snapshot_id?: string
  fetched_at?: number
  rows?: BailianV2DisplayRow[]
  overrides?: BailianV2OverrideView[]
  /** L0b status metadata only; no credential reference or value is exposed. */
  l0b_enabled?: boolean
  l0b_reason?: string
  /** Unpaged spec count for the current filter, so the pager can show a total. */
  total?: number
  limit?: number
  offset?: number
}

/**
 * Fetch the published V2 mirror matrix. No client-side price derivation.
 *
 * The published snapshot holds 1600+ specs; the viewer must page over them.
 * Returning everything produced thousands of cards and froze the page.
 */
export async function getBailianV2Matrix(params: {
  model?: string
  region?: string
  limit?: number
  offset?: number
}): Promise<BailianV2MatrixResponse> {
  const query = new URLSearchParams()
  if (params.model) query.set('model', params.model)
  if (params.region) query.set('region', params.region)
  if (params.limit !== undefined) query.set('limit', String(params.limit))
  if (params.offset !== undefined) query.set('offset', String(params.offset))
  const suffix = query.toString() ? `?${query.toString()}` : ''
  const res = await api.get<BailianV2MatrixResponse>(
    `/api/ratio_sync/bailian/v2/matrix${suffix}`
  )
  return res.data
}

/** Trigger one collect -> parse -> publish cycle. */
export async function syncBailianV2Mirror(): Promise<{
  success: boolean
  message?: string
  status?: string
  reason?: string
}> {
  const res = await api.post<{
    success: boolean
    message?: string
    status?: string
    reason?: string
  }>('/api/ratio_sync/bailian/v2/sync')
  return res.data
}

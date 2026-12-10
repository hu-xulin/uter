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

export type MirrorConfigResult = {
  success: boolean
  message?: string
  entry_id?: string
  mode?: string
  value?: string
  l0b_enabled?: boolean
  l0b_reason?: string
  channel_id?: number
  mirror_mode?: boolean
}

/** Save the L0b billing fact-source reference (a config key, never a secret). */
export async function setBailianV2BillingSource(input: {
  credentialRef: string
  enabled: boolean
  channelId?: number
}): Promise<MirrorConfigResult> {
  const res = await api.post<MirrorConfigResult>(
    '/api/ratio_sync/bailian/v2/billing-source',
    {
      credential_ref: input.credentialRef,
      enabled: input.enabled,
      channel_id: input.channelId ?? 0,
    },
  )
  return res.data
}

/** Save one explicit L4 override (absolute amount or multiplier). */
export async function setBailianV2Override(input: {
  entryId: string
  mode: 'ABSOLUTE' | 'MULTIPLIER'
  value: string
  currency?: string
}): Promise<MirrorConfigResult> {
  const res = await api.post<MirrorConfigResult>(
    '/api/ratio_sync/bailian/v2/override',
    {
      entry_id: input.entryId,
      mode: input.mode,
      value: input.value,
      currency: input.currency ?? '',
    },
  )
  return res.data
}

export async function getUterRouteMirrorMode(channelId: number): Promise<MirrorConfigResult> {
  const res = await api.get<MirrorConfigResult>(
    '/api/ratio_sync/uterroute/mirror-mode',
    { params: { channel_id: channelId } },
  )
  return res.data
}

/** Operator-only opt-in; the UI requires an explicit action. */
export async function setUterRouteMirrorMode(
  channelId: number,
  enabled: boolean,
): Promise<MirrorConfigResult> {
  const res = await api.post<MirrorConfigResult>(
    '/api/ratio_sync/uterroute/mirror-mode',
    { channel_id: channelId, enabled },
  )
  return res.data
}

/**
 * Brand-neutral mirror-mode read for Uter-Router / Uter-Claude / Uter-GPT.
 * Shares the same option and default-on semantics as the Router endpoint.
 */
export async function getUterMirrorMode(channelId: number): Promise<MirrorConfigResult> {
  const res = await api.get<MirrorConfigResult>(
    '/api/ratio_sync/uter/mirror-mode',
    { params: { channel_id: channelId } },
  )
  return res.data
}

/** Operator-only mirror-mode write across all three Uter upstream brands. */
export async function setUterMirrorMode(
  channelId: number,
  enabled: boolean,
): Promise<MirrorConfigResult> {
  const res = await api.post<MirrorConfigResult>(
    '/api/ratio_sync/uter/mirror-mode',
    { channel_id: channelId, enabled },
  )
  return res.data
}

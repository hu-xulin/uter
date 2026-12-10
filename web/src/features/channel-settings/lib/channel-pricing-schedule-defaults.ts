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
import type { ChannelPricingSchedule } from '../api'
import { CHANNEL_TYPE_UTER_API, CHANNEL_TYPE_UTER_ROUTE } from '../constants'

// Product defaults for automatic updates: model-list, official-price and
// channel-price cadences all run every 10 minutes. These refreshes do NOT call
// a metered upstream API key, so they must be fast enough to follow upstream
// changes. The 30-day default belongs exclusively to 管理-监测 (probe calls
// consume tokens) and must never be reused here.
export const DEFAULT_MODEL_SYNC_INTERVAL_MINUTES = 10
export const DEFAULT_OFFICIAL_SYNC_INTERVAL_MINUTES = 10
export const DEFAULT_CHANNEL_SYNC_INTERVAL_MINUTES = 10

export function defaultModelListModeForType(
  channelType: number | null | undefined
): 'manual' | 'upstream' | 'review' {
  return channelType === CHANNEL_TYPE_UTER_API ||
    channelType === CHANNEL_TYPE_UTER_ROUTE
    ? 'upstream'
    : 'manual'
}

export function defaultScheduleForType(
  channelType: number | null | undefined
): ChannelPricingSchedule {
  return {
    enabled: false,
    basis: 'official',
    mode: 'multiply',
    value: 0.6,
    apply_on_sync: false,
    interval_minutes: 5,
    review_mode: 'auto',
    threshold_percent: 20,
    model_sync_interval_minutes: DEFAULT_MODEL_SYNC_INTERVAL_MINUTES,
    official_sync_interval_minutes: DEFAULT_OFFICIAL_SYNC_INTERVAL_MINUTES,
    channel_sync_interval_minutes: DEFAULT_CHANNEL_SYNC_INTERVAL_MINUTES,
    detection_interval_minutes: 0,
    model_list_mode: defaultModelListModeForType(channelType),
  }
}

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

import {
  channelBatchPricingVersionKey,
  channelModelPricingIdentityKey,
} from '../../components/channel-model-pricing-utils'
import type { ChannelModelPricingRecord } from '../../types'
import {
  filterPricingRowsToPublishedAliases,
  remapPricingRowsForPreview,
} from '../model-mapping-validation'

function groupedRow(
  group: string,
  version: string
): ChannelModelPricingRecord {
  return {
    channel_id: 65,
    model_name: 'claude-fable-5',
    provider: 'uterroute',
    region: '',
    deployment_id: '',
    condition_key: `upstream_group:${group}`,
    upstream_group: group,
    currency: 'USD',
    pricing_source: 'uterroute-official',
    pricing_status: 'configured',
    pricing_version: version,
    price_supported: true,
    fetched_at: 1,
    updated_at: 2,
    stale: false,
    fetched_age_hours: 0,
  }
}

test('同模型不同上游分组生成不同记录身份与批量版本键', () => {
  const claude = groupedRow('claude', 'v-claude')
  const claudeAws = groupedRow('claude-aws', 'v-claude-aws')

  expect(channelModelPricingIdentityKey(claude)).not.toBe(
    channelModelPricingIdentityKey(claudeAws)
  )
  expect(channelBatchPricingVersionKey(claude)).toBe(
    'claude-fable-5|uterroute|||upstream_group:claude'
  )
  expect(channelBatchPricingVersionKey(claudeAws)).toBe(
    'claude-fable-5|uterroute|||upstream_group:claude-aws'
  )
})

test('重定向别名预览保留同模型的所有上游分组价格行', () => {
  const rows = [
    groupedRow('claude', 'v-claude'),
    groupedRow('claude-aws', 'v-claude-aws'),
  ]
  const mapping = '{"claude-fable-5-alias":"claude-fable-5"}'

  const preview = remapPricingRowsForPreview(
    rows,
    mapping,
    ['claude-fable-5-alias']
  )
  expect(preview.map((row) => [row.model_name, row.upstream_group])).toEqual([
    ['claude-fable-5-alias', 'claude'],
    ['claude-fable-5-alias', 'claude-aws'],
  ])

  const visible = filterPricingRowsToPublishedAliases(
    rows,
    mapping,
    ['claude-fable-5-alias']
  )
  expect(visible.map((row) => [row.model_name, row.upstream_group])).toEqual([
    ['claude-fable-5-alias', 'claude'],
    ['claude-fable-5-alias', 'claude-aws'],
  ])
})

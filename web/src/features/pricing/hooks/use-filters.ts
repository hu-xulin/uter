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
import { useSearch } from '@tanstack/react-router'
import { useMemo, useCallback, useState } from 'react'

import { useDebounce } from '@/hooks/use-debounce'

import {
  DEFAULT_CHANNEL_FILTER,
  DEFAULT_SORT_OPTION,
  FILTER_ALL,
  QUOTA_TYPES,
  ENDPOINT_TYPES,
  DEFAULT_TOKEN_UNIT,
  VIEW_MODES,
  type ViewMode,
  CONTEXT_SIZE_TAG_PATTERN,
} from '../constants'
import { buildChannelIdByName } from '../lib/channel-view'
import {
  buildFacetModels,
  filterAndSortModels,
  normalizeQuotaType,
} from '../lib/filters'
import type { PricingChannel, PricingModel, TokenUnit } from '../types'

type FilterState = {
  search?: string
  sort?: string
  vendor?: string
  channel?: string
  quotaType?: string
  endpointType?: string
  tag?: string
  tokenUnit?: TokenUnit
  view?: ViewMode
  rechargePrice?: boolean
}

function normalizeViewMode(value: unknown): ViewMode {
  if (value === VIEW_MODES.TABLE) {
    return VIEW_MODES.TABLE
  }
  return VIEW_MODES.CARD
}

// Channel filter values are channel IDs. Legacy URLs/bookmarks may still carry
// a display name; resolve it once catalogue metadata is available so the URL
// parameter, facet counts and cache keys all use the stable identity.
function resolveChannelValue(
  value: string | undefined,
  channelIdByName: Record<string, number>
): string | undefined {
  if (!value || value === FILTER_ALL || /^\d+$/.test(value)) return value
  const mapped = channelIdByName[value]
  return mapped === undefined ? value : String(mapped)
}

export function useFilters(
  models: PricingModel[],
  channelMetadata: PricingChannel[] = []
) {
  const search = useSearch({ from: '/_public/pricing/' })
  const [filterState, setFilterState] = useState<FilterState>(() => ({
    search: search.search,
    sort: search.sort,
    vendor: search.vendor,
    channel:
      search.channel === undefined ? DEFAULT_CHANNEL_FILTER : search.channel,
    quotaType: search.quotaType,
    endpointType: search.endpointType,
    tag: search.tag,
    tokenUnit: search.tokenUnit,
    view: search.view,
    rechargePrice: search.rechargePrice,
  }))

  const searchInput = filterState.search || ''
  const debouncedSearchInput = useDebounce(searchInput, 200)
  const sortBy = filterState.sort || DEFAULT_SORT_OPTION
  const vendorFilter = filterState.vendor || FILTER_ALL
  const channelIdByName = useMemo(
    () => buildChannelIdByName(models, channelMetadata),
    [models, channelMetadata]
  )
  // 默认渠道在目录中不存在（渠道尚未创建或被停用）时降级为「所有渠道」，
  // 避免访客看到空白列表；URL 显式指定的渠道不受影响。
  const selectedChannel =
    resolveChannelValue(filterState.channel, channelIdByName) || FILTER_ALL
  const defaultChannelIDs = channelMetadata
    .filter((channel) => channel.name === DEFAULT_CHANNEL_FILTER)
    .map((channel) => String(channel.id))
  const isDefaultChannel =
    selectedChannel === DEFAULT_CHANNEL_FILTER ||
    defaultChannelIDs.includes(selectedChannel)
  const selectedChannelExists = /^\d+$/.test(selectedChannel)
    ? models.some((model) =>
        model.channel_ids?.includes(Number(selectedChannel))
      )
    : models.some((model) => model.channels?.includes(selectedChannel))
  const channelFilter =
    isDefaultChannel && models.length > 0 && !selectedChannelExists
      ? FILTER_ALL
      : selectedChannel
  // 旧 URL 的按秒视频/音频值统一到合并后的 second，侧栏选中态才不会落空。
  const quotaTypeFilter = normalizeQuotaType(filterState.quotaType)
  const endpointTypeFilter = filterState.endpointType || ENDPOINT_TYPES.ALL
  // A `?tag=1m` bookmark created before context-size labels were hidden would
  // otherwise match nothing and render an empty list, so fall back to "all".
  const tagFilter =
    filterState.tag && CONTEXT_SIZE_TAG_PATTERN.test(filterState.tag)
      ? FILTER_ALL
      : filterState.tag || FILTER_ALL
  const tokenUnit: TokenUnit =
    filterState.tokenUnit === 'K' ? 'K' : DEFAULT_TOKEN_UNIT
  const viewMode = normalizeViewMode(filterState.view)
  const showRechargePrice = filterState.rechargePrice === true

  const updateFilters = useCallback((updates: Record<string, unknown>) => {
    setFilterState((prev) => {
      const next: Record<string, unknown> = { ...prev, ...updates }
      for (const key of Object.keys(next)) {
        if (next[key] === undefined || next[key] === null) {
          delete next[key]
        }
      }
      return next as FilterState
    })
  }, [])

  const setSearchInput = useCallback(
    (v: string) => updateFilters({ search: v || undefined }),
    [updateFilters]
  )
  const setSortBy = useCallback(
    (v: string) =>
      updateFilters({ sort: v === DEFAULT_SORT_OPTION ? undefined : v }),
    [updateFilters]
  )
  const setVendorFilter = useCallback(
    (v: string) => updateFilters({ vendor: v === FILTER_ALL ? undefined : v }),
    [updateFilters]
  )
  const setChannelFilter = useCallback(
    (v: string) => updateFilters({ channel: v === FILTER_ALL ? undefined : v }),
    [updateFilters]
  )
  const setQuotaTypeFilter = useCallback(
    (v: string) =>
      updateFilters({ quotaType: v === QUOTA_TYPES.ALL ? undefined : v }),
    [updateFilters]
  )
  const setEndpointTypeFilter = useCallback(
    (v: string) =>
      updateFilters({
        endpointType: v === ENDPOINT_TYPES.ALL ? undefined : v,
      }),
    [updateFilters]
  )
  const setTagFilter = useCallback(
    (v: string) => updateFilters({ tag: v === FILTER_ALL ? undefined : v }),
    [updateFilters]
  )
  const setTokenUnit = useCallback(
    (v: TokenUnit) =>
      updateFilters({ tokenUnit: v === DEFAULT_TOKEN_UNIT ? undefined : v }),
    [updateFilters]
  )
  const setViewMode = useCallback(
    (v: ViewMode) =>
      updateFilters({ view: v === VIEW_MODES.CARD ? undefined : v }),
    [updateFilters]
  )
  const setShowRechargePrice = useCallback(
    (v: boolean) => updateFilters({ rechargePrice: v || undefined }),
    [updateFilters]
  )

  // Faceted options: each section is computed with every other active filter
  // applied, but its own filter reset. Selecting a channel therefore narrows
  // vendors/tags/pricing types/endpoints to what that channel actually serves.
  const facetModels = useMemo(
    () =>
      buildFacetModels(models, {
        search: debouncedSearchInput,
        vendor: vendorFilter,
        channel: channelFilter,
        quotaType: quotaTypeFilter,
        endpointType: endpointTypeFilter,
        tag: tagFilter,
      }),
    [
      models,
      debouncedSearchInput,
      vendorFilter,
      channelFilter,
      quotaTypeFilter,
      endpointTypeFilter,
      tagFilter,
    ]
  )

  const filteredModels = useMemo(() => {
    if (!models || models.length === 0) return []

    return filterAndSortModels(models, {
      search: debouncedSearchInput,
      vendor: vendorFilter,
      channel: channelFilter,
      quotaType: quotaTypeFilter,
      endpointType: endpointTypeFilter,
      tag: tagFilter,
      sortBy,
    })
  }, [
    models,
    debouncedSearchInput,
    vendorFilter,
    channelFilter,
    quotaTypeFilter,
    endpointTypeFilter,
    tagFilter,
    sortBy,
  ])

  const hasActiveFilters = useMemo(
    () =>
      vendorFilter !== FILTER_ALL ||
      channelFilter !== FILTER_ALL ||
      quotaTypeFilter !== QUOTA_TYPES.ALL ||
      endpointTypeFilter !== ENDPOINT_TYPES.ALL ||
      tagFilter !== FILTER_ALL,
    [
      vendorFilter,
      channelFilter,
      quotaTypeFilter,
      endpointTypeFilter,
      tagFilter,
    ]
  )

  const activeFilterCount = useMemo(
    () =>
      (vendorFilter !== FILTER_ALL ? 1 : 0) +
      (channelFilter !== FILTER_ALL ? 1 : 0) +
      (quotaTypeFilter !== QUOTA_TYPES.ALL ? 1 : 0) +
      (endpointTypeFilter !== ENDPOINT_TYPES.ALL ? 1 : 0) +
      (tagFilter !== FILTER_ALL ? 1 : 0),
    [
      vendorFilter,
      channelFilter,
      quotaTypeFilter,
      endpointTypeFilter,
      tagFilter,
    ]
  )

  const clearFilters = useCallback(() => {
    updateFilters({
      vendor: undefined,
      channel: undefined,
      quotaType: undefined,
      endpointType: undefined,
      tag: undefined,
    })
  }, [updateFilters])

  const clearSearch = useCallback(() => {
    updateFilters({ search: undefined })
  }, [updateFilters])

  return {
    searchInput,
    sortBy,
    vendorFilter,
    channelFilter,
    quotaTypeFilter,
    endpointTypeFilter,
    tagFilter,
    tokenUnit,
    viewMode,
    showRechargePrice,
    setSearchInput,
    setSortBy,
    setVendorFilter,
    setChannelFilter,
    setQuotaTypeFilter,
    setEndpointTypeFilter,
    setTagFilter,
    setTokenUnit,
    setViewMode,
    setShowRechargePrice,
    filteredModels,
    facetModels,
    hasActiveFilters,
    activeFilterCount,
    clearFilters,
    clearSearch,
  }
}

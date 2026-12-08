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
import { lazy, Suspense, useCallback, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PublicLayout } from '@/components/layout'
import { PageTransition } from '@/components/page-transition'
import { Heading, Text } from '@/design-system'
import { useIsSuperAdmin } from '@/hooks/use-admin'

import {
  LoadingSkeleton,
  EmptyState,
  SearchBar,
  PricingTable,
  PricingSidebar,
  PricingToolbar,
  ModelCardGrid,
} from './components'
import { FILTER_ALL, VIEW_MODES } from './constants'
import { useFilters } from './hooks/use-filters'
import { PricingComparisonProvider } from './hooks/use-pricing-comparison'
import { usePricingComparisonResults } from './hooks/use-pricing-comparison-hooks'
import { usePricingData } from './hooks/use-pricing-data'
import { applyChannelView, buildChannelIdByName } from './lib/channel-view'
import { sortModels } from './lib/filters'

// 详情抽屉会连带引入 VChart 等图表依赖（约 2MB）。它只在用户点击模型后
// 才需要，改为按需加载，避免定价列表首屏为其付出下载与解析成本。
const ModelDetailsDrawer = lazy(() =>
  import('./components/model-details').then((module) => ({
    default: module.ModelDetailsDrawer,
  }))
)

export function Pricing() {
  const { t } = useTranslation()
  const [selectedModelName, setSelectedModelName] = useState<string | null>(
    null
  )

  const {
    models,
    vendors,
    channels: channelMetadata,
    groupRatio,
    usableGroup,
    endpointMap,
    autoGroups,
    isLoading,
    priceRate,
    usdExchangeRate,
    pricingSource,
    officialPrices,
  } = usePricingData()

  const isSuperAdmin = useIsSuperAdmin()

  const {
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
  } = useFilters(models || [], channelMetadata || [])

  // 后端统一比较 API 用稳定渠道 ID 身份；旧链接的展示名先映射到目录 ID。
  // 同名渠道优先取有可计费价格行的 ID，避免 needs_review 行遮蔽计费行。
  const channelIdByName = useMemo(
    () => buildChannelIdByName(models || [], channelMetadata || []),
    [models, channelMetadata]
  )
  const selectedComparisonChannelId = useMemo(() => {
    if (!channelFilter || channelFilter === FILTER_ALL) return undefined
    if (/^\d+$/.test(channelFilter)) return Number(channelFilter)
    return channelIdByName[channelFilter]
  }, [channelFilter, channelIdByName])

  // 稳定渠道身份：目录的 channel_id/channel_ids 是权威，展示名只做标签。
  // 同名渠道因此可以各自独立筛选；旧 payload 没有 ID 时仍按名称回退。

  // When a channel filter is active, show that channel's configured sale
  // price and official basis instead of the cheapest price across channels.
  // 折扣角标和排序都消费同一份后端比较结果，因此排序在 applyChannelView 之后
  // 进行，并带上同一个渠道 ID，保证「2 折排在 3 折前」与角标数值一致。
  const channelView = useMemo(
    () =>
      applyChannelView(
        filteredModels,
        channelFilter,
        officialPrices,
        FILTER_ALL,
        channelIdByName
      ),
    [filteredModels, channelFilter, officialPrices, channelIdByName]
  )

  // 角标与折扣排序共用同一份后端结果；请求失败只留空缓存，不回退本地算法。
  const comparison = usePricingComparisonResults(
    channelView.models,
    FILTER_ALL,
    selectedComparisonChannelId
  )

  const displayModels = useMemo(
    () =>
      sortModels(
        channelView.models,
        sortBy,
        undefined,
        FILTER_ALL,
        comparison.results,
        selectedComparisonChannelId
      ),
    [
      channelView.models,
      sortBy,
      comparison.results,
      selectedComparisonChannelId,
    ]
  )

  const handleModelClick = useCallback((modelName: string) => {
    setSelectedModelName(modelName)
  }, [])

  const selectedModel = useMemo(
    () =>
      selectedModelName
        ? displayModels.find(
            (model) => model.model_name === selectedModelName
          ) || null
        : null,
    [displayModels, selectedModelName]
  )

  // 渠道筛选的可选值来自目录里每个模型实际承载的启用渠道；value 用 ID，
  // label 用名称。图标与 branding 也按 ID 索引，同名渠道不会互相覆盖。
  const channelTypes = useMemo(
    () =>
      Object.fromEntries(
        (channelMetadata ?? [])
          .filter((channel) => typeof channel.id === 'number')
          .map((channel) => [String(channel.id), channel.type])
      ) as Record<string, number>,
    [channelMetadata]
  )

  const channelBrandings = useMemo(
    () =>
      Object.fromEntries(
        (channelMetadata ?? [])
          .filter((channel) => typeof channel.id === 'number')
          .map((channel) => [String(channel.id), channel])
      ) as Record<string, (typeof channelMetadata)[number]>,
    [channelMetadata]
  )

  const availableChannels = useMemo(() => {
    const seenNames = new Set<string>()
    const seenIDs = new Set<number>()
    for (const model of models || []) {
      for (const channel of model.channels ?? []) seenNames.add(channel)
      for (const channel of model.channel_ids ?? []) seenIDs.add(channel)
    }
    return (channelMetadata ?? []).filter(
      (channel) =>
        typeof channel.id === 'number' &&
        (seenNames.has(channel.name) || seenIDs.has(channel.id))
    )
  }, [models, channelMetadata])

  const handleClearAll = useCallback(() => {
    clearFilters()
    clearSearch()
  }, [clearFilters, clearSearch])

  const renderPricingContent = () => {
    if (displayModels.length === 0) {
      return (
        <EmptyState
          searchQuery={searchInput}
          hasActiveFilters={hasActiveFilters}
          onClearFilters={handleClearAll}
        />
      )
    }

    if (viewMode === VIEW_MODES.CARD) {
      return (
        <ModelCardGrid
          models={displayModels}
          onModelClick={handleModelClick}
          priceRate={priceRate}
          usdExchangeRate={usdExchangeRate}
          tokenUnit={tokenUnit}
          showRechargePrice={showRechargePrice}
          selectedGroup={FILTER_ALL}
          pricingSource={pricingSource}
          officialPrices={channelView.officialPrices}
          isSuperAdmin={isSuperAdmin}
        />
      )
    }

    return (
      <PricingTable
        models={displayModels}
        priceRate={priceRate}
        usdExchangeRate={usdExchangeRate}
        tokenUnit={tokenUnit}
        showRechargePrice={showRechargePrice}
        selectedGroup={FILTER_ALL}
        pricingSource={pricingSource}
        officialPrices={channelView.officialPrices}
        isSuperAdmin={isSuperAdmin}
        onModelClick={handleModelClick}
      />
    )
  }

  if (isLoading) {
    return (
      <PricingComparisonProvider value={comparison}>
        <PublicLayout showMainContainer={false}>
          <div className='max-w-container-wide mx-auto w-full px-3 pt-16 pb-8 sm:px-6 sm:pt-20 sm:pb-10 xl:px-8'>
            <LoadingSkeleton viewMode={viewMode} />
          </div>
        </PublicLayout>
      </PricingComparisonProvider>
    )
  }

  return (
    <PricingComparisonProvider value={comparison}>
      <PublicLayout showMainContainer={false}>
        <div className='relative'>
          <PageTransition
            entrance='light'
            className='max-w-container-wide relative mx-auto w-full px-3 pt-16 pb-8 sm:px-6 sm:pt-20 sm:pb-10 xl:px-8'
          >
            <header className='mx-auto mb-5 max-w-3xl pt-5 text-center sm:mb-10 sm:pt-10'>
              <Heading variant='display' level={1}>
                {t('Model Square')}
              </Heading>
              <Text
                as='p'
                variant='body'
                className='text-muted-foreground mt-3'
              >
                {t('This site currently has {{count}} models enabled', {
                  count: models?.length || 0,
                })}
              </Text>
              <Text
                as='p'
                variant='body-sm'
                className='text-muted-foreground mx-auto mt-2 max-w-2xl'
              >
                {t(
                  'Discover curated AI models, compare pricing and capabilities, and choose the right model for every scenario.'
                )}
              </Text>
              <SearchBar
                value={searchInput}
                onChange={setSearchInput}
                onClear={clearSearch}
                placeholder={t(
                  'Search model name, provider, endpoint, or tag...'
                )}
                className='mx-auto mt-4 max-w-2xl sm:mt-6'
              />
            </header>

            <div className='grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]'>
              <PricingSidebar
                quotaTypeFilter={quotaTypeFilter}
                endpointTypeFilter={endpointTypeFilter}
                vendorFilter={vendorFilter}
                channelFilter={channelFilter}
                tagFilter={tagFilter}
                onQuotaTypeChange={setQuotaTypeFilter}
                onEndpointTypeChange={setEndpointTypeFilter}
                onVendorChange={setVendorFilter}
                onChannelChange={setChannelFilter}
                onTagChange={setTagFilter}
                vendors={vendors || []}
                channels={availableChannels}
                channelTypes={channelTypes}
                channelBrandings={channelBrandings}
                models={models || []}
                facetModels={facetModels}
                hasActiveFilters={hasActiveFilters}
                onClearFilters={clearFilters}
                className='hover-scrollbar sticky top-20 hidden max-h-[calc(100dvh-6rem)] self-start overflow-y-auto xl:block'
              />

              <main className='min-w-0 space-y-4'>
                <PricingToolbar
                  filteredCount={filteredModels.length}
                  totalCount={models?.length}
                  sortBy={sortBy}
                  onSortChange={setSortBy}
                  tokenUnit={tokenUnit}
                  onTokenUnitChange={setTokenUnit}
                  showRechargePrice={showRechargePrice}
                  onRechargePriceChange={setShowRechargePrice}
                  viewMode={viewMode}
                  onViewModeChange={setViewMode}
                  quotaTypeFilter={quotaTypeFilter}
                  endpointTypeFilter={endpointTypeFilter}
                  vendorFilter={vendorFilter}
                  channelFilter={channelFilter}
                  tagFilter={tagFilter}
                  onQuotaTypeChange={setQuotaTypeFilter}
                  onEndpointTypeChange={setEndpointTypeFilter}
                  onVendorChange={setVendorFilter}
                  onChannelChange={setChannelFilter}
                  onTagChange={setTagFilter}
                  vendors={vendors || []}
                  channels={availableChannels}
                  channelTypes={channelTypes}
                  channelBrandings={channelBrandings}
                  models={models || []}
                  facetModels={facetModels}
                  hasActiveFilters={hasActiveFilters}
                  activeFilterCount={activeFilterCount}
                  onClearFilters={clearFilters}
                />

                {renderPricingContent()}
              </main>
            </div>

            {selectedModel && (
              <Suspense fallback={null}>
                <ModelDetailsDrawer
                  open={Boolean(selectedModel)}
                  onOpenChange={(open) => {
                    if (!open) setSelectedModelName(null)
                  }}
                  model={selectedModel}
                  groupRatio={groupRatio || {}}
                  usableGroup={usableGroup || {}}
                  endpointMap={
                    (endpointMap as Record<
                      string,
                      { path?: string; method?: string }
                    >) || {}
                  }
                  autoGroups={autoGroups || []}
                  priceRate={priceRate ?? 1}
                  usdExchangeRate={usdExchangeRate ?? 1}
                  tokenUnit={tokenUnit}
                  showRechargePrice={showRechargePrice}
                  pricingSource={pricingSource}
                  officialPrices={channelView.officialPrices}
                  isSuperAdmin={isSuperAdmin}
                />
              </Suspense>
            )}
          </PageTransition>
        </div>
      </PublicLayout>
    </PricingComparisonProvider>
  )
}

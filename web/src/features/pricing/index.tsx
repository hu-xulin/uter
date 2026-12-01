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
import { usePricingData } from './hooks/use-pricing-data'
import { applyChannelView } from './lib/channel-view'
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
  } = useFilters(models || [])

  // 稳定渠道身份：展示名可变且不唯一，定价按渠道 ID 绑定才不会在改名或
  // 删后重建时串价。同名渠道以目录中最后一个为准（与后端 channel ID 视图
  // 的冲突解决保持一致）。
  const channelIdByName = useMemo(
    () =>
      Object.fromEntries(
        (channelMetadata ?? [])
          .filter((channel) => typeof channel.id === 'number')
          .map((channel) => [channel.name, channel.id as number])
      ) as Record<string, number>,
    [channelMetadata]
  )

  // When a channel filter is active, show that channel's configured sale
  // price and official basis instead of the cheapest price across channels.
  // 折扣角标用渠道视图价格计算，因此排序必须在 applyChannelView 之后进行，
  // 并传入同一份渠道官方价，保证「2 折排在 3 折前」的顺序与角标数值一致。
  const channelView = useMemo(() => {
    const view = applyChannelView(
      filteredModels,
      channelFilter,
      officialPrices,
      FILTER_ALL,
      channelIdByName
    )
    return {
      ...view,
      models: sortModels(view.models, sortBy, view.officialPrices, FILTER_ALL),
    }
  }, [filteredModels, channelFilter, officialPrices, sortBy, channelIdByName])

  const handleModelClick = useCallback((modelName: string) => {
    setSelectedModelName(modelName)
  }, [])

  const selectedModel = useMemo(
    () =>
      selectedModelName
        ? channelView.models.find(
            (model) => model.model_name === selectedModelName
          ) || null
        : null,
    [channelView.models, selectedModelName]
  )

  // 渠道筛选的可选值来自目录里每个模型实际承载的启用渠道（管理-渠道的
  // name），只保留能在当前目录命中的渠道，避免出现点了必然为空的选项。
  const channelTypes = useMemo(
    () =>
      Object.fromEntries(
        (channelMetadata ?? []).map((channel) => [channel.name, channel.type])
      ) as Record<string, number>,
    [channelMetadata]
  )

  // 渠道自定义 logo（branding 白名单）按展示名索引，供侧栏优先于类型图标渲染。
  const channelBrandings = useMemo(
    () =>
      Object.fromEntries(
        (channelMetadata ?? []).map((channel) => [channel.name, channel])
      ),
    [channelMetadata]
  )

  const availableChannels = useMemo(() => {
    const seen = new Set<string>()
    for (const model of models || []) {
      for (const channel of model.channels ?? []) seen.add(channel)
    }
    return [...seen]
  }, [models])

  const handleClearAll = useCallback(() => {
    clearFilters()
    clearSearch()
  }, [clearFilters, clearSearch])

  const renderPricingContent = () => {
    if (channelView.models.length === 0) {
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
          models={channelView.models}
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
        models={channelView.models}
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
      <PublicLayout showMainContainer={false}>
        <div className='max-w-container-wide mx-auto w-full px-3 pt-16 pb-8 sm:px-6 sm:pt-20 sm:pb-10 xl:px-8'>
          <LoadingSkeleton viewMode={viewMode} />
        </div>
      </PublicLayout>
    )
  }

  return (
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
            <Text as='p' variant='body' className='text-muted-foreground mt-3'>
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
  )
}

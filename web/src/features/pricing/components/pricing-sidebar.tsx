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
import { memo, useMemo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { UterBrandLogo } from '@/components/layout/components/uter-brand-logo'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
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
import {
  ChevronDown,
  Combine,
  Eraser,
  Layers,
} from '@/components/ui/hugeicon-adapter'
import { useTheme } from '@/context/theme-provider'
import { Heading } from '@/design-system'
import { ChannelTypeLogo } from '@/features/channel-settings/components/channel-type-badge'
import {
  UTER_FILTER_ICON_SIZE,
  isUterBrandIconType,
} from '@/features/channel-settings/lib/channel-utils'
import { comparePinnedChannelOrder } from '@/lib/channel-order'
import { getLobeIcon, monoIconName } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import {
  ENDPOINT_TYPES,
  FILTER_ALL,
  MODEL_CATEGORIES,
  MODEL_CATEGORY_VALUES,
  QUOTA_TYPES,
  QUOTA_TYPE_FILTER_VALUES,
  getEndpointTypeLabels,
  getModelCategoryLabels,
  getQuotaTypeLabels,
} from '../constants'
import { matchesQuotaType } from '../lib/filters'
import { orderVendorsByModelCount } from '../lib/vendor-order'
import type {
  PricingChannel,
  PricingFacetModels,
  PricingModel,
  PricingVendor,
} from '../types'

type FilterOption = {
  value: string
  label: string
  count?: number
  icon?: ReactNode
}

type FilterSectionProps = {
  title: string
  value: string
  options: FilterOption[]
  onChange: (value: string) => void
}

type FilterChipProps = {
  option: FilterOption
  active: boolean
  onClick: () => void
}

export interface PricingSidebarProps {
  quotaTypeFilter: string
  endpointTypeFilter: string
  vendorFilter: string
  channelFilter: string
  tagFilter: string
  onQuotaTypeChange: (value: string) => void
  onEndpointTypeChange: (value: string) => void
  onVendorChange: (value: string) => void
  onChannelChange: (value: string) => void
  onTagChange: (value: string) => void
  vendors: PricingVendor[]
  /** 可筛选的渠道（来自管理-渠道）；筛选 value 用 ID，label 用名称。 */
  channels: PricingChannel[]
  /** 渠道 ID → 渠道类型，用于复用创建渠道时的 ChannelTypeLogo。 */
  channelTypes?: Record<string, number>
  /** 渠道 ID → branding 白名单，自定义 logo 优先于 ChannelTypeLogo。 */
  channelBrandings?: Record<string, PricingChannel>
  models: PricingModel[]
  facetModels: PricingFacetModels
  hasActiveFilters: boolean
  onClearFilters: () => void
  className?: string
}

function countBy(
  models: PricingModel[],
  predicate: (model: PricingModel) => boolean
): number {
  return models.reduce((count, model) => count + (predicate(model) ? 1 : 0), 0)
}

// Stable filter value. Legacy payloads without an ID keep their name as the
// value; new payloads always bind to the channel ID.
function channelValue(channel: PricingChannel): string {
  return typeof channel.id === 'number' && channel.id > 0
    ? String(channel.id)
    : channel.name
}

// 同名渠道在筛选里必须是可区分的两个选项；ID 后缀只用于重名场景，
// 避免把单一渠道的日常标签也变成带编号的技术文案。
function channelLabel(
  channel: PricingChannel,
  duplicateNames: Set<string>
): string {
  return duplicateNames.has(channel.name) && typeof channel.id === 'number'
    ? `${channel.name} #${channel.id}`
    : channel.name
}

function FilterChip(props: FilterChipProps) {
  let badgeClass = 'bg-muted text-muted-foreground'
  if (props.active) {
    // 选中态是品牌主色底，徽标跟着转白字，整块读起来才是一体的。
    // 底色用 `primary-active` 而不是 20% 白蒙版：白字压在半透明白底上
    // 只有约 3.3:1，12px 文字不达 AA；压在主色加深档上是 7.9:1。
    badgeClass = 'bg-primary-active text-primary-foreground'
  }
  return (
    <Button
      type='button'
      variant='outline'
      size='sm'
      onClick={props.onClick}
      aria-pressed={props.active}
      className={cn(
        // 固定 32px 高：定高后同一列 chip 高度完全一致。
        'h-(--ds-control-sm) max-w-full gap-1.5 text-sm',
        // 一行一个，宽度占行宽的 2/3：长名（「SiliconFlow 硅基流动」）不再
        // 被两列布局挤成省略号，右侧留出的 1/3 是固定的呼吸位，不用铺满整行。
        'w-2/3 justify-start',
        // 选中态与工具栏的「标准/充值」分段控件同一套规则：品牌主色底 + 白字。
        // Base UI 的 Button 输出 aria-pressed（不是 data-state），故用 aria-pressed 变体。
        props.active &&
          'aria-pressed:border-primary aria-pressed:bg-primary aria-pressed:text-primary-foreground aria-pressed:shadow-none aria-pressed:hover:bg-primary-hover aria-pressed:hover:text-primary-foreground'
      )}
      title={props.option.label}
    >
      {props.option.icon && (
        <span
          className={cn(
            'flex size-3.5 shrink-0 items-center justify-center',
            // 选中态是品牌主色底：彩色/深色品牌图标需要转成白色剪影，
            // 否则像阿里百炼的紫色图标会与紫底融为一体。
            props.active &&
              '[&_img]:brightness-0 [&_img]:invert [&_svg]:brightness-0 [&_svg]:invert'
          )}
        >
          {props.option.icon}
        </span>
      )}
      <span className='truncate'>{props.option.label}</span>
      {props.option.count != null && (
        <span
          className={cn(
            'shrink-0 rounded-md px-1.5 py-0.5 text-sm',
            // 计数贴到 chip 右端，与左对齐的名称拉开距离。
            'ml-auto',
            badgeClass
          )}
        >
          {props.option.count}
        </span>
      )}
    </Button>
  )
}

function FilterSection(props: FilterSectionProps) {
  return (
    <Collapsible
      defaultOpen
      className='border-border/70 border-b pb-3 last:border-b-0'
    >
      {/* 折叠组标题是卡片**内部**的分组标题：group-title 15/600/22。
          此前是 14/600（text-sm font-semibold），属于规范硬规则 2 明令
          禁止的「用 text-sm font-semibold 做分组标题」。

          结构是 ARIA accordion 的标准写法：标题元素包住触发器，而不是
          在 `<button>` 里塞一个 `<span>` 假装标题 —— button 的内容模型
          只允许 phrasing content，塞不进 h4。 */}
      <Heading variant='group-title' level={4}>
        <CollapsibleTrigger className='group flex w-full items-center justify-between py-2.5 text-left'>
          <span>{props.title}</span>
          <ChevronDown className='text-muted-foreground size-4 transition-transform group-data-[panel-open]:rotate-180' />
        </CollapsibleTrigger>
      </Heading>
      <CollapsibleContent>
        {/* 一行一个：所有筛选按钮纵向排列，宽度由 FilterChip 固定为行宽的
            2/3。此前「渠道」「厂商」两列定宽、「标签」按内容瀑布流，同一张
            侧栏里三种排法，长名还被挤成省略号。 */}
        <div className='flex flex-col items-start gap-1.5'>
          {props.options.map((option) => (
            <FilterChip
              key={option.value}
              option={option}
              active={props.value === option.value}
              onClick={() => props.onChange(option.value)}
            />
          ))}
        </div>
      </CollapsibleContent>
    </Collapsible>
  )
}

/**
 * 每个渠道出现最多的供应商图标，预计算一次即可。原实现在 channelMarkOf 里
 * 对每个渠道都全量遍历 models（O(渠道×模型)），在滚动触发的父级重渲染中
 * 反复执行；这里改为一次 O(模型) 扫描。
 */
function buildChannelVendorIcons(models: PricingModel[]): Map<string, string> {
  const perChannel = new Map<string, Map<string, number>>()
  for (const model of models) {
    if (!model.vendor_icon) continue
    const icon = monoIconName(model.vendor_icon)
    for (const channel of model.channels ?? []) {
      let icons = perChannel.get(channel)
      if (!icons) {
        icons = new Map<string, number>()
        perChannel.set(channel, icons)
      }
      icons.set(icon, (icons.get(icon) ?? 0) + 1)
    }
  }
  const top = new Map<string, string>()
  for (const [channel, icons] of perChannel) {
    const winner = [...icons.entries()].sort(
      (a, b) => b[1] - a[1] || a[0].localeCompare(b[0])
    )[0]
    if (winner) top.set(channel, winner[0])
  }
  return top
}

function PricingSidebarImpl(props: PricingSidebarProps) {
  const { t } = useTranslation()
  const { resolvedTheme } = useTheme()
  const isDark = resolvedTheme === 'dark'
  const quotaTypeLabels = getQuotaTypeLabels(t)
  const endpointTypeLabels = getEndpointTypeLabels(t)

  const channelVendorIcons = useMemo(
    () => buildChannelVendorIcons(props.models),
    [props.models]
  )

  // Vendors are ordered by how many models they publish (most models first),
  // so the largest providers surface at the top. Equal counts fall back to
  // name order to keep the list deterministic. "All Vendors" stays pinned
  // first because it resets the filter.
  const orderedVendors = orderVendorsByModelCount(
    props.facetModels.vendor,
    props.vendors,
    false
  )

  // 「所有…」chip 的徽标统一表示**该分区里可选项的数量**，不是模型总数。
  // 此前五个分区（渠道/厂商/标签/计费类型/端点类型）的「所有…」都显示模型
  // 总数：同一串数字重复 5 遍，既看不出这一分区有多少个可选项，也和旁边
  // 展示模型数的具体项混在一起。现在各分区各说各的：渠道数、厂商数、
  // 标签数、计费类型数、端点类型数。
  const hasVendor = orderedVendors.some(
    (vendor) => vendor.name === props.vendorFilter
  )
  const vendorOptions: FilterOption[] = [
    {
      value: FILTER_ALL,
      label: t('All Vendors'),
      count:
        orderedVendors.length +
        (props.vendorFilter !== FILTER_ALL && !hasVendor ? 1 : 0),
    },
    ...orderedVendors.map((vendor) => ({
      value: vendor.name,
      label: vendor.name,
      count: vendor.count,
      // Vendor chips stay monochrome so the colored model cards keep the
      // visual weight; any stored ".Color" key is stripped here.
      icon: vendor.icon
        ? getLobeIcon(monoIconName(vendor.icon), 14)
        : undefined,
    })),
    ...(!hasVendor && props.vendorFilter !== FILTER_ALL
      ? [{ value: props.vendorFilter, label: props.vendorFilter, count: 0 }]
      : []),
  ]

  // 渠道来自管理-渠道的展示名（`channels`）。九个业务指定渠道固定在前面；
  // 其余渠道按承载模型数降序、同数量按名称排序，保持原有可发现性。
  // 「所有渠道」的徽标是**可筛选渠道数量**，具体渠道则显示各自承载的模型数。
  const duplicateChannelNames = (() => {
    const counts = new Map<string, number>()
    for (const channel of props.channels) {
      counts.set(channel.name, (counts.get(channel.name) ?? 0) + 1)
    }
    return new Set(
      [...counts.entries()]
        .filter(([, count]) => count > 1)
        .map(([name]) => name)
    )
  })()
  const knownChannelCounts = props.channels
    .map((channel) => ({
      channel,
      count: countBy(props.facetModels.channel, (model) => {
        if (
          typeof channel.id === 'number' &&
          model.channel_ids?.includes(channel.id)
        ) {
          return true
        }
        // 老 payload 没有 channel_ids 时仍按名称回退；新 payload 中已有 ID
        // 的模型不能再靠同名命中，否则多个同名渠道会共享同一份计数。
        return (
          !model.channel_ids?.length &&
          model.channels?.includes(channel.name) === true
        )
      }),
    }))
    .filter(
      ({ channel, count }) =>
        count > 0 || channelValue(channel) === props.channelFilter
    )
  if (
    props.channelFilter !== FILTER_ALL &&
    !knownChannelCounts.some(
      ({ channel }) => channelValue(channel) === props.channelFilter
    )
  ) {
    const numericID = Number(props.channelFilter)
    knownChannelCounts.push({
      channel:
        Number.isInteger(numericID) && numericID > 0
          ? { id: numericID, name: props.channelFilter, type: 0 }
          : { name: props.channelFilter, type: 0 },
      count: 0,
    })
  }
  const channelCounts = knownChannelCounts.sort(
    (a, b) =>
      comparePinnedChannelOrder(
        a.channel.name,
        a.count,
        b.channel.name,
        b.count
      ) || (a.channel.id ?? 0) - (b.channel.id ?? 0)
  )
  // 每个渠道都带一枚标识：优特/内部渠道用品牌 Logo，聚合渠道用合并图标；
  // 其余渠道按它承载模型的供应商图标推断（同名渠道取出现最多的供应商），
  // 没有供应商图标时退回通用渠道图标。图标尺寸统一为 14px，由 FilterChip
  // 的 14px flex 容器负责上下居中，与厂商列表完全一致。
  const channelMarks: Record<string, ReactNode> = {
    聚合渠道: <Combine className='size-4' aria-hidden='true' />,
    优特渠道: <UterBrandLogo alt='' className='size-3.5 rounded-sm' />,
    内部渠道: <UterBrandLogo alt='' className='size-3.5 rounded-sm' />,
  }
  const channelMarkOf = (channel: PricingChannel): ReactNode => {
    const value = channelValue(channel)
    // 渠道自定义 logo（branding 白名单）优先于类型图标：与渠道列表页一致，
    // 暗色模式优先 logo_dark，缺失时回退 logo。data URL 与 http(s) URL 均支持。
    const branding =
      props.channelBrandings?.[value] ?? props.channelBrandings?.[channel.name]
    const customLogo = branding
      ? (isDark
          ? branding.logo_dark?.trim() || branding.logo?.trim()
          : branding.logo?.trim()) || ''
      : ''
    if (customLogo) {
      return (
        <img
          src={customLogo}
          alt=''
          className='size-3.5 shrink-0 rounded-sm object-contain'
        />
      )
    }
    const channelType =
      props.channelTypes?.[value] ?? props.channelTypes?.[channel.name]
    if (channelType !== undefined) {
      // Uter 母版是扁环（图形高度只占 viewBox 的 70.7%），厂商 Mono 图标占
      // 91.7% 且被按钮兜底撑到 18px 盒子（可视墨迹约 16.5px）。按可视墨迹高
      // 反推把 Uter 放大到 23px，使两组图标看起来一样大；母版几何不变形，
      // 其它渠道仍为 14px。
      const markSize = isUterBrandIconType(channelType)
        ? UTER_FILTER_ICON_SIZE
        : 14
      return <ChannelTypeLogo type={channelType} size={markSize} />
    }
    const fixed = channelMarks[channel.name]
    if (fixed) return fixed
    const topVendorIcon = channelVendorIcons.get(channel.name)
    return topVendorIcon ? (
      getLobeIcon(topVendorIcon, 16)
    ) : (
      <Layers className='size-4' aria-hidden='true' />
    )
  }
  const channelOptions: FilterOption[] = [
    {
      value: FILTER_ALL,
      label: t('All Channels'),
      count: props.channels.length,
    },
    ...channelCounts.map(({ channel, count }) => ({
      value: channelValue(channel),
      label: channelLabel(channel, duplicateChannelNames),
      count,
      icon: channelMarkOf(channel),
    })),
  ]

  // 定价类型 = 计量口径（方案 B），选项/计数/过滤/徽标共用 matchesQuotaType，
  // 避免旧「任务计费」桶或按秒视频/音频拆算导致的计数与过滤失配。
  // 旧 URL 的 `task`/`videoSecond`/`audioSecond` 仍可过滤，但不作为选项展示。
  const quotaTypeOptions: FilterOption[] = QUOTA_TYPE_FILTER_VALUES.map(
    (value) => ({
      value,
      label: quotaTypeLabels[value],
      count: countBy(props.facetModels.quotaType, (model) =>
        matchesQuotaType(model, value)
      ),
    })
  ).filter(
    (option) => option.count > 0 || option.value === props.quotaTypeFilter
  )

  const quotaOptions: FilterOption[] = [
    {
      value: QUOTA_TYPES.ALL,
      label: quotaTypeLabels[QUOTA_TYPES.ALL],
      count: quotaTypeOptions.filter(
        (option) => option.value !== QUOTA_TYPES.ALL
      ).length,
    },
    ...quotaTypeOptions,
  ]

  // The "Model Tags" section lists the API-reference capability groups.
  // Counts use the tag facet (every active filter except this section) so the
  // numbers reflect what a click would actually show.
  const categoryLabels = getModelCategoryLabels(t)
  const categoryOptions: FilterOption[] = MODEL_CATEGORY_VALUES.filter(
    (value) => value !== MODEL_CATEGORIES.ALL
  )
    .map((value) => ({
      value,
      label: categoryLabels[value],
      count: countBy(
        props.facetModels.tag,
        (model) => model.category?.toLowerCase() === value.toLowerCase()
      ),
    }))
    .filter((option) => option.count > 0 || option.value === props.tagFilter)
  const tagOptions: FilterOption[] = [
    {
      value: FILTER_ALL,
      label: categoryLabels[MODEL_CATEGORIES.ALL],
      count: categoryOptions.length,
    },
    ...categoryOptions,
  ]

  const endpointTypeOptions: FilterOption[] = Object.entries(endpointTypeLabels)
    .filter(([value]) => value !== ENDPOINT_TYPES.ALL)
    .map(([value, label]) => ({
      value,
      label,
      count: countBy(
        props.facetModels.endpointType,
        (model) => model.supported_endpoint_types?.includes(value) ?? false
      ),
    }))
    .filter(
      (option) => option.count > 0 || option.value === props.endpointTypeFilter
    )

  const endpointOptions: FilterOption[] = [
    {
      value: ENDPOINT_TYPES.ALL,
      label: endpointTypeLabels[ENDPOINT_TYPES.ALL],
      count: endpointTypeOptions.length,
    },
    ...endpointTypeOptions,
  ]

  return (
    <aside className={cn('bg-card rounded-lg border p-3', props.className)}>
      <div className='mb-2.5 flex items-center justify-between gap-2'>
        <div>
          {/* 侧栏是一张卡片，所以「筛选」是**卡片标题**（h3 18/600/26），
              不是卡片内的分组标题。此前写成 16/600，既不是 18 的卡片标题，
              也不是 16 的分组标题档位对应位置（它在卡片头部，不在卡片内部再分组）。
              下面 FilterSection 的「渠道」「厂商」才是 group-title 16/600。 */}
          <Heading variant='card-title' level={2}>
            {t('Filter')}
          </Heading>
          <p className='text-muted-foreground mt-1 text-sm'>
            {t('Refine models by channel, vendor, type, and tags.')}
          </p>
        </div>
        <Button
          type='button'
          variant='ghost'
          size='sm'
          onClick={props.onClearFilters}
          disabled={!props.hasActiveFilters}
          className='gap-2 text-sm'
        >
          <Eraser className='size-4.5' aria-hidden='true' />
          {t('Reset')}
        </Button>
      </div>

      {props.hasActiveFilters && (
        <Badge variant='secondary' className='mb-3'>
          {t('Filters active')}
        </Badge>
      )}

      <div className='space-y-1'>
        <FilterSection
          title={t('Channels')}
          value={props.channelFilter}
          options={channelOptions}
          onChange={props.onChannelChange}
        />
        <FilterSection
          title={t('Vendors')}
          value={props.vendorFilter}
          options={vendorOptions}
          onChange={props.onVendorChange}
        />
        <FilterSection
          title={t('Model Tags')}
          value={props.tagFilter}
          options={tagOptions}
          onChange={props.onTagChange}
        />
        <FilterSection
          title={t('Pricing Type')}
          value={props.quotaTypeFilter}
          options={quotaOptions}
          onChange={props.onQuotaTypeChange}
        />
        <FilterSection
          title={t('Endpoint Type')}
          value={props.endpointTypeFilter}
          options={endpointOptions}
          onChange={props.onEndpointTypeChange}
        />
      </div>
    </aside>
  )
}

export const PricingSidebar = memo(PricingSidebarImpl)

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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTableViewModeToggle } from '@/components/data-table'
import {
  sideDrawerContentClassName,
  sideDrawerFormClassName,
  sideDrawerHeaderClassName,
} from '@/components/drawer-layout'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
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
  ArrowDown,
  ArrowUp,
  ArrowUpDown,
  Filter,
} from '@/components/ui/hugeicon-adapter'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { cn } from '@/lib/utils'

import { SORT_OPTIONS, type ViewMode } from '../constants'
import type {
  PricingChannel,
  PricingFacetModels,
  PricingModel,
  PricingVendor,
  TokenUnit,
} from '../types'
import { PricingSidebar } from './pricing-sidebar'

// 选中态配色对齐「卡片/表格视图」切换按钮（Button variant='default' = bg-primary）。
// 标准/充值、/1M//1K 这两个 outline 分段控件原本选中为 aria-pressed:bg-muted，这里统一改成品牌主色。
// 注意：Base UI 的 Toggle 实际输出 aria-pressed / data-pressed，并非 data-state=on（后者在本项目是死选择器，写它不生效）。
const primarySelectedToggleClass =
  'aria-pressed:border-primary aria-pressed:bg-primary aria-pressed:text-primary-foreground aria-pressed:shadow-none aria-pressed:hover:bg-primary-hover aria-pressed:hover:text-primary-foreground'

// 行高一致：同一行里的按钮、分段控件、视图切换必须等高，且按 UDS 8.0.0
// 规范取 Small 档 32px —— 用规范 token `--ds-control-sm`（TOKEN-MANIFEST /
// 18-BUTTON-STANDARD 定义 Small = 32px，themeIndependent，见 spacing.css），
// 不硬编码 h-8，也不用随密度变的 --ds-button-height-sm（默认档 40px）。
// Toggle 的 size=sm 是 h-7（28px）、Button sm 走 --ds-button-height-sm，
// 均被 className 最后的 h-(--ds-control-sm) 覆盖（cn 里 className 在末尾）。
const toolbarSegmentClass = 'h-(--ds-control-sm)'

// 等宽口径：每个「控件组」整体算一个按钮框——「标准/充值」「/1M //1K」两个
// 分段控件、折扣/时间/名称/价格排序按钮、网格/列表视图切换，七组框统一固定
// 80px CSS（用户 2026-12-10 指定；2× Retina 截图上为 160 物理 px）。
//
// 规范偏离（有意为之）：80px 下两字段组每格仅 40px，容不下 UDS8-S18 rule 10
// 的两字 16px 内边距（28px 字 + 16px×2 = 60px > 40px），故内边距被压缩到
// 6px；排序按钮压到 12px。这是为满足固定 80px 而对内间距条款的刻意偏离，
// 已由用户明确指定宽度，字体大小未改（字号仍为规范 Small 档）。
// 用显式 px 而非 w-20：Tailwind 的 w-20 走 --spacing，会被 density 档改成
// 72/89.6/96px；固定 80px 必须绕开 --spacing。
const toolbarControlGroupWidthClass = 'w-[80px] shrink-0 justify-center'

type SortDirectionButtonProps = {
  /** 可见文案（随界面语言）。 */
  label: string
  /** 无障碍名用固定英文「维度 + 方向」，不随语言变化，便于稳定定位。 */
  ariaLabel: string
  active: boolean
  ascending: boolean
  onClick: () => void
}

/**
 * 排序维度按钮：文案固定为维度名，箭头随当前方向切换
 * （升序 ArrowUp、降序 ArrowDown，未选中该维度时显示双向 ArrowUpDown）。
 */
function SortDirectionButton(props: SortDirectionButtonProps) {
  let Icon = ArrowUpDown
  if (props.active) {
    Icon = props.ascending ? ArrowUp : ArrowDown
  }
  return (
    <Button
      type='button'
      variant='outline'
      size='sm'
      // WCAG 2.5.3 / axe label-content-name-mismatch：accessible name 必须包含
      // 可见文本（<span>{label}</span>）。原 aria-label 是英文方向描述，中文
      // 界面下可见的「折扣/时间/名称/价格」不在 name 中，触发 serious 违规。
      // 英文界面 ariaLabel 已含 label（如 "Name A to Z"），无需重复拼接；
      // 其他语言才补上可见文本前缀。排序逻辑与英文测试断言均不变。
      aria-label={
        props.ariaLabel.includes(props.label)
          ? props.ariaLabel
          : `${props.label} ${props.ariaLabel}`
      }
      aria-pressed={props.active}
      onClick={props.onClick}
      className={cn(
        // 固定 80px 组内需压缩内边距：图标 18 + gap 8 + 两字 28 + px 12×2 = 78px，
        // 加 2px 描边正好 80px。用 Small 档 12px 覆盖两字 16px token（规范偏离）。
        'gap-(--primitive-space-2) text-sm px-(--ds-button-padding-x-sm)',
        toolbarControlGroupWidthClass,
        toolbarSegmentClass,
        props.active && primarySelectedToggleClass
      )}
    >
      <Icon className='size-4.5' />
      <span>{props.label}</span>
    </Button>
  )
}

export interface PricingToolbarProps {
  filteredCount: number
  totalCount?: number
  sortBy: string
  onSortChange: (value: string) => void
  tokenUnit: TokenUnit
  onTokenUnitChange: (value: TokenUnit) => void
  showRechargePrice: boolean
  onRechargePriceChange: (value: boolean) => void
  viewMode: ViewMode
  onViewModeChange: (value: ViewMode) => void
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
  channels: PricingChannel[]
  channelTypes?: Record<string, number>
  channelBrandings?: Record<string, PricingChannel>
  models: PricingModel[]
  facetModels: PricingFacetModels
  hasActiveFilters: boolean
  activeFilterCount: number
  onClearFilters: () => void
}

export function PricingToolbar(props: PricingToolbarProps) {
  const { t } = useTranslation()
  const [mobileFiltersOpen, setMobileFiltersOpen] = useState(false)

  return (
    <div className='bg-card rounded-lg border p-3'>
      <div className='flex flex-wrap items-center justify-between gap-3'>
        <div className='flex items-center gap-2'>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={() => setMobileFiltersOpen(true)}
            className='gap-1.5 xl:hidden'
          >
            <Filter className='size-4.5' />
            {t('Filter')}
            {props.activeFilterCount > 0 && (
              <Badge className='ml-0.5 size-5 justify-center p-0 text-xs'>
                {props.activeFilterCount}
              </Badge>
            )}
          </Button>

          <div className='text-muted-foreground flex items-baseline gap-1 text-sm'>
            <span className='text-foreground font-semibold tabular-nums'>
              {props.filteredCount.toLocaleString()}
            </span>
            <span>{props.filteredCount === 1 ? t('model') : t('models')}</span>
            {props.totalCount != null &&
              props.filteredCount !== props.totalCount && (
                <span className='text-muted-foreground text-sm'>
                  / {props.totalCount.toLocaleString()}
                </span>
              )}
          </div>
        </div>

        <div className='flex min-w-0 flex-wrap items-center gap-2'>
          <ToggleGroup
            value={[props.showRechargePrice ? 'recharge' : 'standard']}
            onValueChange={(values) => {
              if (values.length > 0) {
                props.onRechargePriceChange(values[0] === 'recharge')
              }
            }}
            variant='outline'
            size='sm'
            aria-label={t('Price display mode')}
            // 整组等宽：宽度加在容器上，两个 item 用 flex-1 平分。
            className={cn(toolbarControlGroupWidthClass)}
          >
            <ToggleGroupItem
              value='standard'
              className={cn(
                // 80px 整组平分后每格 40px：两字 28px + 6px×2 = 40px。
                // 需带同款 group-data variant 覆盖 toggleVariants 的 px-2 强制。
                // UDS8 两字 16px 内边距在固定 80px 下无法容纳，属刻意偏离。
                'group-data-[spacing=0]/toggle-group:px-(--primitive-space-1-5)',
                primarySelectedToggleClass,
                'flex-1',
                toolbarSegmentClass
              )}
            >
              {t('Standard')}
            </ToggleGroupItem>
            <ToggleGroupItem
              value='recharge'
              className={cn(
                'group-data-[spacing=0]/toggle-group:px-(--primitive-space-1-5)',
                primarySelectedToggleClass,
                'flex-1',
                toolbarSegmentClass
              )}
            >
              {t('Recharge')}
            </ToggleGroupItem>
          </ToggleGroup>
          <ToggleGroup
            value={[props.tokenUnit]}
            onValueChange={(values) => {
              if (values[0] === 'M' || values[0] === 'K') {
                props.onTokenUnitChange(values[0])
              }
            }}
            variant='outline'
            size='sm'
            aria-label={t('Token unit')}
            className={cn(toolbarControlGroupWidthClass)}
          >
            <ToggleGroupItem
              value='M'
              className={cn(
                // /1M 非两字：40px 格内用 6px 内边距，与两字段一致。
                'group-data-[spacing=0]/toggle-group:px-(--primitive-space-1-5)',
                primarySelectedToggleClass,
                'flex-1',
                toolbarSegmentClass
              )}
            >
              /1M
            </ToggleGroupItem>
            <ToggleGroupItem
              value='K'
              className={cn(
                'group-data-[spacing=0]/toggle-group:px-(--primitive-space-1-5)',
                primarySelectedToggleClass,
                'flex-1',
                toolbarSegmentClass
              )}
            >
              /1K
            </ToggleGroupItem>
          </ToggleGroup>

          <SortDirectionButton
            label={t('Price discount')}
            ariaLabel={
              props.sortBy === SORT_OPTIONS.DISCOUNT_HIGH_TO_LOW
                ? 'Discount High to Low'
                : 'Discount Low to High'
            }
            active={
              props.sortBy === SORT_OPTIONS.DISCOUNT_LOW_TO_HIGH ||
              props.sortBy === SORT_OPTIONS.DISCOUNT_HIGH_TO_LOW
            }
            ascending={props.sortBy !== SORT_OPTIONS.DISCOUNT_HIGH_TO_LOW}
            onClick={() =>
              props.onSortChange(
                props.sortBy === SORT_OPTIONS.DISCOUNT_LOW_TO_HIGH
                  ? SORT_OPTIONS.DISCOUNT_HIGH_TO_LOW
                  : SORT_OPTIONS.DISCOUNT_LOW_TO_HIGH
              )
            }
          />
          <SortDirectionButton
            label={t('Time')}
            ariaLabel={
              props.sortBy === SORT_OPTIONS.TIME_OLDEST_TO_NEWEST
                ? 'Time Oldest to Newest'
                : 'Time Newest to Oldest'
            }
            active={
              props.sortBy === SORT_OPTIONS.TIME_NEWEST_TO_OLDEST ||
              props.sortBy === SORT_OPTIONS.TIME_OLDEST_TO_NEWEST
            }
            ascending={props.sortBy !== SORT_OPTIONS.TIME_OLDEST_TO_NEWEST}
            onClick={() =>
              props.onSortChange(
                props.sortBy === SORT_OPTIONS.TIME_NEWEST_TO_OLDEST
                  ? SORT_OPTIONS.TIME_OLDEST_TO_NEWEST
                  : SORT_OPTIONS.TIME_NEWEST_TO_OLDEST
              )
            }
          />

          <SortDirectionButton
            label={t('Name')}
            ariaLabel={
              props.sortBy === SORT_OPTIONS.NAME_DESC
                ? 'Name Z to A'
                : 'Name A to Z'
            }
            active={
              props.sortBy === SORT_OPTIONS.NAME ||
              props.sortBy === SORT_OPTIONS.NAME_DESC
            }
            ascending={props.sortBy !== SORT_OPTIONS.NAME_DESC}
            onClick={() =>
              props.onSortChange(
                props.sortBy === SORT_OPTIONS.NAME
                  ? SORT_OPTIONS.NAME_DESC
                  : SORT_OPTIONS.NAME
              )
            }
          />
          <SortDirectionButton
            label={t('Sort price')}
            ariaLabel={
              props.sortBy === SORT_OPTIONS.INPUT_PRICE_HIGH
                ? 'Input Price High to Low'
                : 'Input Price Low to High'
            }
            active={
              props.sortBy === SORT_OPTIONS.INPUT_PRICE_LOW ||
              props.sortBy === SORT_OPTIONS.INPUT_PRICE_HIGH
            }
            ascending={props.sortBy !== SORT_OPTIONS.INPUT_PRICE_HIGH}
            onClick={() =>
              props.onSortChange(
                props.sortBy === SORT_OPTIONS.INPUT_PRICE_LOW
                  ? SORT_OPTIONS.INPUT_PRICE_HIGH
                  : SORT_OPTIONS.INPUT_PRICE_LOW
              )
            }
          />

          <DataTableViewModeToggle
            value={props.viewMode}
            onChange={props.onViewModeChange}
            // 整组等宽：外层框与排序按钮、两个分段控件同宽、同高；
            // toolbarControlGroupWidthClass 自带的 justify-center 让内部两个
            // 方形图标按钮居中，icon 档的正方形命中区与间距保持不变。
            className={cn(toolbarControlGroupWidthClass, toolbarSegmentClass)}
          />
        </div>
      </div>

      <Sheet open={mobileFiltersOpen} onOpenChange={setMobileFiltersOpen}>
        <SheetContent
          side='left'
          className={sideDrawerContentClassName('sm:max-w-md')}
        >
          <SheetHeader className={sideDrawerHeaderClassName()}>
            <SheetTitle>{t('Filter')}</SheetTitle>
            <SheetDescription>
              {t('Filter models by channel, vendor, type, endpoint, and tags.')}
            </SheetDescription>
          </SheetHeader>
          <div className={sideDrawerFormClassName('gap-0')}>
            <PricingSidebar
              quotaTypeFilter={props.quotaTypeFilter}
              endpointTypeFilter={props.endpointTypeFilter}
              vendorFilter={props.vendorFilter}
              channelFilter={props.channelFilter}
              tagFilter={props.tagFilter}
              onQuotaTypeChange={props.onQuotaTypeChange}
              onEndpointTypeChange={props.onEndpointTypeChange}
              onVendorChange={props.onVendorChange}
              onChannelChange={props.onChannelChange}
              onTagChange={props.onTagChange}
              vendors={props.vendors}
              channels={props.channels}
              channelTypes={props.channelTypes ?? {}}
              channelBrandings={props.channelBrandings ?? {}}
              models={props.models}
              facetModels={props.facetModels}
              hasActiveFilters={props.hasActiveFilters}
              onClearFilters={props.onClearFilters}
              className='border-0 bg-transparent p-0 shadow-none'
            />
          </div>
        </SheetContent>
      </Sheet>
    </div>
  )
}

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
import { cleanup, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { PricingSidebar } from '../components/pricing-sidebar'
import {
  PricingToolbar,
  type PricingToolbarProps,
} from '../components/pricing-toolbar'
import type { PricingFacetModels, PricingModel } from '../types'

function facetsOf(models: PricingModel[]): PricingFacetModels {
  return {
    channel: models,
    vendor: models,
    tag: models,
    quotaType: models,
    endpointType: models,
  }
}

function toolbarProps(): PricingToolbarProps {
  return {
    filteredCount: 2,
    totalCount: 2,
    sortBy: 'name',
    tokenUnit: 'M',
    showRechargePrice: false,
    viewMode: 'card',
    quotaTypeFilter: 'all',
    endpointTypeFilter: 'all',
    vendorFilter: 'all',
    channelFilter: 'all',
    tagFilter: 'all',
    onSortChange: vi.fn(),
    onTokenUnitChange: vi.fn(),
    onRechargePriceChange: vi.fn(),
    onViewModeChange: vi.fn(),
    onQuotaTypeChange: vi.fn(),
    onEndpointTypeChange: vi.fn(),
    onVendorChange: vi.fn(),
    onChannelChange: vi.fn(),
    onTagChange: vi.fn(),
    vendors: [],
    channels: [
      { id: 1, name: '优特渠道', type: 0 },
      { id: 2, name: '聚合渠道', type: 0 },
    ],
    models: [],
    facetModels: facetsOf([]),
    hasActiveFilters: false,
    activeFilterCount: 0,
    onClearFilters: vi.fn(),
  }
}

describe('pricing controls', () => {
  it('counts each model once per filter and updates counts when the catalog changes', () => {
    const props = toolbarProps()
    const base: PricingModel = {
      id: 1,
      model_name: 'text-model',
      vendor_name: 'Vendor A',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      tags: 'Chat,chat',
      category: 'chat',
      supported_endpoint_types: ['openai', 'openai'],
    }
    const models: PricingModel[] = [
      base,
      {
        ...base,
        id: 2,
        model_name: 'image-model',
        quota_type: 1,
        tags: 'chat,Image',
        category: 'chat',
        supported_endpoint_types: ['image-generation'],
      },
      {
        ...base,
        id: 3,
        model_name: 'task-model',
        vendor_name: 'Vendor B',
        tags: 'Video',
        category: 'video',
        supported_endpoint_types: ['openai-video'],
        billing_usage_schema: { seconds: { type: 'number', unit: 'second' } },
      },
    ]
    const sidebarProps = {
      ...props,
      vendors: [
        { id: 1, name: 'Vendor A' },
        { id: 2, name: 'Vendor B' },
      ],
      tags: ['Chat', 'Image', 'Video'],
    }
    const { rerender } = render(
      <PricingSidebar
        {...sidebarProps}
        models={models}
        facetModels={facetsOf(models)}
      />
    )

    // 「所有厂商」统计的是**厂商数量**（2 个有模型的厂商），不是模型总数。
    expect(
      screen.getByRole('button', { name: /^All Vendors\s*2$/ })
    ).toBeVisible()
    expect(screen.getByRole('button', { name: /^Vendor A\s*2$/ })).toBeVisible()
    expect(screen.getByRole('button', { name: /^Vendor B\s*1$/ })).toBeVisible()
    expect(screen.getByRole('button', { name: /^Chat\s*2$/i })).toBeVisible()
    // base 与 task-model（无表达式）都属倍率按量收费；image-model（quota_type=1）
    // 属通用按次收费。
    expect(
      screen.getByRole('button', { name: /^Group metering\s*2$/ })
    ).toBeVisible()
    expect(
      screen.getByRole('button', { name: /^Task metering\s*1$/ })
    ).toBeVisible()

    rerender(
      <PricingSidebar
        {...sidebarProps}
        models={[models[1]]}
        facetModels={facetsOf([models[1]])}
      />
    )
    // 厂商数量随目录变化：Vendor B 已无模型，被移出列表，剩 1 个。
    expect(
      screen.getByRole('button', { name: /^All Vendors\s*1$/ })
    ).toBeVisible()
    expect(screen.getByRole('button', { name: /^Vendor A\s*1$/ })).toBeVisible()
    expect(screen.queryByRole('button', { name: /^Vendor B\s*1$/ })).toBeNull()
    expect(screen.getByRole('button', { name: /^Chat\s*1$/i })).toBeVisible()
    expect(screen.queryByRole('button', { name: /^Video/ })).toBeNull()
    expect(screen.queryByRole('button', { name: /^Group metering/ })).toBeNull()
    expect(
      screen.getByRole('button', { name: /^Task metering\s*1$/ })
    ).toBeVisible()
  })

  // 「所有…」chip 的徽标统一表示该分区的**可选项数量**（渠道数、厂商数、
  // 标签数、计费类型数、端点类型数），不是模型总数。此前五个分区全都显示模型
  // 总数，同一串数字重复 5 遍，看不出这一分区有多少个可选项。
  it('counts the options of each section on its "All" chip', () => {
    cleanup()
    const props = toolbarProps()
    const base: PricingModel = {
      id: 1,
      model_name: 'text-model',
      vendor_name: 'Vendor A',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      tags: 'Chat',
      category: 'chat',
      supported_endpoint_types: ['openai'],
      channels: ['优特渠道', '聚合渠道'],
    }
    const facetModels: PricingModel[] = [
      base,
      {
        ...base,
        id: 2,
        quota_type: 1,
        tags: 'Image',
        category: 'image',
        supported_endpoint_types: ['image-generation'],
        channels: ['共享渠道', '代理渠道'],
      },
      {
        ...base,
        id: 3,
        vendor_name: 'Vendor B',
        tags: 'Video',
        category: 'video',
        supported_endpoint_types: ['openai-video'],
        channels: ['内部渠道', '测试渠道'],
        billing_usage_schema: { seconds: { type: 'number', unit: 'second' } },
      },
    ]
    render(
      <PricingSidebar
        {...props}
        channels={[
          '优特渠道',
          '聚合渠道',
          '共享渠道',
          '代理渠道',
          '内部渠道',
          '测试渠道',
        ].map((name, index) => ({ id: index + 1, name, type: 0 }))}
        vendors={[
          { id: 1, name: 'Vendor A' },
          { id: 2, name: 'Vendor B' },
        ]}
        models={facetModels}
        facetModels={facetsOf(facetModels)}
      />
    )

    // 渠道数
    expect(
      screen.getByRole('button', { name: /^All Channels\s*6$/ })
    ).toBeVisible()
    // 厂商数
    expect(
      screen.getByRole('button', { name: /^All Vendors\s*2$/ })
    ).toBeVisible()
    // 标签数：目录里实际出现的 3 个标签
    expect(screen.getByRole('button', { name: /^All Tags\s*3$/ })).toBeVisible()
    // 3 个模型只命中 2 种计费种类：base 与 video（无表达式）都属倍率按量收费，
    // image（quota_type=1）属图像按张收费。
    expect(
      screen.getAllByRole('button', { name: /^All Types\s*2$/ })
    ).toHaveLength(1)
    // 端点类型分区另有 1 个可选项（openai / image-generation / openai-video）。
    expect(
      screen.getAllByRole('button', { name: /^All Types\s*3$/ })
    ).toHaveLength(1)
  })

  it('changes the token unit and keeps the selected unit pressed when clicked again', async () => {
    const props = toolbarProps()
    const user = userEvent.setup()
    const { rerender } = render(<PricingToolbar {...props} />)
    await user.click(screen.getByRole('button', { name: '/1K' }))
    expect(props.onTokenUnitChange).toHaveBeenCalledWith('K')
    rerender(<PricingToolbar {...props} tokenUnit='K' />)
    const selected = screen.getByRole('button', { name: '/1K' })
    expect(selected).toHaveAttribute('aria-pressed', 'true')
    await user.click(selected)
    expect(selected).toHaveAttribute('aria-pressed', 'true')
    expect(props.onTokenUnitChange).toHaveBeenCalledTimes(1)
  })

  it('changes the recharge display mode with an accessible selected state', async () => {
    const props = toolbarProps()
    const user = userEvent.setup()
    const { rerender } = render(<PricingToolbar {...props} />)
    await user.click(screen.getByRole('button', { name: 'Recharge' }))
    expect(props.onRechargePriceChange).toHaveBeenCalledWith(true)
    rerender(<PricingToolbar {...props} showRechargePrice />)
    expect(screen.getByRole('button', { name: 'Recharge' })).toHaveAttribute(
      'aria-pressed',
      'true'
    )
    expect(screen.getByRole('button', { name: 'Standard' })).toHaveAttribute(
      'aria-pressed',
      'false'
    )
  })

  it('switches to table view with the keyboard and exposes the selected view', async () => {
    const props = toolbarProps()
    const user = userEvent.setup()
    const { rerender } = render(<PricingToolbar {...props} />)
    const tableButton = screen.getByRole('button', { name: 'Table view' })
    tableButton.focus()
    await user.keyboard('{Enter}')
    expect(props.onViewModeChange).toHaveBeenCalledWith('table')
    rerender(<PricingToolbar {...props} viewMode='table' />)
    expect(tableButton).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Card view' })).toHaveAttribute(
      'aria-pressed',
      'false'
    )
  })

  it('exposes discount, time, name and input-price as four sort dimensions', () => {
    render(<PricingToolbar {...toolbarProps()} />)
    expect(
      screen.getByRole('button', { name: /Discount Low to High/ })
    ).toBeVisible()
    expect(
      screen.getByRole('button', { name: /Time Newest to Oldest/ })
    ).toBeVisible()
    expect(screen.getByRole('button', { name: 'Name A to Z' })).toBeVisible()
    expect(
      screen.getByRole('button', { name: /Input Price Low to High/ })
    ).toBeVisible()
    // 旧的下拉排序菜单已移除，避免它跟着 sortBy 显示成第二个「时间」按钮。
    expect(screen.queryByRole('menuitem')).toBeNull()
  })

  it('toggles name direction from A to Z to Z to A and back', async () => {
    const props = toolbarProps()
    const user = userEvent.setup()
    const { rerender } = render(
      <PricingToolbar {...props} sortBy='discount-low-to-high' />
    )

    await user.click(screen.getByRole('button', { name: 'Name A to Z' }))
    expect(props.onSortChange).toHaveBeenCalledWith('name')

    rerender(<PricingToolbar {...props} sortBy='name' />)
    const ascendingActive = screen.getByRole('button', {
      name: 'Name A to Z',
    })
    expect(ascendingActive).toHaveAttribute('aria-pressed', 'true')
    expect(ascendingActive.querySelector('svg')).toHaveAttribute(
      'data-icon',
      'ArrowUp'
    )
    await user.click(ascendingActive)
    expect(props.onSortChange).toHaveBeenLastCalledWith('name-desc')

    rerender(<PricingToolbar {...props} sortBy='name-desc' />)
    const descendingActive = screen.getByRole('button', {
      name: 'Name Z to A',
    })
    expect(descendingActive).toHaveAttribute('aria-pressed', 'true')
    expect(descendingActive.querySelector('svg')).toHaveAttribute(
      'data-icon',
      'ArrowDown'
    )
    await user.click(descendingActive)
    expect(props.onSortChange).toHaveBeenLastCalledWith('name')
  })

  it('toggles input price direction from low-to-high to high-to-low and back', async () => {
    const props = toolbarProps()
    const user = userEvent.setup()
    const { rerender } = render(<PricingToolbar {...props} />)

    await user.click(
      screen.getByRole('button', { name: /Input Price Low to High/ })
    )
    expect(props.onSortChange).toHaveBeenCalledWith('input-price-low')

    rerender(<PricingToolbar {...props} sortBy='input-price-low' />)
    const ascendingActive = screen.getByRole('button', {
      name: /Input Price Low to High/,
    })
    expect(ascendingActive).toHaveAttribute('aria-pressed', 'true')
    await user.click(ascendingActive)
    expect(props.onSortChange).toHaveBeenLastCalledWith('input-price-high')

    rerender(<PricingToolbar {...props} sortBy='input-price-high' />)
    await user.click(
      screen.getByRole('button', { name: /Input Price High to Low/ })
    )
    expect(props.onSortChange).toHaveBeenLastCalledWith('input-price-low')
  })

  it('toggles discount direction from low-to-high to high-to-low and back', async () => {
    const props = toolbarProps()
    const user = userEvent.setup()
    const { rerender } = render(<PricingToolbar {...props} />)

    const lowToHigh = screen.getByRole('button', {
      name: /Discount Low to High/,
    })
    await user.click(lowToHigh)
    expect(props.onSortChange).toHaveBeenCalledWith('discount-low-to-high')

    // 已按折扣升序：按钮 aria-label 仍描述当前方向，aria-pressed 反映选中。
    rerender(<PricingToolbar {...props} sortBy='discount-low-to-high' />)
    const ascendingActive = screen.getByRole('button', {
      name: /Discount Low to High/,
    })
    expect(ascendingActive).toHaveAttribute('aria-pressed', 'true')
    await user.click(ascendingActive)
    expect(props.onSortChange).toHaveBeenLastCalledWith('discount-high-to-low')

    // 已按折扣降序：名称与箭头切换为「从高到低」，再点回到升序。
    rerender(<PricingToolbar {...props} sortBy='discount-high-to-low' />)
    await user.click(
      screen.getByRole('button', { name: /Discount High to Low/ })
    )
    expect(props.onSortChange).toHaveBeenLastCalledWith('discount-low-to-high')
  })

  it('toggles time direction from newest-to-oldest to oldest-to-newest and back', async () => {
    const props = toolbarProps()
    const user = userEvent.setup()
    const { rerender } = render(<PricingToolbar {...props} />)

    await user.click(
      screen.getByRole('button', { name: /Time Newest to Oldest/ })
    )
    expect(props.onSortChange).toHaveBeenCalledWith('time-newest-to-oldest')

    rerender(<PricingToolbar {...props} sortBy='time-newest-to-oldest' />)
    const newestActive = screen.getByRole('button', {
      name: /Time Newest to Oldest/,
    })
    expect(newestActive).toHaveAttribute('aria-pressed', 'true')
    await user.click(newestActive)
    expect(props.onSortChange).toHaveBeenLastCalledWith('time-oldest-to-newest')

    rerender(<PricingToolbar {...props} sortBy='time-oldest-to-newest' />)
    await user.click(
      screen.getByRole('button', { name: /Time Oldest to Newest/ })
    )
    expect(props.onSortChange).toHaveBeenLastCalledWith('time-newest-to-oldest')
  })

  it('opens mobile filters from the left, selects a channel, and restores focus on close', async () => {
    const base: PricingModel = {
      id: 1,
      model_name: 'text-model',
      vendor_name: 'Vendor A',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      channels: ['优特渠道', '聚合渠道'],
    }
    const props = {
      ...toolbarProps(),
      models: [base],
      facetModels: facetsOf([base]),
    }
    const user = userEvent.setup()
    const { rerender } = render(<PricingToolbar {...props} />)
    await user.click(screen.getByRole('button', { name: 'Filter' }))
    const dialog = await screen.findByRole('dialog', { name: 'Filter' })
    expect(dialog).toHaveAttribute('data-side', 'left')
    expect(within(dialog).getByRole('button', { name: 'Reset' })).toBeDisabled()
    await user.click(within(dialog).getByRole('button', { name: /聚合渠道/ }))
    expect(props.onChannelChange).toHaveBeenCalledWith('2')
    rerender(
      <PricingToolbar
        {...props}
        channelFilter='2'
        hasActiveFilters
        activeFilterCount={1}
      />
    )
    expect(
      within(dialog).getByRole('button', { name: /聚合渠道/ })
    ).toHaveAttribute('aria-pressed', 'true')
    await user.click(within(dialog).getByRole('button', { name: 'Reset' }))
    expect(props.onClearFilters).toHaveBeenCalledOnce()
    await user.keyboard('{Escape}')
    expect(await screen.findByRole('button', { name: /Filter/ })).toHaveFocus()
  })

  // 侧栏筛选按钮统一「一行一个，宽度占行宽 2/3」：此前渠道/厂商是两列
  // 定宽、标签是内容瀑布流，同一张侧栏三种排法，长名被挤成省略号。
  it('stacks every filter chip in a single column at two thirds width', () => {
    // 这份用例文件没有全局 afterEach，前一条用例的 DOM 还挂在 body 上，
    // 不清掉会撞名（同名「All Channels」按钮出现两次）。
    cleanup()
    const props = toolbarProps()
    const base: PricingModel = {
      id: 1,
      model_name: 'text-model',
      vendor_name: 'Vendor A',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      tags: 'Chat,Image',
      category: 'chat',
      supported_endpoint_types: ['openai'],
      channels: ['优特渠道', '聚合渠道'],
    }
    const stackModels = [base, { ...base, id: 2 }, { ...base, id: 3 }]
    render(
      <PricingSidebar
        {...props}
        vendors={[{ id: 1, name: 'Vendor A' }]}
        models={stackModels}
        facetModels={facetsOf(stackModels)}
      />
    )

    // 名称末尾带计数（如「All Vendors3」），锚定到结尾以精确匹配「所有…」chip，
    // 不受同分区里具体项名称影响。
    for (const allChip of [
      /^All Channels\d+$/,
      /^All Vendors\d+$/,
      /^All Tags\d+$/,
    ]) {
      const chip = screen.getByRole('button', { name: allChip })
      expect(chip).toHaveClass('w-2/3')
      // 单列容器：父级是 flex 列，不是 grid / flex-wrap。
      const container = chip.parentElement as HTMLElement
      expect(container).toHaveClass('flex', 'flex-col')
      expect(container.className).not.toContain('grid')
      // 同一分区里的每个按钮都是同样的 2/3 宽度。
      const siblings = within(container).getAllByRole('button')
      expect(siblings.length).toBeGreaterThan(1)
      for (const sibling of siblings) {
        expect(sibling).toHaveClass('w-2/3')
      }
    }

    // 「所有渠道」的徽标是**渠道数量**（props.channels.length），不是模型总数。
    expect(
      screen.getByRole('button', { name: /^All Channels2$/ })
    ).toBeVisible()
  })

  // 工具栏一行里的按钮、分段控件、视图切换必须等高，且按 UDS 8.0.0 规范
  // 取 Small 档 32px（--ds-control-sm）：分段控件原本写死 h-7（28px），
  // 其余走 --ds-button-height-sm（默认档 40px），一行出现三种高度。
  it('keeps every control in the toolbar row on the UDS Small 32px token', () => {
    cleanup()
    render(<PricingToolbar {...toolbarProps()} />)

    for (const name of ['Standard', 'Recharge', '/1M', '/1K']) {
      expect(screen.getByRole('button', { name })).toHaveClass(
        'h-(--ds-control-sm)'
      )
    }
    expect(screen.getByRole('button', { name: 'Name A to Z' })).toHaveClass(
      'h-(--ds-control-sm)'
    )
    expect(screen.getByRole('group', { name: 'View mode' })).toHaveClass(
      'h-(--ds-control-sm)'
    )
  })
  it('shows a mark on every channel chip, including vendor-derived and fallback ones', () => {
    cleanup()
    const props = toolbarProps()
    const base: PricingModel = {
      id: 1,
      model_name: 'qwen',
      vendor_name: 'Alibaba',
      vendor_icon: 'Alibaba.Color',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      channels: ['优特渠道', '阿里百炼', '未知渠道'],
    }
    render(
      <PricingSidebar
        {...props}
        channels={['优特渠道', '阿里百炼', '未知渠道'].map((name, index) => ({
          id: index + 1,
          name,
          type: 0,
        }))}
        vendors={[]}
        models={[base]}
        facetModels={facetsOf([base])}
      />
    )

    for (const name of [/优特渠道/, /阿里百炼/, /未知渠道/]) {
      const chip = screen.getByRole('button', { name })
      expect(chip.querySelector('svg, img, div')).not.toBeNull()
    }
  })
})

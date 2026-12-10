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
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, test } from 'vitest'

import {
  FOUR_STEP_SECTIONS,
  toFourStepSection,
  type ChannelConfigurationSection,
  type ChannelConfigurationStatus,
} from '../../../lib/channel-configuration'
import { ChannelConfiguration } from '../channel-configuration'

/**
 * Every channel type renders the upstream new-api four-step configuration.
 * Channel-scoped pricing controls are composed into the `other` step by the
 * drawer; this component only owns the four-tab contract.
 */

const ALL_STATUSES = Object.fromEntries(
  (
    [
      'connection',
      'models',
      'pricing',
      'pricing_fetch',
      'pricing_config',
      'auto_update',
      'routing',
      'request',
      'other',
      'review',
    ] as ChannelConfigurationSection[]
  ).map((id) => [id, 'idle' as ChannelConfigurationStatus])
) as Record<ChannelConfigurationSection, ChannelConfigurationStatus>

function renderConfiguration(props: {
  variant?: 'uter' | 'upstream'
  section?: ChannelConfigurationSection
  onSectionChange?: (section: ChannelConfigurationSection) => void
}) {
  function Harness() {
    const [section, setSection] = useState<ChannelConfigurationSection>(
      props.section ?? 'connection'
    )
    return (
      <ChannelConfiguration
        variant={props.variant}
        section={section}
        onSectionChange={(next) => {
          props.onSectionChange?.(next)
          setSection(next)
        }}
        statuses={ALL_STATUSES}
        connection={<div>connection-slot</div>}
        models={<div>models-slot</div>}
        pricing={<div>pricing-slot</div>}
        pricingFetch={<div>pricing-fetch-slot</div>}
        autoUpdate={<div>auto-update-slot</div>}
        quickOptions={<div>quick-options-slot</div>}
        routing={<div>routing-slot</div>}
        request={<div>request-slot</div>}
        other={<div>other-slot</div>}
        review={<div>review-slot</div>}
      />
    )
  }
  return render(<Harness />)
}

describe('渠道配置向导四步契约', () => {
  test('upstream 变体展示 upstream 的四步，不出现 Uter 定价步骤', () => {
    renderConfiguration({ variant: 'upstream' })
    expect(screen.getAllByRole('tab')).toHaveLength(4)
    expect(
      screen.getByRole('tab', { name: /Connection & Models/ })
    ).toBeVisible()
    expect(screen.getByRole('tab', { name: /Routing & Mapping/ })).toBeVisible()
    expect(
      screen.getByRole('tab', { name: /Request & Response/ })
    ).toBeVisible()
    expect(screen.getByRole('tab', { name: /Other Settings/ })).toBeVisible()
    expect(screen.queryByRole('tab', { name: /Fetch prices/ })).toBeNull()
    expect(screen.queryByRole('tab', { name: /Configure prices/ })).toBeNull()
    expect(screen.queryByRole('tab', { name: /Automatic updates/ })).toBeNull()
  })

  test('uter 变体同样只展示四步（价格控件由 drawer 组合进 other）', () => {
    renderConfiguration({ variant: 'uter' })
    expect(screen.getAllByRole('tab')).toHaveLength(4)
    expect(
      screen.queryByRole('tab', { name: /Fetch prices/ })
    ).toBeNull()
    expect(screen.queryByRole('tab', { name: /Fetch models/ })).toBeNull()
  })

  test('未指定 variant 时默认走四步', () => {
    renderConfiguration({})
    expect(screen.getAllByRole('tab')).toHaveLength(4)
    expect(
      screen.queryByRole('tab', { name: /Connection & Models/ })
    ).toBeVisible()
  })

  test('连接步骤同时展示连接、模型与快捷选项（各渠道专属面板在此承载）', () => {
    renderConfiguration({ variant: 'uter', section: 'connection' })
    expect(screen.getByText('connection-slot')).toBeVisible()
    expect(screen.getByText('models-slot')).toBeVisible()
    expect(screen.getByText('quick-options-slot')).toBeVisible()
  })

  test('其他设置步骤展示 other 与复核摘要，但不通过 legacy slot 渲染定价面板', async () => {
    const user = userEvent.setup()
    renderConfiguration({ variant: 'uter', section: 'connection' })
    await user.click(screen.getByRole('tab', { name: /Other Settings/ }))
    expect(screen.getByText('other-slot')).toBeVisible()
    expect(screen.getByText('review-slot')).toBeVisible()
    expect(screen.queryByText('auto-update-slot')).toBeNull()
    expect(screen.queryByText('pricing-slot')).toBeNull()
    expect(screen.queryByText('pricing-fetch-slot')).toBeNull()
  })

  test('切换步骤时向外抛出四步 section id', async () => {
    const user = userEvent.setup()
    const changes: ChannelConfigurationSection[] = []
    renderConfiguration({
      variant: 'uter',
      onSectionChange: (section) => changes.push(section),
    })
    await user.click(screen.getByRole('tab', { name: /Routing & Mapping/ }))
    expect(changes).toContain('routing')
    await user.click(screen.getByRole('tab', { name: /Request & Response/ }))
    expect(changes).toContain('request')
  })

  test('toFourStepSection 把内部 section 映射到对应四步', () => {
    expect(FOUR_STEP_SECTIONS).toEqual([
      'connection',
      'routing',
      'request',
      'other',
    ])
    expect(toFourStepSection('connection')).toBe('connection')
    expect(toFourStepSection('models')).toBe('connection')
    expect(toFourStepSection('routing')).toBe('routing')
    expect(toFourStepSection('request')).toBe('request')
    expect(toFourStepSection('other')).toBe('other')
    expect(toFourStepSection('pricing_fetch')).toBe('other')
    expect(toFourStepSection('pricing_config')).toBe('other')
    expect(toFourStepSection('auto_update')).toBe('other')
    expect(toFourStepSection('review')).toBe('other')
  })
})

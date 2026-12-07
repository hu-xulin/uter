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

import { isUterCustomWizardChannel } from '../../../constants'
import type {
  ChannelConfigurationSection,
  ChannelConfigurationStatus,
} from '../../../lib/channel-configuration'
import { ChannelConfiguration } from '../channel-configuration'

/**
 * Only Uter-owned custom channels (64-68) may use the six-step wizard with the
 * pricing workbench. Every other channel must render the upstream new-api
 * four-step configuration so its code and styling stay aligned with upstream.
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

describe('渠道配置向导变体分流', () => {
  test('isUterCustomWizardChannel 仅对 64-68 返回 true', () => {
    expect(isUterCustomWizardChannel(64)).toBe(true)
    expect(isUterCustomWizardChannel(65)).toBe(true)
    expect(isUterCustomWizardChannel(66)).toBe(true)
    expect(isUterCustomWizardChannel(67)).toBe(true)
    expect(isUterCustomWizardChannel(68)).toBe(true)
    // 上游内置渠道与 Uter.ai(60) 都不走六步向导。
    expect(isUterCustomWizardChannel(60)).toBe(false)
    expect(isUterCustomWizardChannel(1)).toBe(false)
    expect(isUterCustomWizardChannel(undefined)).toBe(false)
  })

  test('upstream 变体只展示 upstream 的四步，不出现 Uter 定价步骤', () => {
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

  test('upstream 变体把模型与快捷选项放在连接步骤，其他设置不渲染 Uter 自动更新', async () => {
    const user = userEvent.setup()
    renderConfiguration({ variant: 'upstream', section: 'connection' })
    expect(screen.getByText('connection-slot')).toBeVisible()
    expect(screen.getByText('models-slot')).toBeVisible()
    expect(screen.getByText('quick-options-slot')).toBeVisible()
    await user.click(screen.getByRole('tab', { name: /Other Settings/ }))
    expect(screen.getByText('other-slot')).toBeVisible()
    expect(screen.queryByText('auto-update-slot')).toBeNull()
  })

  test('upstream 变体切换步骤时向外抛出 upstream 的 section id', async () => {
    const user = userEvent.setup()
    const changes: ChannelConfigurationSection[] = []
    renderConfiguration({
      variant: 'upstream',
      onSectionChange: (section) => changes.push(section),
    })
    await user.click(screen.getByRole('tab', { name: /Routing & Mapping/ }))
    expect(changes).toContain('routing')
  })

  test('uter 变体保留六步向导与定价步骤', () => {
    renderConfiguration({ variant: 'uter' })
    expect(screen.getAllByRole('tab')).toHaveLength(6)
    expect(screen.getByRole('tab', { name: /Fetch prices/ })).toBeVisible()
    expect(screen.getByRole('tab', { name: /Configure prices/ })).toBeVisible()
    expect(screen.getByRole('tab', { name: /Automatic updates/ })).toBeVisible()
  })

  test('未指定 variant 时默认走 Uter 六步，保持既有调用行为', () => {
    renderConfiguration({})
    expect(screen.getAllByRole('tab')).toHaveLength(6)
    expect(
      screen.queryByRole('tab', { name: /Connection & Models/ })
    ).toBeNull()
  })
  test('六步向导的步骤导航粘在表单底部，长步骤无需滚到底才能翻页', () => {
    renderConfiguration({ variant: 'uter' })
    const nav = screen.getByTestId('wizard-step-navigation')
    expect(nav).toHaveClass('sticky')
    expect(nav).toHaveClass('bottom-0')
    expect(nav.querySelector('button')).toBeTruthy()
  })

  test('步骤导航粘底后点击下一步仍能切换到下一步', async () => {
    const user = userEvent.setup()
    renderConfiguration({ variant: 'uter' })
    await user.click(screen.getByRole('button', { name: /Next/ }))
    expect(screen.getByText('models-slot')).toBeTruthy()
    expect(screen.getByText('Step 2 of 6')).toBeTruthy()
  })
})

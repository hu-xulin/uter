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
  WIZARD_STEP_IDS,
  toWizardStep,
  type ChannelConfigurationSection,
  type ChannelConfigurationStatus,
} from '../../../lib/channel-configuration'
import { ChannelConfiguration } from '../channel-configuration'

/**
 * Every channel type renders the same six-step configuration wizard. The
 * drawer composes each channel's content into the matching step; this
 * component only owns the six-tab contract.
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
  missingFields?: { connection?: string[] }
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
        missingFields={props.missingFields}
        connection={<div>connection-slot</div>}
        models={<div>models-slot</div>}
        pricing={<div>pricing-slot</div>}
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

const EXPECTED_TABS = [
  'Connection & Models',
  'Prices & Pricing',
  'Detection & Updates',
  'Routing & Mapping',
  'Request & Response',
  'Other & Confirm',
] as const

describe('渠道配置向导六步契约', () => {
  test.each(['upstream', 'uter', undefined] as const)(
    'variant=%s 展示相同的六步，无旧四步标签残留',
    (variant) => {
      renderConfiguration({ variant })
      const tabs = screen.getAllByRole('tab')
      expect(tabs).toHaveLength(6)
      for (const label of EXPECTED_TABS) {
        expect(
          screen.getByRole('tab', { name: new RegExp(label) })
        ).toBeVisible()
      }
      expect(screen.queryByRole('tab', { name: /Other Settings/ })).toBeNull()
      expect(screen.queryByRole('tab', { name: /Fetch prices/ })).toBeNull()
      expect(screen.queryByRole('tab', { name: /Configure prices/ })).toBeNull()
      expect(
        screen.queryByRole('tab', { name: /Automatic updates/ })
      ).toBeNull()
    }
  )

  test('连接步骤同时展示连接、模型与快捷选项', () => {
    renderConfiguration({ variant: 'uter', section: 'connection' })
    expect(screen.getByText('connection-slot')).toBeVisible()
    expect(screen.getByText('models-slot')).toBeVisible()
    expect(screen.getByText('quick-options-slot')).toBeVisible()
  })

  test('价格与定价步骤只展示定价内容，不含自动更新与复核', async () => {
    const user = userEvent.setup()
    renderConfiguration({ variant: 'upstream', section: 'connection' })
    await user.click(screen.getByRole('tab', { name: /Prices & Pricing/ }))
    expect(screen.getByText('pricing-slot')).toBeVisible()
    expect(screen.queryByText('auto-update-slot')).toBeNull()
    expect(screen.queryByText('review-slot')).toBeNull()
  })

  test('检测与更新步骤只展示自动更新内容', async () => {
    const user = userEvent.setup()
    renderConfiguration({ variant: 'upstream', section: 'connection' })
    await user.click(screen.getByRole('tab', { name: /Detection & Updates/ }))
    expect(screen.getByText('auto-update-slot')).toBeVisible()
    expect(screen.queryByText('pricing-slot')).toBeNull()
  })

  test('其他与确认步骤展示 other 与复核摘要，不渲染定价面板', async () => {
    const user = userEvent.setup()
    renderConfiguration({ variant: 'uter', section: 'connection' })
    await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
    expect(screen.getByText('other-slot')).toBeVisible()
    expect(screen.getByText('review-slot')).toBeVisible()
    expect(screen.queryByText('auto-update-slot')).toBeNull()
    expect(screen.queryByText('pricing-slot')).toBeNull()
  })

  test.each([
    ['Routing & Mapping', 'routing'],
    ['Request & Response', 'request'],
    ['Prices & Pricing', 'pricing'],
    ['Detection & Updates', 'auto_update'],
    ['Other & Confirm', 'other'],
  ] as const)('点击 %s 抛出 section id %s', async (label, expected) => {
    const user = userEvent.setup()
    const changes: ChannelConfigurationSection[] = []
    renderConfiguration({
      variant: 'uter',
      onSectionChange: (section) => changes.push(section),
    })
    await user.click(screen.getByRole('tab', { name: new RegExp(label) }))
    expect(changes).toContain(expected)
  })

  test('connection 步骤状态指示在 tooltip 里点名缺失的必填字段', () => {
    renderConfiguration({ missingFields: { connection: ['Name', 'Key'] } })
    const status = screen.getByRole('img', {
      name: /Incomplete.*Missing: Name, Key/,
    })
    expect(status).toBeTruthy()
  })

  test('没有缺失字段时状态指示不追加 Missing 文案', () => {
    renderConfiguration({ missingFields: { connection: [] } })
    expect(screen.queryByRole('img', { name: /Missing:/ })).toBeNull()
  })

  test('toWizardStep 把每个内部 section 映射到六步之一', () => {
    expect(WIZARD_STEP_IDS).toEqual([
      'connection',
      'pricing',
      'auto_update',
      'routing',
      'request',
      'other',
    ])
    expect(toWizardStep('connection')).toBe('connection')
    expect(toWizardStep('models')).toBe('connection')
    expect(toWizardStep('pricing')).toBe('pricing')
    expect(toWizardStep('pricing_fetch')).toBe('pricing')
    expect(toWizardStep('pricing_config')).toBe('pricing')
    expect(toWizardStep('auto_update')).toBe('auto_update')
    expect(toWizardStep('routing')).toBe('routing')
    expect(toWizardStep('request')).toBe('request')
    expect(toWizardStep('other')).toBe('other')
    expect(toWizardStep('review')).toBe('other')
  })
})

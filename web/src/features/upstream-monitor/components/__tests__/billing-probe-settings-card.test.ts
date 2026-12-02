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
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const SOURCE = join(
  process.cwd(),
  'src/features/upstream-monitor/components/billing-probe-settings-card.tsx'
)
const ACTIONS_SOURCE = join(
  process.cwd(),
  'src/features/upstream-monitor/lib/upstream-monitor-actions.ts'
)
const INDEX_SOURCE = join(
  process.cwd(),
  'src/features/upstream-monitor/index.tsx'
)

describe('billing probe settings card', () => {
  const source = readFileSync(SOURCE, 'utf8')
  const actionsSource = readFileSync(ACTIONS_SOURCE, 'utf8')

  it('mirrors the server switch value and lets the user turn it off', () => {
    expect(source).toContain(
      'const effectiveEnabled = pendingEnabled ?? serverEnabled'
    )
    expect(source).toContain('checked={effectiveEnabled}')
    expect(source).toContain(
      'onCheckedChange={(checked) => setPendingEnabled(checked)}'
    )
    expect(source).not.toContain('useEffect')
  })

  it('only submits credentials and option values that actually changed', () => {
    const normalized = source.replaceAll(/\s+/g, ' ')
    expect(normalized).toContain("if (draft !== '' && !isMaskedSecret(draft))")
    expect(source).toContain('if (draft === stored) continue')
    expect(source).toContain(
      'if (pendingEnabled !== null && pendingEnabled !== serverEnabled)'
    )
  })

  it('shows each stored channel token through the verified secret field and keeps it on an unchanged submit', () => {
    // 每个渠道的服务端掩码由共享的 verified-secret 控件展示（掩码 + 二次揭示），
    // 不渲染空密码框；提交时掩码或未改动的值一律视为「未修改」，真实凭据不被覆盖。
    expect(source).toContain('const serverTokenMap = useMemo(')
    expect(source).toContain('map.set(channelID, option.value)')
    expect(source).toContain(
      "const stored = serverTokenMap.get(channel.id) ?? ''"
    )
    expect(source).toContain(
      "import { VerifiedSecretInput } from '../../system-settings/components/verified-secret-input'"
    )
    expect(source).toContain(
      "import { SystemSecretDisclosureProvider } from '../../system-settings/hooks/use-system-secret-disclosure'"
    )
    expect(source).toContain('<SystemSecretDisclosureProvider>')
    expect(source).toContain(
      'optionKey={billingProbeChannelTokenKey(channel.id)}'
    )
    expect(source).toContain('!isMaskedSecret(draft)')
    expect(source).toContain('maskSecret(draft)')
    expect(source).not.toContain("type='password'")
  })

  it('has removed the global probe token entirely', () => {
    // 全局探针令牌已删除：没有 TOKEN_OPTION 输入框、没有全局 token state，
    // 也没有对已删除常量的引用。运行时只使用按渠道令牌（见 service 单测）。
    expect(source).not.toContain('TOKEN_OPTION')
    expect(source).not.toContain("'monitor_setting.billing_probe_token'")
    expect(source).not.toContain('setToken(')
    expect(source).not.toContain('const token =')
  })

  it('echoes the configured gateway candidates and only submits when changed', () => {
    // 普通文本字段必须与密钥字段一样遵守「加载后回显、编辑态不覆盖、
    // 未变更不提交、保存后回显」的统一契约，不能刷新后清空。
    expect(source).toContain(
      "const BASE_URL_OPTION = 'monitor_setting.billing_probe_base_url'"
    )
    expect(source).toContain(
      "options.find((o) => o.key === BASE_URL_OPTION)?.value ?? ''"
    )
    expect(source).toContain(
      'const effectiveBaseURL = baseURL ?? storedBaseURL'
    )
    expect(source).toContain('value={effectiveBaseURL}')
    expect(source).toContain(
      'onChange={(event) => setBaseURL(event.target.value)}'
    )
    expect(source).toContain('enteredBaseURL !== storedBaseURL.trim()')
    expect(source).toContain('setBaseURL(enteredBaseURL)')
  })

  it('keeps the header save button in the default size tier', () => {
    // 保存按钮已按用户要求移到页头「添加监测」右侧，但样式契约不变：
    // 与首页登录按钮同为 default 档 + rounded-(--ds-radius-lg)，不退回 sm。
    const indexSource = readFileSync(INDEX_SOURCE, 'utf8')
    const saveButtonStart = indexSource.indexOf(
      'form={BILLING_PROBE_SETTINGS_FORM_ID}'
    )
    expect(saveButtonStart).toBeGreaterThan(-1)
    const saveButton = indexSource.slice(
      saveButtonStart,
      indexSource.indexOf('</Button>', saveButtonStart)
    )
    expect(saveButton).toContain("className='rounded-(--ds-radius-lg)'")
    expect(saveButton).not.toContain("size='sm'")
  })

  it('renders the save button in the header Actions right after Add monitor', () => {
    // 用户要求：保存按钮放到顶部「添加监测」按钮右边。表单本体仍留在卡片内，
    // 页头按钮用 form 属性提交同一张表单，不能在卡片内再留一个重复提交按钮。
    const indexSource = readFileSync(INDEX_SOURCE, 'utf8')
    const actionsStart = indexSource.indexOf('<SectionPageLayout.Actions>')
    const actionsEnd = indexSource.indexOf(
      '</SectionPageLayout.Actions>',
      actionsStart
    )
    expect(actionsStart).toBeGreaterThan(-1)
    expect(actionsEnd).toBeGreaterThan(actionsStart)
    const actions = indexSource.slice(actionsStart, actionsEnd)
    expect(actions).toContain("t('Add monitor')")
    expect(actions).toContain('form={BILLING_PROBE_SETTINGS_FORM_ID}')
    expect(actions.indexOf("t('Add monitor')")).toBeLessThan(
      actions.indexOf('form={BILLING_PROBE_SETTINGS_FORM_ID}')
    )
    expect(source).toContain('id={BILLING_PROBE_SETTINGS_FORM_ID}')
    expect(source).not.toContain("type='submit'")
  })

  it('shares the real saving state between the card and the header button', () => {
    // 保存中禁用是原有行为，移到页头后不能丢失；两侧通过同一个 mutationKey
    // 观察真实的保存状态，避免页头按钮另起一个 mutation 实例各自为政。
    const indexSource = readFileSync(INDEX_SOURCE, 'utf8')
    // 两个共享常量必须定义在 lib 而非组件文件，既保证单一真源，也不破坏
    // 组件文件的 Fast Refresh（oxlint react/only-export-components）。
    expect(actionsSource).toContain(
      'export const BILLING_PROBE_SETTINGS_FORM_ID'
    )
    expect(actionsSource).toContain(
      'export const BILLING_PROBE_SAVE_MUTATION_KEY'
    )
    expect(source).toContain('useUpdateOption(BILLING_PROBE_SAVE_MUTATION_KEY)')
    expect(indexSource).toContain('useIsMutating({')
    expect(indexSource).toContain(
      'mutationKey: BILLING_PROBE_SAVE_MUTATION_KEY'
    )
    expect(indexSource).toContain('disabled={isSavingSettings}')
    expect(indexSource).toContain(
      "isSavingSettings ? t('Saving...') : t('Save')"
    )
  })

  it('lists every channel instead of a selector and keeps one token per channel', () => {
    // 用户要求：不采用下拉选择，全部渠道逐行列出；每行一个独立探针令牌，
    // 仍写入 monitor_setting.billing_probe_token.<id>，并复用掩码/揭示契约。
    expect(source).toContain(
      "const CHANNEL_TOKEN_PREFIX = 'monitor_setting.billing_probe_token.'"
    )
    expect(actionsSource).toContain(
      'export function billingProbeChannelTokenKey(channelID: number): string'
    )
    expect(source).toContain('billingProbeChannelTokenKey,')
    expect(source).toContain('queryFn: fetchUpstreamMonitorChannels')
    // 下拉选择已彻底移除。
    expect(source).not.toContain('<Select')
    expect(source).not.toContain('selectedChannelID')
    expect(source).not.toContain('SelectItem')
    // 全量遍历 channels，每行独立 optionKey 与草稿值。
    expect(source).toContain('channels.map((channel) => {')
    expect(source).toContain(
      'optionKey={billingProbeChannelTokenKey(channel.id)}'
    )
    expect(source).toContain("value={tokenDrafts[channel.id] ?? ''}")
    expect(source).toContain('setTokenDrafts((prev) => ({')
    // 保存时遍历全部渠道，只提交真正改过的非掩码值。
    expect(source).toContain('for (const channel of channels) {')
    expect(source).toContain(
      "const draft = (tokenDrafts[channel.id] ?? '').trim()"
    )
    expect(source).toContain("if (draft !== '' && !isMaskedSecret(draft))")
    // 删除仍走独立按钮，清空写入空串（该渠道不再做全链对账）。
    expect(source).toContain(
      "await updateOption.mutateAsync({ key, value: '' })"
    )
  })

  it('rebuilds the listed rows when channels are added or removed', () => {
    // 渠道列表与服务端令牌共同构成同步快照：Uter 新增/停用渠道时 channels
    // 变化，草稿随之重建，从而「新增渠道出现一行、减少渠道消失一行」；
    // refetch 到相同值时快照不变，不覆盖操作员正在输入的新密钥。
    const normalized = source.replaceAll(/\s+/g, ' ')
    expect(source).toContain('const tokenSnapshot = useMemo(')
    expect(normalized).toContain('channels .map(')
    expect(normalized).toContain(
      "`${channel.id}:${serverTokenMap.get(channel.id) ?? ''}`"
    )
    expect(normalized).toContain(".join('|')")
    expect(normalized).toContain(
      'if (optionsQuery.isSuccess && syncedTokenSnapshot !== tokenSnapshot)'
    )
    expect(source).toContain('setTokenDrafts(')
    expect(source).toContain('Object.fromEntries(')
  })

  it('renders the gateway hint at the 14px body size used elsewhere on the page', () => {
    // 用户明确要求：红框提示文字 14px，与卡片内其它说明保持一致。
    const hintBlock = source.slice(
      source.indexOf('billing-probe-base-url'),
      source.indexOf('Enable full-chain reconciliation')
    )
    expect(hintBlock).toContain('text-muted-foreground text-sm')
    expect(hintBlock).not.toContain('text-2xs')
  })

  it('uses the system settings form layout and components', () => {
    // 样式按系统设置-系统信息/优特精选对齐：SettingsSection 作区块标题，
    // SettingsForm/SettingsFormGrid 作单列表单布局，Input 组件（带默认文字）
    // 承载网关地址，Label tier='field' 作字段标签。
    expect(source).toContain(
      "import { SettingsSection } from '../../system-settings/components/settings-section'"
    )
    expect(source).toContain('SettingsForm')
    expect(source).toContain('SettingsFormGrid')
    expect(source).toContain("import { Input } from '@/components/ui/input'")
    expect(source).toContain("tier='field'")
    expect(source).toContain('placeholder={t(')
    // 网关地址输入框带默认文字（placeholder）。
    const baseUrlBlock = source.slice(
      source.indexOf('billing-probe-base-url'),
      source.indexOf('Enable full-chain reconciliation')
    )
    expect(baseUrlBlock).toContain('placeholder=')
    // 不再用 TitledCard 裸 input + p 的旧样式。
    expect(source).not.toContain('TitledCard')
  })
})

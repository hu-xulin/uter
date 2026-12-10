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
import { useQuery } from '@tanstack/react-query'
import { Plus, Trash2 } from '@/components/ui/hugeicon-adapter'
import {
  type Dispatch,
  type SetStateAction,
  useEffect,
  useMemo,
  useState,
} from 'react'
import {
  Controller,
  useFieldArray,
  useForm,
  useWatch,
  type Control,
} from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Combobox } from '@/components/ui/combobox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { getChannels } from '@/features/channel-settings/api'
import type { Channel } from '@/features/channel-settings/types'
import { cn } from '@/lib/utils'

import {
  SettingsControlChildren,
  SettingsFormGrid,
  SettingsFormGridItem,
  SettingsSwitchField,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useAutoSave } from '../hooks/use-auto-save'
import { useUpdateOption } from '../hooks/use-update-option'

export const CHANNEL_PRICE_OPTION_KEY = 'ChannelPriceSetting'

type RuleMode = 'multiplier' | 'price' | 'fixed_base'

type ModelRuleDraft = {
  id: string
  model: string
  mode: RuleMode
  value: string
}

type ChannelDraft = {
  id: string
  channelId: string
  enabled: boolean
  ratio: string
  models: ModelRuleDraft[]
}

type Draft = {
  enabled: boolean
  channels: ChannelDraft[]
}

const EMPTY_DRAFT: Draft = { enabled: false, channels: [] }

let rowSeq = 0
const nextId = () => `row-${Date.now()}-${rowSeq++}`

function newChannelRow(channelId = ''): ChannelDraft {
  return {
    id: nextId(),
    channelId,
    enabled: true,
    ratio: '',
    models: [],
  }
}

function newModelRow(): ModelRuleDraft {
  return { id: nextId(), model: '', mode: 'multiplier', value: '' }
}

// ----------------------------------------------------------------------------
// Serialization
// ----------------------------------------------------------------------------

type SerializedRule = { mode: string; value: number }
type SerializedChannel = {
  enabled: boolean
  ratio?: number
  models: Record<string, SerializedRule>
}
type SerializedSetting = {
  enabled: boolean
  channels: Record<string, SerializedChannel>
}

function serialize(draft: Draft): string {
  const channels: Record<string, SerializedChannel> = {}
  for (const row of draft.channels) {
    if (!row.channelId) continue
    const models: Record<string, SerializedRule> = {}
    for (const rule of row.models) {
      const model = rule.model.trim()
      if (!model) continue
      const value = Number(rule.value)
      if (!Number.isFinite(value) || value < 0) continue
      models[model] = { mode: rule.mode, value }
    }
    const entry: SerializedChannel = { enabled: row.enabled, models }
    const ratio = Number(row.ratio)
    if (row.ratio.trim() !== '' && Number.isFinite(ratio) && ratio >= 0) {
      entry.ratio = ratio
    }
    channels[row.channelId] = entry
  }
  return JSON.stringify({ enabled: draft.enabled, channels })
}

function rulePlaceholder(mode: RuleMode): string {
  switch (mode) {
    case 'price':
      return '2.5'
    case 'fixed_base':
      return '4'
    default:
      return '0.8'
  }
}

function normalizeRuleMode(mode: string | undefined): RuleMode {
  switch (mode) {
    case 'price':
    case 'fixed_final':
      return 'price'
    case 'fixed_base':
      return 'fixed_base'
    default:
      return 'multiplier'
  }
}

function deserialize(raw: string): Draft {
  if (!raw || !raw.trim()) return structuredClone(EMPTY_DRAFT)
  let parsed: SerializedSetting
  try {
    parsed = JSON.parse(raw) as SerializedSetting
  } catch {
    return structuredClone(EMPTY_DRAFT)
  }
  const channels: ChannelDraft[] = []
  for (const [channelId, config] of Object.entries(parsed.channels ?? {})) {
    const models: ModelRuleDraft[] = []
    for (const [model, rule] of Object.entries(config.models ?? {})) {
      models.push({
        id: nextId(),
        model,
        mode: normalizeRuleMode(rule.mode),
        value: String(rule.value ?? ''),
      })
    }
    channels.push({
      id: nextId(),
      channelId,
      enabled: config.enabled !== false,
      ratio: config.ratio === undefined ? '' : String(config.ratio),
      models,
    })
  }
  return { enabled: parsed.enabled === true, channels }
}

// ----------------------------------------------------------------------------
// Component
// ----------------------------------------------------------------------------

/**
 * Keyword-searchable multi-select for a channel's configured models. Lets an
 * operator tick several models at once instead of typing each name by hand.
 */
function ChannelModelPicker({
  models,
  existing,
  onApply,
  onClose,
}: {
  models: string[]
  existing: Set<string>
  onApply: (models: string[]) => void
  onClose: () => void
}) {
  const { t } = useTranslation()
  const [query, setQuery] = useState('')
  const [selected, setSelected] = useState<string[]>([])
  const filtered = useMemo(
    () =>
      models.filter((m) =>
        m.toLowerCase().includes(query.trim().toLowerCase())
      ),
    [models, query]
  )
  const toggle = (model: string) =>
    setSelected((prev) =>
      prev.includes(model) ? prev.filter((x) => x !== model) : [...prev, model]
    )
  const apply = () => {
    onApply(selected)
    setSelected([])
    setQuery('')
    onClose()
  }
  return (
    <div className='bg-popover space-y-2 rounded-lg border p-3'>
      <div className='flex items-center gap-2'>
        <Input
          autoComplete='off'
          className='flex-1'
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={t('Search models')}
          aria-label={t('Search models')}
        />
        <Button type='button' variant='ghost' size='sm' onClick={onClose}>
          {t('Cancel')}
        </Button>
      </div>
      <div className='bg-muted/20 max-h-56 space-y-1 overflow-y-auto rounded-md p-1'>
        {filtered.length === 0 ? (
          <p className='text-muted-foreground px-2 py-3 text-sm'>
            {t('No models configured for channel')}
          </p>
        ) : (
          filtered.map((model) => {
            const checked = selected.includes(model)
            const disabled = existing.has(model)
            return (
              <label
                key={model}
                className={cn(
                  'flex items-center gap-2 rounded-md px-2 py-1 text-sm',
                  disabled ? 'opacity-50' : 'hover:bg-muted/60 cursor-pointer'
                )}
              >
                <input
                  type='checkbox'
                  checked={checked}
                  disabled={disabled}
                  onChange={() => toggle(model)}
                />
                <span className='text-mono font-mono break-all'>{model}</span>
                {disabled && (
                  <span className='text-muted-foreground ml-auto text-xs'>
                    {t('Already added')}
                  </span>
                )}
              </label>
            )
          })
        )}
      </div>
      <div className='flex items-center justify-between gap-2'>
        <span className='text-muted-foreground text-sm'>
          {t('{{count}} selected models', { count: selected.length })}
        </span>
        <div className='flex gap-2'>
          <Button
            type='button'
            variant='ghost'
            size='sm'
            onClick={() => setSelected([])}
          >
            {t('Clear')}
          </Button>
          <Button
            type='button'
            size='sm'
            disabled={selected.length === 0}
            onClick={apply}
          >
            {t('Apply selected')}
          </Button>
        </div>
      </div>
    </div>
  )
}

// ----------------------------------------------------------------------------
// Nested models field array
// ----------------------------------------------------------------------------

/**
 * A channel's per-model pricing rules. Kept as a child component so the nested
 * `channels.${index}.models` array can be driven by its own useFieldArray
 * (hooks must not be called inside a map callback).
 */
function ChannelModelsEditor({
  control,
  rowId,
  index,
  channelId,
  models,
  channelModelsMap,
  pickerRowId,
  setPickerRowId,
}: {
  control: Control<Draft>
  rowId: string
  index: number
  channelId: string
  models: ModelRuleDraft[]
  channelModelsMap: Record<string, string[]>
  pickerRowId: string | null
  setPickerRowId: Dispatch<SetStateAction<string | null>>
}) {
  const { t } = useTranslation()
  const { fields, append, remove } = useFieldArray({
    control,
    name: `channels.${index}.models`,
  })
  // A channel's pickable models are its configured model list plus everything
  // the upstream price sheet returned.
  function modelsForRow(): string[] {
    const configured = channelModelsMap[channelId] ?? []
    return [...new Set(configured)]
  }

  return (
    <SettingsControlChildren className='space-y-2'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <Label tier='default' className='text-muted-foreground'>
          {t('Per-model overrides')}
        </Label>
        <Button
          type='button'
          variant='outline'
          size='sm'
          disabled={!channelId}
          onClick={() =>
            setPickerRowId((prev) => (prev === rowId ? null : rowId))
          }
        >
          <Plus data-icon='inline-start' />
          <span>{t('Batch add models')}</span>
        </Button>
      </div>
      {pickerRowId === rowId && (
        <ChannelModelPicker
          models={modelsForRow()}
          existing={new Set(models.map((m) => m.model))}
          onApply={(pickedModels) => {
            const current = new Set(models.map((m) => m.model))
            const additions = pickedModels
              .filter((m) => !current.has(m))
              .map((m) => ({ ...newModelRow(), model: m }))
            if (additions.length) append(additions)
          }}
          onClose={() => setPickerRowId(null)}
        />
      )}
      {models.length === 0 ? (
        <p className='text-muted-foreground text-sm'>
          {t('No models configured for channel')}
        </p>
      ) : (
        fields.map((modelField, ruleIndex) => {
          const model = models[ruleIndex] ?? (modelField as ModelRuleDraft)
          const modelOptions = modelsForRow().map((m) => ({
            value: m,
            label: m,
          }))
          return (
            <div
              key={modelField.id}
              className='flex flex-wrap items-center gap-2'
            >
              <Controller
                control={control}
                name={`channels.${index}.models.${ruleIndex}.model`}
                render={({ field: input }) => (
                  <Combobox
                    options={modelOptions}
                    value={input.value || null}
                    onValueChange={(value) => input.onChange(value ?? '')}
                    allowCustomValue
                    searchPlaceholder={t('Search models')}
                    placeholder='gpt-4o'
                    className='w-56'
                  />
                )}
              />
              <Controller
                control={control}
                name={`channels.${index}.models.${ruleIndex}.mode`}
                render={({ field: input }) => (
                  <Combobox
                    options={[
                      {
                        value: 'multiplier',
                        label: t('Multiplier'),
                      },
                      {
                        value: 'price',
                        label: t('Absolute final price'),
                      },
                      {
                        value: 'fixed_base',
                        label: t('Absolute base price'),
                      },
                    ]}
                    value={input.value}
                    onValueChange={(value) =>
                      input.onChange(normalizeRuleMode(value ?? undefined))
                    }
                    className='w-52'
                  />
                )}
              />
              <Controller
                control={control}
                name={`channels.${index}.models.${ruleIndex}.value`}
                render={({ field: input }) => (
                  <Input
                    {...input}
                    autoComplete='off'
                    className='w-32'
                    inputMode='decimal'
                    placeholder={rulePlaceholder(model.mode)}
                  />
                )}
              />
              <Button
                type='button'
                variant='ghost'
                size='icon'
                aria-label={t('Remove')}
                onClick={() => remove(ruleIndex)}
              >
                <Trash2 />
              </Button>
            </div>
          )
        })
      )}
      {/* 「新增模型规则」是这一组里的主操作，用矩形描边按钮而不是
          无边框的文字按钮：它和底部的「新增渠道规则」同级，样式要一致。 */}
      <Button
        type='button'
        variant='outline'
        size='sm'
        onClick={() => append(newModelRow())}
      >
        <Plus data-icon='inline-start' />
        <span>{t('Add model rule')}</span>
      </Button>
      <p className='text-muted-foreground text-sm'>{t('Pricing mode hint')}</p>
    </SettingsControlChildren>
  )
}

/**
 * Per-channel model pricing (需求2).
 *
 * Lets an operator override either a multiplier ("ratio", e.g. 0.8 bills the
 * model at 80% of the configured platform price) or an absolute price
 * ("price") for individual models coming from a given channel. Overrides are
 * folded into the group ratio on the relay billing path, so they change what
 * the user is actually charged — not just what the UI shows.
 */
export function ChannelPricingSection({
  defaultSetting,
}: {
  defaultSetting: string
}) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()

  const [saved, setSaved] = useState(() =>
    serialize(deserialize(defaultSetting))
  )
  const form = useForm<Draft>({
    defaultValues: deserialize(defaultSetting),
  })
  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'channels',
  })
  const draft = useWatch({ control: form.control }) as Draft
  const [pickerRowId, setPickerRowId] = useState<string | null>(null)

  const channelsQuery = useQuery({
    queryKey: ['channels', 'channel-pricing-picker'],
    queryFn: () => getChannels({ p: 0, page_size: 500, id_sort: true }),
    staleTime: 60_000,
  })

  const channelOptions = useMemo(() => {
    const items = channelsQuery.data?.data?.items ?? []
    return items.map((channel: Channel) => ({
      value: String(channel.id),
      label: `#${channel.id} · ${channel.name}`,
    }))
  }, [channelsQuery.data])

  // Models configured on each channel (comma-separated `models` field), used to
  // power the keyword-searchable model picker so operators don't have to memorise
  // model names.
  const channelModelsMap = useMemo(() => {
    const map: Record<string, string[]> = {}
    for (const channel of channelsQuery.data?.data?.items ?? []) {
      const list = (channel.models ?? '')
        .split(',')
        .map((m) => m.trim())
        .filter(Boolean)
      if (list.length) map[String(channel.id)] = [...new Set(list)]
    }
    return map
  }, [channelsQuery.data])

  function validate(): boolean {
    const seen = new Set<string>()
    for (const row of draft.channels) {
      if (!row.channelId) {
        toast.error(t('Select a channel for every rule'))
        return false
      }
      if (seen.has(row.channelId)) {
        toast.error(t('The same channel cannot be added twice'))
        return false
      }
      seen.add(row.channelId)
      if (row.ratio.trim() !== '') {
        const ratio = Number(row.ratio)
        if (!Number.isFinite(ratio) || ratio < 0) {
          toast.error(t('Multiplier must be a non-negative number'))
          return false
        }
      }
      const names = new Set<string>()
      for (const rule of row.models) {
        const model = rule.model.trim()
        if (!model) {
          toast.error(t('Model name is required'))
          return false
        }
        if (names.has(model)) {
          toast.error(t('The same model cannot be added twice'))
          return false
        }
        names.add(model)
        const value = Number(rule.value)
        if (!Number.isFinite(value) || value < 0) {
          toast.error(t('Value must be a non-negative number'))
          return false
        }
      }
    }
    return true
  }

  const serialized = serialize(draft)
  const isDirty = serialized !== saved

  // 外部（其他管理员 / 后台同步）改变存储值时回填；有未保存编辑时不覆盖。
  useEffect(() => {
    const incoming = serialize(deserialize(defaultSetting))
    if (incoming === saved) return
    if (serialized !== saved) return // 本地有未保存编辑，保留用户草稿
    form.reset(deserialize(defaultSetting))
    // 基线推进放到微任务：避免在 effect 中同步 setState（React Compiler 规则），
    // 同时保证下一次渲染前 saved 已与新 props 对齐。
    queueMicrotask(() => setSaved(incoming))
    // serialized 随 form 变化，此处只应在 props 变化时触发。
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [defaultSetting])

  async function onSave() {
    if (!validate()) return
    await updateOption.mutateAsync({
      key: CHANNEL_PRICE_OPTION_KEY,
      value: serialized,
    })
    setSaved(serialized)
  }

  useAutoSave({
    revision: serialized,
    mode: 'explicit',
    save: onSave,
    enabled: isDirty,
  })

  function onReset() {
    form.reset(deserialize(defaultSetting))
  }

  return (
    <SettingsSection title={t('Channel Pricing')}>
      <SettingsPageFormActions
        onSave={onSave}
        onReset={onReset}
        isSaving={updateOption.isPending}
        isSaveDisabled={!isDirty}
        isResetDisabled={!isDirty}
        saveLabel='Save channel pricing'
      />
      <SettingsFormGrid>
        <SettingsFormGridItem span='full'>
          <Controller
            control={form.control}
            name='enabled'
            render={({ field }) => (
              <SettingsSwitchField
                controlId='channel-pricing-enabled'
                checked={field.value}
                onCheckedChange={field.onChange}
                label={t('Enabled')}
                // 整段功能的总开关也是一条配置项标题：与全站设置页统一 16/600，
                // 不再单独放大到 18px。
                description={t(
                  'Charge requests differently depending on which upstream channel served them.'
                )}
              />
            )}
          />
        </SettingsFormGridItem>

        {draft.channels.length === 0 ? (
          <SettingsFormGridItem span='full'>
            <p className='text-muted-foreground text-sm'>
              {t('No channel rule yet')}
            </p>
          </SettingsFormGridItem>
        ) : null}

        {fields.map((field, index) => {
          const row = draft.channels[index] ?? field
          return (
            <SettingsFormGridItem key={field.id} span='full'>
              <div className='bg-muted/20 space-y-3 rounded-lg border p-3'>
                <div className='flex flex-wrap items-end justify-between gap-3'>
                  <div className='flex min-w-0 flex-wrap items-end gap-3'>
                    {/* 用 `flex flex-col gap-1` 而不是 `space-y-1`：Base UI 的
                        Combobox 会在末尾渲染一个 `position: fixed` 的隐藏
                        input，Tailwind v4 的 `space-y-*` 是
                        `> :not(:last-child) { margin-bottom }`，这个隐藏节点
                        把下拉框挤成「非最后一个子元素」，于是多出一份 4px 下
                        边距 —— 三个控件在 `items-end` 里就差了 4px。
                        flex 的 `gap` 不作用于脱离文档流的子元素，正好没有这个问题。 */}
                    <div className='flex flex-col gap-1'>
                      <Label tier='field' className='text-muted-foreground'>
                        {t('Channel')}
                      </Label>
                      <Controller
                        control={form.control}
                        name={`channels.${index}.channelId`}
                        render={({ field: input }) => (
                          <Combobox
                            options={channelOptions}
                            value={input.value}
                            onValueChange={(value) =>
                              input.onChange(value ?? '')
                            }
                            disabled={channelsQuery.isLoading}
                            placeholder={t('Select a channel')}
                            // 与同一行的倍率输入框、启用开关同高
                            // （--ds-control-height-md）：InputGroup 会按内容撑出
                            // 2px，这里显式钉住高度。
                            className='h-(--ds-control-height-md) w-64'
                          />
                        )}
                      />
                    </div>
                    <div className='flex flex-col gap-1'>
                      <Label tier='field' className='text-muted-foreground'>
                        {t('Channel-wide multiplier')}
                      </Label>
                      <Controller
                        control={form.control}
                        name={`channels.${index}.ratio`}
                        render={({ field: input }) => (
                          <Input
                            {...input}
                            autoComplete='off'
                            className='h-(--ds-control-height-md) w-32'
                            inputMode='decimal'
                            placeholder='1'
                          />
                        )}
                      />
                    </div>
                    {/* 开关组按控件高度居中，不再靠 pb-1 目测微调。 */}
                    <div className='flex h-(--ds-control-height-md) items-center gap-2'>
                      <Controller
                        control={form.control}
                        name={`channels.${index}.enabled`}
                        render={({ field: input }) => (
                          <Switch
                            checked={input.value}
                            onCheckedChange={input.onChange}
                          />
                        )}
                      />
                      <Label tier='default'>{t('Enabled')}</Label>
                    </div>
                  </div>
                  <div className='flex items-center gap-2'>
                    <Button
                      type='button'
                      variant='ghost'
                      size='sm'
                      onClick={() => remove(index)}
                    >
                      <Trash2 data-icon='inline-start' />
                      <span>{t('Remove')}</span>
                    </Button>
                  </div>
                </div>
                <p className='text-muted-foreground text-sm'>
                  {t('Channel-wide multiplier hint')}
                </p>
                <ChannelModelsEditor
                  control={form.control}
                  rowId={row.id}
                  index={index}
                  channelId={row.channelId}
                  models={row.models}
                  channelModelsMap={channelModelsMap}
                  pickerRowId={pickerRowId}
                  setPickerRowId={setPickerRowId}
                />
              </div>
            </SettingsFormGridItem>
          )
        })}

        <SettingsFormGridItem span='full'>
          <Button
            type='button'
            variant='outline'
            size='sm'
            disabled={!draft.enabled}
            onClick={() => append(newChannelRow())}
          >
            <Plus data-icon='inline-start' />
            <span>{t('Add channel rule')}</span>
          </Button>
        </SettingsFormGridItem>
      </SettingsFormGrid>
    </SettingsSection>
  )
}

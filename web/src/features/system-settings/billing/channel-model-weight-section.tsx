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

export const CHANNEL_MODEL_WEIGHT_OPTION_KEY = 'ChannelModelWeight'

type ModelRuleDraft = {
  id: string
  model: string
  weight: string
  priority: string
}

type ChannelDraft = {
  id: string
  channelId: string
  enabled: boolean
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
  return { id: nextId(), channelId, enabled: true, models: [] }
}

function newModelRow(): ModelRuleDraft {
  return { id: nextId(), model: '', weight: '', priority: '' }
}

// ----------------------------------------------------------------------------
// Serialization
// ----------------------------------------------------------------------------

type SerializedRule = { weight: number; priority: number }
type SerializedChannel = Record<string, SerializedRule>
type SerializedSetting = {
  enabled: boolean
  channels: Record<string, SerializedChannel>
}

function serialize(draft: Draft): string {
  const channels: Record<string, SerializedChannel> = {}
  for (const row of draft.channels) {
    if (!row.channelId) continue
    const models: SerializedChannel = {}
    for (const rule of row.models) {
      const model = rule.model.trim()
      if (!model) continue
      const weight = Number(rule.weight)
      const priority = Number(rule.priority)
      if (!Number.isFinite(weight) || weight < 0) continue
      if (!Number.isFinite(priority) || !Number.isInteger(priority)) continue
      models[model] = { weight, priority }
    }
    channels[row.channelId] = models
  }
  return JSON.stringify({ enabled: draft.enabled, channels })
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
  for (const [channelId, models] of Object.entries(parsed.channels ?? {})) {
    const rules: ModelRuleDraft[] = []
    for (const [model, rule] of Object.entries(models ?? {})) {
      rules.push({
        id: nextId(),
        model,
        weight: String(rule.weight ?? ''),
        priority: String(rule.priority ?? ''),
      })
    }
    channels.push({
      id: nextId(),
      channelId,
      enabled: true,
      models: rules,
    })
  }
  return { enabled: parsed.enabled === true, channels }
}

// ----------------------------------------------------------------------------
// Model picker (keyword-searchable multi-select)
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
 * A channel's per-model rules. Kept as a child component so the nested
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
          models={channelModelsMap[channelId] ?? []}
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
          const modelOptions = (channelModelsMap[channelId] ?? []).map((m) => ({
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
                name={`channels.${index}.models.${ruleIndex}.weight`}
                render={({ field: input }) => (
                  <Input
                    {...input}
                    autoComplete='off'
                    className='w-24'
                    inputMode='decimal'
                    placeholder={t('Weight')}
                  />
                )}
              />
              <Controller
                control={control}
                name={`channels.${index}.models.${ruleIndex}.priority`}
                render={({ field: input }) => (
                  <Input
                    {...input}
                    autoComplete='off'
                    className='w-24'
                    inputMode='decimal'
                    placeholder={t('Priority')}
                    aria-label={`${t('Priority')} - ${model.model || ''}`}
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
      <Button
        type='button'
        variant='ghost'
        size='sm'
        onClick={() => append(newModelRow())}
      >
        <Plus data-icon='inline-start' />
        <span>{t('Add model rule')}</span>
      </Button>
      <p className='text-muted-foreground text-sm'>
        {t('Per-model weight & priority hint')}
      </p>
    </SettingsControlChildren>
  )
}

// ----------------------------------------------------------------------------
// Component
// ----------------------------------------------------------------------------

/**
 * Per-(channel, model) routing weights and priorities (需求: 每渠道下每个大模型单独权重/优先级).
 *
 * Lets an operator set a traffic weight and a priority tier for individual
 * models coming from a given channel. The relay reads these on top of the
 * channel-level values; unset fields fall back to the channel-level Weight /
 * Priority. Entries are folded into the candidate selection in
 * model/channel_cache.go and the persisted abilities table.
 */
export function ChannelModelWeightSection({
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
    queryKey: ['channels', 'channel-model-weight-picker'],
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
        const weight = Number(rule.weight)
        if (!Number.isFinite(weight) || weight < 0) {
          toast.error(t('Weight must be a non-negative integer'))
          return false
        }
        const priority = Number(rule.priority)
        if (!Number.isFinite(priority) || !Number.isInteger(priority)) {
          toast.error(t('Priority must be an integer'))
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
    if (serialized !== saved) return
    form.reset(deserialize(defaultSetting))
    // 基线推进放到微任务，避免在 effect 中同步 setState（React Compiler 规则）。
    queueMicrotask(() => setSaved(incoming))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [defaultSetting])

  async function onSave() {
    if (!validate()) return
    await updateOption.mutateAsync({
      key: CHANNEL_MODEL_WEIGHT_OPTION_KEY,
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
    <SettingsSection title={t('Channel Model Weight')}>
      <SettingsPageFormActions
        onSave={onSave}
        onReset={onReset}
        isSaving={updateOption.isPending}
        isSaveDisabled={!isDirty}
        isResetDisabled={!isDirty}
        saveLabel='Save channel model weight'
      />
      <SettingsFormGrid>
        <SettingsFormGridItem span='full'>
          <Controller
            control={form.control}
            name='enabled'
            render={({ field }) => (
              <SettingsSwitchField
                controlId='channel-model-weight-enabled'
                checked={field.value}
                onCheckedChange={field.onChange}
                label={t('Enabled')}
                description={t(
                  'Route models per (channel, model) instead of using the channel-level weight / priority for every model.'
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
                    <div className='space-y-1'>
                      <Label tier='default' className='text-muted-foreground'>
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
                            className='w-64'
                          />
                        )}
                      />
                    </div>
                    <div className='flex items-center gap-2 pb-1'>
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

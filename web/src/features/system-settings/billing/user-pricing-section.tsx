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
import { useEffect, useState } from 'react'
import { Controller, useFieldArray, useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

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
import { Plus, Trash2 } from '@/components/ui/hugeicon-adapter'
import { Input } from '@/components/ui/input'
import { getCurrencyDisplay } from '@/lib/currency'

import {
  SettingsFormGrid,
  SettingsFormGridItem,
  SettingsSwitchField,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useAutoSave } from '../hooks/use-auto-save'
import { useUpdateOption } from '../hooks/use-update-option'

export const USER_PRICE_OPTION_KEY = 'UserPriceSetting'

type TierDraft = {
  id: string
  min: string
  max: string
  ratio: string
  label: string
}

type Draft = {
  enabled: boolean
  tiers: TierDraft[]
}

let rowSeq = 0
const nextId = () => `tier-${Date.now()}-${rowSeq++}`

function newTier(min = ''): TierDraft {
  return { id: nextId(), min, max: '', ratio: '1', label: '' }
}

type SerializedTier = {
  min_amount: number
  max_amount: number | null
  ratio: number
  label?: string
}

type SerializedSetting = {
  enabled: boolean
  tiers: SerializedTier[]
}

function serialize(draft: Draft): string {
  const tiers: SerializedTier[] = []
  for (const tier of draft.tiers) {
    const min = Number(tier.min)
    if (!Number.isFinite(min) || min < 0) continue
    const ratio = Number(tier.ratio)
    if (!Number.isFinite(ratio) || ratio < 0) continue
    const max = tier.max.trim() === '' ? null : Number(tier.max)
    if (max !== null && (!Number.isFinite(max) || max < 0)) continue
    const entry: SerializedTier = {
      min_amount: min,
      max_amount: max,
      ratio,
    }
    const label = tier.label.trim()
    if (label) entry.label = label
    tiers.push(entry)
  }
  return JSON.stringify({ enabled: draft.enabled, tiers })
}

function deserialize(raw: string): Draft {
  if (!raw || !raw.trim()) return { enabled: false, tiers: [] }
  let parsed: SerializedSetting
  try {
    parsed = JSON.parse(raw) as SerializedSetting
  } catch {
    return { enabled: false, tiers: [] }
  }
  const tiers = (parsed.tiers ?? []).map((tier) => ({
    id: nextId(),
    min: String(tier.min_amount ?? 0),
    max:
      tier.max_amount === null || tier.max_amount === undefined
        ? ''
        : String(tier.max_amount),
    ratio: String(tier.ratio ?? 1),
    label: tier.label ?? '',
  }))
  return { enabled: parsed.enabled === true, tiers }
}

/**
 * Per-user monthly-tier pricing (需求3).
 *
 * Each tier maps a monthly consumption range to a multiplier that is folded
 * into the group ratio when billing, so heavy users can be charged a lower
 * (or higher) effective rate. Ranges are half-open: min <= spend < max, and an
 * empty upper bound means "no upper limit".
 *
 * 表单状态由标准 RHF 管理：useForm + useFieldArray + Controller + useWatch。
 */
export function UserPricingSection({
  defaultSetting,
}: {
  defaultSetting: string
}) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const { meta } = getCurrencyDisplay()
  // Billing thresholds are always stored/compared in USD; when the display
  // currency is TOKENS we still label the field in USD so the operator knows
  // what the number means.
  let currencyUnit: string
  if (meta.kind === 'tokens') {
    currencyUnit = 'USD'
  } else if (meta.kind === 'currency') {
    currencyUnit = meta.currencyCode
  } else {
    currencyUnit = meta.symbol
  }

  const [saved, setSaved] = useState(() =>
    serialize(deserialize(defaultSetting))
  )
  const form = useForm<Draft>({
    defaultValues: deserialize(defaultSetting),
  })
  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'tiers',
  })
  const draft = useWatch({ control: form.control }) as Draft

  function validate(): boolean {
    for (const tier of draft.tiers) {
      const min = Number(tier.min)
      if (!Number.isFinite(min) || min < 0) {
        toast.error(t('Monthly spend must be a non-negative number'))
        return false
      }
      const ratio = Number(tier.ratio)
      if (!Number.isFinite(ratio) || ratio < 0) {
        toast.error(t('Multiplier must be a non-negative number'))
        return false
      }
      if (tier.max.trim() !== '') {
        const max = Number(tier.max)
        if (!Number.isFinite(max) || max < 0) {
          toast.error(t('Monthly spend must be a non-negative number'))
          return false
        }
        if (max <= min) {
          toast.error(t('The upper bound must be greater than the lower bound'))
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
      key: USER_PRICE_OPTION_KEY,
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
    <SettingsSection title={t('User Pricing')}>
      <SettingsPageFormActions
        onSave={onSave}
        onReset={onReset}
        isSaving={updateOption.isPending}
        isResetDisabled={!isDirty}
        saveLabel='Save user pricing'
      />
      <SettingsFormGrid>
        <SettingsFormGridItem span='full'>
          <Controller
            control={form.control}
            name='enabled'
            render={({ field }) => (
              <SettingsSwitchField
                controlId='user-pricing-enabled'
                checked={field.value}
                onCheckedChange={field.onChange}
                label={t('Enabled')}
                // 整段功能的总开关也是一条配置项标题：与全站设置页统一 16/600，
                // 不再单独放大到 18px。
                description={t(
                  'Give users a different rate depending on how much they spent this month.'
                )}
              />
            )}
          />
        </SettingsFormGridItem>

        <SettingsFormGridItem span='full'>
          <div className='bg-muted/20 space-y-3 rounded-lg border p-3'>
            <div className='text-muted-foreground grid grid-cols-[1fr_1fr_1fr_1.2fr_auto] items-center gap-2 text-sm'>
              <span>
                {t('Monthly spend from')} ({currencyUnit})
              </span>
              <span>
                {t('Monthly spend to')} ({currencyUnit})
              </span>
              <span>{t('Multiplier')}</span>
              <span>{t('Description')}</span>
              <span />
            </div>
            {fields.map((field, index) => (
              <div
                key={field.id}
                className='grid grid-cols-[1fr_1fr_1fr_1.2fr_auto] items-center gap-2'
              >
                <Controller
                  control={form.control}
                  name={`tiers.${index}.min`}
                  render={({ field: input }) => (
                    <Input
                      {...input}
                      autoComplete='off'
                      inputMode='decimal'
                      placeholder='0'
                    />
                  )}
                />
                <Controller
                  control={form.control}
                  name={`tiers.${index}.max`}
                  render={({ field: input }) => (
                    <Input
                      {...input}
                      autoComplete='off'
                      inputMode='decimal'
                      placeholder={t('No upper limit')}
                    />
                  )}
                />
                <Controller
                  control={form.control}
                  name={`tiers.${index}.ratio`}
                  render={({ field: input }) => (
                    <Input
                      {...input}
                      autoComplete='off'
                      inputMode='decimal'
                      placeholder='1'
                    />
                  )}
                />
                <Controller
                  control={form.control}
                  name={`tiers.${index}.label`}
                  render={({ field: input }) => (
                    <Input
                      {...input}
                      autoComplete='off'
                      placeholder={t('Description')}
                    />
                  )}
                />
                <Button
                  type='button'
                  variant='ghost'
                  size='icon'
                  aria-label={t('Remove')}
                  onClick={() => remove(index)}
                >
                  <Trash2 />
                </Button>
              </div>
            ))}
            <Button
              type='button'
              variant='outline'
              size='sm'
              disabled={!draft.enabled}
              onClick={() => append(newTier())}
            >
              <Plus data-icon='inline-start' />
              <span>{t('Add tier')}</span>
            </Button>
            <p className='text-muted-foreground text-sm'>
              {t('Monthly spend hint')}
            </p>
            <p className='text-muted-foreground text-sm'>
              {t('Monthly spend unit hint', { unit: currencyUnit })}
            </p>
          </div>
        </SettingsFormGridItem>
      </SettingsFormGrid>
    </SettingsSection>
  )
}

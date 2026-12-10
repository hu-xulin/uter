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
import { memo, useCallback, useEffect, useMemo, useState } from 'react'
import { Controller, useFieldArray, useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { StaticDataTable } from '@/components/data-table'
import { JsonCodeEditor } from '@/components/json-code-editor'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Field, FieldError } from '@/components/ui/field'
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
  Code2,
  Copy,
  Eye,
  Plus,
  Trash2,
} from '@/components/ui/hugeicon-adapter'
import { Input } from '@/components/ui/input'

import { useAutoSave } from '../hooks/use-auto-save'
import { useUpdateOption } from '../hooks/use-update-option'

const OPTION_KEY = 'tool_price_setting.prices'

const DEFAULT_PRICES: Record<string, number> = {
  web_search: 10.0,
  web_search_preview: 10.0,
  'web_search_preview:gpt-4o*': 25.0,
  'web_search_preview:gpt-4.1*': 25.0,
  'web_search_preview:gpt-4o-mini*': 25.0,
  'web_search_preview:gpt-4.1-mini*': 25.0,
  file_search: 2.5,
  google_search: 14.0,
  'google_search:gemini-2.5*': 0.0,
  'google_search:gemini-2.0*': 0.0,
  'google_search:gemini-1.5*': 0.0,
  'google_search_grounded_prompt:gemini-2.5*': 35.0,
  'google_search_grounded_prompt:gemini-2.0*': 35.0,
  'google_search_grounded_prompt:gemini-1.5*': 35.0,
  image_generation: 150.0,
  search_std: 10.0,
  search_pro: 30.0,
  search_pro_sogou: 50.0,
  search_pro_quark: 50.0,
  search_strategy_turbo: 3.0,
  search_strategy_max: 4.0,
  search_strategy_agent: 4.0,
  search_strategy_agent_max: 4.0,
  bing_web_search: 14.0,
  'web_search:grok*': 5.0,
  x_search_posts: 5.0,
  x_search_profiles: 10.0,
  deepseek_search: 0.75,
  deepseek_fetch: 0.75,
}

type ToolPriceRow = {
  id: number
  key: string
  price: string
}

type Draft = {
  rows: ToolPriceRow[]
}

function parseToolPrice(value: string): number | null {
  if (value.trim() === '') return null
  const price = Number(value)
  if (!Number.isFinite(price) || price < 0) return null
  return price
}

function rowsToObject(rows: ToolPriceRow[]): Record<string, number> {
  const prices: Record<string, number> = {}
  for (const row of rows) {
    const k = row.key.trim()
    if (!k) continue
    const price = parseToolPrice(row.price)
    if (price === null) continue
    prices[k] = price
  }
  return prices
}

function serializeRows(rows: ToolPriceRow[]): string {
  return JSON.stringify(rowsToObject(rows))
}

function objectToRows(prices: Record<string, number>): ToolPriceRow[] {
  return Object.entries(prices).map(([key, price], index) => ({
    id: index + 1,
    key,
    price: String(price),
  }))
}

function parseInitialPrices(
  rawValue: string | undefined
): Record<string, number> {
  if (!rawValue) return { ...DEFAULT_PRICES }
  try {
    const parsed = JSON.parse(rawValue) as unknown
    if (
      parsed &&
      typeof parsed === 'object' &&
      !Array.isArray(parsed) &&
      Object.keys(parsed as object).length > 0
    ) {
      const validPrices: Record<string, number> = {}
      for (const [key, value] of Object.entries(parsed)) {
        if (typeof value === 'number' && Number.isFinite(value) && value >= 0) {
          validPrices[key] = value
        }
      }
      // Merge defaults first so newly introduced tools appear for old stored
      // configs, while explicit stored values (including 0) still win.
      return {
        ...DEFAULT_PRICES,
        ...validPrices,
      }
    }
  } catch {
    // fall through to defaults
  }
  return { ...DEFAULT_PRICES }
}

type ToolPriceSettingsProps = {
  defaultValue: string
}

export const ToolPriceSettings = memo(function ToolPriceSettings({
  defaultValue,
}: ToolPriceSettingsProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const [editMode, setEditMode] = useState<'visual' | 'json'>('visual')
  const [jsonText, setJsonText] = useState('')
  const [jsonError, setJsonError] = useState('')
  const [nextRowId, setNextRowId] = useState(1)

  // 草稿由标准 RHF 管理；基线用 state 保存 serialized，不写 ref。
  const [saved, setSaved] = useState(() =>
    serializeRows(objectToRows(parseInitialPrices(defaultValue)))
  )
  const form = useForm<Draft>({
    defaultValues: { rows: objectToRows(parseInitialPrices(defaultValue)) },
  })
  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'rows',
  })
  const draft = useWatch({ control: form.control }) as Draft
  const rows = draft.rows
  const serialized = useMemo(() => serializeRows(rows), [rows])
  const isDirty = serialized !== saved
  const invalidRowIndexes = useMemo(
    () =>
      new Set(
        rows
          .map((row, index) =>
            parseToolPrice(row.price) === null ? index : -1
          )
          .filter((index) => index >= 0)
      ),
    [rows]
  )

  useEffect(() => {
    const prices = parseInitialPrices(defaultValue)
    const initialRows = objectToRows(prices)
    form.reset({ rows: initialRows })
    setJsonText(JSON.stringify(prices, null, 2))
    setJsonError('')
    setNextRowId(initialRows.length + 1)
    setSaved(serializeRows(initialRows))
  }, [defaultValue, form])

  // 可视化表格的每次编辑都同步回 JSON 编辑器载体，并清除 JSON 解析错误。
  const syncJsonFromForm = useCallback(() => {
    setJsonText(JSON.stringify(rowsToObject(form.getValues('rows')), null, 2))
    setJsonError('')
  }, [form])

  // JSON 编辑器是本地 state 驱动的编辑模式载体；解析成功才 reset 进表单。
  const applyJsonText = useCallback(
    (text: string) => {
      setJsonText(text)
      try {
        const parsed = JSON.parse(text) as unknown
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          setJsonError(t('JSON must be an object'))
          return
        }
        const prices: Record<string, number> = {}
        for (const [key, value] of Object.entries(parsed)) {
          if (
            typeof value !== 'number' ||
            !Number.isFinite(value) ||
            value < 0
          ) {
            setJsonError(t('Please enter a valid number'))
            return
          }
          prices[key] = value
        }
        const nextRows = objectToRows(prices)
        form.reset({ rows: nextRows })
        setNextRowId(nextRows.length + 1)
        setJsonError('')
      } catch (error) {
        setJsonError(error instanceof Error ? error.message : t('Invalid JSON'))
      }
    },
    [form, t]
  )

  const addRow = useCallback(() => {
    append({ id: nextRowId, key: '', price: '0' })
    setNextRowId((prev) => prev + 1)
    syncJsonFromForm()
  }, [append, nextRowId, syncJsonFromForm])

  const removeRow = useCallback(
    (index: number) => {
      remove(index)
      syncJsonFromForm()
    },
    [remove, syncJsonFromForm]
  )

  const resetToDefault = useCallback(() => {
    const initialRows = objectToRows(DEFAULT_PRICES)
    form.reset({ rows: initialRows })
    setJsonText(JSON.stringify(DEFAULT_PRICES, null, 2))
    setJsonError('')
    setNextRowId(initialRows.length + 1)
  }, [form])

  const handleCopyJson = useCallback(async () => {
    try {
      await navigator.clipboard.writeText(jsonText)
      toast.success(t('Copied to clipboard'))
    } catch {
      toast.error(t('Failed to copy'))
    }
  }, [jsonText, t])

  const handleSave = useCallback(async () => {
    if (invalidRowIndexes.size > 0) {
      toast.error(t('Please enter a valid number'))
      return
    }
    if (editMode === 'json' && jsonError) {
      toast.error(t('Please fix JSON errors before saving'))
      return
    }
    await updateOption.mutateAsync({
      key: OPTION_KEY,
      value: serialized,
    })
    if (isDirty) setSaved(serialized)
  }, [
    editMode,
    invalidRowIndexes.size,
    isDirty,
    jsonError,
    serialized,
    t,
    updateOption,
  ])

  useAutoSave({
    revision: `${editMode}:${jsonError}:${serialized}`,
    save: handleSave,
  })

  const toggleEditMode = useCallback(() => {
    if (editMode === 'json') {
      applyJsonText(jsonText)
    }
    setEditMode((prev) => (prev === 'visual' ? 'json' : 'visual'))
  }, [applyJsonText, editMode, jsonText])

  return (
    <div className='space-y-4'>
      <Alert>
        <AlertDescription className='space-y-1 text-sm'>
          <div>
            {t(
              'Configure per-tool unit prices ($/1K calls). Per-request models do not incur additional tool fees.'
            )}
          </div>
          <div>
            <span className='font-medium'>{t('Format')}:</span>{' '}
            <code className='text-mono-base bg-muted rounded px-1 py-0.5 font-mono'>
              web_search_preview
            </code>{' '}
            {t('is the default price; ')}
            <code className='text-mono-base bg-muted rounded px-1 py-0.5 font-mono'>
              web_search_preview:gpt-4o*
            </code>{' '}
            {t('overrides for matching model prefix.')}
          </div>
        </AlertDescription>
      </Alert>

      <div className='flex flex-wrap items-center justify-between gap-2'>
        <div className='flex flex-wrap items-center gap-2'>
          {editMode === 'visual' ? (
            <>
              <Button variant='outline' size='sm' onClick={addRow}>
                <Plus className='h-4.5 w-4.5' />
                {t('Add')}
              </Button>
              <Button variant='ghost' size='sm' onClick={resetToDefault}>
                {t('Restore defaults')}
              </Button>
            </>
          ) : (
            <>
              <Button variant='ghost' size='sm' onClick={handleCopyJson}>
                <Copy className='h-4.5 w-4.5' />
                {t('Copy')}
              </Button>
              <Button variant='ghost' size='sm' onClick={resetToDefault}>
                {t('Restore defaults')}
              </Button>
            </>
          )}
        </div>
        <Button variant='outline' size='sm' onClick={toggleEditMode}>
          {editMode === 'visual' ? (
            <>
              <Code2 className='h-4.5 w-4.5' />
              {t('Switch to JSON')}
            </>
          ) : (
            <>
              <Eye className='h-4.5 w-4.5' />
              {t('Switch to Visual')}
            </>
          )}
        </Button>
      </div>

      {editMode === 'visual' ? (
        <StaticDataTable
          data={rows}
          getRowKey={(_row, index) => fields[index]?.id ?? index}
          emptyClassName='text-muted-foreground py-8'
          emptyContent={t('No tools configured')}
          columns={[
            {
              id: 'tool',
              header: t('Tool identifier'),
              cell: (_row, index) => (
                <Controller
                  control={form.control}
                  name={`rows.${index}.key`}
                  render={({ field }) => (
                    <Input
                      {...field}
                      autoComplete='off'
                      placeholder='web_search_preview:gpt-4o*'
                      // 工具标识是机器可读的键（`web_search_preview:gpt-4o*`）：
                      // 等宽后 `_` 与 `:` 位置稳定，多个近似键才能逐字对上。
                      mono
                      onChange={(event) => {
                        field.onChange(event)
                        syncJsonFromForm()
                      }}
                    />
                  )}
                />
              ),
            },
            {
              id: 'price',
              header: t('Price ($/1K calls)'),
              className: 'w-[200px]',
              cell: (row, index) => {
                const isInvalid = invalidRowIndexes.has(index)
                return (
                  <Controller
                    control={form.control}
                    name={`rows.${index}.price`}
                    render={({ field }) => (
                      <Field data-invalid={isInvalid}>
                        <Input
                          {...field}
                          autoComplete='off'
                          type='number'
                          min={0}
                          step={0.0001}
                          aria-invalid={isInvalid}
                          aria-label={`${t('Price ($/1K calls)')}: ${row.key || t('Tool identifier')}`}
                          onChange={(event) => {
                            field.onChange(event)
                            syncJsonFromForm()
                          }}
                        />
                        {isInvalid ? (
                          <FieldError>
                            {t('Please enter a valid number')}
                          </FieldError>
                        ) : null}
                      </Field>
                    )}
                  />
                )
              },
            },
            {
              id: 'actions',
              header: t('Actions'),
              className: 'text-right',
              cellClassName: 'text-right',
              cell: (_row, index) => (
                <Button
                  variant='ghost'
                  size='icon'
                  onClick={() => removeRow(index)}
                  aria-label={t('Delete')}
                >
                  <Trash2 className='text-destructive h-4.5 w-4.5' />
                </Button>
              ),
            },
          ]}
        />
      ) : (
        <div className='space-y-2'>
          <JsonCodeEditor
            value={jsonText}
            onChange={applyJsonText}
            heightClassName='h-72 min-h-72 max-h-72'
            aria-invalid={Boolean(jsonError)}
          />
          {jsonError && <p className='text-destructive text-sm'>{jsonError}</p>}
        </div>
      )}

      <div className='flex justify-end'>
        <Button
          onClick={handleSave}
          disabled={
            updateOption.isPending ||
            invalidRowIndexes.size > 0 ||
            (editMode === 'json' && !!jsonError)
          }
        >
          {t('Save tool prices')}
        </Button>
      </div>
    </div>
  )
})

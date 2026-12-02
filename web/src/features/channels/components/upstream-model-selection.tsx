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
import { ArrowRightLeft, ChevronDown, Info } from 'lucide-react'
import { useEffect, useId, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'

import {
  PRICE_ANOMALY_CHANNEL_UNAVAILABLE,
  PRICE_ANOMALY_OFFICIAL_UNAVAILABLE,
  categorizeModelsBySection,
  categorizeModelsWithRedirect,
  collectModelAnnotations,
  isModelAnnotated,
  type ModelAnnotations,
  type ModelSectionGroup,
  normalizeModelName,
  selectableModels,
} from '../lib'

// 模型列表固定展示约 10 行，其余内容在列表内滚动，避免一次展开几十个
// 模型把抽屉整体撑长、需要多次滚动页面才能看到底部。
const MODEL_LIST_SCROLL_CLASS =
  'max-h-[17.5rem] space-y-2 overflow-y-auto overscroll-contain'

type ModelCategoryProps = {
  name: string
  models: string[]
  selected: string[]
  redirectOnly: Set<string>
  onChange: (models: string[]) => void
  onRedirectModel?: (model: string) => void
  aliases?: Record<string, string>
  priceAnomalies?: Record<string, string[]>
  /** 请求模型 -> 上游实际返回模型，来自真实计费流量的 response_model 证据。 */
  substitutedModels?: Record<string, string>
  /** 三类标注（被替换/无官方价/无渠道价）的统一视图，标注模型只允许取消勾选。 */
  annotations?: ModelAnnotations
}

function ModelCategory(props: ModelCategoryProps) {
  const { t } = useTranslation()
  const categoryName = props.name === 'Other' ? t('Other') : props.name
  const id = useId()
  const selected = new Set(props.selected)
  // 三类标注模型（被替换/无官方价/无渠道价）恒禁选：既不能被新勾选，也不能
  // 保持选中。上层 UpstreamModelSelection 会在渲染时把已选中的标注模型剔除，
  // 这里再做一层防御，确保任何入口都不会让标注模型进入选中集合。
  const selectable = props.annotations
    ? selectableModels(props.models, props.annotations)
    : props.models
  const selectedCount = selectable.filter((model) =>
    selected.has(model)
  ).length
  const allSelected =
    selectable.length > 0 && selectable.every((model) => selected.has(model))

  return (
    <Collapsible defaultOpen className='@container rounded-lg border'>
      <div className='flex items-center gap-3 px-3'>
        <Checkbox
          aria-label={t('Select all models in {{category}}', {
            category: categoryName,
          })}
          checked={allSelected}
          indeterminate={selectedCount > 0 && !allSelected}
          onCheckedChange={(checked) => {
            if (checked) {
              props.onChange([...new Set([...props.selected, ...selectable])])
            } else {
              props.onChange(
                props.selected.filter((model) => !props.models.includes(model))
              )
            }
          }}
        />
        <CollapsibleTrigger
          render={
            <Button
              type='button'
              variant='ghost'
              className='min-w-0 flex-1 justify-between px-0 hover:bg-transparent aria-expanded:bg-transparent dark:hover:bg-transparent'
            />
          }
        >
          <span className='truncate'>
            {categoryName} ({props.models.length})
          </span>
          <span className='text-muted-foreground ml-auto text-xs'>
            {selectedCount} / {props.models.length}
          </span>
          <ChevronDown className='size-4.5' aria-hidden='true' />
        </CollapsibleTrigger>
      </div>
      <CollapsibleContent className='border-t px-3 py-2'>
        <div className='grid gap-2 @lg:grid-cols-2'>
          {props.models.map((model) => {
            // 标注模型恒禁选：不允许新勾选，也不允许保持选中。
            const annotationLocked =
              !!props.annotations && isModelAnnotated(model, props.annotations)
            return (
            <div key={model} className='flex min-w-0 items-start gap-2'>
              <Checkbox
                id={`${id}-${model}`}
                className='mt-0.5 shrink-0'
                checked={selected.has(model)}
                disabled={annotationLocked}
                onCheckedChange={(checked) =>
                  props.onChange(
                    checked
                      ? [...props.selected, model]
                      : props.selected.filter((item) => item !== model)
                  )
                }
              />
              <Label
                htmlFor={`${id}-${model}`}
                className={`min-w-0 text-sm font-normal break-all ${
                  annotationLocked ? 'cursor-not-allowed opacity-60' : 'cursor-pointer'
                }`}
              >
                {model}
              </Label>
              {props.aliases?.[model] && (
                <Badge
                  variant='outline'
                  aria-label={t('Published as {{model}}', {
                    model: props.aliases[model],
                  })}
                  title={t('Published as {{model}}', {
                    model: props.aliases[model],
                  })}
                  className='max-w-40 shrink-0 truncate font-normal'
                >
                  {props.aliases[model]}
                </Badge>
              )}
              {(props.priceAnomalies?.[normalizeModelName(model)] ?? []).map(
                (code) => {
                  let label = ''
                  if (code === PRICE_ANOMALY_OFFICIAL_UNAVAILABLE) {
                    label = t('No official price (confirmed)')
                  } else if (code === PRICE_ANOMALY_CHANNEL_UNAVAILABLE) {
                    label = t('No channel price (confirmed)')
                  }
                  if (!label) return null
                  return (
                    <Badge
                      key={code}
                      variant='outline'
                      aria-label={label}
                      title={label}
                      className='max-w-40 shrink-0 truncate font-normal'
                    >
                      {label}
                    </Badge>
                  )
                }
              )}
              {props.substitutedModels?.[normalizeModelName(model)] && (
                <Tooltip>
                  <TooltipTrigger
                    render={
                      <Badge
                        variant='outline'
                        aria-label={t('Upstream returned {{model}}', {
                          model:
                            props.substitutedModels[normalizeModelName(model)],
                        })}
                        className='max-w-40 shrink-0 truncate font-normal'
                      >
                        {t('Substituted')}
                      </Badge>
                    }
                  />
                  <TooltipContent>
                    {t('Upstream returned {{model}}', {
                      model: props.substitutedModels[model],
                    })}
                  </TooltipContent>
                </Tooltip>
              )}
              {props.redirectOnly.has(normalizeModelName(model)) && (
                <Tooltip>
                  <TooltipTrigger
                    render={<Info className='text-warning size-4 shrink-0' />}
                  />
                  <TooltipContent>
                    {t('From model redirect, not yet added to models list')}
                  </TooltipContent>
                </Tooltip>
              )}
              {props.onRedirectModel && (
                <Button
                  type='button'
                  variant='ghost'
                  size='icon-xs'
                  className='text-muted-foreground hover:text-foreground -my-1 ml-auto shrink-0'
                  aria-label={t('Redirect {{model}}', { model })}
                  title={t('Set up redirect')}
                  onClick={() => props.onRedirectModel?.(model)}
                >
                  <ArrowRightLeft aria-hidden='true' />
                </Button>
              )}
            </div>
            )
          })}
        </div>
      </CollapsibleContent>
    </Collapsible>
  )
}

type ModelGroupsProps = {
  models: string[]
  selected: string[]
  redirectOnly: Set<string>
  onChange: (models: string[]) => void
  onRedirectModel?: (model: string) => void
  aliases?: Record<string, string>
  priceAnomalies?: Record<string, string[]>
  providerByModel?: Record<string, string>
  substitutedModels?: Record<string, string>
  annotations?: ModelAnnotations
}

function ModelGroups(props: ModelGroupsProps) {
  const groups = categorizeModelsBySection(props.models, props.providerByModel)
  const hasSections = groups.some((group) => group.secondary)

  if (!hasSections) {
    return groups.map((group) => (
      <ModelCategory
        key={group.primary}
        name={group.primary}
        models={group.models}
        selected={props.selected}
        redirectOnly={props.redirectOnly}
        onChange={props.onChange}
        onRedirectModel={props.onRedirectModel}
        aliases={props.aliases}
        priceAnomalies={props.priceAnomalies}
        substitutedModels={props.substitutedModels}
        annotations={props.annotations}
      />
    ))
  }

  const primaryGroups = new Map<string, ModelSectionGroup[]>()
  for (const group of groups) {
    const children = primaryGroups.get(group.primary) ?? []
    children.push(group)
    primaryGroups.set(group.primary, children)
  }

  return [...primaryGroups.entries()].map(([primary, children]) => (
    <div key={primary} className='space-y-2'>
      <div className='text-muted-foreground px-1 font-medium'>{primary}</div>
      <div className='border-border ml-1 space-y-2 border-l pl-3'>
        {children.map((group) => (
          <ModelCategory
            key={`${group.primary}/${group.secondary ?? ''}`}
            name={group.secondary ?? group.primary}
            models={group.models}
            selected={props.selected}
            redirectOnly={props.redirectOnly}
            onChange={props.onChange}
            onRedirectModel={props.onRedirectModel}
            aliases={props.aliases}
            priceAnomalies={props.priceAnomalies}
            substitutedModels={props.substitutedModels}
            annotations={props.annotations}
          />
        ))}
      </div>
    </div>
  ))
}

type ChangeTab = 'new' | 'existing' | 'removed'

type UpstreamModelSelectionProps = {
  models: string[]
  selected: string[]
  onChange: (models: string[]) => void
  existingModels: string[]
  redirectModels?: string[]
  redirectSourceModels?: string[]
  showChanges?: boolean
  summaryText?: string
  /** Renders a per-model action that starts a redirect for that model. */
  onRedirectModel?: (model: string) => void
  /** Upstream model name to the request name it is published under. */
  aliases?: Record<string, string>
  /** Confirmed price absences by normalized model name. */
  priceAnomalies?: Record<string, string[]>
  /** Upstream model family from the catalog, keyed by normalized model name. */
  providerByModel?: Record<string, string>
  /** Request model -> returned upstream model, from charge logs or explicit probe. */
  substitutedModels?: Record<string, string>
}

export function UpstreamModelSelection(props: UpstreamModelSelectionProps) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const substitutionMap = useMemo(() => {
    const result: Record<string, string> = {}
    for (const [requested, returned] of Object.entries(
      props.substitutedModels ?? {}
    )) {
      const key = normalizeModelName(requested)
      if (key && returned) result[key] = returned
    }
    return result
  }, [props.substitutedModels])
  const annotations = useMemo(
    () => collectModelAnnotations(props.priceAnomalies, substitutionMap),
    [props.priceAnomalies, substitutionMap]
  )
  // 标准：带任一标注（被替换/无官方价/无渠道价）的模型必须自动取消选中。
  // 这里计算净化后的选中集合供展示与计数；并通过 effect 把剔除结果上报给
  // 受控父组件，使标注模型真正从选中集合移除（而非仅视觉隐藏）。effect 幂等：
  // 剔除后 props.selected 不再含标注模型，不会再次触发。
  const effectiveSelected = useMemo(
    () => selectableModels(props.selected, annotations),
    [props.selected, annotations]
  )
  useEffect(() => {
    if (effectiveSelected.length === props.selected.length) return
    props.onChange(effectiveSelected)
  }, [effectiveSelected, props.selected, props.onChange])
  // Keep models seen in this picker session available even after deselection.
  const [candidateModels, setCandidateModels] = useState(effectiveSelected)
  const candidateSet = new Set(candidateModels)
  if (effectiveSelected.some((model) => !candidateSet.has(model))) {
    setCandidateModels([...new Set([...candidateModels, ...effectiveSelected])])
  }
  const categorized = useMemo(() => {
    const classification = categorizeModelsWithRedirect(
      props.existingModels,
      props.redirectModels ?? []
    )
    const models = [
      ...new Set(props.models.map(normalizeModelName).filter(Boolean)),
    ]
    const modelSet = new Set(models)
    const sourceSet = new Set(
      (props.redirectSourceModels ?? []).map(normalizeModelName)
    )
    const keyword = search.toLowerCase().trim()
    const filtered = models.filter((model) =>
      model.toLowerCase().includes(keyword)
    )
    const existing = filtered.filter((model) =>
      classification.classificationSet.has(model)
    )
    const added = filtered.filter(
      (model) => !classification.classificationSet.has(model)
    )
    const removed = [
      ...new Set(candidateModels.map(normalizeModelName).filter(Boolean)),
    ].filter(
      (model) =>
        !modelSet.has(model) &&
        !sourceSet.has(model) &&
        model.toLowerCase().includes(keyword)
    )
    return {
      // `models` is the normalized, de-duplicated full set and is NOT affected
      // by the search keyword — it backs the global select-all action.
      models,
      filtered,
      existing,
      added,
      removed,
      redirectOnly: classification.redirectOnlySet,
    }
  }, [
    props.existingModels,
    props.models,
    props.redirectModels,
    props.redirectSourceModels,
    candidateModels,
    search,
  ])

  const showChanges = props.showChanges ?? true
  const selectedSet = new Set(effectiveSelected)
  const selectableAll = selectableModels(categorized.models, annotations)
  const allSelected =
    selectableAll.length > 0 &&
    selectableAll.every((model) => selectedSet.has(model))
  const counts = {
    new: categorized.added.length,
    existing: categorized.existing.length,
    removed: categorized.removed.length,
  }
  let defaultTab: ChangeTab = 'existing'
  if (counts.new) defaultTab = 'new'
  else if (counts.removed) defaultTab = 'removed'
  // A fresh upstream list resets the tab to the default; selection and alias
  // edits keep the current tab so the user is not yanked elsewhere. Only an
  // emptied tab falls through, preferring the rows the user was working on.
  const [tabState, setTabState] = useState({
    models: props.models,
    tab: defaultTab,
  })
  if (tabState.models !== props.models) {
    setTabState({ models: props.models, tab: defaultTab })
  }
  let fallbackTab: ChangeTab = 'new'
  if (counts.existing) fallbackTab = 'existing'
  else if (counts.removed) fallbackTab = 'removed'
  const activeTab = counts[tabState.tab] > 0 ? tabState.tab : fallbackTab

  return (
    <div className='space-y-3'>
      <Input
        aria-label={t('Search models...')}
        placeholder={t('Search models...')}
        value={search}
        onChange={(event) => setSearch(event.target.value)}
      />
      {!showChanges && (
        <div className='flex items-center justify-between gap-2'>
          <span className='text-muted-foreground min-w-0 truncate text-xs'>
            {props.summaryText ??
              t('Fetched {{count}} models', { count: props.models.length })}
          </span>
          <span className='flex shrink-0 items-center gap-2'>
            {search.trim().length > 0 && (
              <Button
                type='button'
                variant='outline'
                size='sm'
                disabled={!categorized.filtered.length}
                onClick={() =>
                  props.onChange([
                    ...new Set([
                      ...effectiveSelected,
                      ...selectableModels(categorized.filtered, annotations),
                    ]),
                  ])
                }
              >
                {t('Select all matching models')}
              </Button>
            )}
            <Button
              type='button'
              variant='outline'
              size='sm'
              disabled={!categorized.models.length}
              onClick={() =>
                props.onChange(
                  allSelected
                    ? []
                    : [...new Set([...effectiveSelected, ...selectableAll])]
                )
              }
            >
              {allSelected ? t('Clear selection') : t('Select all models')}
            </Button>
          </span>
        </div>
      )}
      {showChanges ? (
        <Tabs
          value={activeTab}
          onValueChange={(value) => {
            if (
              value === 'new' ||
              value === 'existing' ||
              value === 'removed'
            ) {
              setTabState({ models: props.models, tab: value })
            }
          }}
        >
          <TabsList className='flex h-auto w-full flex-wrap'>
            <TabsTrigger value='new' disabled={!categorized.added.length}>
              {t('New Models ({{count}})', { count: categorized.added.length })}
            </TabsTrigger>
            <TabsTrigger
              value='existing'
              disabled={!categorized.existing.length}
            >
              {t('Existing Models ({{count}})', {
                count: categorized.existing.length,
              })}
            </TabsTrigger>
            {categorized.removed.length > 0 && (
              <TabsTrigger value='removed'>
                {t('Removed Models ({{count}})', {
                  count: categorized.removed.length,
                })}
              </TabsTrigger>
            )}
          </TabsList>
          <TabsContent value='new' className={MODEL_LIST_SCROLL_CLASS}>
            <ModelGroups
              models={categorized.added}
              selected={effectiveSelected}
              redirectOnly={categorized.redirectOnly}
              onChange={props.onChange}
              onRedirectModel={props.onRedirectModel}
              aliases={props.aliases}
              priceAnomalies={props.priceAnomalies}
              providerByModel={props.providerByModel}
              substitutedModels={substitutionMap}
              annotations={annotations}
            />
          </TabsContent>
          <TabsContent value='existing' className={MODEL_LIST_SCROLL_CLASS}>
            <ModelGroups
              models={categorized.existing}
              selected={effectiveSelected}
              redirectOnly={categorized.redirectOnly}
              onChange={props.onChange}
              onRedirectModel={props.onRedirectModel}
              aliases={props.aliases}
              priceAnomalies={props.priceAnomalies}
              providerByModel={props.providerByModel}
              substitutedModels={substitutionMap}
              annotations={annotations}
            />
          </TabsContent>
          {categorized.removed.length > 0 && (
            <TabsContent value='removed' className={MODEL_LIST_SCROLL_CLASS}>
              <p className='text-muted-foreground text-sm'>
                {t(
                  'These models were not returned by the upstream. Uncheck to remove them, or select them again before saving. Model mapping source aliases are excluded.'
                )}
              </p>
              <ModelCategory
                name={t('Removed')}
                models={categorized.removed}
                selected={effectiveSelected}
                redirectOnly={categorized.redirectOnly}
                onChange={props.onChange}
                onRedirectModel={props.onRedirectModel}
                aliases={props.aliases}
                priceAnomalies={props.priceAnomalies}
                substitutedModels={substitutionMap}
                annotations={annotations}
              />
            </TabsContent>
          )}
        </Tabs>
      ) : (
        <div className={MODEL_LIST_SCROLL_CLASS}>
          <ModelGroups
            models={categorized.filtered}
            selected={effectiveSelected}
            redirectOnly={categorized.redirectOnly}
            onChange={props.onChange}
            onRedirectModel={props.onRedirectModel}
            aliases={props.aliases}
            priceAnomalies={props.priceAnomalies}
            providerByModel={props.providerByModel}
            substitutedModels={substitutionMap}
            annotations={annotations}
          />
          {!categorized.filtered.length && (
            <p className='text-muted-foreground py-3 text-sm'>
              {t('No matching items')}
            </p>
          )}
        </div>
      )}
      <p className='text-muted-foreground text-sm'>
        {t('{{n}} model(s) selected', { n: effectiveSelected.length })}
      </p>
    </div>
  )
}

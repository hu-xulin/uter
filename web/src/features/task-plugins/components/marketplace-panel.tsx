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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from '@/components/ui/empty'
import {
  RefreshCw,
  Settings2,
  TriangleAlert,
} from '@/components/ui/hugeicon-adapter'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'

import {
  fetchMarketplaceIndex,
  listMarketplaceSources,
  listTaskPlugins,
} from '../api'
import {
  deriveInstallState,
  indexHasIntegrityHashes,
  isOfficialMarketplaceSource,
  marketplaceIndexDisplayName,
} from '../lib/marketplace'
import type { MarketplaceIndex, MarketplaceSource } from '../types'
import {
  MarketplaceInstallDialog,
  type MarketplaceInstallTarget,
} from './marketplace-install-dialog'
import { MarketplacePluginCard } from './marketplace-plugin-card'
import { MarketplaceSourcesDialog } from './marketplace-sources-dialog'

export function MarketplacePanel() {
  const { t } = useTranslation()
  const [sourcesOpen, setSourcesOpen] = useState(false)
  const [selectedSourceUrl, setSelectedSourceUrl] = useState('')
  const [installTarget, setInstallTarget] =
    useState<MarketplaceInstallTarget | null>(null)
  const [kindFilter, setKindFilter] = useState('all')

  const sourcesQuery = useQuery({
    queryKey: ['task-plugin-marketplace-sources'],
    queryFn: listMarketplaceSources,
  })
  const installedQuery = useQuery({
    queryKey: ['task-plugins'],
    queryFn: listTaskPlugins,
  })
  const sources = sourcesQuery.data ?? []
  const selectedSource =
    sources.find((source) => source.index_url === selectedSourceUrl) ??
    sources[0]

  // Only the selected source is requested. Alternate sources stay idle until
  // the administrator explicitly switches to them.
  const indexQuery = useQuery({
    queryKey: ['task-plugin-marketplace', selectedSource?.index_url],
    enabled: Boolean(selectedSource),
    retry: false,
    meta: { errorToast: false },
    queryFn: async (): Promise<MarketplaceIndex> => {
      if (!selectedSource) throw new Error('marketplace source is not selected')
      return fetchMarketplaceIndex(selectedSource.index_url)
    },
  })

  return (
    <>
      <div className='h-full space-y-4 overflow-y-auto'>
        <div className='flex flex-wrap items-center justify-between gap-2'>
          <p className='text-muted-foreground text-sm'>
            {t(
              'Plugin indexes are fetched by your browser. Installing runs the same review and admission pipeline as a manual upload.'
            )}
          </p>
          <div className='flex shrink-0 gap-2'>
            <Select
              items={[
                { value: 'all', label: t('All plugin kinds') },
                { value: 'task', label: t('Task plugins') },
                { value: 'provider', label: t('Provider plugins') },
                { value: 'request', label: t('Request processing') },
              ]}
              onValueChange={(value) => {
                if (value) setKindFilter(value)
              }}
              value={kindFilter}
            >
              <SelectTrigger className='w-[190px]'>
                <SelectValue />
              </SelectTrigger>
              <SelectContent alignItemWithTrigger={false}>
                <SelectItem value='all'>{t('All plugin kinds')}</SelectItem>
                <SelectItem value='task'>{t('Task plugins')}</SelectItem>
                <SelectItem value='provider'>
                  {t('Provider plugins')}
                </SelectItem>
                <SelectItem value='request'>
                  {t('Request processing')}
                </SelectItem>
              </SelectContent>
            </Select>
            <Button
              variant='outline'
              size='sm'
              disabled={!selectedSource || indexQuery.isFetching}
              onClick={() => void indexQuery.refetch()}
            >
              <RefreshCw />
              {t('Refresh')}
            </Button>
            <Button
              variant='outline'
              size='sm'
              onClick={() => setSourcesOpen(true)}
            >
              <Settings2 />
              {t('Manage sources')}
            </Button>
          </div>
        </div>

        {sourcesQuery.isLoading && <Skeleton className='h-24 w-full' />}

        {!sourcesQuery.isLoading && sources.length === 0 && (
          <Empty className='border'>
            <EmptyHeader>
              <EmptyTitle>{t('No marketplace sources configured.')}</EmptyTitle>
              <EmptyDescription>
                {t('Add an index URL to browse installable plugins.')}
              </EmptyDescription>
            </EmptyHeader>
            <Button onClick={() => setSourcesOpen(true)}>
              {t('Manage sources')}
            </Button>
          </Empty>
        )}

        {sources.length > 1 && selectedSource && (
          <ToggleGroup
            value={[selectedSource.index_url]}
            onValueChange={(value) => {
              const nextSourceUrl = value.find(
                (item) => item !== selectedSource.index_url
              )
              if (nextSourceUrl) setSelectedSourceUrl(nextSourceUrl)
            }}
            aria-label={t('Marketplace sources')}
            variant='outline'
            size='sm'
            className='max-w-full overflow-x-auto'
          >
            {sources.map((source) => (
              <ToggleGroupItem
                key={`${source.index_url}|${source.name}`}
                value={source.index_url}
              >
                {t(source.name)}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        )}

        {selectedSource && (
          <MarketplaceSourceSection
            key={`${selectedSource.index_url}|${selectedSource.name}`}
            source={selectedSource}
            index={indexQuery.data}
            isLoading={indexQuery.isLoading}
            error={indexQuery.error}
            installed={installedQuery.data ?? []}
            kind={kindFilter}
            onInstall={setInstallTarget}
          />
        )}
      </div>

      <MarketplaceSourcesDialog
        open={sourcesOpen}
        onOpenChange={setSourcesOpen}
      />
      <MarketplaceInstallDialog
        key={`${installTarget?.plugin.key ?? ''}-${installTarget?.version ?? ''}`}
        target={installTarget}
        onOpenChange={(open) => {
          if (!open) setInstallTarget(null)
        }}
      />
    </>
  )
}

type MarketplaceSourceSectionProps = {
  source: MarketplaceSource
  index?: MarketplaceIndex
  isLoading: boolean
  error: Error | null
  installed: Awaited<ReturnType<typeof listTaskPlugins>>
  kind: string
  onInstall: (target: MarketplaceInstallTarget) => void
}

function MarketplaceSourceSection(props: MarketplaceSourceSectionProps) {
  const { t } = useTranslation()
  const isOfficial = isOfficialMarketplaceSource(props.source.index_url)
  const missingHashes = props.index
    ? !indexHasIntegrityHashes(props.index)
    : false
  const plugins =
    props.index?.plugins.filter(
      (plugin) =>
        props.kind === 'all' ||
        plugin.versions.some(
          (version) => (version.kind ?? 'task') === props.kind
        )
    ) ?? []

  return (
    <section className='space-y-3'>
      <div className='flex flex-wrap items-center gap-2'>
        <h3 className='text-lg font-semibold'>
          {marketplaceIndexDisplayName({
            indexName: props.index?.name,
            sourceName: props.source.name,
            isOfficial,
          })}
        </h3>
        {isOfficial && <Badge variant='secondary'>{t('Official')}</Badge>}
        {missingHashes && (
          <Badge variant='destructive'>
            <TriangleAlert aria-hidden='true' />
            {t('No integrity verification')}
          </Badge>
        )}
      </div>

      {props.isLoading && (
        <div className='grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3'>
          <Skeleton className='h-40 w-full' />
          <Skeleton className='h-40 w-full' />
          <Skeleton className='h-40 w-full' />
        </div>
      )}

      {props.error && (
        <Alert variant='destructive'>
          <TriangleAlert />
          <AlertTitle>{t('Could not load this source')}</AlertTitle>
          <AlertDescription>
            {t(
              'The index could not be fetched or parsed: {{message}}. The host may block cross-origin requests.',
              { message: props.error.message }
            )}
          </AlertDescription>
        </Alert>
      )}

      {props.index && plugins.length === 0 && (
        <p className='text-muted-foreground text-sm'>
          {t('This source lists no installable plugins of this kind.')}
        </p>
      )}

      {props.index && plugins.length > 0 && (
        <div className='grid grid-cols-1 gap-3 sm:grid-cols-2 sm:gap-4 xl:grid-cols-3'>
          {plugins.map((plugin) => {
            const installState = deriveInstallState(plugin, props.installed)
            return (
              <MarketplacePluginCard
                key={plugin.key}
                plugin={plugin}
                indexUrl={props.source.index_url}
                installState={installState}
                installed={props.installed.find(
                  (item) => item.meta.key === plugin.key
                )}
                onInstall={() =>
                  props.onInstall({
                    source: props.source,
                    plugin,
                    version: plugin.latest,
                    installState,
                  })
                }
              />
            )
          })}
        </div>
      )}
    </section>
  )
}

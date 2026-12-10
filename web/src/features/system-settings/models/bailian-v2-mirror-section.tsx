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
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { RefreshCw } from '@/components/ui/hugeicon-adapter'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Text } from '@/design-system'
import { handleServerError } from '@/lib/handle-server-error'
import {
  BailianV2MirrorCard,
} from '@/features/channel-settings/components/bailian-v2-mirror-card'
import {
  getBailianV2Matrix,
  syncBailianV2Mirror,
} from '@/features/channel-settings/lib/bailian-v2-mirror'

import { SettingsSection } from '../components/settings-section'
import { BailianV2ConfigForms } from './bailian-v2-config-forms'

/**
 * Uter-Bailian V2 mirror viewer (design §8, §9, §15.2).
 *
 * Reads only the latest published matrix from the RootAuth-protected API.
 * L4 overrides are rendered on their own line and never fall back to mirror
 * prices. L0b is status-only metadata; no credential reference is displayed.
 * This section is intentionally standalone so it never touches the public
 * pricing page or the concurrently edited channel drawer.
 */
export function BailianV2MirrorSection() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const queryKey = ['bailian-v2-matrix']

  const matrix = useQuery({
    queryKey,
    queryFn: () => getBailianV2Matrix({}),
    refetchOnWindowFocus: false,
  })

  const sync = useMutation({
    mutationFn: () => syncBailianV2Mirror(),
    onSuccess: (result) => {
      if (!result.success) {
        toast.error(result.message || t('Bailian V2: sync failed'))
        return
      }
      toast.success(t('Bailian V2: sync complete'))
      void queryClient.invalidateQueries({ queryKey })
    },
    onError: (error) => handleServerError(error),
  })

  const rows = matrix.data?.rows ?? []
  const overrides = matrix.data?.overrides ?? []
  const l0bEnabled = matrix.data?.l0b_enabled === true

  return (
    <SettingsSection title={t('Bailian V2 Mirror')}>
      <div className='flex flex-wrap items-center gap-2'>
        <Button
          size='sm'
          variant='outline'
          disabled={sync.isPending}
          onClick={() => sync.mutate()}
        >
          <RefreshCw className='size-3.5' />
          {t('Bailian V2: sync now')}
        </Button>
        <Badge variant={l0bEnabled ? 'secondary' : 'outline'}>
          {l0bEnabled
            ? t('Bailian V2: billing source on')
            : t('Bailian V2: billing source off')}
        </Badge>
        <Text className='text-xs text-muted-foreground'>
          {t('Bailian V2: mirror snapshot hint')}
        </Text>
      </div>

      {matrix.isError && (
        <Text className='text-sm text-destructive'>
          {t('Bailian V2: matrix unavailable')}
        </Text>
      )}

      {matrix.isSuccess && rows.length === 0 && (
        <Text className='text-sm text-muted-foreground'>
          {t('Bailian V2: no published snapshot')}
        </Text>
      )}

      <div className='flex flex-col gap-3'>
        {rows.map((row) => {
          const rowOverrides = overrides.filter(
            (override) => override.entryId === row.cells[0]?.entryId
          )
          return (
            <BailianV2MirrorCard
              key={row.specId || row.modelId}
              row={row}
              overrideViews={rowOverrides}
            />
          )
        })}
      </div>

      <BailianV2ConfigForms
        entryIds={rows.flatMap((row) =>
          row.cells.map((cell) => cell.entryId).filter(Boolean)
        )}
        onSaved={() => void queryClient.invalidateQueries({ queryKey })}
      />
    </SettingsSection>
  )
}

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
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { UpstreamRatioSync } from '@/features/system-settings/models/upstream-ratio-sync'

/**
 * Model Settings → Sync price baseline.
 *
 * This dialog owns only the global model-price baseline (one source per model).
 * Channel-scoped configuration, sale-price rules and the refresh schedule are
 * configured in the channel wizard, where the channel id already exists.
 */
export function PriceSyncDialog(props: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const { t } = useTranslation()
  return (
    <Dialog
      open={props.open}
      onOpenChange={props.onOpenChange}
      title={t('Sync price baseline')}
      description={t('Compare prices and choose a source for each model.')}
      contentClassName='sm:max-w-6xl'
      contentHeight='min(75vh, 800px)'
      bodyClassName='h-full'
    >
      {props.open && <UpstreamRatioSync />}
    </Dialog>
  )
}

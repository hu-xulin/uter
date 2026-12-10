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
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Text } from '@/design-system'
import { handleServerError } from '@/lib/handle-server-error'

import { SettingsSection } from '../components/settings-section'
import {
  getUterRouteMirrorMode,
  setUterRouteMirrorMode,
} from './lib/bailian-v2-config-api'

/** Operator-only opt-in for Uter-Router pure mirror mode (design §11.2 D1-D3). */
export function UterRouteMirrorModeSection() {
  const { t } = useTranslation()
  const [channelId, setChannelId] = useState('')
  const [mirrorMode, setMirrorMode] = useState(false)
  const [loading, setLoading] = useState(false)

  const validChannelId = /^\d+$/.test(channelId.trim()) && Number(channelId) > 0

  useEffect(() => {
    if (!validChannelId) return
    let active = true
    getUterRouteMirrorMode(Number(channelId))
      .then((result) => {
        if (active && result.success) setMirrorMode(result.mirror_mode === true)
      })
      .catch(() => {
        if (active) setMirrorMode(false)
      })
    return () => {
      active = false
    }
  }, [channelId, validChannelId])

  const apply = async (enabled: boolean) => {
    const id = Number(channelId)
    if (!Number.isInteger(id) || id <= 0) {
      toast.error(t('Uter-Router mirror: channel id required'))
      return
    }
    setLoading(true)
    try {
      const result = await setUterRouteMirrorMode(id, enabled)
      if (!result.success) {
        toast.error(t(result.message || 'Uter-Router mirror: save failed'))
        return
      }
      setMirrorMode(result.mirror_mode === true)
      toast.success(t(enabled ? 'Uter-Router mirror: enabled' : 'Uter-Router mirror: disabled'))
    } catch (error) {
      handleServerError(error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <SettingsSection title={t('Uter-Router mirror mode')}>
      <div className='flex flex-col gap-2'>
        <Text className='text-xs text-muted-foreground'>
          {t('Uter-Router mirror: hint')}
        </Text>
        <div className='flex flex-wrap items-end gap-3'>
          <div className='flex flex-col gap-1'>
            <Label htmlFor='uterroute-mirror-channel'>{t('Uter-Router mirror: channel id')}</Label>
            <Input
              id='uterroute-mirror-channel'
              className='w-32'
              inputMode='numeric'
              placeholder='0'
              value={channelId}
              onChange={(event) => setChannelId(event.target.value)}
            />
          </div>
          <Badge variant={validChannelId && mirrorMode ? 'secondary' : 'outline'}>
            {validChannelId && mirrorMode
              ? t('Uter-Router mirror: on')
              : t('Uter-Router mirror: off')}
          </Badge>
          <Button
            size='sm'
            variant='outline'
            disabled={loading || !validChannelId || mirrorMode}
            onClick={() => apply(true)}
          >
            {t('Uter-Router mirror: enable')}
          </Button>
          <Button
            size='sm'
            variant='outline'
            disabled={loading || !validChannelId || !mirrorMode}
            onClick={() => apply(false)}
          >
            {t('Uter-Router mirror: disable')}
          </Button>
        </div>
      </div>
    </SettingsSection>
  )
}

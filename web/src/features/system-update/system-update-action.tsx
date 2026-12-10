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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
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
import { ChevronUp, Info, RefreshCw } from '@/components/ui/hugeicon-adapter'
import { Spinner } from '@/components/ui/spinner'
import { ROLE } from '@/lib/roles'
import { cn } from '@/lib/utils'
import { useAuthStore } from '@/stores/auth-store'

import { SystemUpdateDialog } from './system-update-dialog'
import { useSystemUpdate } from './use-system-update'

type SystemUpdateActionProps = {
  /** Version labels expand when the header's system-brand container has room. */
  presentation?: 'action' | 'version'
  compact?: boolean
}

export function SystemUpdateAction(props: SystemUpdateActionProps) {
  const isAdmin = useAuthStore(
    (state) => (state.auth.user?.role ?? 0) >= ROLE.ADMIN
  )
  if (!isAdmin) return null
  return <AdminSystemUpdateAction {...props} />
}

function AdminSystemUpdateAction(props: SystemUpdateActionProps) {
  const { t } = useTranslation()
  const update = useSystemUpdate()
  const [open, setOpen] = useState(false)
  const compact = props.compact ?? true
  const versionPresentation = props.presentation === 'version'
  const version = update.currentVersion?.trim() || t('Unknown version')
  const label = update.shouldNotify
    ? t('Update available')
    : t('Check for updates')
  let description = label
  if (update.shouldNotify) {
    description = t('New version available: {{version}}', {
      version: update.release?.tag_name,
    })
  } else if (update.snapshot?.error) {
    description = t('Failed to check for updates')
  }
  const updateAnnouncement = update.shouldNotify ? description : ''
  if (versionPresentation) {
    const versionDescription = t(
      'System updates, current version: {{version}}',
      { version }
    )
    description =
      update.shouldNotify || update.snapshot?.error
        ? `${versionDescription}\n${description}`
        : versionDescription
  }

  // 三种状态的触发图标：用 if/else 而不是嵌套三元，避免 no-nested-ternary。
  let triggerIcon = <RefreshCw data-icon='inline-start' aria-hidden='true' />
  if (update.checking) {
    triggerIcon = <Spinner data-icon='inline-start' aria-hidden='true' />
  } else if (update.shouldNotify) {
    triggerIcon = <ChevronUp data-icon='inline-start' aria-hidden='true' />
  }

  let triggerContent = (
    <>
      {triggerIcon}
      <span className={cn(compact && 'hidden lg:inline')}>{label}</span>
    </>
  )
  if (versionPresentation) {
    triggerContent = (
      <>
        {update.shouldNotify ? (
          <ChevronUp
            className={cn('@min-[22rem]/system-brand:hidden', 'text-primary')}
            aria-hidden='true'
          />
        ) : (
          <Info
            className={cn(
              '@min-[22rem]/system-brand:hidden',
              update.shouldNotify && 'text-primary'
            )}
            aria-hidden='true'
          />
        )}
        <span className='text-mono hidden max-w-32 truncate font-mono @min-[22rem]/system-brand:inline'>
          {version}
        </span>
        {update.shouldNotify && (
          <Badge
            variant='secondary'
            className='bg-primary-subtle text-primary-subtle-foreground hidden h-5 px-1.5 text-xs @min-[22rem]/system-brand:inline-flex'
          >
            {t('Update available')}
          </Badge>
        )}
      </>
    )
  }

  return (
    <SystemUpdateDialog
      open={open}
      onOpenChange={setOpen}
      update={update}
      trigger={
        <Button
          size='sm'
          type='button'
          variant={
            !versionPresentation && update.shouldNotify ? 'outline' : 'ghost'
          }
          aria-label={description}
          title={description}
          aria-busy={update.checking}
          className={cn(
            'relative',
            versionPresentation &&
              'text-muted-foreground px-0 @min-[22rem]/system-brand:w-auto @min-[22rem]/system-brand:gap-1.5 @min-[22rem]/system-brand:px-1.5',
            !versionPresentation && compact && 'px-0 lg:w-auto lg:gap-1.5 lg:',
            !versionPresentation &&
              update.shouldNotify &&
              'border-primary/40 bg-primary-subtle text-primary-subtle-foreground'
          )}
        >
          {triggerContent}
          {update.shouldNotify && (versionPresentation || compact) && (
            <Badge
              aria-hidden='true'
              className={cn(
                'absolute -end-0.5 -top-0.5 size-1.5 min-w-0 p-0',
                versionPresentation
                  ? '@min-[22rem]/system-brand:hidden'
                  : 'lg:hidden'
              )}
            />
          )}
          <span className='sr-only' role='status' aria-live='polite'>
            {updateAnnouncement}
          </span>
        </Button>
      }
    />
  )
}

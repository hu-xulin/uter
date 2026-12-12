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

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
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
import { LockKeyhole, Trash2 } from '@/components/ui/hugeicon-adapter'
import { IconBadge } from '@/components/ui/icon-badge'

import { ChangePasswordDialog } from './dialogs/change-password-dialog'
import { DeleteAccountDialog } from './dialogs/delete-account-dialog'

type AccountActionCardProps = {
  action: 'password' | 'delete'
  username: string
  hasPassword?: boolean
  onUpdate?: () => void
}

export function AccountActionCard(props: AccountActionCardProps) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const actions = {
    password: {
      title: t(
        props.hasPassword === false ? 'Set Password' : 'Change Password'
      ),
      description: t(
        props.hasPassword === false
          ? 'Add a password after verifying your identity'
          : 'Update your password to keep your account secure'
      ),
      // 设置/更改密码=锁（LockKeyhole）；盾牌表达的是整体安全防护，
      // 与「安全与访问」的 ShieldCheck 语义重叠。
      icon: LockKeyhole,
    },
    delete: {
      title: t('Delete Account'),
      description: t('Permanently delete your account and all data'),
      icon: Trash2,
    },
  }
  const action = actions[props.action]
  return (
    <>
      <Card
        data-card-hover='false'
        className={`gap-0 py-0 ${props.action === 'delete' ? 'ring-destructive/30' : ''}`}
      >
        <div className='flex items-center gap-3 px-3 py-2.5 sm:px-4'>
          <IconBadge tone='neutral' size='sm'>
            <action.icon />
          </IconBadge>
          <div className='min-w-0 flex-1 space-y-0.5'>
            {/* 行标题 16/600：**用户明确指定**（2026-10-27 截图红字「16px，加粗」，
                「删除账户」「更改密码」两处）。`typography.md` 对「名称 + 说明
                成对出现的列表行」写的是 16/500，这一处是按用户要求上调一档的
                登记例外，不要按规范改回 font-medium。 */}
            <p className='text-base font-medium'>{action.title}</p>
            <p className='text-muted-foreground text-sm'>
              {action.description}
            </p>
          </div>
          <Button
            type='button'
            size='sm'
            variant={props.action === 'delete' ? 'destructive' : 'outline'}
            onClick={() => setOpen(true)}
          >
            {action.title}
          </Button>
        </div>
      </Card>
      {props.action === 'password' && (
        <ChangePasswordDialog
          open={open}
          onOpenChange={setOpen}
          username={props.username}
          hasPassword={props.hasPassword}
          onSuccess={props.onUpdate}
        />
      )}
      {props.action === 'delete' && (
        <DeleteAccountDialog
          open={open}
          onOpenChange={setOpen}
          username={props.username}
        />
      )}
    </>
  )
}

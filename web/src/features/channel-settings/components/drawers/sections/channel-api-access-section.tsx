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
import { type ReactNode, useId } from 'react'
import { useTranslation } from 'react-i18next'

import {
  SideDrawerSection,
  SideDrawerSectionHeader,
} from '@/components/drawer-layout'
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
import { Key } from '@/components/ui/hugeicon-adapter'

type ChannelApiAccessSectionProps = {
  children: ReactNode
}

export function ChannelApiAccessSection(props: ChannelApiAccessSectionProps) {
  const { t } = useTranslation()
  const headingId = useId()

  return (
    <SideDrawerSection ariaLabelledBy={headingId} className='gap-6'>
      <SideDrawerSectionHeader
        headingId={headingId}
        title={t('Credentials')}
        // 原先副标题写的是「Authentication」，与下方 ChannelAuthSection
        // 的子分组标题完全重复；去掉后标题层级变为「凭证 → 身份验证」。
        icon={<Key className='h-4 w-4' aria-hidden='true' />}
        iconTone='success'
      />
      {props.children}
    </SideDrawerSection>
  )
}

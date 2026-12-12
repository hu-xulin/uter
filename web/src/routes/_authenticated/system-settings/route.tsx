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
import { createFileRoute, redirect } from '@tanstack/react-router'

import { SystemSettings } from '@/features/system-settings'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

// Channel Settings and Model Settings are the migrated home of the brand
// channel / brand model surfaces. They used to live at /channels and /models,
// which only required ADMIN, so guarding them at SUPER_ADMIN locked every
// operations account out of work it could do before. Only these two surfaces
// are relaxed: every other system-settings page keeps the SUPER_ADMIN gate, and
// the sensitive actions inside them (create channel, edit keys/base URL, reveal
// a secret) still require ChannelSensitiveWrite, which ADMIN does not hold.
const ADMIN_SURFACES = [
  '/system-settings/channel-settings',
  '/system-settings/model-settings',
]

export const Route = createFileRoute('/_authenticated/system-settings')({
  beforeLoad: ({ location }) => {
    const { auth } = useAuthStore.getState()
    const role = auth.user?.role

    if (ADMIN_SURFACES.some((path) => location.pathname.startsWith(path))) {
      if (!role || role < ROLE.ADMIN) {
        throw redirect({
          to: '/403',
        })
      }
      return
    }

    if (role !== ROLE.SUPER_ADMIN) {
      throw redirect({
        to: '/403',
      })
    }
  },
  component: SystemSettings,
})

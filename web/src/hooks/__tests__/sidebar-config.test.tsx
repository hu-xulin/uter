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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { checkIsActive } from '@/components/layout/lib/url-utils'
import { Audit01Icon, TaskDone01Icon } from '@/components/ui/hugeicon-adapter'
import {
  parseSidebarModulesAdmin,
  serializeSidebarModulesAdmin,
} from '@/features/system-settings/maintenance/config'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { useSidebarConfig } from '../use-sidebar-config'
import { useSidebarData } from '../use-sidebar-data'

beforeEach(() => {
  vi.stubGlobal('localStorage', {
    getItem: () => null,
    setItem: () => undefined,
    removeItem: () => undefined,
  })
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  useAuthStore.getState().auth.reset()
})

function sidebarFor(
  admin?: object,
  user?: object,
  canConfigure = true,
  organizationId?: number,
  role = 1,
  orgRole?: string
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  client.setQueryData(['status'], {
    SidebarModulesAdmin: admin ? JSON.stringify(admin) : '',
  })
  useAuthStore.getState().auth.setUser({
    id: 1,
    username: 'alice',
    role,
    organization_id: organizationId,
    org_role: orgRole,
    permissions: { sidebar_settings: canConfigure },
    sidebar_modules: user ? JSON.stringify(user) : '',
  })
  function Wrapper(props: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        {props.children}
      </QueryClientProvider>
    )
  }
  const result = renderHook(
    () => useSidebarConfig(useSidebarData().navGroups),
    { wrapper: Wrapper }
  )
  return result
}

describe('security sidebar visibility', () => {
  it('old configurations show Security & Access after Settings and keep API Keys', () => {
    const { result } = sidebarFor(
      { personal: { enabled: true, personal: true, topup: true } },
      { personal: { enabled: true, personal: true } }
    )
    expect(
      result.current
        .find((group) => group.id === 'personal')
        ?.items.map((item) => item.title)
    ).toEqual([
      'Wallet',
      'Redemption Code',
      'Referral Program',
      'Daily Check-in',
      'Settings',
      'Security & Access',
    ])
    expect(
      result.current
        .flatMap((group) => group.items)
        .some((item) => item.title === 'API Keys')
    ).toBe(true)
  })
  it.each([
    [{ personal: { enabled: true, security: false } }, undefined],
    [{ personal: { enabled: false } }, { personal: { security: true } }],
    [undefined, { personal: { enabled: true, security: false } }],
    [undefined, { personal: { enabled: false } }],
  ])(
    'admin or user disablement hides Security & Access (%j, %j)',
    (admin, user) => {
      const { result } = sidebarFor(admin, user)
      expect(
        result.current
          .flatMap((group) => group.items)
          .some((item) => item.title === 'Security & Access')
      ).toBe(false)
    }
  )
  it('users without sidebar configuration permission retain the admin view', () => {
    const { result } = sidebarFor(
      undefined,
      { personal: { security: false } },
      false
    )
    expect(
      result.current
        .flatMap((group) => group.items)
        .some((item) => item.title === 'Security & Access')
    ).toBe(true)
  })
})

describe('organization sidebar visibility', () => {
  // 组织管理角色可与后端 middleware.OrgAdminAuth 的放行清单保持一致。
  it.each(['owner', 'admin', 'department_admin'])(
    'organization "%s" sees the organization group',
    (orgRole) => {
      const { result } = sidebarFor(
        undefined,
        undefined,
        true,
        1,
        ROLE.USER,
        orgRole
      )
      expect(result.current.some((group) => group.id === 'organization')).toBe(
        true
      )
    }
  )

  // 普通组织成员在后端会被 OrgAdminAuth 拒为 403，前端也不应展示入口。
  it('plain organization members never see the organization group', () => {
    const { result } = sidebarFor(
      undefined,
      undefined,
      true,
      1,
      ROLE.USER,
      'member'
    )
    expect(result.current.some((group) => group.id === 'organization')).toBe(
      false
    )
  })

  it.each([
    [0, undefined],
    [undefined, undefined],
    [0, 'member'],
  ])(
    'users without organization management authority never see it (%s, %s)',
    (organizationId, orgRole) => {
      const { result } = sidebarFor(
        undefined,
        undefined,
        true,
        organizationId,
        ROLE.USER,
        orgRole
      )
      expect(result.current.some((group) => group.id === 'organization')).toBe(
        false
      )
    }
  )

  it('super admins see the organization group without org membership', () => {
    const { result } = sidebarFor(
      undefined,
      undefined,
      true,
      undefined,
      ROLE.SUPER_ADMIN
    )
    expect(result.current.some((group) => group.id === 'organization')).toBe(
      true
    )
  })

  it('admin disablement hides the organization group even for owners', () => {
    const { result } = sidebarFor(
      { organization: { enabled: false, organization: true } },
      undefined,
      true,
      1,
      ROLE.USER,
      'owner'
    )
    expect(result.current.some((group) => group.id === 'organization')).toBe(
      false
    )
  })
})

describe('audit log sidebar entry', () => {
  it('admin settings default Audit Logs to visible and preserve its independent toggle when saved', () => {
    const config = parseSidebarModulesAdmin(
      '{"console":{"enabled":true,"log":true}}'
    )
    expect(config.console.audit).toBe(true)
    config.console.audit = false
    const saved = parseSidebarModulesAdmin(serializeSidebarModulesAdmin(config))
    const { result } = sidebarFor(saved)
    const titles = result.current
      .flatMap((group) => group.items)
      .map((item) => item.title)
    expect(titles).not.toContain('Audit Logs')
    expect(titles).toContain('Usage Logs')
  })

  it('legacy configurations show a separate Audit Logs link immediately after Usage Logs', () => {
    const { result } = sidebarFor(
      { console: { enabled: true, log: true } },
      { console: { enabled: true, log: true } }
    )
    const items =
      result.current.find((group) => group.id === 'general')?.items ?? []
    const usageIndex = items.findIndex((item) => item.title === 'Usage Logs')
    expect(items[usageIndex + 1]).toMatchObject({
      title: 'Audit Logs',
      url: '/usage-logs/audit',
    })
    const selected = items.filter((item) =>
      checkIsActive('/usage-logs/audit', item)
    )
    expect(selected.map((item) => item.title)).toEqual(['Audit Logs'])
  })

  it.each([
    [{ console: { enabled: true, audit: false } }, undefined],
    [{ console: { enabled: false } }, { console: { audit: true } }],
    [undefined, { console: { enabled: true, audit: false } }],
    [undefined, { console: { enabled: false } }],
  ])(
    'admin and personal visibility rules can hide Audit Logs (%j, %j)',
    (admin, user) => {
      const { result } = sidebarFor(admin, user)
      expect(
        result.current
          .flatMap((group) => group.items)
          .some((item) => item.title === 'Audit Logs')
      ).toBe(false)
    }
  )

  it('hiding Usage Logs does not hide the independently configured Audit Logs entry', () => {
    const { result } = sidebarFor({ console: { enabled: true, log: false } })
    const titles = result.current
      .flatMap((group) => group.items)
      .map((item) => item.title)
    expect(titles).not.toContain('Usage Logs')
    expect(titles).toContain('Audit Logs')
  })
})

describe('日志菜单图标语义区分', () => {
  it('审计日志用审计徽章、任务日志用完成勾选，二者不是同一底层图标', () => {
    const { result } = renderHook(() => useSidebarData())
    const general = result.current.navGroups.find(
      (group) => group.id === 'general'
    )
    const audit = general?.items.find((item) => item.title === 'Audit Logs')
    const task = general?.items.find((item) => item.title === 'Task Logs')
    expect(audit?.icon).toBe(Audit01Icon)
    expect(task?.icon).toBe(TaskDone01Icon)
    expect(audit?.icon).not.toBe(task?.icon)
  })
})

describe('admin sidebar order', () => {
  it('lists channel, channel settings, model, model settings, monitor, user, subscription, redemption, plugin, request, info and settings in that order', () => {
    const { result } = sidebarFor()
    const admin = result.current.find((group) => group.id === 'admin')
    expect(admin).toBeDefined()
    expect(admin?.items.map((item) => item.url)).toEqual([
      '/channels',
      '/system-settings/channel-settings',
      '/models/metadata',
      '/system-settings/model-settings',
      '/upstream-monitor',
      '/users',
      '/subscriptions',
      '/redemption-codes',
      '/task-plugins',
      '/request-processing',
      '/system-info',
      '/system-settings/site',
    ])
  })
})

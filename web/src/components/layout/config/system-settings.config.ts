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
import type { TFunction } from 'i18next'

import {
  Box,
  CreditCard,
  Globe2,
  ListChecks,
  LockKeyhole,
  Note01Icon,
  Presentation,
  Server,
  ShieldAlert,
  Wrench,
} from '@/components/ui/hugeicon-adapter'
import { getAuthSectionNavItems } from '@/features/system-settings/auth/section-registry.tsx'
import { getBillingSectionNavItems } from '@/features/system-settings/billing/section-registry.tsx'
import { getChannelSectionNavItems } from '@/features/system-settings/channels/section-registry.tsx'
import { getContentSectionNavItems } from '@/features/system-settings/content/section-registry.tsx'
import { getModelsSectionNavItems } from '@/features/system-settings/models/section-registry.tsx'
import { getOperationsSectionNavItems } from '@/features/system-settings/operations/section-registry.tsx'
import { getPolicySectionNavItems } from '@/features/system-settings/request-policies/section-registry'
import { getSecuritySectionNavItems } from '@/features/system-settings/security/section-registry.tsx'
import { getSiteSectionNavItems } from '@/features/system-settings/site/section-registry.tsx'
import { ROLE } from '@/lib/roles'

import type { NavGroup, SidebarView } from '../types'

/** Server-rendered product prototype centre, served at the Uter origin. */
const PRODUCT_PROTOTYPE_URL =
  import.meta.env.VITE_PRODUCT_WORKSPACE_URL || '/product-spec/'

/**
 * Sidebar nav groups for the System Settings nested view.
 *
 * Kept as a single group because the workspace title in the sidebar
 * header already provides top-level context — the inner group label
 * scopes the items as "administration" actions.
 */
function getSystemSettingsNavGroups(t: TFunction): NavGroup[] {
  return [
    {
      id: 'system-administration',
      title: t('System Administration'),
      items: [
        {
          // 站点与品牌=站点本体（Globe）。适配层的 Palette 实际映射为取色滴管，
          // 表达的是「取色」而不是「站点/品牌」。
          title: t('Site & Branding'),
          icon: Globe2,
          items: getSiteSectionNavItems(t),
          requiredRole: ROLE.SUPER_ADMIN,
        },
        {
          // 身份验证=钥匙锁孔（LockKey），比裸钥匙更能表达「凭据 + 保护」，
          // 的盾牌语义重复。
          title: t('Authentication'),
          icon: LockKeyhole,
          items: getAuthSectionNavItems(t),
          requiredRole: ROLE.SUPER_ADMIN,
        },
        {
          title: t('Billing & Payment'),
          icon: CreditCard,
          items: getBillingSectionNavItems(t),
          requiredRole: ROLE.SUPER_ADMIN,
        },
        {
          // 渠道管理=服务器栈（ServerStack01），强调「接入了哪些上游实例」；
          // 主侧边栏「渠道」仍用 Route（路由走向），两者刻意区分。
          title: t('Channel Management'),
          icon: Server,
          items: [
            // Channel Settings is the first entry under Channel Management.
            // It lists the brand channels themselves; the per-provider pages
            // below hold the shared credentials those channels are created
            // from, so both belong here.
            {
              title: t('Channel Settings'),
              url: '/system-settings/channel-settings',
            },
            ...getChannelSectionNavItems(t),
          ],
        },
        {
          title: t('Model management'),
          icon: Box,
          items: [
            // Model Settings lists the brand model catalog. The sections below
            // are the catalog's global configuration (pass-through, per-vendor
            // rules, deployment), which is a different surface.
            {
              title: t('Model Settings'),
              url: '/system-settings/model-settings',
            },
            ...getModelsSectionNavItems(t),
          ],
        },
        {
          // 请求策略=一组规则清单（ListChecks）；Target 是靶心，不表达策略。
          title: t('Request policies'),
          icon: ListChecks,
          items: getPolicySectionNavItems(t),
          requiredRole: ROLE.SUPER_ADMIN,
        },
        {
          title: t('Security & Limits'),
          icon: ShieldAlert,
          items: getSecuritySectionNavItems(t),
          requiredRole: ROLE.SUPER_ADMIN,
        },
        {
          // 管理内容=文字条目（Note01），比通用文件图标更像「可编辑内容」。
          title: t('Console Content'),
          icon: Note01Icon,
          items: getContentSectionNavItems(t),
          requiredRole: ROLE.SUPER_ADMIN,
        },
        {
          title: t('Operations Management'),
          icon: Wrench,
          items: getOperationsSectionNavItems(t),
          requiredRole: ROLE.SUPER_ADMIN,
        },
        {
          // 产品原型=演示画板（Presentation01），表达「可展示的原型」。此前
          // 为试管，表达的是「实验」；Puzzle 已用于「插件」，都不表达原型。
          title: t('Product Prototypes'),
          icon: Presentation,
          url: PRODUCT_PROTOTYPE_URL,
          requiredRole: ROLE.SUPER_ADMIN,
        },
      ],
    },
  ]
}

/**
 * Nested sidebar view for `/system-settings/*`.
 *
 * Activates the Vercel / Cloudflare-style drill-in sidebar:
 * the root navigation is replaced by the system administration
 * groups, with a "Back to Dashboard" affordance in the header.
 */
export const SYSTEM_SETTINGS_VIEW: SidebarView = {
  id: 'system-settings',
  pathPattern: /^\/system-settings(\/|$)/,
  parent: {
    to: '/dashboard/overview',
    label: 'Back to Dashboard',
  },
  getNavGroups: getSystemSettingsNavGroups,
}

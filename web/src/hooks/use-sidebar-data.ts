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
import {
  Box,
  Building2,
  Calendar,
  FileText,
  FlaskConical,
  Activity,
  Ticket,
  HeartPulse,
  History,
  Key,
  LayoutDashboard,
  MessageSquare,
  PlugZap,
  Receipt,
  Route,
  ScrollText,
  ServerCog,
  SlidersHorizontal,
  Share2,
  ShieldCheck,
  UserCog,
  Users,
  Wallet,
  Workflow,
} from '@/components/ui/hugeicon-adapter'
import { useTranslation } from 'react-i18next'

import type { SidebarData } from '@/components/layout/types'
import { ROLE } from '@/lib/roles'

/**
 * Root navigation groups for the application sidebar.
 *
 * These are shown when the URL does not match any nested sidebar view
 * registered in `layout/lib/sidebar-view-registry.ts`.
 */
export function useSidebarData(): SidebarData {
  const { t } = useTranslation()

  return {
    navGroups: [
      {
        id: 'chat',
        title: t('Chat'),
        items: [
          {
            title: t('Playground'),
            url: '/playground',
            icon: FlaskConical,
          },
          {
            title: t('Chat'),
            icon: MessageSquare,
            type: 'chat-presets',
          },
        ],
      },
      {
        id: 'general',
        title: t('General'),
        items: [
          {
            title: t('Overview'),
            url: '/dashboard/overview',
            icon: Activity,
          },
          {
            title: t('Dashboard'),
            url: '/dashboard/models',
            // 数据看板是一个页面里的多个 tab（模型调用分析 / 分流 / 用户统计）。
            // 切换 tab 只改路径段，侧边栏这一行必须保持选中，否则用户会以为
            // 自己离开了看板。概览有自己的入口（/dashboard/overview），不在此列。
            activeUrls: ['/dashboard/flow', '/dashboard/users'],
            icon: LayoutDashboard,
          },
          {
            title: t('API Keys'),
            url: '/keys',
            icon: Key,
          },
          {
            title: t('Usage Logs'),
            url: '/usage-logs/common',
            icon: FileText,
          },
          {
            title: t('Audit Logs'),
            url: '/usage-logs/audit',
            // 审计=合规留痕台账，用卷宗图标；与任务日志的执行历史图标区分。
            icon: ScrollText,
          },
          {
            title: t('Task Logs'),
            url: '/usage-logs/task',
            activeUrls: ['/usage-logs/drawing'],
            configUrls: ['/usage-logs/drawing', '/usage-logs/task'],
            // 任务日志=后台作业执行历史，用历史时钟图标；与审计台账图标区分。
            icon: History,
          },
        ],
      },
      {
        id: 'personal',
        title: t('Personal'),
        items: [
          {
            title: t('Wallet'),
            url: '/wallet',
            icon: Wallet,
          },
          {
            title: t('Redemption Code'),
            url: '/redeem',
            // 个人兑换入口用礼券图标；管理端的兑换码库仍用票券图标，
            // 两者语义不同（自己兑换 vs 管理码库），不能共用同一图标。
            icon: Ticket,
          },
          {
            title: t('Referral Program'),
            url: '/referral',
            icon: Share2,
          },
          {
            title: t('Daily Check-in'),
            url: '/checkin',
            icon: Calendar,
          },
          {
            title: t('Settings'),
            url: '/profile',
            icon: UserCog,
          },
          {
            title: t('Security & Access'),
            url: '/security',
            icon: ShieldCheck,
          },
        ],
      },
      {
        id: 'organization',
        title: t('Organization'),
        items: [
          {
            title: t('Organization'),
            url: '/organization',
            icon: Building2,
          },
        ],
      },
      {
        id: 'admin',
        title: t('Admin'),
        items: [
          {
            title: t('Channels'),
            url: '/channels',
            icon: Route,
          },
          {
            title: t('Models'),
            url: '/models/metadata',
            icon: Box,
          },
          {
            title: t('Sidebar Monitor'),
            url: '/upstream-monitor',
            // 监测=上游健康与可用性，用心跳图标；Activity 保留给看板里的
            // 请求数指标，避免同一图标在导航里同时代表两种语义。
            icon: HeartPulse,
          },
          {
            title: t('Users'),
            url: '/users',
            icon: Users,
          },
          {
            title: t('Subscriptions'),
            url: '/subscriptions',
            // 订阅=周期性账单，用票据图标；CreditCard 只保留给系统设置里的
            // 「计费与支付」，两者语义不同不能共用。
            icon: Receipt,
          },
          {
            title: t('Redemption Codes'),
            url: '/redemption-codes',
            icon: Ticket,
          },
          {
            title: t('Sidebar Channel Plugins'),
            url: '/task-plugins',
            icon: PlugZap,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('Request processing'),
            url: '/request-processing',
            icon: Workflow,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('System Info'),
            url: '/system-info',
            icon: ServerCog,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('System Settings'),
            url: '/system-settings/site',
            activeUrls: ['/system-settings'],
            icon: SlidersHorizontal,
            requiredRole: ROLE.SUPER_ADMIN,
          },
        ],
      },
    ],
  }
}

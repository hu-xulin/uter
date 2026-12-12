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
  AreaChart,
  Audit01Icon,
  CalendarCheck01Icon,
  DiscountTag01Icon,
  FileText,
  FlaskConical,
  Key,
  LayoutDashboard,
  LogIn,
  Share2,
  ShieldCheck,
  TaskDone01Icon,
  Ticket,
  Trophy,
  UserCog,
  Wallet,
  type LucideIcon,
} from '@/components/ui/hugeicon-adapter'

/**
 * Title icons for the user-guide chapter cards, keyed by locale-neutral slug.
 *
 * Every entry mirrors the icon the matching console entry uses, so a reader
 * who follows a card lands on a page whose sidebar shows the same glyph:
 * the guide is an index of the product, not a second visual language.
 * Keep this table in the same order and coverage as
 * {@link USER_GUIDE_CHAPTER_SLUGS}; a missing slug falls back to a book.
 *
 * Kept out of the component module so the component file stays fast-refresh
 * safe (it only exports components), and so the consistency test can import
 * the mapping as a contract.
 */
export const CHAPTER_ICONS: Record<string, LucideIcon> = {
  // 登录=Login01，与登录页按钮保持同一图形（用户 2026-12-12 决策）。
  auth: LogIn,
  playground: FlaskConical,
  // 概览=指标总览布局，与侧边栏「概览」一致。
  overview: LayoutDashboard,
  // 数据看板=趋势分析，与侧边栏「数据看板」一致。
  dashboard: AreaChart,
  'api-keys': Key,
  'usage-logs': FileText,
  'audit-logs': Audit01Icon,
  'task-logs': TaskDone01Icon,
  wallet: Wallet,
  // 兑换码 / 推荐计划 / 每日签到与侧边栏同名入口取同一图标。
  redeem: Ticket,
  referral: Share2,
  checkin: CalendarCheck01Icon,
  // 设置=账号设置，与侧边栏「设置」一致。
  profile: UserCog,
  security: ShieldCheck,
  // 定价=折扣价签，与概览快捷操作「定价」一致。
  pricing: DiscountTag01Icon,
  ranking: Trophy,
}

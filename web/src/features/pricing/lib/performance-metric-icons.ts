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
  Cardiogram01Icon,
  Clock03Icon,
  DashboardSpeed01Icon,
  type LucideIcon,
} from '@/components/ui/hugeicon-adapter'

/**
 * 定价页性能三项指标的唯一图标契约。
 *
 * 2026-12-12 用户裁决：TPS 用速度仪表盘，平均延迟用时钟，成功率保持心跳脉冲。
 * 概览指标卡与性能页指标卡必须共用本映射，避免再次出现两项指标同用秒表。
 */
export const PERFORMANCE_METRIC_ICONS = {
  tps: DashboardSpeed01Icon,
  latency: Clock03Icon,
  success: Cardiogram01Icon,
} as const satisfies Record<'tps' | 'latency' | 'success', LucideIcon>

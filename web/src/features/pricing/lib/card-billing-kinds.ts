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
/**
 * 卡片计费种类目录（独立真源模块）。
 *
 * 为什么要单独成文件：`constants.ts`（侧栏筛选选项）与
 * `lib/card-billing-kind.ts`（卡片徽标判定）都需要这份目录，若后者从前者
 * 取值就会形成 `constants → card-billing-kind → billing-mode →
 * dynamic-price → model-helpers → constants` 的循环依赖。本模块不依赖
 * pricing 目录内的任何其他模块，从结构上断开该环。
 *
 * 表内容与后端 `model.CardBillingKindCatalog()` 严格一一对应：标识、
 * 展示文案键与计量族都必须逐项一致，后端判定结果与前端展示选项才不会漂移。
 *
 * labelKey 采用「key 即英文原文」约定：key 本身就是英文展示名，翻译由
 * i18n 语言包提供（en 语言的译文与 key 相同）。
 */

/** 卡片计费种类的稳定标识，与后端 `model.CardBillingKind` 对应。 */
export type CardBillingKind =
  | "token_single"
  | "token_context"
  | "token_time_gated"
  | "token_ratio"
  | "image_token"
  | "image_call"
  | "image_second"
  | "video_second"
  | "video_call"
  | "audio_second"
  | "audio_call"
  | "token_call";

/** 计量单位族，与形态维度正交，供侧栏聚合筛选使用。 */
export type CardMetering = "token" | "request" | "image" | "second";

export type CardBillingKindInfo = {
  kind: CardBillingKind;
  /** i18n 键（key 即英文原文）。 */
  labelKey: string;
  metering: CardMetering;
};

/**
 * 计费种类真源表：与后端 `model.CardBillingKindCatalog()` 保持一致。
 *
 * 每一项都必须在此登记，侧栏筛选与卡片徽标共用该表，避免两处漂移。
 */
export const CARD_BILLING_KINDS: readonly CardBillingKindInfo[] = [
  {
    kind: "token_single",
    labelKey: "Token metering",
    metering: "token",
  },
  {
    kind: "token_context",
    labelKey: "Tiered metering",
    metering: "token",
  },
  {
    kind: "token_time_gated",
    labelKey: "Time-tiered",
    metering: "token",
  },
  {
    kind: "token_ratio",
    labelKey: "Group metering",
    metering: "token",
  },
  {
    kind: "image_token",
    labelKey: "Image billing",
    metering: "token",
  },
  {
    kind: "image_call",
    labelKey: "Image metering",
    metering: "image",
  },
  {
    kind: "image_second",
    labelKey: "Second metering",
    metering: "second",
  },
  {
    kind: "video_second",
    labelKey: "Second metering",
    metering: "second",
  },
  {
    kind: "video_call",
    labelKey: "Request metering",
    metering: "request",
  },
  {
    kind: "audio_second",
    labelKey: "Second metering",
    metering: "second",
  },
  {
    kind: "audio_call",
    labelKey: "Request metering",
    metering: "request",
  },
  {
    kind: "token_call",
    labelKey: "Task metering",
    metering: "request",
  },
];

/**
 * 同名计费种类合并后的侧栏显示组（2026-12-11 用户决策）。
 *
 * 「同名的合在一起」：12 种计费种类改名后，按展示文案键聚合成 9 个
 * 筛选选项——「按秒收费」合并 image_second / video_second / audio_second，
 * 「按次收费」合并 video_call / audio_call。组代表取真源表中首个同名种类，
 * 侧栏筛选值、URL 值与归一化目标都使用代表值；组内成员共同参与计数与过滤，
 * 避免同名选项重复出现或筛选漏项。
 */
export type CardBillingGroup = {
  /** 组代表 kind：侧栏筛选值与 URL 值。 */
  representative: CardBillingKind;
  /** 组内所有同名种类共享的展示文案键。 */
  labelKey: string;
  /** 组内全部计费种类。 */
  members: readonly CardBillingKind[];
};

function buildCardBillingGroups(): readonly CardBillingGroup[] {
  const groups: CardBillingGroup[] = []
  const byLabelKey = new Map<string, CardBillingGroup>()
  for (const info of CARD_BILLING_KINDS) {
    const group = byLabelKey.get(info.labelKey)
    if (group) {
      ;(group.members as CardBillingKind[]).push(info.kind)
      continue
    }
    const created: CardBillingGroup = {
      representative: info.kind,
      labelKey: info.labelKey,
      members: [info.kind],
    }
    groups.push(created)
    byLabelKey.set(info.labelKey, created)
  }
  return groups
}

/** 9 个合并后的显示组，顺序与真源表一致。 */
export const CARD_BILLING_GROUPS = buildCardBillingGroups()

/** 组代表 kind → 显示组。 */
const GROUP_BY_REPRESENTATIVE = new Map(
  CARD_BILLING_GROUPS.map((group) => [group.representative, group] as const)
)

/** 任意计费种类 → 其所在显示组的代表 kind。 */
const REPRESENTATIVE_BY_MEMBER = new Map(
  CARD_BILLING_GROUPS.flatMap((group) =>
    group.members.map((member) => [member, group.representative] as const)
  )
)

/** 取某组代表 kind 对应的显示组（含全部成员）。 */
export function cardBillingGroupOf(
  representative: string
): CardBillingGroup | undefined {
  return GROUP_BY_REPRESENTATIVE.get(representative as CardBillingKind)
}

/** 把任意计费种类归一化到其显示组代表值；未知值原样返回。 */
export function toCardBillingGroupRepresentative(value: string): string {
  return REPRESENTATIVE_BY_MEMBER.get(value as CardBillingKind) ?? value
}

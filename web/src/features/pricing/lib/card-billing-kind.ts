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
import type { PricingModel } from "../types";
import { parseTiersFromExpr } from "./billing-expr";
import { getBillingMetering, type BillingMetering } from "./billing-mode";
import {
  CARD_BILLING_KINDS,
  type CardBillingKind,
  type CardBillingKindInfo,
  type CardMetering,
} from "./card-billing-kinds";

/**
 * 卡片计费种类（前端镜像）。
 *
 * 标识与后端 `model.CardBillingKind` 严格一一对应；后端在定价数据里下发
 * `card_billing_kind`，前端优先采用后端判定结果，后端缺字段时才回退到本地
 * 推导，保证卡片标签与上游计费形态一致。
 *
 * 形态与计量单位是两个维度：
 *   - 计量单位（token / request / image / second）决定「按什么收」；
 *   - 计费形态（单档 / 上下文多档 / 时段门控 / 图像 token / 纯倍率 …）
 *     决定「怎么算」。
 * 旧徽标只表达计量单位，导致「按 token 计费的图像模型」与「按 token 计费的
 * 文本模型」在卡片上完全一样。新体系用 `<形态>_<单位>` 的标识同时承载两者。
 */
export type { CardBillingKind, CardBillingKindInfo, CardMetering };
export { CARD_BILLING_KINDS };

const CARD_BILLING_KIND_BY_ID = new Map<CardBillingKind, CardBillingKindInfo>(
  CARD_BILLING_KINDS.map((info) => [info.kind, info]),
);

export function cardBillingKindInfo(
  kind: CardBillingKind,
): CardBillingKindInfo | undefined {
  return CARD_BILLING_KIND_BY_ID.get(kind);
}

export function isCardBillingKind(value: unknown): value is CardBillingKind {
  return (
    typeof value === "string" &&
    CARD_BILLING_KIND_BY_ID.has(value as CardBillingKind)
  );
}

/**
 * 卡片的计费种类判定结果。
 *
 * `kind` 用于渲染徽标；`metering` 保留原有的计量口径，供既有筛选与
 * 「按量 / 按次 / 按张 / 按秒 / 分时」逻辑继续复用，无需两套判定。
 */
export type CardBilling = {
  kind: CardBillingKind;
  metering: BillingMetering;
  /** 后端是否给出了权威判定结果。 */
  fromBackend: boolean;
};

/**
 * 后端下发的计费种类（后端权威，前端不重复推导）。
 */
export function backendCardBillingKind(
  model: PricingModel,
): CardBillingKind | undefined {
  const raw = (model as { card_billing_kind?: string }).card_billing_kind;
  return isCardBillingKind(raw) ? raw : undefined;
}

/**
 * 本地回退判定：后端未下发计费种类时用真实字段推导。
 *
 * 判据与后端一致：
 *   1. 表达式含图像维度 img/img_o（含插件变体）→ image_token（优先于固定价）
 *   2. 固定价（quota_type=1）→ 按次绝对价，按媒体族分流
 *   3. 按秒价 → 按秒，按媒体族分流
 *   4. 图像族 + schema 按件计量 → image_call（按张）
 *   5. 表达式含时间函数 → token_time_gated
 *   6. 表达式多档且含长度比较 → token_context
 *   7. 其余可执行表达式 → token_single
 *   8. 无表达式 → token_ratio
 */
export function deriveCardBillingKind(model: PricingModel): CardBillingKind {
  const expr = model.billing_expr ?? "";
  const variantExprs = (model.billing_plugin_variants ?? [])
    .map((variant) => variant.billing_expr ?? "")
    .filter((value) => value.trim().length > 0);

  if (exprHasImageDimension(expr) || variantExprs.some(exprHasImageDimension)) {
    return "image_token";
  }

  if (model.quota_type === 1) {
    if (isImageFamily(model)) return "image_call";
    if (isVideoFamily(model)) return "video_call";
    if (isAudioFamily(model)) return "audio_call";
    return "token_call";
  }

  if ((model.channel_internal_per_second_usd ?? 0) > 0) {
    if (isImageFamily(model)) return "image_second";
    if (isAudioModel(model)) return "audio_second";
    return "video_second";
  }

  // 图像族 + schema 按件计量 → 按张计费（上游「图片生成单价」）。
  if (isImageFamily(model) && hasCountUnit(model)) return "image_call";
  // 表达式按图片张数计价 → 按张计费（wan2.2-s2v-detect 无 schema，
  // 只有 u("image_count") 能证明它按张计费）。
  if (
    exprHasImageCountUsage(expr) ||
    variantExprs.some(exprHasImageCountUsage)
  ) {
    return "image_call";
  }

  if (!expr.trim()) return "token_ratio";

  if (exprHasTimeFunction(expr)) return "token_time_gated";

  if (exprHasContextBranch(expr)) return "token_context";

  if (exprHasTaskBranch(expr)) {
    // 任务分支按用量键分流：token 维度仍是单档 token 计价，
    // 只有按秒（seconds/duration）或按张（image_count）才是任务形态。
    if (exprHasTokenUsage(expr)) return "token_single";
    return isImageFamily(model) ? "image_second" : "video_second";
  }

  return "token_single";
}

/**
 * 卡片的计费种类。
 *
 * 后端判定优先；后端缺字段（历史缓存、非 Uter-Router 渠道）时回退本地推导，
 * 保证任何来源的模型都有确定的标签。
 */
export function getCardBilling(model: PricingModel): CardBilling {
  const backend = backendCardBillingKind(model);
  const metering = getBillingMetering(model);
  if (backend) {
    return { kind: backend, metering, fromBackend: true };
  }
  return {
    kind: deriveCardBillingKind(model),
    metering,
    fromBackend: false,
  };
}

/** 表达式是否引用图像维度变量 img / img_o。 */
export function exprHasImageDimension(expr: string): boolean {
  if (!expr.trim()) return false;
  return /\bimg_o\b/.test(expr) || /\bimg\b/.test(expr);
}

/** 表达式是否引用时间函数（hour/minute/weekday/month/day）。 */
export function exprHasTimeFunction(expr: string): boolean {
  if (!expr.trim()) return false;
  return /\b(hour|minute|weekday|month|day)\s*\(/.test(expr);
}

/**
 * 表达式是否为上下文多档。
 *
 * 必须同时满足「多档」（tier 数量 > 1）与「长度比较」：单档表达式同样引用
 * p（输入 token），变量存在不足以证明分档。
 */
export function exprHasContextBranch(expr: string): boolean {
  if (!expr.trim()) return false;
  const tiers = parseTiersFromExpr(expr);
  if (tiers.length < 2) return false;
  const hasLengthVar = /\blen\b/.test(expr) || /\bp\b/.test(expr);
  if (!hasLengthVar) return false;
  return /<=|>=|<|>/.test(expr);
}

/**
 * 表达式是否含任务参数分支（分辨率等请求侧选档）。
 *
 * 判据与后端一致：表达式引用了请求侧函数（param / header / u）。这些函数
 * 只能出现在按请求参数选档的任务表达式里——单档与上下文表达式都不会用到。
 *
 * 说明：前端编译器的 requestRules 面向的是独立的请求规则语法，对
 * `has(lower(param(...)))` 这类内联任务分支不产出条目，故此处以函数引用为准。
 */
export function exprHasTaskBranch(expr: string): boolean {
  if (!expr.trim()) return false;
  return /\b(param|header|u)\s*\(/.test(expr);
}

/**
 * 表达式是否按「图片张数」计价。
 *
 * 判据是表达式里 `u("...")` 引用的用量键名包含图片张数特征
 * （image_count 等）。上游「图片生成单价」正是按张计费，例如
 * `tier("official-image", u("image_count") * 0.00048)`。
 */
const IMAGE_COUNT_USAGE_PATTERN =
  /image.*count|count.*image|image_num|image_size/i;

export function exprHasImageCountUsage(expr: string): boolean {
  if (!expr.trim()) return false;
  for (const key of exprUsageKeys(expr)) {
    if (IMAGE_COUNT_USAGE_PATTERN.test(key)) return true;
  }
  return false;
}

/**
 * 表达式是否按 token 维度计价。
 *
 * 判据是 `u("...")` 引用的用量键名含 token（如 `u("tokens")`）：这类模型
 * 计量的是 token 数，属单档 token 计价，不能因为「引用了 u()」就被当成
 * 按秒的任务模型。
 */
export function exprHasTokenUsage(expr: string): boolean {
  if (!expr.trim()) return false;
  return exprUsageKeys(expr).some((key) => key.toLowerCase().includes("token"));
}

/** 提取表达式中 `u("...")` 引用的用量键。 */
function exprUsageKeys(expr: string): string[] {
  const usagePattern = /\bu\(\s*["']([^"']+)["']\s*\)/g;
  const keys: string[] = [];
  for (const match of expr.matchAll(usagePattern)) {
    if (match[1]) keys.push(match[1]);
  }
  return keys;
}

function categoryFamily(model: PricingModel): string {
  return (model.category ?? "").trim().toLowerCase();
}

export function isImageFamily(model: PricingModel): boolean {
  return ["image", "image-generation", "image_generation"].includes(
    categoryFamily(model),
  );
}

export function isVideoFamily(model: PricingModel): boolean {
  return ["video", "video-generation", "video_generation"].includes(
    categoryFamily(model),
  );
}

export function isAudioFamily(model: PricingModel): boolean {
  return ["audio", "realtime", "speech", "asr"].includes(categoryFamily(model));
}

/**
 * 语音/音频模型的命名特征。
 *
 * 部分语音识别模型挂在 chat 类别下（fun-asr、paraformer-v2、qwen3-asr-flash），
 * 只看 category 无法识别它们属于音频族；这类模型按**音频秒**计费，
 * 判成视频按秒会在卡片上显示错误单位。
 */
const AUDIO_MODEL_PATTERN = /asr|audio|speech|voice|transcribe|paraformer/i;

/**
 * 模型是否属于音频族。
 *
 * 类别命中即成立；chat 类别下的语音模型靠命名特征补齐。
 */
export function isAudioModel(model: PricingModel): boolean {
  if (isAudioFamily(model)) return true;
  return AUDIO_MODEL_PATTERN.test(model.model_name ?? "");
}

/**
 * schema 计量单位里是否有「按件计费」的单位。
 *
 * count / image / credit 都是按件（按张）计量：上游「图片生成单价」的
 * 单位正是 count（张）。
 */
export function hasCountUnit(model: PricingModel): boolean {
  const schemas = [
    model.billing_usage_schema ?? {},
    ...(model.billing_plugin_variants ?? []).map(
      (variant) => variant.billing_usage_schema ?? {},
    ),
  ];
  for (const schema of schemas) {
    for (const field of Object.values(schema)) {
      if (field.type !== "number") continue;
      // 后端 wire 层 unit 是 string，枚举集合比前端 BillingUsageUnit 更宽
      // （image/credit 由后端判据消费）。此处按字符串比对，避免窄类型误伤。
      const unit: string | undefined = field.unit;
      if (unit === "count" || unit === "image" || unit === "credit") {
        return true;
      }
    }
  }
  return false;
}

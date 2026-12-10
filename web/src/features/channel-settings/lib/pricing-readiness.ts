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
import type { ChannelModelPricingRecord } from '../types'
import { canDisplayChannelPrice } from './channel-price-display'
import { resolveBillingIdentity } from './model-mapping-validation'

export interface SelectedPricingReadiness {
  /** Number of models the operator selected for this channel. */
  selected: number
  /** Selected models that already have a billable sale price. */
  configured: number
  /** Selected models whose price rows all carry a fetched official price. */
  officialFetched: number
  /** Selected models whose price rows all carry a displayable channel quote. */
  channelQuoteFetched: number
  /**
   * Selected models that have a catalogue row but no billable price yet.
   * These are exactly the models the server refuses to publish
   * (`draftPublishBlockers`), so the UI must not offer to submit them.
   */
  blocking: string[]
  /**
   * Selected models without any catalogue row. The server does not block on
   * them (it only inspects existing rows), but they cannot bill either, so
   * they are reported as pending work.
   */
  missing: string[]
  /** Every selected model that still needs a price: blocking + missing. */
  pending: string[]
}

const MISSING = 'missing'

export const PRICE_ANOMALY_OFFICIAL_UNAVAILABLE = 'OFFICIAL_PRICE_UNAVAILABLE'
export const PRICE_ANOMALY_CHANNEL_UNAVAILABLE = 'CHANNEL_PRICE_UNAVAILABLE'

// These reasons are emitted only after a price source was actually queried and
// positively reported no price. Reasons such as a failed exchange-rate lookup
// or an unsupported shape mean "we could not derive it", not "the channel has
// no price", and must never become a label.
const CONFIRMED_OFFICIAL_ABSENCE_REASONS = new Set([
  'catalog lists no price',
  'ABSENT_ABSOLUTE_PRICE',
  'NO_USABLE_RATIO',
])
const CONFIRMED_CHANNEL_ABSENCE_REASONS = new Set([
  'NO_UPSTREAM_DISCOUNT',
  'NO_USABLE_RATIO',
])

/**
 * Build a per-billing-identity label map for the upstream picker. A label is
 * added only when the backend already exposed `price_anomalies` or when a
 * successfully fetched official view carries an explicit "no price" reason.
 * A missing row, failed request or derivation error stays unlabelled.
 */
export function modelPriceAnomalies(
  records: ChannelModelPricingRecord[],
  modelMapping?: string
): Record<string, string[]> {
  const mapping = parseReadinessMapping(modelMapping)
  const byModel: Record<string, Set<string>> = {}
  const add = (identity: string, code: string) => {
    if (!byModel[identity]) byModel[identity] = new Set()
    byModel[identity].add(code)
  }
  for (const record of records) {
    const identity = billingIdentity(record.model_name, mapping)
    if (!identity) continue
    for (const code of record.price_anomalies ?? []) {
      if (
        code === PRICE_ANOMALY_OFFICIAL_UNAVAILABLE ||
        code === PRICE_ANOMALY_CHANNEL_UNAVAILABLE
      ) {
        add(identity, code)
      }
    }
    const official = record.official
    if (!official || !official.fetched_at || !official.source) continue
    const reasons = new Set(
      (official.review_reasons ?? []).map((reason) => reason.trim())
    )
    const hasConfirmedOfficialAbsence = [
      ...CONFIRMED_OFFICIAL_ABSENCE_REASONS,
    ].some((reason) => reasons.has(reason))
    const hasConfirmedChannelAbsence =
      [...CONFIRMED_CHANNEL_ABSENCE_REASONS].some((reason) =>
        reasons.has(reason)
      ) ||
      (reasons.has('catalog lists no price') &&
        String(record.pricing_source || '')
          .trim()
          .toLowerCase() === 'bailian-channel')
    if (hasConfirmedOfficialAbsence) {
      add(identity, PRICE_ANOMALY_OFFICIAL_UNAVAILABLE)
    }
    if (hasConfirmedChannelAbsence) {
      add(identity, PRICE_ANOMALY_CHANNEL_UNAVAILABLE)
    }
  }
  const result: Record<string, string[]> = {}
  for (const [identity, codes] of Object.entries(byModel)) {
    result[identity] = [
      ...(codes.has(PRICE_ANOMALY_OFFICIAL_UNAVAILABLE)
        ? [PRICE_ANOMALY_OFFICIAL_UNAVAILABLE]
        : []),
      ...(codes.has(PRICE_ANOMALY_CHANNEL_UNAVAILABLE)
        ? [PRICE_ANOMALY_CHANNEL_UNAVAILABLE]
        : []),
    ]
  }
  return result
}

// A configured row means the model can bill. Any other status (needs_review,
// official_only, ...) has no sale price yet, so the model is not billable and
// publishing would either block on the server or silently under-bill.
function isConfigured(status: string): boolean {
  return status === 'configured'
}

function formatPending(model: string, status: string): string {
  return `${model} (${status})`
}

function hasFetchedOfficialPrice(record: ChannelModelPricingRecord): boolean {
  return Boolean(record.official && record.official.fetched_at > 0)
}

function countFetched(
  flags: Map<string, boolean>,
  wanted: Map<string, string>
): number {
  let count = 0
  for (const identity of wanted.values()) {
    if (flags.get(identity)) count++
  }
  return count
}

/**
 * Parse a channel's model_mapping into the plain string map the resolver
 * needs. A malformed mapping is ignored rather than guessed — readiness then
 * falls back to exact-name matching, which is the conservative behavior.
 */
function parseReadinessMapping(
  modelMapping?: string
): Record<string, string> | null {
  if (!modelMapping?.trim()) return null
  let parsed: unknown
  try {
    parsed = JSON.parse(modelMapping)
  } catch {
    return null
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return null
  }
  if (Object.values(parsed).some((value) => typeof value !== 'string')) {
    return null
  }
  return parsed as Record<string, string>
}

/**
 * The identity a name bills under. A redirect alias and its upstream name are
 * the same billable model: the catalogue row may still be keyed by the upstream
 * name while the channel publishes the alias, or vice versa. The mapping can
 * be authored in either direction (see `resolveBillingIdentity`), so both
 * sides are normalized through the undirected component rather than a
 * one-way chain. A broken/self mapping falls back to the trimmed name and can
 * never invent a match.
 */
function billingIdentity(
  name: string,
  mapping: Record<string, string> | null
): string {
  return resolveBillingIdentity(name, mapping)
}

/**
 * Summarize publish readiness for the models the operator actually selected.
 *
 * The draft catalogue sync writes the whole upstream directory, so rows for
 * models the channel never serves are expected and must not be reported here —
 * this mirrors `draftPublishBlockers` on the server, which only inspects
 * `channel.Models`.
 *
 * The server walks rows one by one and blocks on the first row of a selected
 * model that is not `configured`, so a model with one configured and one
 * review-only row is still blocked. This summary keeps the same rule: a
 * model is billable only when every one of its rows is configured.
 *
 * `modelMapping` makes the match redirect-aware: an alias and its upstream
 * name share one billing identity, so a redirected model is not reported as
 * missing when its catalogue row exists under the other name.
 */
/**
 * Keep only upstream models the channel can actually bill. This is the
 * discovery-list counterpart of `summarizeSelectedPricingReadiness`: a model
 * with no price row, an official-only row or a needs-review row must never be
 * offered for selection, otherwise the operator can select a model that every
 * relay call rejects at settlement time.
 *
 * Redirect aliases share a billing identity with their upstream name, so the
 * filter matches the same identity the readiness summary uses.
 */
export function filterModelsWithBillablePrice(
  records: ChannelModelPricingRecord[],
  models: string[],
  modelMapping?: string
): string[] {
  const mapping = parseReadinessMapping(modelMapping)
  const configured = new Set<string>()
  const blocked = new Set<string>()
  for (const record of records) {
    const identity = billingIdentity(record.model_name, mapping)
    if (isConfigured(record.pricing_status)) configured.add(identity)
    else blocked.add(identity)
  }
  for (const identity of blocked) configured.delete(identity)
  return models.filter((model) => {
    const trimmed = model.trim()
    return Boolean(trimmed) && configured.has(billingIdentity(trimmed, mapping))
  })
}

/**
 * Pick the rows the readiness summary must inspect. Uter-API creation now
 * auto-provisions a disabled draft channel, so `effectiveChannelId` is already
 * set while the only prices the operator has seen still come from the public
 * catalogue preview. Reading the empty draft table in that state reports every
 * selected model as missing even though the preview shows official and channel
 * prices for all of them. Prefer the preview whenever it has rows; use saved
 * rows only when no preview is available (edit flow, other providers).
 */
export function selectPricingRowsForReadiness(
  previewRows: ChannelModelPricingRecord[],
  savedRows: ChannelModelPricingRecord[],
  preferPreview: boolean
): ChannelModelPricingRecord[] {
  return preferPreview && previewRows.length > 0 ? previewRows : savedRows
}

/**
 * 批量定价预览只展示渠道真正选择的模型。草稿同步会把整份上游目录写进
 * 价格表，直接渲染 preview.items 会把 27 个已选模型淹没在 159 条目录行里
 * （截图所见）。重定向别名与上游原名共用计费身份，因此两边都要能匹配。
 *
 * 待配置价格（毛利异常或缺采购价）的行排在最前面，让操作员一打开预览
 * 就先看到阻断发布的项目。没有传已选模型时保持原样，避免草稿尚未确定
 * 模型范围时误隐藏全部预览。
 */
export function selectPreviewItemsForSelectedModels<
  T extends {
    model_name: string
    dimension_margins?: Array<{ issue?: string }>
    protection_state?: string
  },
>(
  items: T[],
  selectedModels: string[] | undefined,
  modelMapping?: string
): T[] {
  const selected = (selectedModels ?? [])
    .map((name) => name.trim())
    .filter(Boolean)
  if (selected.length === 0) return items
  const mapping = parseReadinessMapping(modelMapping)
  const identities = new Set(
    selected.map((name) => billingIdentity(name, mapping))
  )
  const visible = items.filter((item) =>
    identities.has(billingIdentity(item.model_name, mapping))
  )
  const needsAttention = (item: T): boolean =>
    item.protection_state === 'blocked' ||
    Boolean(item.dimension_margins?.some((margin) => Boolean(margin.issue)))
  return [
    ...visible.filter(needsAttention),
    ...visible.filter((item) => !needsAttention(item)),
  ]
}

export function summarizeSelectedPricingReadiness(
  records: ChannelModelPricingRecord[],
  selectedModels: string[],
  modelMapping?: string
): SelectedPricingReadiness {
  const mapping = parseReadinessMapping(modelMapping)
  // Keep the original selected name for display, but index rows by the
  // identity they bill under so an alias matches its upstream price row.
  const wanted = new Map<string, string>()
  for (const name of selectedModels) {
    const trimmed = name.trim()
    if (trimmed) wanted.set(trimmed, billingIdentity(trimmed, mapping))
  }

  // Duplicate rows per model are possible (one per provider identity). The
  // worst status wins, so a review-only duplicate cannot hide behind a
  // configured row the way it would on the server. A chain that resolves to
  // the same tail counts as a duplicate of that identity.
  const byModel = new Map<string, string>()
  const officialByModel = new Map<string, boolean>()
  const channelByModel = new Map<string, boolean>()
  for (const record of records) {
    const identity = billingIdentity(record.model_name, mapping)
    let matched = false
    for (const wantedIdentity of wanted.values()) {
      if (wantedIdentity === identity) {
        matched = true
        break
      }
    }
    if (!matched) continue
    const previous = byModel.get(identity)
    if (previous == null || isConfigured(previous)) {
      byModel.set(identity, record.pricing_status)
    }
    // Same worst-wins rule as the status: a selected model counts as quoted
    // only when every one of its price rows carries that price. Once a row
    // lacks it, later duplicates cannot restore the count.
    if (officialByModel.get(identity) !== false) {
      officialByModel.set(identity, hasFetchedOfficialPrice(record))
    }
    if (channelByModel.get(identity) !== false) {
      channelByModel.set(identity, canDisplayChannelPrice(record))
    }
  }

  const blocking: string[] = []
  const missing: string[] = []
  let configured = 0
  for (const [name, identity] of wanted) {
    const status = byModel.get(identity)
    if (status == null) {
      missing.push(formatPending(name, MISSING))
      continue
    }
    if (isConfigured(status)) {
      configured++
      continue
    }
    blocking.push(formatPending(name, status))
  }

  return {
    selected: wanted.size,
    configured,
    officialFetched: countFetched(officialByModel, wanted),
    channelQuoteFetched: countFetched(channelByModel, wanted),
    blocking,
    missing,
    pending: [...blocking, ...missing],
  }
}

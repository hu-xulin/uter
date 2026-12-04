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
package model

import (
	"encoding/json"
	"strings"
	"time"
)

// officialEvidenceFreshnessTTL 是维度级官方价可标 VERIFIED 的最长有效期。
// 超期后保留 last-known-good，但只允许标 STALE；来源/价格必须重新验证才能
// 回到 VERIFIED（方案 §2.1 D5 / §3.3 四状态语义）。
const officialEvidenceFreshnessTTL = 24 * time.Hour

// officialEvidenceClockSkew 容忍客户端/上游轻微时钟偏差；明显未来时间不得
// 借 TTL 漏洞冒充新鲜价。
const officialEvidenceClockSkew = 5 * time.Minute

// applyOfficialPriceEvidence 把官方价同步写入的唯一入口接上逐维证据。
// 只有来源身份、模型身份、抓取时间、原始内容哈希与标准化价格都成立时，
// 一个维度才可能被标为 VERIFIED；跨来源冲突会把该维度降为 NEEDS_REVIEW。
// 任何解析失败都保留原始 JSON，由既有写入门禁继续 fail-closed。
func applyOfficialPriceEvidence(record *ChannelOfficialPricingRecord, existing *ChannelModelPricing) {
	raw := strings.TrimSpace(record.NormalizedPricing)
	if raw == "" {
		return
	}
	var view ChannelOfficialPricing
	if err := json.Unmarshal([]byte(raw), &view); err != nil {
		return
	}
	eligible := officialEvidenceSourceEligible(record, view)
	// §2.3：官方字段写入的身份守卫。无法归类的 PriceKind 不得被当成官方
	// 标价写进证据链；该记录降为 NEEDS_REVIEW 并保留原始 JSON 供人工复核。
	if err := GuardOfficialFieldWrite(view); err != nil {
		view.NeedsReview = true
		view.ReviewReasons = append(view.ReviewReasons, err.Error())
		eligible = false
	}
	// §3.5：先由计费类型转换器声明价格身份。倍率推导价、未知形状都不得
	// 借 tier 金额进入官方证据，即使来源名看起来像厂商官方页。
	conversion, convertErr := ConvertOfficialPriceView(view)
	if convertErr != nil || !conversion.OfficialEligible {
		eligible = false
	}
	evidence := buildOfficialPriceEvidence(record, view, eligible)

	// §9.2：先判断是否存在 last-known-good。只有历史上真的验证过，过期快照
	// 才允许降为 LAST_KNOWN_GOOD；从未验证过的数据只能是 STALE。
	knownGood := false
	if existing != nil && strings.TrimSpace(existing.NormalizedPricing) != "" {
		var previousView ChannelOfficialPricing
		if err := json.Unmarshal([]byte(existing.NormalizedPricing), &previousView); err == nil {
			knownGood = ParsePriceVerificationStatus(previousView.VerificationStatus) == PriceVerificationVerified ||
				len(previousView.Evidence) > 0 && officialEvidenceSetStatus(previousView.Evidence) == PriceVerificationVerified
		}
	}

	if existing != nil && strings.TrimSpace(existing.NormalizedPricing) != "" {
		var previous ChannelOfficialPricing
		if err := json.Unmarshal([]byte(existing.NormalizedPricing), &previous); err == nil {
			for dimension, incoming := range evidence {
				old, ok := previous.Evidence[dimension]
				if !ok {
					continue
				}
				result := (PriceConsistencyGuard{}).Compare(old, incoming)
				if IsBlocking(result) {
					incoming.Status = PriceVerificationNeedsReview
					incoming.RawEvidenceRef = strings.TrimSpace(incoming.RawEvidenceRef + " consistency=" + string(result.Outcome))
					evidence[dimension] = incoming
					view.ReviewReasons = append(view.ReviewReasons,
						"official evidence conflict on "+string(dimension)+": "+result.Reason)
					// §3.4：冲突必须落到模型级 NeedsReview 上。只写
					// ReviewReasons 而不置位会让 IncomingChannelPricingStatus
					// 仍然按 configured/official_only 放行，冲突被静默吞掉。
					view.NeedsReview = true
				}
			}
			// §14：仅 Input 更新的不完整批次不得静默抹掉历史维度证据。
			// 上次有 Output/Cache、这次只给 Input 时，缺失维度保留为 STALE
			// （本次未核实），并把整条记录降为 NEEDS_REVIEW，禁止自动发布。
			// 若历史上也没有该维度，则属于该计费类型本来就不产出此维度，
			// 不在这里误报。
			for dimension, old := range previous.Evidence {
				if _, refreshed := evidence[dimension]; refreshed {
					continue
				}
				old.Status = PriceVerificationStale
				old.RawEvidenceRef = strings.TrimSpace(old.RawEvidenceRef + " incomplete_batch")
				evidence[dimension] = old
				view.NeedsReview = true
				view.ReviewReasons = append(view.ReviewReasons,
					"incomplete official batch: dimension "+string(dimension)+" was not refreshed")
			}
		}
	}

	view.Evidence = evidence
	// §13.3：定价卡片展示的来源 URL 必须是证据链里的真实来源，不能用
	// 「当前渠道名」或客户端拼出来的地址冒充。
	if url := strings.TrimSpace(evidence[DimensionInput].SourceURL); url != "" {
		view.SourceURL = url
	} else if strings.TrimSpace(view.SourceURL) == "" {
		view.SourceURL = strings.TrimSpace(record.SourceURL)
	}
	setStatus := officialEvidenceSetStatus(evidence)
	// 记录级复核标记必须压过证据级状态：冲突、不完整批次、身份守卫拒绝
	// 都把 NeedsReview 置位，此时模型级状态不能退回 STALE/UNVERIFIED，
	// 否则下游只看 VerificationStatus 的地方会把待复核价格当成可展示快照。
	if view.NeedsReview {
		setStatus = PriceVerificationNeedsReview
	}
	view.VerificationStatus = string(setStatus)
	view.FreshnessState = string(ResolvePriceFreshness(setStatus, knownGood))
	encoded, err := json.Marshal(&view)
	if err != nil {
		return
	}
	record.NormalizedPricing = string(encoded)
}

func officialEvidenceSourceEligible(record *ChannelOfficialPricingRecord, view ChannelOfficialPricing) bool {
	source := strings.TrimSpace(record.Source)
	if IsBailianHelpCenterOfficialSource(source) {
		// §5.3：百炼帮助中心只对阿里自有模型构成官方价证据，第三方模型
		// 即使是同一页面抓取，也只能保留渠道报价身份。
		if !IsAlibabaOwnedBailianModel(record.ModelName, record.ModelProvider) {
			return false
		}
	} else if !IsOfficialListingSource(source) {
		return false
	}
	// v1 语义中 ratio 推导价不是官方绝对价，即使来源名字看起来像官方页。
	if strings.TrimSpace(view.PriceKind) != "" && !ClassifyPriceKind(view.PriceKind).OfficialEligible {
		return false
	}
	return true
}

func buildOfficialPriceEvidence(
	record *ChannelOfficialPricingRecord,
	view ChannelOfficialPricing,
	eligible bool,
) map[OfficialPriceDimension]OfficialPriceEvidence {
	evidence := make(map[OfficialPriceDimension]OfficialPriceEvidence)
	rawHash := ComputeRawHash(record.OfficialPricing)
	if rawHash == "" {
		rawHash = ComputeRawHash(record.NormalizedPricing)
	}
	modelKey := strings.TrimSpace(record.ModelName)
	if provider := strings.TrimSpace(record.ModelProvider); provider != "" {
		modelKey = provider + "/" + modelKey
	}
	currency := strings.TrimSpace(record.Currency)
	if currency == "" {
		currency = strings.TrimSpace(view.Currency)
	}
	unit := strings.TrimSpace(view.Unit)
	fetchedAt := record.FetchedAt
	sourceURL := strings.TrimSpace(record.SourceURL)
	serviceTier := strings.TrimSpace(record.ServiceTier)
	if serviceTier == "" {
		serviceTier = strings.TrimSpace(view.ServiceTier)
	}
	region := strings.TrimSpace(record.Region)
	if region == "" {
		region = strings.TrimSpace(view.Region)
	}

	add := func(dimension OfficialPriceDimension, amount *Money) {
		if amount == nil || amount.IsZero() {
			return
		}
		// RawValue 保留来源精度，NormalizedUSD 是标准化后的展示值：两者
		// 不能写成同一个字符串，否则原始金额在证据链里永久丢失。
		rawValue := strings.TrimSpace(amount.String())
		normalized := strings.TrimSpace(amount.Decimal().Round(6).String())
		if rawValue == "" || rawValue == "NaN" || normalized == "" || normalized == "NaN" {
			return
		}
		status := officialEvidenceStatus(
			eligible, fetchedAt, modelKey, strings.TrimSpace(record.Source),
			currency, unit, rawHash, normalized,
		)
		evidence[dimension] = OfficialPriceEvidence{
			ModelKey:       modelKey,
			Dimension:      dimension,
			SourceType:     strings.TrimSpace(record.Source),
			SourceURL:      sourceURL,
			SourceRecordID: strings.TrimSpace(view.ExpressionHash),
			FetchedAt:      fetchedAt,
			// 官方发布即生效：抓取时间是唯一可证实的生效起点，不能用
			// 客户端时间或当前时间伪造 effective_from。
			EffectiveFrom: fetchedAt,
			// §3.3：来源明示失效期时透传；未声明保持 0（无限期恒成立），不臆造。
			EffectiveUntil: view.EffectiveUntil,
			SourceVersion:  strings.TrimSpace(view.ExpressionHash),
			RawHash:        rawHash,
			RawCurrency:    currency,
			RawUnit:        unit,
			RawValue:       rawValue,
			NormalizedUSD:  normalized,
			Status:         status,
			Region:         region,
			ServiceTier:    serviceTier,
			ConditionKey:   officialEvidenceConditionKey(dimension),
			RawEvidenceRef: officialEvidenceRef(record.Source, rawHash),
		}
	}

	for _, tier := range view.Tiers {
		add(DimensionInput, tier.InputPerMillionUSD)
		add(DimensionOutput, tier.OutputPerMillionUSD)
		add(DimensionCacheRead, tier.CachePerMillionUSD)
		add(DimensionCacheWrite, tier.CreateCachePerMillionUSD)
		// 当上游把缓存写入按 TTL 分档发布时，默认缓存写入价就是 5m 档，
		// 必须单独成维；只有默认价时不额外产出一个语义重复的维度。
		if tier.CreateCache1hPerMillionUSD != nil || tier.CreateCache12hPerMillionUSD != nil {
			add(DimensionCacheWrite5m, tier.CreateCachePerMillionUSD)
		}
		add(DimensionCacheWrite1h, tier.CreateCache1hPerMillionUSD)
		add(DimensionCacheWrite12h, tier.CreateCache12hPerMillionUSD)
		add(DimensionAudioInput, tier.AudioInputPerMillionUSD)
		add(DimensionAudioOutput, tier.AudioOutputPerMillionUSD)
		add(DimensionImageInput, tier.ImageInputPerMillionUSD)
		add(DimensionImageOutput, tier.ImageOutputPerMillionUSD)
	}
	for _, component := range view.ComponentPrices {
		switch strings.ToLower(strings.TrimSpace(component.Type)) {
		case "per_second", "per-second":
			add(DimensionPerSecond, &component.USD)
		case "per_image", "per-image":
			add(DimensionPerImage, &component.USD)
		case "per_call", "per-call":
			add(DimensionPerCall, &component.USD)
		}
	}
	return evidence
}

// officialEvidenceStatus 是维度证据四状态的唯一判定。VERIFIED 要求来源身份、
// 模型身份、币种/单位、原始内容哈希、标准化值和抓取时间全部成立且在有效期内；
// 曾经可验证但超过 TTL 的快照降为 STALE，证据缺口保持 UNVERIFIED。
func officialEvidenceStatus(
	eligible bool,
	fetchedAt int64,
	modelKey, source, currency, unit, rawHash, normalized string,
) PriceVerificationStatus {
	if !eligible || fetchedAt <= 0 ||
		strings.TrimSpace(modelKey) == "" || strings.TrimSpace(source) == "" ||
		strings.TrimSpace(currency) == "" || strings.TrimSpace(unit) == "" ||
		strings.TrimSpace(rawHash) == "" || strings.TrimSpace(normalized) == "" {
		return PriceVerificationUnverifiedValue
	}
	now := time.Now()
	fetched := time.Unix(fetchedAt, 0)
	if fetched.After(now.Add(officialEvidenceClockSkew)) {
		return PriceVerificationUnverifiedValue
	}
	if now.Sub(fetched) > officialEvidenceFreshnessTTL {
		return PriceVerificationStale
	}
	return PriceVerificationVerified
}

func officialEvidenceRef(source, rawHash string) string {
	if rawHash == "" {
		return ""
	}
	if len(rawHash) > 12 {
		rawHash = rawHash[:12]
	}
	return strings.TrimSpace(source) + ":" + rawHash
}

func officialEvidenceSetStatus(evidence map[OfficialPriceDimension]OfficialPriceEvidence) PriceVerificationStatus {
	if len(evidence) == 0 {
		return PriceVerificationUnverifiedValue
	}
	// 固定优先级，避免 map 遍历顺序决定模型级状态。NEEDS_REVIEW 最严格，
	// 其次是 STALE；只有全部维度 VERIFIED 才允许模型级 VERIFIED。
	hasStale, hasUnverified := false, false
	for _, item := range evidence {
		switch item.Status {
		case PriceVerificationNeedsReview:
			return PriceVerificationNeedsReview
		case PriceVerificationStale:
			hasStale = true
		case PriceVerificationVerified:
			continue
		default:
			hasUnverified = true
		}
	}
	if hasStale {
		return PriceVerificationStale
	}
	if hasUnverified {
		return PriceVerificationUnverifiedValue
	}
	return PriceVerificationVerified
}

// officialEvidenceConditionKey 把维度映射为它的生效条件。条件不同的价格
// 不能直接互相印证（方案 §3.4）：5m/1h/12h 缓存、长上下文、批处理与优先级
// 都是独立条件，而不是同一个维度的不同写法。
func officialEvidenceConditionKey(dimension OfficialPriceDimension) string {
	switch dimension {
	case DimensionCacheWrite5m:
		return "cache_ttl=5m"
	case DimensionCacheWrite1h:
		return "cache_ttl=1h"
	case DimensionCacheWrite12h:
		return "cache_ttl=12h"
	case DimensionLongContext:
		return "context=long"
	case DimensionBatch:
		return "mode=batch"
	case DimensionPriority:
		return "mode=priority"
	default:
		return ""
	}
}

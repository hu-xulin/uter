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
	"strconv"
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

// officialVendorPageEvidenceSourceType 是「写入期出处断言证明这是一手厂商页面
// 标价」的证据来源标签。它必须是语义标签而不是厂商 URL：IsOfficialListingSource
// 只认封闭词表里的词元，docs.anthropic.com 这类原始地址会被判为未知来源；真实
// 地址始终落在 SourceURL 字段。该标签经 ClassifyOfficialSource 归入最高优先级的
// VENDOR_SITE 层，与「厂商自有页面」语义一致。
const officialVendorPageEvidenceSourceType = "vendor-official"

// applyOfficialPriceEvidence 把官方价同步写入的唯一入口接上逐条证据。
// 主存储按 EvidenceKey 索引：同一维度不同档位/条件各自独立，互不覆盖。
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
			// §9.2 冷缓存保护：参考链出处断言只在缓存 FRESH 时给出。缓存冷启动
			// 或抓取失败的那一次同步并没有「推翻」厂商标价，只是「没有新证据」，
			// 因此同一档位、同一金额不得从 VERIFIED 一脚踢回 UNVERIFIED；降为
			// STALE 保留 last-known-good 语义。金额或单位一旦变化立即 fail-closed。
			preserveVerifiedEvidenceOnColdWrite(previous.Evidence, evidence, eligible)
			// §10.3：身份一致才允许比较金额；冲突进 NEEDS_REVIEW，禁止自动选价。
			for evidenceKey, incoming := range evidence {
				old, ok := previous.Evidence[evidenceKey]
				if !ok {
					continue
				}
				result := (PriceConsistencyGuard{}).Compare(old, incoming)
				if IsBlocking(result) {
					incoming.Status = PriceVerificationNeedsReview
					incoming.RawEvidenceRef = strings.TrimSpace(incoming.RawEvidenceRef + " consistency=" + string(result.Outcome))
					evidence[evidenceKey] = incoming
					view.ReviewReasons = append(view.ReviewReasons,
						"official evidence conflict on "+evidenceKey+": "+result.Reason)
					view.NeedsReview = true
				}
			}
			// §10.4：按证据身份保留历史档位。未刷新的证据不能静默丢失；
			// 若本次出现「同条件但身份字段变化」的新证据（来源切换导致单位或
			// 条件键改变），两条都进 NEEDS_REVIEW 等待仲裁，不得自动择优。
			for evidenceKey, old := range previous.Evidence {
				if _, refreshed := evidence[evidenceKey]; refreshed {
					continue
				}
				candidates := officialEvidenceLooseIdentityMatches(evidence, old)
				if len(candidates) > 0 {
					old.Status = PriceVerificationNeedsReview
					old.RawEvidenceRef = strings.TrimSpace(old.RawEvidenceRef + " ambiguous_identity_candidate")
					evidence[evidenceKey] = old
					for _, candidate := range candidates {
						incoming := evidence[candidate]
						incoming.Status = PriceVerificationNeedsReview
						incoming.RawEvidenceRef = strings.TrimSpace(incoming.RawEvidenceRef + " ambiguous_identity_candidate")
						evidence[candidate] = incoming
					}
					view.NeedsReview = true
					view.ReviewReasons = append(view.ReviewReasons,
						"ambiguous official evidence candidates for "+evidenceKey+": "+strings.Join(candidates, ","))
					continue
				}
				old.Status = PriceVerificationStale
				old.RawEvidenceRef = strings.TrimSpace(old.RawEvidenceRef + " incomplete_batch")
				evidence[evidenceKey] = old
				view.NeedsReview = true
				view.ReviewReasons = append(view.ReviewReasons,
					"incomplete official batch: evidence "+evidenceKey+" was not refreshed")
			}
		}
	}

	view.Evidence = evidence
	// 官网官方价只展示：证据链冲突/过期/缺失只更新展示状态与审计原因，
	// 不再把价格行推入 needs_review，也不参与任何计费判断。
	if !hasBillableReviewReason(view.ReviewReasons) {
		view.NeedsReview = false
	}
	// §13.3：定价卡片展示的来源 URL 必须是证据链里的真实来源，不能用
	// 「当前渠道名」或客户端拼出来的地址冒充。
	if ev, ok := firstEvidenceForDimension(evidence, DimensionInput); ok && strings.TrimSpace(ev.SourceURL) != "" {
		view.SourceURL = ev.SourceURL
	} else if strings.TrimSpace(view.SourceURL) == "" {
		view.SourceURL = strings.TrimSpace(record.SourceURL)
	}
	setStatus := officialEvidenceSetStatus(evidence)
	// 记录级复核标记必须压过证据级状态：冲突、不完整批次、身份守卫拒绝
	// 都把 NeedsReview 置位，此时模型级状态不能退回 STALE/UNVERIFIED。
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

// preserveVerifiedEvidenceOnColdWrite 处理「本次写入拿不到出处断言」的降级：
// 只有当新证据与原证据是同一档位、同一金额、同一币种单位，仅仅因为来源资格
// 缺失而判 UNVERIFIED 时，才把它保留为 STALE（last-known-good）。任何数字或
// 口径变化都必须回到 UNVERIFIED，避免过期结论靠自我引用长期存活。
func preserveVerifiedEvidenceOnColdWrite(
	previous map[string]OfficialPriceEvidence,
	evidence map[string]OfficialPriceEvidence,
	eligible bool,
) {
	if eligible || len(previous) == 0 {
		return
	}
	for key, incoming := range evidence {
		if incoming.Status != PriceVerificationUnverifiedValue {
			continue
		}
		old, ok := previous[key]
		if !ok || old.Status != PriceVerificationVerified {
			continue
		}
		if old.RawValue != incoming.RawValue || old.NormalizedUSD != incoming.NormalizedUSD ||
			old.RawCurrency != incoming.RawCurrency || old.RawUnit != incoming.RawUnit {
			continue
		}
		incoming.Status = PriceVerificationStale
		incoming.RawEvidenceRef = strings.TrimSpace(incoming.RawEvidenceRef + " cold_reference_last_known_good")
		evidence[key] = incoming
	}
}

// officialEvidenceLooseIdentityMatches 找出「模型+维度+档位+地区+部署+
// 服务等级相同、但单位/条件/来源不同」的新证据。它们不能被当成缺失档位
// 标 STALE 后与新证据并存，必须进入人工仲裁。
func officialEvidenceLooseIdentityMatches(
	evidence map[string]OfficialPriceEvidence,
	old OfficialPriceEvidence,
) []string {
	keys := make([]string, 0)
	for key, incoming := range evidence {
		if !strings.EqualFold(strings.TrimSpace(incoming.ModelKey), strings.TrimSpace(old.ModelKey)) ||
			incoming.Dimension != old.Dimension ||
			!strings.EqualFold(strings.TrimSpace(incoming.TierKey), strings.TrimSpace(old.TierKey)) ||
			!strings.EqualFold(strings.TrimSpace(incoming.Region), strings.TrimSpace(old.Region)) ||
			!strings.EqualFold(strings.TrimSpace(incoming.Deployment), strings.TrimSpace(old.Deployment)) ||
			!strings.EqualFold(strings.TrimSpace(incoming.ServiceTier), strings.TrimSpace(old.ServiceTier)) {
			continue
		}
		if incoming.BillingUnit == old.BillingUnit && incoming.ConditionKey == old.ConditionKey &&
			incoming.TierMin == old.TierMin && incoming.TierMax == old.TierMax {
			continue
		}
		keys = append(keys, key)
	}
	sortStrings(keys)
	return keys
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// officialEvidenceSourceEligible 回答「这次写入的官方侧金额，有没有可审计的
// 一手来源」。
//
// 缺陷 B 的修复点：资格判定以**写入期出处断言**为准，而不是从落库 JSON 的
// 来源名反推。record.OfficialReference 是 json:"-" 字段，只有采集链能在同一次
// 写入里填上；客户端、历史行、以及把 uterapi 响应体改名为 official 的手段都
// 造不出它。断言要求 VENDOR_PAGE + http(s) 厂商页 URL + 文档哈希 + 抓取时间，
// 缺一即 fail-closed。
//
// 断言缺失时退回既有的来源名判定（UterRoute 自营官方 API、百炼帮助中心等），
// 行为保持原样；百炼第三方模型分支（§5.3）同样保留。最后的 PriceKind 守卫
// 在两条路径之后统一生效：倍率推导价即使带厂商出处，也不是厂商绝对标价。
func officialEvidenceSourceEligible(record *ChannelOfficialPricingRecord, view ChannelOfficialPricing) bool {
	if record.OfficialReference.IsVendorPage() {
		return officialEvidenceKindEligible(view)
	}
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
	return officialEvidenceKindEligible(view)
}

// officialEvidenceKindEligible 是价格身份守卫：v1 语义中 ratio 推导价不是官方
// 绝对价，即使来源名字或出处断言看起来像官方页。
func officialEvidenceKindEligible(view ChannelOfficialPricing) bool {
	if strings.TrimSpace(view.PriceKind) != "" && !ClassifyPriceKind(view.PriceKind).OfficialEligible {
		return false
	}
	return true
}

// evidenceIdentity 是一次 add 调用的档位与条件上下文，逐档独立，不共享
// Dimension 键，因此同一维度的两个档位不会互相覆盖。
type evidenceIdentity struct {
	tierKey     string
	tierMin     string
	tierMax     string
	timeBand    string
	unit        string
	region      string
	deployment  string
	serviceTier string
}

func buildOfficialPriceEvidence(
	record *ChannelOfficialPricingRecord,
	view ChannelOfficialPricing,
	eligible bool,
) map[string]OfficialPriceEvidence {
	evidence := make(map[string]OfficialPriceEvidence)
	rawHash := ComputeRawHash(record.OfficialPricing)
	if rawHash == "" {
		rawHash = ComputeRawHash(record.NormalizedPricing)
	}
	sourceDocumentHash := strings.TrimSpace(record.SourceDocumentHash)
	sourceVersion := rawHash
	if sourceDocumentHash != "" {
		sourceVersion = sourceDocumentHash
	}
	// upstreamHash 保留上游报价记录哈希。出处断言成立时 RawHash 仍须标识
	// 模型报价记录本身，厂商文档哈希单独写入 SourceDocumentHash/SourceVersion，
	// 两种哈希语义不得互相冒充。
	upstreamHash := rawHash
	modelKey := strings.TrimSpace(record.ModelName)
	if provider := strings.TrimSpace(record.ModelProvider); provider != "" {
		modelKey = provider + "/" + modelKey
	}
	currency := strings.TrimSpace(record.Currency)
	if currency == "" {
		currency = strings.TrimSpace(view.Currency)
	}
	serviceTier := strings.TrimSpace(record.ServiceTier)
	if serviceTier == "" {
		serviceTier = strings.TrimSpace(view.ServiceTier)
	}
	region := strings.TrimSpace(record.Region)
	if region == "" {
		region = strings.TrimSpace(view.Region)
	}
	deployment := strings.TrimSpace(record.DeploymentId)
	fetchedAt := record.FetchedAt
	sourceLabel := strings.TrimSpace(record.Source)
	sourceURL := strings.TrimSpace(record.SourceURL)
	// 出处断言成立时，来源身份与内容版本必须换成**厂商页面**那一套：
	// 用上游响应体哈希当来源内容版本，等于把「网关回显了我写进去的数字」当成
	// 厂商证据。上游响应哈希挪进 RawEvidenceRef 继续留痕，两条哈希都可复核。
	sourceRef := officialEvidenceRef(sourceLabel, sourceVersion)
	if record.OfficialReference.IsVendorPage() {
		prov := record.OfficialReference
		sourceDocumentHash = strings.TrimSpace(prov.ContentHash)
		sourceVersion = sourceDocumentHash
		sourceLabel = officialVendorPageEvidenceSourceType
		sourceURL = strings.TrimSpace(prov.SourceURL)
		fetchedAt = prov.FetchedAt
		if currency == "" {
			// 参考链的绝对标价一律已折算成美元（折算失败即 fail-closed，
			// 不会产出出处断言），空币种按 USD 补齐而不是留空判 UNVERIFIED。
			currency = "USD"
		}
		sourceRef = officialEvidenceRef(sourceLabel, sourceDocumentHash)
		if ref := officialEvidenceRef("upstream", upstreamHash); ref != "" {
			sourceRef += " " + ref
		}
	}

	add := func(dimension OfficialPriceDimension, amount *Money, identity evidenceIdentity, rawComponent *ChannelPricingRawComponent) {
		if amount == nil || amount.IsZero() {
			return
		}
		// NormalizedUSD 来自标准化价格；RawValue / RawCurrency / RawUnit
		// 必须来自同一计费维度的原始组件。跨币种但无原始组件时 fail-closed。
		// Money is exact decimal data. Rounding to six places silently changes
		// low-priced models and breaks parity with the published source quote.
		normalized := strings.TrimSpace(amount.Decimal().String())
		if normalized == "" || normalized == "NaN" {
			return
		}
		rawValue := ""
		rawCurrency := currency
		rawUnit := strings.TrimSpace(identity.unit)
		var fxRate float64
		var fxSource string
		var fxTimestamp int64
		currencyInferred := false
		if rawComponent != nil {
			// 原始组件必须自带币种和单位；不能回退到已标准化的记录字段。
			rawCurrency, rawUnit = "", ""
			rawValue = strings.TrimSpace(rawComponent.RawAmount.String())
			if strings.TrimSpace(rawComponent.RawCurrency) != "" {
				rawCurrency = strings.TrimSpace(rawComponent.RawCurrency)
			} else if strings.TrimSpace(rawComponent.SourceCurrency) != "" {
				rawCurrency = strings.TrimSpace(rawComponent.SourceCurrency)
			}
			if strings.TrimSpace(rawComponent.RawUnit) != "" {
				rawUnit = strings.TrimSpace(rawComponent.RawUnit)
			}
			fxRate, fxSource, fxTimestamp = rawComponent.FXRate, strings.TrimSpace(rawComponent.FXSource), rawComponent.FXTimestamp
			currencyInferred = rawComponent.CurrencyInferred
		}
		// 原始组件缺失或与标准化金额无法匹配时，仍保留该维度的
		// UNVERIFIED 证据行。否则新金额会被静默丢弃，冷写比较无法发现
		// 与 last-known-good 的冲突，也无法把该维度明确标记为待复核。
		if rawValue == "NaN" {
			rawValue = ""
		}
		if rawValue == "" {
			rawCurrency = ""
			rawUnit = ""
		}
		condition := OfficialPriceCondition{
			Region:      identity.region,
			Deployment:  identity.deployment,
			ServiceTier: identity.serviceTier,
			BillingUnit: identity.unit,
			TierMin:     identity.tierMin,
			TierMax:     identity.tierMax,
			TimeBand:    identity.timeBand,
		}
		// 条件由维度语义派生，不能让来源缺失条件时退化成普通价格。
		switch dimension {
		case DimensionCacheWrite5m:
			condition.CacheTTL = "5m"
		case DimensionCacheWrite1h:
			condition.CacheTTL = "1h"
		case DimensionCacheWrite12h:
			condition.CacheTTL = "12h"
		case DimensionLongContext:
			condition.ContextMode = "long"
		case DimensionBatch:
			condition.BatchMode = "batch"
		case DimensionPriority:
			condition.PriorityMode = "priority"
		}
		conditionKey := officialConditionKey(condition)
		unit := strings.TrimSpace(identity.unit)
		evidenceKey := OfficialEvidenceKey(modelKey, dimension,
			identity.tierKey, identity.tierMin, identity.tierMax,
			unit, identity.region, identity.deployment, identity.serviceTier, conditionKey)
		status := officialEvidenceStatus(
			eligible, fetchedAt, view.EffectiveFrom, view.EffectiveUntil, modelKey, sourceLabel,
			currency, unit, sourceVersion, normalized,
		)
		if rawValue == "" || rawCurrency == "" || rawUnit == "" || currencyInferred {
			status = PriceVerificationUnverifiedValue
		}
		if sourceURL != "" && sourceDocumentHash == "" {
			status = PriceVerificationUnverifiedValue
		}
		evidence[evidenceKey] = OfficialPriceEvidence{
			EvidenceKey: evidenceKey,
			TierKey:     identity.tierKey,
			TierMin:     identity.tierMin,
			TierMax:     identity.tierMax,
			BillingUnit: unit,
			ModelKey:    modelKey,
			Dimension:   dimension,
			SourceType:  sourceLabel,
			SourceURL:   sourceURL,
			// SourceRecordID 只接受上游真实记录标识。当前 record/view 均无该字段，
			// 留空 fail-closed：不得用 ExpressionHash 等近似字段伪造记录 ID。
			SourceRecordID: "",
			FetchedAt:      fetchedAt,
			// 抓取时间仅表示观察时间，不等于价格生效时间。只有来源明确
			// 声明的 effective_from 才能进入证据；未声明保持 0。
			EffectiveFrom: view.EffectiveFrom,
			// §3.3：来源明示失效期时透传；未声明保持 0（无限期恒成立），不臆造。
			EffectiveUntil: view.EffectiveUntil,
			// SourceVersion 优先使用发布页原始文档哈希；RawHash 独立标识模型报价记录。
			// ExpressionHash 是计费表达式审计字段，不得冒充来源版本。
			SourceVersion:      sourceVersion,
			RawHash:            rawHash,
			SourceDocumentHash: sourceDocumentHash,
			RawCurrency:        rawCurrency,
			RawUnit:            rawUnit,
			RawValue:           rawValue,
			FXRate:             fxRate,
			FXSource:           fxSource,
			FXTimestamp:        fxTimestamp,
			CurrencyInferred:   currencyInferred,
			NormalizedUSD:      normalized,
			Status:             status,
			Region:             identity.region,
			Deployment:         identity.deployment,
			ServiceTier:        identity.serviceTier,
			ConditionKey:       conditionKey,
			RawEvidenceRef:     sourceRef,
		}
	}

	for _, tier := range view.Tiers {
		tierKey := strings.TrimSpace(tier.RangeName)
		if tierKey == "" {
			tierKey = "default"
		}
		identity := evidenceIdentity{
			tierKey:     tierKey,
			tierMin:     formatEvidenceBoundary(tier.MinInputTokens),
			tierMax:     formatEvidenceBoundary(tier.MaxInputTokens),
			timeBand:    strings.TrimSpace(tier.TimeBand),
			unit:        strings.TrimSpace(tier.Unit),
			region:      region,
			deployment:  deployment,
			serviceTier: serviceTier,
		}
		if identity.unit == "" {
			identity.unit = strings.TrimSpace(view.Unit)
		}
		add(DimensionInput, tier.InputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionInput, tier.InputPerMillionUSD))
		add(DimensionOutput, tier.OutputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionOutput, tier.OutputPerMillionUSD))
		add(DimensionCacheRead, tier.CachePerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionCacheRead, tier.CachePerMillionUSD))
		add(DimensionCacheWrite, tier.CreateCachePerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionCacheWrite, tier.CreateCachePerMillionUSD))
		// The explicit 5m dimension exists whenever the source publishes a 5m
		// component, including the common case where 5m is the only TTL. Do not
		// require 1h/12h siblings: that dropped the sole 5m quote from evidence.
		if raw5m := rawComponentForOfficialDimension(tier, DimensionCacheWrite5m, tier.CreateCachePerMillionUSD); raw5m != nil {
			add(DimensionCacheWrite5m, tier.CreateCachePerMillionUSD, identity, raw5m)
		}
		add(DimensionCacheWrite1h, tier.CreateCache1hPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionCacheWrite1h, tier.CreateCache1hPerMillionUSD))
		add(DimensionCacheWrite12h, tier.CreateCache12hPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionCacheWrite12h, tier.CreateCache12hPerMillionUSD))
		add(DimensionAudioInput, tier.AudioInputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionAudioInput, tier.AudioInputPerMillionUSD))
		add(DimensionAudioOutput, tier.AudioOutputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionAudioOutput, tier.AudioOutputPerMillionUSD))
		add(DimensionImageInput, tier.ImageInputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionImageInput, tier.ImageInputPerMillionUSD))
		add(DimensionImageOutput, tier.ImageOutputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionImageOutput, tier.ImageOutputPerMillionUSD))
		add(DimensionImageCache, tier.ImageCachePerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionImageCache, tier.ImageCachePerMillionUSD))
		add(DimensionThinkingInput, tier.ThinkingInputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionThinkingInput, tier.ThinkingInputPerMillionUSD))
		add(DimensionThinkingOutput, tier.ThinkingOutputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionThinkingOutput, tier.ThinkingOutputPerMillionUSD))
		add(DimensionThinkingCacheRead, tier.ThinkingCachePerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionThinkingCacheRead, tier.ThinkingCachePerMillionUSD))
		add(DimensionThinkingCacheWrite, tier.ThinkingCreateCachePerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionThinkingCacheWrite, tier.ThinkingCreateCachePerMillionUSD))
		add(DimensionThinkingImageInput, tier.ThinkingImageInputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionThinkingImageInput, tier.ThinkingImageInputPerMillionUSD))
		add(DimensionMultiInputOutput, tier.MultiInputOutputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionMultiInputOutput, tier.MultiInputOutputPerMillionUSD))
		add(DimensionThinkingMultiOutput, tier.ThinkingMultiInputOutputPerMillionUSD, identity, rawComponentForOfficialDimension(tier, DimensionThinkingMultiOutput, tier.ThinkingMultiInputOutputPerMillionUSD))
		switch strings.ToLower(strings.TrimSpace(tier.Unit)) {
		case "per_second":
			add(DimensionPerSecond, tier.PerUnitUSD, identity, rawComponentForOfficialDimension(tier, DimensionPerSecond, tier.PerUnitUSD))
		case "per_minute":
			add(DimensionPerMinute, tier.PerUnitUSD, identity, rawComponentForOfficialDimension(tier, DimensionPerMinute, tier.PerUnitUSD))
		case "per_image":
			add(DimensionPerImage, tier.PerUnitUSD, identity, rawComponentForOfficialDimension(tier, DimensionPerImage, tier.PerUnitUSD))
		case "per_call":
			add(DimensionPerCall, tier.PerUnitUSD, identity, rawComponentForOfficialDimension(tier, DimensionPerCall, tier.PerUnitUSD))
		}
	}
	for _, component := range view.ComponentPrices {
		componentType := strings.ToLower(strings.TrimSpace(component.Type))
		componentUnit := strings.ToLower(strings.TrimSpace(component.Unit))
		if componentUnit == "" {
			componentUnit = componentType
		}
		identity := evidenceIdentity{
			tierKey:     "component:" + componentType,
			unit:        strings.TrimSpace(component.Unit),
			region:      region,
			deployment:  deployment,
			serviceTier: serviceTier,
		}
		if identity.unit == "" {
			identity.unit = strings.TrimSpace(view.Unit)
		}
		switch componentUnit {
		case "per_second", "per-second":
			add(DimensionPerSecond, &component.USD, identity, rawComponentForOfficialView(view, DimensionPerSecond, &component.USD))
		case "per_minute", "per-minute":
			add(DimensionPerMinute, &component.USD, identity, rawComponentForOfficialView(view, DimensionPerMinute, &component.USD))
		case "per_image", "per-image":
			add(DimensionPerImage, &component.USD, identity, rawComponentForOfficialView(view, DimensionPerImage, &component.USD))
		case "per_call", "per-call":
			add(DimensionPerCall, &component.USD, identity, rawComponentForOfficialView(view, DimensionPerCall, &component.USD))
		}
	}
	return evidence
}

// formatEvidenceBoundary 只格式化来源明示的边界；0 视为未声明，不伪造 0。
func rawComponentForOfficialDimension(tier ChannelPricingTier, dimension OfficialPriceDimension, amount *Money) *ChannelPricingRawComponent {
	if amount == nil {
		return nil
	}
	var selected *ChannelPricingRawComponent
	selectedPriority := 0
	ambiguous := false
	for i := range tier.RawComponents {
		component := &tier.RawComponents[i]
		if component.NormalizedUSD.IsZero() || component.NormalizedUSD.String() != amount.String() ||
			!officialRawComponentMatchesDimension(*component, dimension) {
			continue
		}
		priority := officialRawComponentPriority(*component, dimension)
		if priority > selectedPriority {
			selected = component
			selectedPriority = priority
			ambiguous = false
		} else if priority == selectedPriority && selected != nil && !sameRawComponentEvidence(*selected, *component) {
			ambiguous = true
		}
	}
	if ambiguous {
		return nil
	}
	return selected
}

func sameRawComponentEvidence(a, b ChannelPricingRawComponent) bool {
	return a.RawAmount.String() == b.RawAmount.String() &&
		strings.EqualFold(strings.TrimSpace(a.RawCurrency), strings.TrimSpace(b.RawCurrency)) &&
		strings.TrimSpace(a.RawUnit) == strings.TrimSpace(b.RawUnit) &&
		a.FXRate == b.FXRate && strings.TrimSpace(a.FXSource) == strings.TrimSpace(b.FXSource) &&
		a.FXTimestamp == b.FXTimestamp && a.CurrencyInferred == b.CurrencyInferred
}

func officialRawComponentPriority(component ChannelPricingRawComponent, dimension OfficialPriceDimension) int {
	name := strings.ToLower(strings.NewReplacer("-", "_", " ", "_").Replace(strings.TrimSpace(component.Type)))
	switch dimension {
	case DimensionCacheRead, DimensionThinkingCacheRead:
		// The implicit cache-hit price is the executable default. An explicit
		// cache_control read price is only the fallback when the implicit row is
		// absent; response order must never decide which raw quote is attached.
		if name == "input_token_cache" || name == "omni_input_token_cache" ||
			name == "thinking_input_token_cache" {
			return 3
		}
		if name == "input_token_cache_read" || name == "omni_input_token_cache_read" ||
			name == "thinking_input_token_cache_read" {
			return 2
		}
	case DimensionCacheWrite, DimensionThinkingCacheWrite:
		if strings.Contains(name, "5m") {
			return 4
		}
		if strings.Contains(name, "1h") {
			return 3
		}
		if strings.Contains(name, "12h") {
			return 2
		}
		return 1
	case DimensionCacheWrite5m:
		if strings.Contains(name, "5m") {
			return 1
		}
	}
	return 1
}

func rawComponentForOfficialView(view ChannelOfficialPricing, dimension OfficialPriceDimension, amount *Money) *ChannelPricingRawComponent {
	var selected *ChannelPricingRawComponent
	matches := 0
	for i := range view.Tiers {
		if component := rawComponentForOfficialDimension(view.Tiers[i], dimension, amount); component != nil {
			selected = component
			matches++
		}
	}
	// ComponentPrices has no tier/range identity. If multiple raw rows match,
	// selecting the first one would attach arbitrary provenance to the component.
	if matches != 1 {
		return nil
	}
	return selected
}

func officialRawComponentMatchesDimension(component ChannelPricingRawComponent, dimension OfficialPriceDimension) bool {
	name := strings.ToLower(strings.NewReplacer("-", "_", " ", "_").Replace(strings.TrimSpace(component.Type)))
	rawUnit := strings.ToLower(strings.TrimSpace(component.RawUnit))
	has := func(part string) bool { return strings.Contains(name, part) }
	switch dimension {
	case DimensionInput:
		return (has("input") || name == "combined_input_output") && !has("cache") && !has("batch") &&
			!has("image") && !has("audio") && name != "thinking_input_token"
	case DimensionOutput:
		return (has("output") || name == "combined_input_output") && !has("cache") && !has("batch") &&
			!has("image") && !has("audio") && name != "thinking_output_token"
	case DimensionCacheRead:
		// Only the exact implicit cache-hit types are defaults. A substring
		// match would also classify input_token_cache_creation as a cache read.
		implicitHit := name == "input_token_cache" || name == "omni_input_token_cache"
		explicitHit := has("cache") && (has("read") || has("hit"))
		return !has("thinking") && !has("image") && !has("audio") &&
			(implicitHit || explicitHit)
	case DimensionCacheWrite:
		return !has("thinking") && !has("image") && !has("audio") &&
			has("cache") && (has("creation") || has("write"))
	case DimensionCacheWrite5m:
		return !has("thinking") && !has("image") && !has("audio") &&
			has("cache") && (has("creation") || has("write")) && has("5m")
	case DimensionCacheWrite1h:
		return !has("thinking") && !has("image") && !has("audio") &&
			has("cache") && (has("creation") || has("write")) && has("1h")
	case DimensionCacheWrite12h:
		return !has("thinking") && !has("image") && !has("audio") &&
			has("cache") && (has("creation") || has("write")) && has("12h")
	case DimensionImageCache:
		return !has("thinking") && (has("image") || has("vision")) && has("cache")
	case DimensionThinkingInput:
		return name == "thinking_input_token"
	case DimensionThinkingOutput:
		return name == "thinking_output_token"
	case DimensionThinkingCacheRead:
		return has("thinking") && has("cache") && (has("read") || name == "thinking_input_token_cache")
	case DimensionThinkingCacheWrite:
		return has("thinking") && has("cache") && (has("creation") || has("write"))
	case DimensionThinkingImageInput:
		return has("thinking") && (has("image") || has("vision")) && has("input")
	case DimensionMultiInputOutput:
		return !has("thinking") && strings.Contains(name, "multiin") && has("output")
	case DimensionThinkingMultiOutput:
		return has("thinking") && strings.Contains(name, "multiin") && has("output")
	case DimensionAudioInput:
		return has("audio") && has("input")
	case DimensionAudioOutput:
		return has("audio") && has("output")
	case DimensionImageInput:
		return !has("thinking") && (has("image") || has("vision")) && has("input")
	case DimensionImageOutput:
		return !has("thinking") && (has("image") || has("vision")) && has("output")
	case DimensionPerSecond:
		return has("per_second") || strings.Contains(rawUnit, "秒") || strings.Contains(rawUnit, "second")
	case DimensionPerMinute:
		return has("per_minute") || strings.Contains(rawUnit, "分钟") || strings.Contains(rawUnit, "minute")
	case DimensionPerImage:
		return has("per_image") || strings.Contains(rawUnit, "张") || strings.Contains(rawUnit, "image")
	case DimensionPerCall:
		return has("per_call") || strings.Contains(rawUnit, "次") || strings.Contains(rawUnit, "call") || strings.Contains(rawUnit, "request")
	default:
		return false
	}
}

func formatEvidenceBoundary(v int64) string {
	if v == 0 {
		return ""
	}
	return strconv.FormatInt(v, 10)
}

// officialEvidenceStatus 是逐条证据四状态的唯一判定。
// VERIFIED 要求来源身份、模型身份、币种/单位、原始内容哈希、
// 标准化值和抓取时间全部成立，并且同时满足来源有效期与系统 TTL。
func officialEvidenceStatus(
	eligible bool,
	fetchedAt int64,
	effectiveFrom int64,
	effectiveUntil int64,
	modelKey, source, currency, unit, rawHash, normalized string,
) PriceVerificationStatus {
	if !eligible || fetchedAt <= 0 || effectiveFrom < 0 || effectiveUntil < 0 ||
		strings.TrimSpace(modelKey) == "" ||
		strings.TrimSpace(source) == "" ||
		strings.TrimSpace(currency) == "" ||
		strings.TrimSpace(unit) == "" ||
		strings.TrimSpace(rawHash) == "" ||
		strings.TrimSpace(normalized) == "" {
		return PriceVerificationUnverifiedValue
	}

	now := time.Now()
	nowUnix := now.Unix()
	fetched := time.Unix(fetchedAt, 0)

	// 明显未来的抓取时间不能获得 VERIFIED。
	if fetched.After(now.Add(officialEvidenceClockSkew)) {
		return PriceVerificationUnverifiedValue
	}

	// 来源明确声明的生效时间具有优先约束力。尚未生效的未来价格不能
	// 提前作为当前官方价发布；到达失效时间的瞬间同样立即失效。
	if effectiveFrom > 0 && nowUnix < effectiveFrom {
		return PriceVerificationStale
	}
	if effectiveUntil > 0 && nowUnix >= effectiveUntil {
		return PriceVerificationStale
	}

	// 来源没有声明失效时间，或者来源失效时间尚未到达，
	// 仍然必须执行 Uter 自身的证据新鲜度 TTL。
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

// officialEvidenceSetStatus 遍历全部证据键做模型级聚合。
// 只有每条证据身份自洽、条件明确、无冲突/过期/不完整批次且全部 VERIFIED，
// 才允许模型级 VERIFIED；任何一条 Input 档位都无法掩盖另一档位的问题。
func officialEvidenceSetStatus(evidence map[string]OfficialPriceEvidence) PriceVerificationStatus {
	if len(evidence) == 0 {
		return PriceVerificationUnverifiedValue
	}
	hasStale, hasUnverified := false, false
	for key, item := range evidence {
		if strings.TrimSpace(item.EvidenceKey) == "" || item.EvidenceKey != key ||
			item.EvidenceKey != OfficialEvidenceKeyFromEvidence(item) ||
			strings.TrimSpace(item.BillingUnit) == "" || item.BillingUnit == "UNKNOWN" ||
			strings.Contains(item.ConditionKey, "unknown") {
			return PriceVerificationNeedsReview
		}
		ref := strings.ToLower(item.RawEvidenceRef)
		if strings.Contains(ref, "incomplete_batch") || strings.Contains(ref, "ambiguous_identity") ||
			strings.Contains(ref, "consistency=") {
			return PriceVerificationNeedsReview
		}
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

// officialEvidenceConditionKey 按维度推导默认条件键（兼容旧调用方）。
// 生产链路必须使用完整 OfficialPriceCondition，不能只传维度。
func officialEvidenceConditionKey(dimension OfficialPriceDimension) string {
	condition := OfficialPriceCondition{}
	switch dimension {
	case DimensionCacheWrite5m:
		condition.CacheTTL = "5m"
	case DimensionCacheWrite1h:
		condition.CacheTTL = "1h"
	case DimensionCacheWrite12h:
		condition.CacheTTL = "12h"
	case DimensionLongContext:
		condition.ContextMode = "long"
	case DimensionBatch:
		condition.BatchMode = "batch"
	case DimensionPriority:
		condition.PriorityMode = "priority"
	}
	return officialConditionKey(condition)
}

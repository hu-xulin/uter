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
package controller

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/setting/ratio_setting"
)

// 测试可替换的数据源；生产链路保持与 /api/pricing 同源。
var (
	comparisonPricingProvider        = model.GetPricing
	comparisonOfficialPricesProvider = cachedResolveOfficialPricesWithError
)

// maxPricingComparisonBatchSize 限制单次批量请求的模型数：定价页当前模型量级
// 远低于此值，上限只为防止误用把接口变成任意大小的 CPU 放大器。
const maxPricingComparisonBatchSize = 1000

type pricingComparisonInput struct {
	ModelName string
	ChannelID int
	Group     string
	Dimension string
	At        time.Time
}

// pricingComparisonDataset 是一次比较请求共享的数据快照。批量接口只解析一次
// 定价与官方价，避免逐模型重复 load —— 那正是 N+1 请求在服务端的一半代价。
type pricingComparisonDataset struct {
	Pricing        []model.Pricing
	OfficialPrices map[string]map[string]float64
	// OfficialBasisFromCatalog 标记官方价是否由全局 catalog 提供。渠道行
	// overlay 只能补同基准缺失维度，不能把分母来源改成渠道报价。
	OfficialBasisFromCatalog map[string]bool
}

// loadPricingComparisonDataset 与 /api/pricing 同源：同一份显示契约、同一份
// 官方参考价、同一套 overlay。单模型与批量接口必须共用，禁止第二套转换。
func loadPricingComparisonDataset() (pricingComparisonDataset, int, gin.H) {
	pricing := comparisonPricingProvider()
	pricingSource := normalizePricingSource(common.GetOption("PricingSource"))
	officialPrices, err := comparisonOfficialPricesProvider(pricingSource)
	if err != nil {
		return pricingComparisonDataset{}, 503, gin.H{
			"success":                false,
			"error":                  "PRICING_VERSION_CONFLICT",
			"pricing_version_status": "STALE",
		}
	}
	// 在渠道 overlay 之前冻结来源身份：只有 catalog 已解析出的模型才使用
	// 全局官方分母证据；overlay 仅补缺失维度，不得改变分母来源。
	basisFromCatalog := make(map[string]bool, len(officialPrices))
	for name, entry := range officialPrices {
		if len(entry) > 0 {
			basisFromCatalog[name] = true
		}
	}
	officialPrices = overlayChannelOfficialPrices(pricing, officialPrices)
	officialPrices = overlaySyncedOfficialRatios(pricing, officialPrices)
	return pricingComparisonDataset{
		Pricing:                  pricing,
		OfficialPrices:           officialPrices,
		OfficialBasisFromCatalog: basisFromCatalog,
	}, 0, nil
}

// computePricingComparison 是后端比较结果的唯一实现：单模型与批量接口都走
// 这里，保证批量返回与逐模型请求逐字段一致。
func computePricingComparison(c *gin.Context, input pricingComparisonInput, data pricingComparisonDataset) service.PricingComparisonResult {
	modelName := input.ModelName
	channelID := input.ChannelID
	group := input.Group
	dimension := input.Dimension
	at := input.At

	var matched *model.Pricing
	for i := range data.Pricing {
		if data.Pricing[i].ModelName == modelName && (channelID <= 0 || containsInt(data.Pricing[i].ChannelIDs, channelID)) {
			matched = &data.Pricing[i]
			break
		}
	}
	if matched == nil {
		return service.PricingComparisonResult{
			Model: modelName, ChannelID: channelID, Group: group,
			Dimension:          dimension,
			At:                 at.UTC().Format(time.RFC3339),
			Dimensions:         map[string]service.ComparisonDimension{},
			Badge:              service.ComparisonBadge{Visible: false, Basis: "NOT_COMPARABLE"},
			VerificationStatus: string(model.PriceVerificationUnverifiedValue),
			FreshnessStatus:    "UNKNOWN",
		}
	}

	view := *matched
	official := data.OfficialPrices[modelName]
	cardOriginalBasis := false
	if channelID > 0 {
		if row, ok := comparisonChannelPrice(&view, channelID); ok {
			// 官方价全局唯一：切换渠道绝不允许改变同一模型的官方比较基准。
			// 与 /api/pricing 主列表 overlayChannelOfficialPrices 共用同一门控，
			// 避免比较 API 与主列表出现两套官方价口径。
			official = guardedOfficialEntryFromChannelPrice(modelName, row, official)
			applyComparisonChannelPrice(&view, row, modelName)
			// 优特-Router/Claude/GPT/Bailian 的③优特原价是角标唯一分母：
			// 它来自当前渠道行的 card_original_price，不跨渠道、不混入官网价
			// 或②渠道原价。缺失时角标必须 fail-closed 隐藏。
			if len(service.CardOriginalOfficialPrices(row.CardOriginalPrice)) > 0 {
				cardOriginalBasis = true
			}
		}
	} else if len(service.CardOriginalOfficialPrices(view.CardOriginalPrice)) > 0 {
		cardOriginalBasis = true
	}

	// 角标证据门禁由控制器基于单一显示契约给出：official 已经过
	// guardedOfficialEntryFromChannelPrice 门控，非空即来自有效官方基准。
	//
	// 分母来源决定谁提供证据：全局 catalog 提供分母时，渠道行只承载售价，
	// 行级 NEEDS_REVIEW/STALE 不能否决角标；只有分母由当前渠道行建基时，
	// 行级状态才是门禁真值。
	//
	// 不同渠道的同名模型绝不混在一起比较：档位只取当前 channel_id 对应行
	// 携带的官方档位。applyComparisonChannelPrice 已把未验证行的档位清空，
	// 当前行没带档位时保持 NOT_COMPARABLE，不借用其他渠道的档位。
	catalogBasis := data.OfficialBasisFromCatalog[modelName]
	// 优特-Router 角标唯一公式：⑥优特售价 ÷ ③优特原价。③缺失时不得回落到
	// 官网原价或②渠道原价，否则同一张卡片会出现两套角标口径。
	isUterRouteChannel := strings.EqualFold(strings.TrimSpace(view.ChannelPriceProvider), "uterroute")
	evidence := service.ComparisonEvidence{
		OfficialBasisVerified:    len(official) > 0,
		OfficialBasisFromCatalog: catalogBasis,
		CardOriginalBasis:        cardOriginalBasis,
		OfficialTiers:            view.ChannelOfficialTiers,
	}
	if isUterRouteChannel && !cardOriginalBasis {
		evidence.OfficialBasisVerified = false
		evidence.HideReason = "CARD_ORIGINAL_PRICE_MISSING"
	} else if cardOriginalBasis {
		// ③是优特售价的唯一定价基准，不依赖官网价证据链；比较引擎会用它
		// 覆盖 official 分母并把来源标为 card_original。
		evidence.OfficialBasisVerified = true
		evidence.HideReason = ""
	} else if !evidence.OfficialBasisVerified {
		evidence.HideReason = "OFFICIAL_PRICE_MISSING"
	} else if !catalogBasis {
		if status := strings.TrimSpace(view.ChannelOfficialVerificationStatus); status != "" &&
			model.ParsePriceVerificationStatus(status) != model.PriceVerificationVerified {
			evidence.HideReason = "OFFICIAL_UNVERIFIED"
		} else if state := strings.TrimSpace(view.ChannelOfficialFreshnessState); state != "" &&
			model.ParsePriceFreshnessState(state) != model.PriceFreshnessCurrentVerified {
			evidence.HideReason = "OFFICIAL_STALE"
		}
	}

	engine := service.PricingComparisonEngine{}
	result := engine.CompareFromPricingViewWithEvidence(
		&view,
		official,
		comparisonDisplayRatio(c, &view, group),
		dimension,
		at,
		evidence,
	)
	result.ChannelID = channelID
	result.Group = group
	// P0-09：比较结果携带规范化身份，前端缓存键据此生成。PriceComparisonScope
	// 是唯一显示契约给出的适用范围（币种/单位/tier/region/deployment）；未声明
	// 的维度留空表示 UNKNOWN，绝不伪造 standard/batch 等默认值。
	identityDims := model.ChannelPricingDimensions{
		Region:         comparisonIdentityPart(view.PriceComparisonScope, "region="),
		DeploymentID:   comparisonIdentityPart(view.PriceComparisonScope, "deployment="),
		ServiceTier:    comparisonIdentityPart(view.PriceComparisonScope, "tier="),
		Unit:           view.ChannelOfficialUnit,
		Currency:       comparisonScopeCurrency(view.PriceComparisonScope),
		PriceDimension: dimension,
	}
	identity := service.BuildComparisonIdentity(modelName, channelID, "", identityDims)
	identity.DimensionStatus = result.VerificationStatus
	result.Identity = &identity
	return result
}

// PricingComparisonBatchResult 是批量接口的单项：model_name/channel_id 是请求
// 回显，前端据此按既有 pricingComparisonKey 组装缓存，不产生第二套键规则。
type PricingComparisonBatchResult struct {
	ModelName string                          `json:"model_name"`
	ChannelID int                             `json:"channel_id"`
	Result    service.PricingComparisonResult `json:"result"`
}

// GetPricingComparisonBatch 一次返回整批模型的比较结果，取代定价页逐模型的
// N+1 请求。计算逐项复用 computePricingComparison，与单模型接口逐字段同构。
func GetPricingComparisonBatch(c *gin.Context) {
	var request struct {
		Models []struct {
			ModelName string `json:"model_name"`
			ChannelID int    `json:"channel_id"`
		} `json:"models"`
		Group     string `json:"group"`
		Dimension string `json:"dimension"`
		At        string `json:"at"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"success": false, "error": "invalid batch request"})
		return
	}
	if len(request.Models) == 0 {
		c.JSON(400, gin.H{"success": false, "error": "models is required"})
		return
	}
	if len(request.Models) > maxPricingComparisonBatchSize {
		c.JSON(400, gin.H{"success": false, "error": "too many models"})
		return
	}
	at := time.Now()
	if rawAt := strings.TrimSpace(request.At); rawAt != "" {
		parsed, err := time.Parse(time.RFC3339, rawAt)
		if err != nil {
			c.JSON(400, gin.H{"success": false, "error": "at must be RFC3339"})
			return
		}
		at = parsed
	}

	data, status, errBody := loadPricingComparisonDataset()
	if status != 0 {
		c.JSON(status, errBody)
		return
	}

	group := strings.TrimSpace(request.Group)
	dimension := strings.TrimSpace(request.Dimension)
	results := make([]PricingComparisonBatchResult, 0, len(request.Models))
	for _, item := range request.Models {
		name := strings.TrimSpace(item.ModelName)
		if name == "" {
			continue
		}
		input := pricingComparisonInput{
			ModelName: name,
			ChannelID: item.ChannelID,
			Group:     group,
			Dimension: dimension,
			At:        at,
		}
		results = append(results, PricingComparisonBatchResult{
			ModelName: name,
			ChannelID: item.ChannelID,
			Result:    computePricingComparison(c, input, data),
		})
	}
	c.JSON(200, gin.H{"success": true, "data": gin.H{"results": results}})
}

// GetPricingComparison 是后端统一比较结果接口（方案 §8.1）。
// 参数：channel_id / model / group / dimension / at。
//
// 本接口是"影子阶段"的后端结果生产者：前端可继续用旧逻辑对照，
// 但比较结果的唯一权威实现在这里。
func GetPricingComparison(c *gin.Context) {
	modelName := strings.TrimSpace(c.Query("model"))
	if modelName == "" {
		c.JSON(400, gin.H{"success": false, "error": "model is required"})
		return
	}
	channelID, _ := strconv.Atoi(c.Query("channel_id"))
	group := strings.TrimSpace(c.Query("group"))
	dimension := strings.TrimSpace(c.Query("dimension"))
	at := time.Now()
	if rawAt := strings.TrimSpace(c.Query("at")); rawAt != "" {
		parsed, err := time.Parse(time.RFC3339, rawAt)
		if err != nil {
			c.JSON(400, gin.H{"success": false, "error": "at must be RFC3339"})
			return
		}
		at = parsed
	}

	data, status, errBody := loadPricingComparisonDataset()
	if status != 0 {
		c.JSON(status, errBody)
		return
	}
	result := computePricingComparison(c, pricingComparisonInput{
		ModelName: modelName,
		ChannelID: channelID,
		Group:     group,
		Dimension: dimension,
		At:        at,
	}, data)
	c.JSON(200, gin.H{"success": true, "data": result})
}

// comparisonScopeCurrency reads the leading currency token from the single
// display contract's scope. An unrecognized scope stays empty (UNKNOWN).
func comparisonScopeCurrency(scope string) string {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return ""
	}
	currency := scope
	if end := strings.IndexAny(scope, " \t"); end >= 0 {
		currency = scope[:end]
	}
	if len(currency) <= 3 {
		return strings.ToUpper(currency)
	}
	return ""
}

// comparisonIdentityPart extracts one labeled component from the single
// display contract's comparison scope (e.g. "USD per_1m_tokens tier=base
// region=us-east-1"). A missing label stays empty, meaning UNKNOWN.
func comparisonIdentityPart(scope, label string) string {
	start := strings.Index(scope, label)
	if start < 0 {
		return ""
	}
	rest := scope[start+len(label):]
	if end := strings.IndexByte(rest, ' '); end >= 0 {
		rest = rest[:end]
	}
	return strings.TrimSpace(rest)
}

// comparisonChannelPrice 按稳定 ID 优先、完整身份次之、展示名兜底的顺序找
// 到一张渠道价格行，与前端 applyChannelView 的选择顺序一致。
func comparisonChannelPrice(view *model.Pricing, channelID int) (model.PricingChannelPrice, bool) {
	if row, ok := view.ChannelPricesByID[strconv.Itoa(channelID)]; ok {
		return row, true
	}
	prefix := strconv.Itoa(channelID) + "|"
	for key, row := range view.ChannelPricesByIdentity {
		if strings.HasPrefix(key, prefix) {
			return row, true
		}
	}
	for _, row := range view.ChannelPrices {
		if row.ChannelID == channelID {
			return row, true
		}
	}
	return model.PricingChannelPrice{}, false
}

// applyComparisonChannelPrice 把渠道价格行合并进单一显示契约视图。字段映射
// 与前端 channel-view.ts#applyChannelPrice 保持一致；不在这里重新计算价格。
func applyComparisonChannelPrice(view *model.Pricing, row model.PricingChannelPrice, modelName string) {
	view.ChannelPriceName = row.Name
	view.ChannelPriceProvider = row.ChannelProvider
	view.ChannelPricingStatus = row.Status
	view.PriceComparisonScope = row.ComparisonScope
	// ②/③跟随当前渠道行；nil 会清掉上一渠道的残留，比较 API 与
	// /api/pricing 的显示契约逐字段同源。
	view.CardOriginalPrice = row.CardOriginalPrice
	view.ChannelOriginalPrice = row.ChannelOriginalPrice
	// ②完整档位也必须跟随当前渠道行：多档卡片与首档角标都只能消费本行
	// 快照，nil 同时清掉上一渠道的残留，禁止跨渠道借档位比价。
	view.CardOriginalTiers = row.CardOriginalTiers
	// 未验证的渠道行不得提供任务档位/按秒官方分母。清零而不是沿用 matched
	// 视图里的旧基准，避免切换渠道后残留上一行的官方价。
	view.ChannelOfficialVerified = false
	view.ChannelOfficialSource = ""
	view.ChannelOfficialVerificationStatus = ""
	view.ChannelOfficialFreshnessState = ""
	view.ChannelOfficialEffectiveFrom = 0
	view.ChannelOfficialSourceURL = ""
	view.ChannelOfficialTiers = nil
	view.ChannelOfficialModelRatio = 0
	view.ChannelOfficialCompletionRatio = 0
	view.ChannelOfficialCacheRatio = 0
	view.ChannelOfficialCreateCacheRatio = 0
	view.ChannelOfficialModelPrice = 0
	view.ChannelOfficialPerSecondUSD = 0
	view.ChannelOfficialUnit = ""
	view.ChannelOfficialImageRatio = nil
	view.ChannelOfficialImageOutputRatio = nil
	view.ChannelOfficialImageCacheRatio = nil
	view.ChannelOfficialCreateCache1hRatio = nil
	view.ChannelOfficialCreateCache12hRatio = nil
	view.ChannelOfficialAudioRatio = nil
	view.ChannelOfficialAudioCompletionRatio = nil
	// 状态元数据属于当前渠道行，与官方价数值是否允许参与比较无关：
	// 过期证据仍须如实回报真实状态，且不得残留上一渠道的值。
	view.ChannelOfficialVerificationStatus = row.OfficialVerificationStatus
	view.ChannelOfficialFreshnessState = row.OfficialFreshnessState
	view.ChannelOfficialEffectiveFrom = row.OfficialEffectiveFrom
	view.ChannelOfficialSourceURL = row.OfficialSourceURL
	if comparisonOfficialVerified(modelName, row) {
		view.ChannelOfficialVerified = true
		view.ChannelOfficialSource = row.OfficialSource
		view.ChannelOfficialTiers = row.OfficialTiers
		view.ChannelOfficialModelRatio = row.OfficialModelRatio
		view.ChannelOfficialCompletionRatio = row.OfficialCompletionRatio
		view.ChannelOfficialCacheRatio = row.OfficialCacheRatio
		view.ChannelOfficialCreateCacheRatio = row.OfficialCreateCacheRatio
		view.ChannelOfficialModelPrice = row.OfficialModelPrice
		view.ChannelOfficialPerSecondUSD = row.OfficialPerSecondUSD
		view.ChannelOfficialUnit = row.OfficialUnit
		view.ChannelOfficialImageRatio = row.OfficialImageRatio
		view.ChannelOfficialImageOutputRatio = row.OfficialImageOutputRatio
		view.ChannelOfficialImageCacheRatio = row.OfficialImageCacheRatio
		view.ChannelOfficialCreateCache1hRatio = row.OfficialCreateCache1hRatio
		view.ChannelOfficialCreateCache12hRatio = row.OfficialCreateCache12hRatio
		view.ChannelOfficialAudioRatio = row.OfficialAudioRatio
		view.ChannelOfficialAudioCompletionRatio = row.OfficialAudioCompletionRatio
	}

	if row.QuotaType < 0 {
		view.ChannelOfficialModelRatio = 0
		view.ChannelOfficialPerSecondUSD = 0
		view.ChannelOfficialTiers = nil
		return
	}
	if row.BillingExpr != "" {
		view.QuotaType = 0
		view.BillingMode = row.BillingMode
		view.BillingExpr = row.BillingExpr
		view.ModelRatio = 0
		view.ModelPrice = 0
		view.CompletionRatio = 0
		view.ChannelInternalPerSecondUSD = 0
		return
	}
	switch row.QuotaType {
	case 2:
		view.QuotaType = 2
		view.ChannelInternalPerSecondUSD = row.PerSecondUSD
		view.ModelRatio = 0
		view.ModelPrice = 0
		view.BillingExpr = ""
		view.BillingMode = ""
	case 3:
		view.QuotaType = 3
		view.ModelRatio = 0
		view.ModelPrice = 0
		view.BillingExpr = ""
		view.BillingMode = ""
	case 1:
		view.QuotaType = 1
		view.ModelPrice = row.ModelPrice
		view.ModelRatio = 0
		view.CompletionRatio = 0
		view.ChannelInternalPerSecondUSD = 0
		view.BillingExpr = ""
		view.BillingMode = ""
	default:
		view.QuotaType = 0
		view.ModelRatio = row.ModelRatio
		view.CompletionRatio = row.CompletionRatio
		view.ModelPrice = 0
		view.BillingExpr = ""
		view.BillingMode = ""
		view.ChannelInternalPerSecondUSD = 0
		if row.CacheRatio > 0 {
			value := row.CacheRatio
			view.CacheRatio = &value
		}
		if row.CreateCacheRatio > 0 {
			value := row.CreateCacheRatio
			view.CreateCacheRatio = &value
		}
		if row.AudioRatio > 0 {
			value := row.AudioRatio
			view.AudioRatio = &value
		}
		if row.AudioCompletionRatio > 0 {
			value := row.AudioCompletionRatio
			view.AudioCompletionRatio = &value
		}
	}
}

// comparisonDisplayRatio 复刻定价广场 getDisplayGroupRatio：未指定分组时取
// 启用分组中的最低倍率，指定分组时只取该分组的配置倍率。用户所属组的倍率
// 覆盖与 /api/pricing 同源。
func comparisonDisplayRatio(c *gin.Context, view *model.Pricing, group string) float64 {
	ratios := ratio_setting.GetGroupRatioCopy()
	if rawID, exists := c.Get("id"); exists {
		if userID, ok := rawID.(int); ok {
			if user, err := model.GetUserCache(userID); err == nil {
				for candidate := range ratios {
					if ratio, ok := ratio_setting.GetGroupGroupRatio(user.Group, candidate); ok {
						ratios[candidate] = ratio
					}
				}
			}
		}
	}
	if group != "" && group != "all" {
		if ratio, ok := ratios[group]; ok {
			return ratio
		}
		return 1
	}
	best := math.Inf(1)
	for _, candidate := range view.EnableGroup {
		if ratio, ok := ratios[candidate]; ok && ratio < best {
			best = ratio
		}
	}
	if math.IsInf(best, 1) {
		return 1
	}
	return best
}

func containsInt(values []int, target int) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

// ReportPricingComparisonShadow 接收阶段一影子比对的逐模型结论（方案 §8.5）。
// 前端仍按本地算法渲染，这里只持久化可审计差异，绝不反向修改展示结果。
func ReportPricingComparisonShadow(c *gin.Context) {
	var request struct {
		Model        string  `json:"model"`
		ChannelID    int     `json:"channel_id"`
		Group        string  `json:"group"`
		Verdict      string  `json:"verdict"`
		LocalRatio   *string `json:"local_ratio"`
		BackendRatio *string `json:"backend_ratio"`
		Reason       string  `json:"reason"`
		ObservedAt   int64   `json:"observed_at"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"success": false, "error": "invalid shadow report"})
		return
	}
	verdict, ok := model.ShadowVerdict(request.Verdict)
	if !ok {
		c.JSON(400, gin.H{"success": false, "error": "unknown shadow verdict"})
		return
	}
	diff := model.PricingComparisonShadowDiff{
		ModelName:  strings.TrimSpace(request.Model),
		ChannelID:  request.ChannelID,
		Group:      strings.TrimSpace(request.Group),
		Verdict:    verdict,
		Reason:     strings.TrimSpace(request.Reason),
		ObservedAt: request.ObservedAt,
	}
	if diff.ModelName == "" {
		c.JSON(400, gin.H{"success": false, "error": "model is required"})
		return
	}
	for _, value := range []*string{request.LocalRatio, request.BackendRatio} {
		if value == nil {
			continue
		}
		_, err := decimal.NewFromString(strings.TrimSpace(*value))
		if err != nil {
			c.JSON(400, gin.H{"success": false, "error": "ratio must be a finite decimal string"})
			return
		}
	}
	if request.LocalRatio != nil {
		diff.LocalRatio = strings.TrimSpace(*request.LocalRatio)
	}
	if request.BackendRatio != nil {
		diff.BackendRatio = strings.TrimSpace(*request.BackendRatio)
	}
	if err := model.RecordPricingComparisonShadowDiff(diff); err != nil {
		c.JSON(500, gin.H{"success": false, "error": "failed to persist shadow report"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

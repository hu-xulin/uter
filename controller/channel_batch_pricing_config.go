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
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// batchPricingConfigKey is the settings sub-block that stores the operator's
// last manually configured batch-pricing rule for a channel. It is kept
// separate from every other setting so saving/restoring it never rewrites the
// draft marker, pricing_mode, console credentials or model-update flags.
const batchPricingConfigKey = "batch_pricing_config"

// ChannelBatchPricingConfig mirrors the pricing panel's manual controls. It is
// stored verbatim in channel.settings and read back when the edit drawer opens,
// so a fully/partially configured rule survives a reload. Values are kept as
// JSON-compatible primitives; the frontend owns their validation.
type ChannelBatchPricingConfig struct {
	Basis string `json:"basis"`
	// BasePriceKind 是方案 §6.2 的显式基准声明。必须与前端保存的字段一致，
	// 否则专用配置保存接口会在反序列化时静默丢弃，自动定价随后退回推断值。
	BasePriceKind     string             `json:"base_price_kind,omitempty"`
	Mode              string             `json:"mode"`
	Value             string             `json:"value"`
	Scope             string             `json:"scope"`
	Prefixes          string             `json:"prefixes"`
	Category          string             `json:"category"`
	SelectedModels    []string           `json:"selected_models"`
	FilterProviders   string             `json:"filter_providers"`
	FilterRegions     string             `json:"filter_regions"`
	FilterDeployments string             `json:"filter_deployments"`
	FilterSources     string             `json:"filter_sources"`
	FilterModes       string             `json:"filter_modes"`
	Dimensions        []string           `json:"dimensions"`
	DimensionValues   map[string]float64 `json:"dimension_values,omitempty"`
	// 方案 §4.3 四层倍率声明。nil/缺省表示历史配置未声明，自动定价按 1 处理；
	// 显式 0/负数/NaN/Inf 由服务层 fail-closed，禁止静默继续使用。
	UpstreamGroupRatio   *float64 `json:"upstream_group_ratio,omitempty"`
	UserGroupRatio       *float64 `json:"user_group_ratio,omitempty"`
	AccountDiscountRatio *float64 `json:"account_discount_ratio,omitempty"`
	UterSaleMultiplier   *float64 `json:"uter_sale_multiplier,omitempty"`
	TierRulesText        string   `json:"tier_rules_text"`
	OverwriteManual      bool     `json:"overwrite_manual"`
	MinMarginPercent     string   `json:"min_margin_percent"`
	ProtectionMode       string   `json:"protection_mode"`
	ApprovalNote         string   `json:"approval_note"`
}

// GetChannelBatchPricingConfig returns the saved batch-pricing rule for a
// channel. An absent block is returned as null with success=true so the panel
// keeps its defaults without treating "never configured" as an error.
func GetChannelBatchPricingConfig(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelById(id, true)
	if err != nil || channel == nil {
		common.ApiErrorMsg(c, "Channel not found")
		return
	}
	settings := parseSettingsMap(channel.OtherSettings)
	raw, exists := settings[batchPricingConfigKey]
	if !exists || raw == nil {
		common.ApiSuccess(c, gin.H{"config": nil})
		return
	}
	common.ApiSuccess(c, gin.H{"config": raw})
}

// preserveBatchPricingConfigOnUpdate keeps the dedicated batch-pricing rule
// authoritative during a generic channel save. The edit drawer builds its
// channel payload from a snapshot taken before the operator changes the rule,
// so that payload can carry a stale (or missing) batch_pricing_config block.
// Re-applying the stored block here prevents a later "Save" in the drawer from
// erasing or rolling back the rule written by SaveChannelBatchPricingConfig.
func preserveBatchPricingConfigOnUpdate(
	channel *model.Channel,
	origin *model.Channel,
	settingsProvided bool,
) {
	if channel == nil || origin == nil {
		return
	}
	// A partial update that carries no settings at all leaves the settings
	// column untouched in GORM. Do not turn it into an unnecessary write.
	if !settingsProvided && channel.OtherSettings == "" {
		return
	}
	originSettings := parseSettingsMap(origin.OtherSettings)
	settings := parseSettingsMap(channel.OtherSettings)
	delete(settings, batchPricingConfigKey)
	if saved, ok := originSettings[batchPricingConfigKey]; ok && saved != nil {
		settings[batchPricingConfigKey] = saved
	}
	channel.OtherSettings = marshalSettingsMap(settings)
}

// SaveChannelBatchPricingConfig persists the operator's manual batch-pricing
// rule on an existing channel. Only the batch_pricing_config block of
// channel.settings is replaced; every other setting is preserved by reading
// the stored row and merging into it. This is a UI-state write, not a billing
// change: the actual prices are still written exclusively by the batch
// pricing endpoint after its own validation.
func SaveChannelBatchPricingConfig(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var config ChannelBatchPricingConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		common.ApiError(c, err)
		return
	}
	// §6.2：新保存的规则必须显式声明基准类型。历史配置可以在读取时缺字段，
	// 但专用保存接口不得把推断值写成声明并参与自动发布。
	if service.ResolveSalePriceBaseKind(config.BasePriceKind) == service.SalePriceBaseUnspecified {
		common.ApiErrorMsg(c, "base_price_kind must be explicitly declared")
		return
	}
	// 非空的最低毛利率必须在保存时就校验：留到自动同步才发现非法，会让
	// 规则静默失效且没有任何提示。
	if err := service.ValidateMinMarginPercent(config.MinMarginPercent); err != nil {
		if coded, ok := service.IsChannelPricingScheduleError(err); ok {
			common.ApiErrorI18n(c, coded.Key)
			return
		}
		common.ApiErrorMsg(c, err.Error())
		return
	}

	channel, err := model.GetChannelById(id, true)
	if err != nil || channel == nil {
		common.ApiErrorMsg(c, "Channel not found")
		return
	}
	settings := parseSettingsMap(channel.OtherSettings)
	settings[batchPricingConfigKey] = config
	merged := marshalSettingsMap(settings)

	// Update only the settings column so no zero-valued channel field can be
	// written by a partial update.
	if err := model.DB.Model(&model.Channel{}).Where("id = ?", id).
		Update("settings", merged).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	// §11/D5：批量定价规则是销售价的输入维度。规则保存后精确失效
	// pricing_rule_version，让派生缓存按快照判定 STALE 重建。
	model.InvalidateCacheDimension(model.CacheDimPricingRule)
	recordManageAudit(c, "channel.batch_pricing_config.save", map[string]any{"id": id})
	common.ApiSuccess(c, gin.H{"id": id, "saved": true})
}

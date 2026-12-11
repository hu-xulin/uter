package helper

import (
	"errors"
	"fmt"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/i18n"
	"github.com/uter-ai/uter/logger"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/relaykit/relayconvert/reasoning"
	"github.com/uter-ai/uter/relaykit/types"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/setting/billing_setting"
	"github.com/uter-ai/uter/setting/custom_pricing"
	"github.com/uter-ai/uter/setting/model_setting"
	"github.com/uter-ai/uter/setting/operation_setting"
	"github.com/uter-ai/uter/setting/pricing_engine"
	"github.com/uter-ai/uter/setting/ratio_setting"
	hostreasoning "github.com/uter-ai/uter/setting/reasoning"
	hosttypes "github.com/uter-ai/uter/types"

	"github.com/gin-gonic/gin"
)

func modelPriceNotConfiguredError(c *gin.Context, modelName string, userId int) error {
	key := i18n.MsgRelayModelPriceNotConfigured
	if model.IsAdmin(userId) {
		key = i18n.MsgRelayModelPriceNotConfiguredAdmin
	}
	return errors.New(i18n.T(c, key, map[string]any{"Model": modelName}))
}

// SetChannelPricingDimensions carries the selected price row's full condition
// identity into the runtime. An incomplete declaration stays empty so the
// billing snapshot and the monitor dimension guard fail closed instead of
// assuming standard/batch conditions.
func SetChannelPricingDimensions(info *relaycommon.RelayInfo, dims model.ChannelPricingDimensions) {
	if info == nil || strings.TrimSpace(dims.Unit) == "" || strings.TrimSpace(dims.PriceDimension) == "" {
		return
	}
	encoded, err := common.Marshal(dims)
	if err != nil {
		return
	}
	info.ChannelPricingDimensionsJSON = string(encoded)
}

// channelPriceNotConfiguredError blocks a channel with an official-only or
// needs-review record from silently falling back to the global model price.
func channelPriceNotConfiguredError(c *gin.Context, channelId int, modelName string) error {
	return errors.New(i18n.T(c, i18n.MsgRelayChannelPriceNotConfigured, map[string]any{
		"Channel": channelId,
		"Model":   modelName,
	}))
}

// channelPriceIdentityError blocks a charge whose channel has several region
// or deployment prices that this request cannot be matched to.
func channelPriceIdentityError(c *gin.Context, channelId int, modelName, reason string) error {
	message := i18n.T(c, i18n.MsgRelayChannelPriceIdentityUnmatched, map[string]any{
		"Channel": channelId,
		"Model":   modelName,
		"Reason":  reason,
	})
	// The localized message explains the failure to the user; the stable code
	// stays in the error so operators and audit logs can classify it.
	if code := strings.TrimSpace(reason); code != "" && !strings.Contains(message, code) {
		message += " (" + code + ")"
	}
	return errors.New(message)
}

// relayChannelPricingMode reads the explicit pricing contract attached to the
// selected channel. A missing ChannelMeta keeps the legacy fallback so old
// channels are not locked out before the distributor attaches its metadata.
func relayChannelPricingMode(info *relaycommon.RelayInfo) string {
	if info == nil || info.ChannelMeta == nil {
		return ""
	}
	return info.ChannelMeta.ChannelOtherSettings.PricingMode
}

// channelPricingIdentity resolves the request identity without assuming the
// RelayInfo has a ChannelMeta yet (the distributor may not have attached one on
// the pre-consume path).
func channelPricingIdentity(c *gin.Context, info *relaycommon.RelayInfo, modelName string) model.ChannelPricingIdentity {
	channelType := common.GetContextKeyInt(c, constant.ContextKeyChannelType)
	baseURL := common.GetContextKeyString(c, constant.ContextKeyChannelBaseUrl)
	deploymentID := ""
	if info.ChannelMeta != nil {
		channelType = info.ChannelType
		baseURL = info.ChannelBaseUrl
		deploymentID = info.ChannelMeta.ChannelOtherSettings.DeploymentID
	}
	identity := service.ChannelPricingIdentityForRequest(channelType, baseURL, deploymentID, modelName)
	ApplyUpstreamGroupPricingIdentity(c, info, &identity, modelName)
	return identity
}

// ApplyUpstreamGroupPricingIdentity attaches the upstream settlement group to
// the price identity. Uter-Router publishes several groups per model; without
// this step every request would resolve under the legacy ungrouped identity
// and could borrow another group's billable price.
//
// A failed resolution writes an explicit unresolved condition. That value
// cannot match any stored row, so billing fails closed instead of silently
// using the default group.
func ApplyUpstreamGroupPricingIdentity(
	c *gin.Context,
	info *relaycommon.RelayInfo,
	identity *model.ChannelPricingIdentity,
	modelName string,
) {
	if c == nil || info == nil || identity == nil || identity.Provider != "uterroute" {
		return
	}
	billingGroup := strings.TrimSpace(info.UsingGroup)
	if autoGroup := common.GetContextKeyString(c, constant.ContextKeyAutoGroup); autoGroup != "" {
		billingGroup = strings.TrimSpace(autoGroup)
	}
	upstreamModelName := strings.TrimSpace(modelName)
	modelMapping := common.GetContextKeyString(c, constant.ContextKeyChannelModelMapping)
	if info.ChannelMeta != nil {
		if info.ChannelMeta.IsModelMapped && strings.TrimSpace(info.ChannelMeta.UpstreamModelName) != "" {
			upstreamModelName = strings.TrimSpace(info.ChannelMeta.UpstreamModelName)
		}
	}
	group, ok := service.UterRouteSettlementUpstreamGroup(upstreamModelName, billingGroup, modelMapping)
	if !ok {
		identity.Dimensions.ConditionKey = model.UpstreamGroupConditionUnresolved
		return
	}
	identity.Dimensions.ConditionKey = model.UpstreamGroupConditionKey(group)
}

// HandleGroupRatio checks for "auto_group" in the context and updates the group ratio and relayInfo.UsingGroup if present
func HandleGroupRatio(ctx *gin.Context, relayInfo *relaycommon.RelayInfo) hosttypes.GroupRatioInfo {
	groupRatioInfo := hosttypes.GroupRatioInfo{
		GroupRatio:        1.0, // default ratio
		GroupSpecialRatio: -1,
	}

	// check auto group
	autoGroup, exists := ctx.Get("auto_group")
	if exists {
		logger.LogDebug(ctx, "final group: %s", autoGroup)
		relayInfo.UsingGroup = autoGroup.(string)
	}

	// check user group special ratio
	userGroupRatio, ok := ratio_setting.GetGroupGroupRatio(relayInfo.UserGroup, relayInfo.UsingGroup)
	if ok {
		// user group special ratio
		groupRatioInfo.GroupSpecialRatio = userGroupRatio
		groupRatioInfo.GroupRatio = userGroupRatio
		groupRatioInfo.HasSpecialRatio = true
	} else {
		// normal group ratio
		groupRatioInfo.GroupRatio = ratio_setting.GetGroupRatio(relayInfo.UsingGroup)
	}

	applyCustomPricing(ctx, relayInfo, &groupRatioInfo)

	return groupRatioInfo
}

// applyCustomPricing folds 渠道定价 and 用户定价 into the group ratio, the one
// multiplier shared by per-token, per-request and task-expression billing.
// Both features are off by default, so this is a cheap no-op then.
func applyCustomPricing(
	ctx *gin.Context,
	relayInfo *relaycommon.RelayInfo,
	groupRatioInfo *hosttypes.GroupRatioInfo,
) {
	if !custom_pricing.ChannelPricingEnabled() && !custom_pricing.UserPricingEnabled() {
		return
	}
	if relayInfo == nil {
		return
	}

	modelName := relayInfo.GetBillingModelName()
	baseValue, usePrice, exists := ratio_setting.GetModelRatioOrPrice(modelName)
	if !exists {
		baseValue, usePrice = 0, false
	}
	channelId := common.GetContextKeyInt(ctx, constant.ContextKeyChannelId)
	// A resolved channel_model_pricing override already replaced the base
	// price. Do not fold the legacy option quote on top of it; user-tier
	// pricing still applies.
	if relayInfo.ChannelPricingApplied {
		channelId = 0
	}

	monthlyUSD := monthlyUSDForUser(relayInfo.UserId)
	if userRatio, ok := custom_pricing.UserTierRatio(monthlyUSD); ok {
		relayInfo.UserPricingApplied = true
		relayInfo.UserPricingRatio = userRatio
		relayInfo.UserPricingMonthlyUSD = monthlyUSD
	}
	if channelFactor, ok := custom_pricing.ChannelModelMultiplier(channelId, modelName, baseValue, usePrice); ok {
		relayInfo.LegacyChannelPricingRatio = channelFactor
	}
	multiplier, applied := custom_pricing.EffectiveMultiplier(custom_pricing.ChargeContext{
		ChannelId:  channelId,
		UserId:     relayInfo.UserId,
		ModelName:  modelName,
		BaseRatio:  baseValue,
		UsePrice:   usePrice,
		MonthlyUSD: monthlyUSD,
	})
	if applied {
		groupRatioInfo.GroupRatio *= multiplier
		logger.LogDebug(ctx, "custom pricing: channel=%d user=%d model=%s multiplier=%.6f groupRatio=%.6f",
			channelId, relayInfo.UserId, modelName, multiplier, groupRatioInfo.GroupRatio)
	}
}

// monthlyUSDForUser resolves month-to-date spend only when 用户定价 is enabled,
// so deployments that do not use it never query the log store on this path.
func monthlyUSDForUser(userId int) float64 {
	if !custom_pricing.UserPricingEnabled() || userId <= 0 {
		return 0
	}
	return model.GetUserMonthConsumedUSD(userId)
}

func ModelPriceHelper(c *gin.Context, info *relaycommon.RelayInfo, promptTokens int, meta *types.TokenCountMeta) (hosttypes.PriceData, error) {
	if info != nil {
		if matched := resolveBillingModelName(info.GetOriginModelName()); matched != "" && matched != info.OriginModelName {
			info.BillingModelName = matched
		}
	}
	billingModelName := info.GetBillingModelName()
	channelId := info.GetChannelID()
	if channelId <= 0 {
		// Distributor selects the channel before billing but RelayInfo may not
		// have ChannelMeta yet; read the already-selected channel from context.
		channelId = common.GetContextKeyInt(c, constant.ContextKeyChannelId)
	}
	// A channel-isolated price is the actual channel's contract and takes
	// precedence over the channel-level upstream pricing engine.
	identity := channelPricingIdentity(c, info, billingModelName)
	identity.ChannelId = channelId
	effective := model.ResolveEffectiveChannelPricingFor(identity)
	channelPricing, hasChannelPricing := effective.Pricing, effective.Billable
	if !hasChannelPricing {
		if effective.Exists {
			if effective.Reason != "" {
				return hosttypes.PriceData{}, channelPriceIdentityError(c, channelId, billingModelName, effective.Reason)
			}
			return hosttypes.PriceData{}, channelPriceNotConfiguredError(c, channelId, billingModelName)
		}
		if model.ChannelScopedPricingRequired(channelId, relayChannelPricingMode(info)) {
			return hosttypes.PriceData{}, channelPriceNotConfiguredError(c, channelId, billingModelName)
		}
		if info != nil && info.ChannelMeta != nil && pricing_engine.UsesUpstream(info.ChannelSetting.PricingEngine) {
			return ModelPriceHelperUpstream(c, info, promptTokens, meta)
		}
	}
	if hasChannelPricing {
		if channelPricing.UsePerSecond {
			return hosttypes.PriceData{}, fmt.Errorf("channel %d model %s uses per-second pricing; only task billing is supported", channelId, billingModelName)
		}
		info.ChannelPricingApplied = true
		info.ChannelPricingModelRatio = channelPricing.ModelRatio
		info.ChannelPricingCompletionRatio = channelPricing.CompletionRatio
		info.ChannelPricingCacheRatio = channelPricing.CacheRatio
		info.ChannelPricingModelPrice = channelPricing.ModelPrice
		info.ChannelPricingUsePrice = channelPricing.UsePrice
		info.ChannelPricingMode = channelPricing.Mode
		info.ChannelPricingProvider = identity.Provider
		info.ChannelPricingRegion = identity.Region
		info.ChannelPricingDeployment = identity.DeploymentId
		info.ChannelPricingPurchaseUSD = channelPricing.PurchaseUSD
		info.ChannelPricingPurchaseVerified = channelPricing.PurchaseVerified
		info.ChannelPricingPurchaseSource = channelPricing.PurchaseSource
		info.ChannelPricingPurchaseVersion = channelPricing.PurchaseVersion
		info.ChannelPricingPurchaseContract = channelPricing.PurchaseContract
		info.ChannelPricingCurrency = channelPricing.Currency
		info.ChannelPricingFXRate = channelPricing.FXRate
		info.ChannelPricingVersion = channelPricing.Version
		info.ChannelPricingReleaseID = channelPricing.ReleaseID
		info.ChannelPricingSourceRunID = channelPricing.SourceRunID
		info.ChannelPricingFXVersion = channelPricing.FXVersion
		info.ChannelPricingBillingRuleVersion = channelPricing.BillingRuleVersion
		if encoded, err := common.Marshal(channelPricing); err == nil {
			info.ChannelPricingContractJSON = string(encoded)
		}
		SetChannelPricingDimensions(info, channelPricing.Dimensions)
	}
	modelPrice, usePrice := ratio_setting.GetModelPrice(billingModelName, false)
	if hasChannelPricing {
		usePrice = channelPricing.UsePrice
		modelPrice = channelPricing.ModelPrice
	}

	groupRatioInfo := HandleGroupRatio(c, info)

	// A configured channel price overrides the global tiered expression. An
	// official-only or needs-review tiered row never reaches this branch.
	// The expression executes through the channel's selected pricing engine;
	// it must never silently switch engines because a channel row won.
	if hasChannelPricing && channelPricing.BillingExpr != "" {
		return executeChannelTieredPricing(c, info, billingModelName, promptTokens, groupRatioInfo, channelPricing.BillingExpr)
	}
	if !hasChannelPricing && billing_setting.GetBillingMode(billingModelName) == billing_setting.BillingModeTieredExpr {
		return modelPriceHelperTiered(c, info, billingModelName, promptTokens, groupRatioInfo)
	}

	var preConsumedQuota int
	var modelRatio float64
	var completionRatio float64
	var cacheRatio float64
	var imageRatio float64
	var cacheCreationRatio float64
	var cacheCreationRatio5m float64
	var cacheCreationRatio1h float64
	var cacheCreationRatio12h float64
	var audioRatio float64
	var audioCompletionRatio float64
	var freeModel bool
	if !usePrice {
		preConsumeMultiplier, err := operation_setting.InputPreConsumeMultiplier()
		if err != nil {
			return hosttypes.PriceData{}, err
		}
		preConsumedTokens := float64(promptTokens) * preConsumeMultiplier
		if hasChannelPricing {
			modelRatio = channelPricing.ModelRatio
		} else {
			var success bool
			var matchName string
			modelRatio, success, matchName = ratio_setting.GetModelRatio(billingModelName)
			if !success {
				acceptUnsetRatio := false
				if info.UserSetting.AcceptUnsetRatioModel {
					acceptUnsetRatio = true
				}
				if !acceptUnsetRatio {
					return hosttypes.PriceData{}, modelPriceNotConfiguredError(c, matchName, info.UserId)
				}
			}
		}
		completionRatio = ratio_setting.GetCompletionRatio(billingModelName)
		if hasChannelPricing && channelPricing.CompletionRatio != nil {
			completionRatio = *channelPricing.CompletionRatio
		}
		cacheRatio, _ = ratio_setting.GetCacheRatio(billingModelName)
		if hasChannelPricing && channelPricing.CacheRatio != nil {
			cacheRatio = *channelPricing.CacheRatio
		}
		cacheCreationRatio, _ = ratio_setting.GetCreateCacheRatio(billingModelName)
		cacheCreationRatio5m = cacheCreationRatio
		// 固定1h和5min缓存写入价格的比例
		cacheCreationRatio1h = cacheCreationRatio * hosttypes.ClaudeCacheCreation1hMultiplier
		cacheCreationRatio12h = cacheCreationRatio * hosttypes.OpenAICacheCreation12hMultiplier
		if hasChannelPricing && channelPricing.CreateCacheRatio != nil {
			cacheCreationRatio = *channelPricing.CreateCacheRatio
			cacheCreationRatio5m = cacheCreationRatio
			cacheCreationRatio1h = cacheCreationRatio * hosttypes.ClaudeCacheCreation1hMultiplier
			cacheCreationRatio12h = cacheCreationRatio * hosttypes.OpenAICacheCreation12hMultiplier
		}
		imageRatio, _ = ratio_setting.GetImageRatio(billingModelName)
		audioRatio = ratio_setting.GetAudioRatio(billingModelName)
		audioCompletionRatio = ratio_setting.GetAudioCompletionRatio(billingModelName)
		if hasChannelPricing && channelPricing.AudioRatio != nil {
			audioRatio = *channelPricing.AudioRatio
		}
		if hasChannelPricing && channelPricing.AudioCompletionRatio != nil {
			audioCompletionRatio = *channelPricing.AudioCompletionRatio
		}
		ratio := modelRatio * groupRatioInfo.GroupRatio
		quota, err := common.QuotaFromFloatStrict(preConsumedTokens * ratio)
		if err != nil {
			return hosttypes.PriceData{}, err
		}
		preConsumedQuota = quota
		if _, image := info.Request.(*dto.ImageRequest); image {
			info.ImageQuotaBeforeGroup = preConsumedTokens * modelRatio
		}
	} else {
		if meta.ImagePriceRatio != 0 {
			modelPrice = modelPrice * meta.ImagePriceRatio
		}
		if _, image := info.Request.(*dto.ImageRequest); image {
			info.ImageQuotaBeforeGroup = modelPrice * common.QuotaPerUnit
		}
	}

	// check if free model pre-consume is disabled
	if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
		// if model price or ratio is 0, do not pre-consume quota
		if groupRatioInfo.GroupRatio == 0 {
			preConsumedQuota = 0
			freeModel = true
		} else if usePrice {
			if modelPrice == 0 {
				preConsumedQuota = 0
				freeModel = true
			}
		} else {
			if modelRatio == 0 {
				preConsumedQuota = 0
				freeModel = true
			}
		}
	}

	priceData := hosttypes.PriceData{
		FreeModel:             freeModel,
		ModelPrice:            modelPrice,
		ModelRatio:            modelRatio,
		CompletionRatio:       completionRatio,
		GroupRatioInfo:        groupRatioInfo,
		UsePrice:              usePrice,
		CacheRatio:            cacheRatio,
		ImageRatio:            imageRatio,
		AudioRatio:            audioRatio,
		AudioCompletionRatio:  audioCompletionRatio,
		CacheCreationRatio:    cacheCreationRatio,
		CacheCreation5mRatio:  cacheCreationRatio5m,
		CacheCreation1hRatio:  cacheCreationRatio1h,
		CacheCreation12hRatio: cacheCreationRatio12h,
		QuotaToPreConsume:     preConsumedQuota,
	}
	if usePrice {
		for name, ratio := range meta.BillingRatios {
			priceData.AddOtherRatio(name, ratio)
		}
	}
	if request, image := info.Request.(*dto.ImageRequest); image {
		count, err := request.ImageCount(false)
		if err != nil {
			return hosttypes.PriceData{}, err
		}
		if usePrice {
			priceData.AddOtherRatio("n", float64(count))
		}
		if !usePrice {
			quota, err := common.QuotaFromFloatStrict(priceData.ApplyOtherRatiosToFloat(info.ImageQuotaBeforeGroup * groupRatioInfo.GroupRatio))
			if err != nil {
				return hosttypes.PriceData{}, err
			}
			priceData.QuotaToPreConsume = quota
		}
	}
	if usePrice {
		quotaToPreConsume := priceData.ApplyOtherRatiosToFloat(modelPrice * common.QuotaPerUnit * groupRatioInfo.GroupRatio)
		quota, err := common.QuotaFromFloatStrict(quotaToPreConsume)
		if err != nil {
			return hosttypes.PriceData{}, err
		}
		priceData.QuotaToPreConsume = quota
	}

	if common.DebugEnabled {
		logger.LogDebug(c, "model_price_helper result: %s", priceData.ToSetting())
	}
	info.PriceData = priceData
	return priceData, nil
}

// ModelPriceHelperPerCall 按次/按量计费的 PriceHelper (MJ、Task)
func ModelPriceHelperPerCall(c *gin.Context, info *relaycommon.RelayInfo) (hosttypes.PriceData, error) {
	billingModelName := info.GetBillingModelName()
	channelId := info.GetChannelID()
	if channelId <= 0 {
		// Distributor selects the channel before billing but RelayInfo may not
		// have ChannelMeta yet; read the already-selected channel from context.
		channelId = common.GetContextKeyInt(c, constant.ContextKeyChannelId)
	}
	identity := channelPricingIdentity(c, info, billingModelName)
	identity.ChannelId = channelId
	effective := model.ResolveEffectiveChannelPricingFor(identity)
	channelPricing, hasChannelPricing := effective.Pricing, effective.Billable
	if !hasChannelPricing {
		if effective.Exists {
			if effective.Reason != "" {
				return hosttypes.PriceData{}, channelPriceIdentityError(c, channelId, billingModelName, effective.Reason)
			}
			return hosttypes.PriceData{}, channelPriceNotConfiguredError(c, channelId, billingModelName)
		}
		if model.ChannelScopedPricingRequired(channelId, relayChannelPricingMode(info)) {
			return hosttypes.PriceData{}, channelPriceNotConfiguredError(c, channelId, billingModelName)
		}
		if info != nil && info.ChannelMeta != nil && pricing_engine.UsesUpstream(info.ChannelSetting.PricingEngine) {
			return ModelPriceHelperPerCallUpstream(c, info)
		}
	}
	if hasChannelPricing {
		if channelPricing.UsePerSecond {
			return hosttypes.PriceData{}, fmt.Errorf("channel %d model %s uses per-second pricing; only task billing is supported", channelId, billingModelName)
		}
		info.ChannelPricingApplied = true
		info.ChannelPricingModelRatio = channelPricing.ModelRatio
		info.ChannelPricingCompletionRatio = channelPricing.CompletionRatio
		info.ChannelPricingCacheRatio = channelPricing.CacheRatio
		info.ChannelPricingModelPrice = channelPricing.ModelPrice
		info.ChannelPricingUsePrice = channelPricing.UsePrice
		info.ChannelPricingMode = channelPricing.Mode
		info.ChannelPricingProvider = identity.Provider
		info.ChannelPricingRegion = identity.Region
		info.ChannelPricingDeployment = identity.DeploymentId
		info.ChannelPricingPurchaseUSD = channelPricing.PurchaseUSD
		info.ChannelPricingPurchaseVerified = channelPricing.PurchaseVerified
		info.ChannelPricingPurchaseSource = channelPricing.PurchaseSource
		info.ChannelPricingPurchaseVersion = channelPricing.PurchaseVersion
		info.ChannelPricingPurchaseContract = channelPricing.PurchaseContract
		info.ChannelPricingCurrency = channelPricing.Currency
		info.ChannelPricingFXRate = channelPricing.FXRate
		info.ChannelPricingVersion = channelPricing.Version
		info.ChannelPricingReleaseID = channelPricing.ReleaseID
		info.ChannelPricingSourceRunID = channelPricing.SourceRunID
		info.ChannelPricingFXVersion = channelPricing.FXVersion
		info.ChannelPricingBillingRuleVersion = channelPricing.BillingRuleVersion
		if encoded, err := common.Marshal(channelPricing); err == nil {
			info.ChannelPricingContractJSON = string(encoded)
		}
		SetChannelPricingDimensions(info, channelPricing.Dimensions)
	}
	groupRatioInfo := HandleGroupRatio(c, info)

	modelPrice, success := ratio_setting.GetModelPrice(info.OriginModelName, true)
	usePrice := success
	var modelRatio float64
	if hasChannelPricing {
		modelPrice = channelPricing.ModelPrice
		usePrice = channelPricing.UsePrice
		modelRatio = channelPricing.ModelRatio
		success = true
	}

	if !success {
		defaultPrice, ok := ratio_setting.GetDefaultModelPriceMap()[info.OriginModelName]
		if ok {
			modelPrice = defaultPrice
			usePrice = true
		} else {
			var ratioSuccess bool
			var matchName string
			modelRatio, ratioSuccess, matchName = ratio_setting.GetModelRatio(info.OriginModelName)
			acceptUnsetRatio := false
			if info.UserSetting.AcceptUnsetRatioModel {
				acceptUnsetRatio = true
			}
			if !ratioSuccess && !acceptUnsetRatio {
				return hosttypes.PriceData{}, modelPriceNotConfiguredError(c, matchName, info.UserId)
			}
		}
	}

	var quota int
	freeModel := false

	if usePrice {
		var err error
		quota, err = common.QuotaFromFloatStrict(modelPrice * common.QuotaPerUnit * groupRatioInfo.GroupRatio)
		if err != nil {
			return hosttypes.PriceData{}, err
		}
		if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
			if groupRatioInfo.GroupRatio == 0 || modelPrice == 0 {
				quota = 0
				freeModel = true
			}
		}
	} else {
		// 按量计费：以模型倍率的一半作为预扣额度
		var err error
		quota, err = common.QuotaFromFloatStrict(modelRatio / 2 * common.QuotaPerUnit * groupRatioInfo.GroupRatio)
		if err != nil {
			return hosttypes.PriceData{}, err
		}
		modelPrice = -1
		if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
			if groupRatioInfo.GroupRatio == 0 || modelRatio == 0 {
				quota = 0
				freeModel = true
			}
		}
	}

	priceData := hosttypes.PriceData{
		FreeModel:      freeModel,
		ModelPrice:     modelPrice,
		ModelRatio:     modelRatio,
		UsePrice:       usePrice,
		Quota:          quota,
		GroupRatioInfo: groupRatioInfo,
	}
	return priceData, nil
}

func HasModelBillingConfig(modelName string) bool {
	if _, ok := ratio_setting.GetModelPrice(modelName, false); ok {
		return true
	}
	if _, ok, _ := ratio_setting.GetModelRatio(modelName); ok {
		return true
	}
	if billing_setting.GetBillingMode(modelName) != billing_setting.BillingModeTieredExpr {
		return false
	}
	expr, ok := billing_setting.GetBillingExpr(modelName)
	return ok && strings.TrimSpace(expr) != ""
}

// HasPriceOrRatioEntry reports whether name has a configured price, ratio, or
// tiered billing-mode entry after a single wildcard normalization. Self-use
// fallback does not count as a configured ratio.
func HasPriceOrRatioEntry(name string) bool {
	formatted := ratio_setting.FormatMatchingModelName(name)
	if _, ok := ratio_setting.GetModelPrice(formatted, false); ok {
		return true
	}
	if ratio_setting.HasConfiguredModelRatio(formatted) {
		return true
	}
	return billing_setting.GetBillingMode(formatted) == billing_setting.BillingModeTieredExpr
}

func resolveBillingModelName(origin string) string {
	var candidates []string
	if !reasoning.ParseModelModifiers(origin).HasModifiers() {
		candidates = append(candidates, origin)
	}
	candidates = append(candidates, hostreasoning.CanonicalBillingModelNames(origin)...)
	base := hostreasoning.BaseModelName(origin)
	// DeepSeek thinking tails (-none/-low/-max) bill at the base model's price,
	// with or without @ modifiers after them.
	if deepSeekBase, _, _, ok := reasoning.ParseDeepSeekV4ThinkingSuffix(base); ok && !model_setting.ShouldPreserveThinkingSuffix(base) {
		candidates = append(candidates, deepSeekBase)
	}
	candidates = append(candidates, base)

	seen := make(map[string]struct{}, len(candidates))
	matched := ""
	for _, name := range candidates {
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		if HasPriceOrRatioEntry(name) {
			matched = name
			break
		}
	}
	if matched == "" {
		matched = base
	}
	return matched
}

func modelPriceHelperTiered(c *gin.Context, info *relaycommon.RelayInfo, billingModelName string, promptTokens int, groupRatioInfo hosttypes.GroupRatioInfo) (hosttypes.PriceData, error) {
	exprStr, ok := billing_setting.GetBillingExpr(billingModelName)
	if !ok {
		return hosttypes.PriceData{}, fmt.Errorf("model %s is configured as tiered_expr but has no billing expression", billingModelName)
	}
	return modelPriceHelperTieredExpr(c, info, billingModelName, promptTokens, groupRatioInfo, exprStr)
}

// channelTieredPricingEngine resolves the pricing stack for a channel-scoped
// expression from the same source at pre-consume and settlement. ChannelMeta is
// embedded as a pointer in RelayInfo, so info.ChannelSetting panics before the
// distributor initialises it. Pre-consume runs in Relay() before a channel is
// selected, yet the chosen channel's settings are already on the gin context
// (distributor sets ContextKeyChannelSetting), which is the exact source
// InitChannelMeta later copies into ChannelMeta. Reading the context when the
// pointer is absent keeps both stages on the same stack without dereferencing
// a nil ChannelMeta.
func channelTieredPricingEngine(c *gin.Context, info *relaycommon.RelayInfo) string {
	if info != nil && info.ChannelMeta != nil {
		return info.ChannelMeta.ChannelSetting.PricingEngine
	}
	if c != nil {
		if setting, ok := common.GetContextKeyType[dto.ChannelSettings](c, constant.ContextKeyChannelSetting); ok {
			return setting.PricingEngine
		}
	}
	return ""
}

// executeChannelTieredPricing is the single dispatch point for a channel-scoped
// billing expression. The engine is resolved from the channel override and the
// instance default — never from the presence of a channel price — so creation
// validation, pre-consume and settlement all interpret the same expression
// under the same stack. An unsupported engine still fails closed instead of
// falling back to the global token price.
//
// ChannelMeta is deliberately NOT required here: pre-consume runs before the
// distributor selects a channel, so RelayInfo.ChannelMeta is nil even though
// the selected channel's settings are resolvable from the gin context. The
// engine stacks themselves need no ChannelMeta to evaluate an expression;
// requiring it made a legitimate Playground pre-consume fail with
// "channel tiered expression has no channel metadata" (HTTP 400).
func executeChannelTieredPricing(
	c *gin.Context,
	info *relaycommon.RelayInfo,
	billingModelName string,
	promptTokens int,
	groupRatioInfo hosttypes.GroupRatioInfo,
	expression string,
) (hosttypes.PriceData, error) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return hosttypes.PriceData{}, fmt.Errorf(
			"model %s channel tiered expression is empty", billingModelName,
		)
	}
	if info == nil {
		return hosttypes.PriceData{}, fmt.Errorf(
			"model %s channel tiered expression has no relay info", billingModelName,
		)
	}
	engine := pricing_engine.Resolve(channelTieredPricingEngine(c, info))
	switch engine {
	case pricing_engine.EngineUter:
		return modelPriceHelperChannelTiered(c, info, billingModelName, promptTokens, groupRatioInfo, expression)
	case pricing_engine.EngineUpstream:
		return modelPriceHelperChannelTieredUpstream(c, info, billingModelName, promptTokens, groupRatioInfo, expression)
	default:
		return hosttypes.PriceData{}, fmt.Errorf(
			"unsupported pricing engine %q for channel %d",
			engine, info.GetChannelID(),
		)
	}
}

// modelPriceHelperChannelTiered prices a request with a channel-scoped tiered
// expression on Uter's own stack, mirroring the global tiered path so
// pre-consume and settlement bind the same expression.
func modelPriceHelperChannelTiered(c *gin.Context, info *relaycommon.RelayInfo, billingModelName string, promptTokens int, groupRatioInfo hosttypes.GroupRatioInfo, exprStr string) (hosttypes.PriceData, error) {
	if strings.TrimSpace(exprStr) == "" {
		return hosttypes.PriceData{}, fmt.Errorf("model %s channel tiered expression is empty", billingModelName)
	}
	return modelPriceHelperTieredExpr(c, info, billingModelName, promptTokens, groupRatioInfo, exprStr)
}

// modelPriceHelperTieredExpr runs a tiered expression on Uter's stack. Body
// reading stays on for the Uter path; upstream callers decide per usedVars.
func modelPriceHelperTieredExpr(c *gin.Context, info *relaycommon.RelayInfo, billingModelName string, promptTokens int, groupRatioInfo hosttypes.GroupRatioInfo, exprStr string) (hosttypes.PriceData, error) {
	return runTieredExprWithBody(c, info, billingModelName, promptTokens, groupRatioInfo, exprStr, true)
}

// runTieredExprWithBody is the shared pre-consume and snapshot core for both
// pricing stacks. Capability guards (task plugins, endpoint selection, fixed
// price compatibility) run before this function so the two engines cannot
// drift in how they freeze an expression into the settlement snapshot.
func runTieredExprWithBody(c *gin.Context, info *relaycommon.RelayInfo, billingModelName string, promptTokens int, groupRatioInfo hosttypes.GroupRatioInfo, exprStr string, readBody bool) (hosttypes.PriceData, error) {
	exprHash := billingexpr.ExprHashString(exprStr)
	if info.RelayFormat == types.RelayFormatOpenAIRealtime && billingexpr.UsesFixedPricingByHash(exprStr, exprHash) {
		return hosttypes.PriceData{}, fmt.Errorf("fixed pricing is not supported for Realtime requests")
	}

	preConsumeMultiplier, err := operation_setting.InputPreConsumeMultiplier()
	if err != nil {
		return hosttypes.PriceData{}, err
	}

	requestInput, err := ResolveIncomingBillingExprRequestInput(c, info, readBody)
	if err != nil {
		return hosttypes.PriceData{}, err
	}
	if billingexpr.UsedVarsByHash(exprStr, exprHash)["image_count"] {
		requestInput, err = ResolveImageBillingRequestInput(c, info, requestInput)
		if err != nil {
			return hosttypes.PriceData{}, err
		}
	}

	rawCost, trace, err := billingexpr.RunExprByHashWithRequest(exprStr, exprHash, billingexpr.TokenParams{
		P:   float64(promptTokens),
		C:   0,
		Len: float64(promptTokens),
	}, requestInput)
	if err != nil {
		return hosttypes.PriceData{}, fmt.Errorf("model %s tiered expr run failed: %w", billingModelName, err)
	}

	// Expression coefficients are $/1M tokens prices; convert to quota the same way per-call billing does.
	quotaBeforeGroup := rawCost / 1_000_000 * common.QuotaPerUnit
	// Scale the reservation, preserving the expression's context-length tier
	// and leaving actual settlement and fixed request prices unchanged.
	if trace.BillingUnit != billingexpr.BillingUnitRequest {
		quotaBeforeGroup *= preConsumeMultiplier
	}
	preConsumedQuota, err := billingexpr.QuotaRoundStrict(quotaBeforeGroup * groupRatioInfo.GroupRatio)
	if err != nil {
		return hosttypes.PriceData{}, err
	}

	freeModel := false
	if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
		if groupRatioInfo.GroupRatio == 0 {
			preConsumedQuota = 0
			freeModel = true
		}
	}

	snapshot := &billingexpr.BillingSnapshot{
		EstimatedImageCount:       trace.ImageCount,
		BillingMode:               billing_setting.BillingModeTieredExpr,
		ModelName:                 billingModelName,
		ExprString:                exprStr,
		ExprHash:                  exprHash,
		GroupRatio:                groupRatioInfo.GroupRatio,
		EstimatedPromptTokens:     promptTokens,
		EstimatedCompletionTokens: 0,
		PreConsumeMultiplier:      preConsumeMultiplier,
		EstimatedQuotaBeforeGroup: quotaBeforeGroup,
		EstimatedQuotaAfterGroup:  preConsumedQuota,
		EstimatedTier:             trace.MatchedTier,
		EstimatedBillingUnit:      trace.BillingUnit,
		EstimatedFixedPrice:       trace.FixedPrice,
		QuotaPerUnit:              common.QuotaPerUnit,
		ExprVersion:               billingexpr.ExprVersion(exprStr),
	}
	info.TieredBillingSnapshot = snapshot
	info.BillingRequestInput = &requestInput

	priceData := hosttypes.PriceData{
		FreeModel:         freeModel,
		GroupRatioInfo:    groupRatioInfo,
		QuotaToPreConsume: preConsumedQuota,
	}

	logger.LogDebug(c, "model_price_helper_tiered result: model=%s preConsume=%d quotaBeforeGroup=%.2f groupRatio=%.2f tier=%s", billingModelName, preConsumedQuota, quotaBeforeGroup, groupRatioInfo.GroupRatio, trace.MatchedTier)

	info.PriceData = priceData
	return priceData, nil
}

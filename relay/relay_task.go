package relay

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/dto"
	"github.com/uter-ai/uter/logger"
	"github.com/uter-ai/uter/middleware"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	"github.com/uter-ai/uter/pkg/jsplugin"
	"github.com/uter-ai/uter/relay/channel"
	"github.com/uter-ai/uter/relay/channel/task/taskcommon"
	relaycommon "github.com/uter-ai/uter/relay/common"
	relayconstant "github.com/uter-ai/uter/relay/constant"
	"github.com/uter-ai/uter/relay/helper"
	"github.com/uter-ai/uter/relay/requestplugin"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/setting/billing_setting"
	"github.com/uter-ai/uter/types"
)

type TaskSubmitResult struct {
	UpstreamTaskID string
	TaskData       []byte
	ClientResponse any
	Platform       constant.TaskPlatform
	Quota          int
	Immediate      *relaycommon.TaskInfo
	PluginState    []byte
	//PerCallPrice   types.PriceData
}

// ResolveOriginTask 处理基于已有任务的提交（remix / continuation）：
// 查找原始任务、从中提取模型名称、将渠道锁定到原始任务的渠道
// （通过 info.LockedChannel，重试时复用同一渠道并轮换 key），
// 以及提取 OtherRatios（时长、分辨率）。
// 该函数在控制器的重试循环之前调用一次，其结果通过 info 字段和上下文持久化。
func ResolveOriginTask(c *gin.Context, info *relaycommon.RelayInfo) *dto.TaskError {
	// 检测 remix action
	path := c.Request.URL.Path
	if strings.Contains(path, "/v1/videos/") && strings.HasSuffix(path, "/remix") {
		info.Action = constant.TaskActionRemix
	}

	// 提取 remix 任务的 video_id
	if info.Action == constant.TaskActionRemix {
		videoID := c.Param("video_id")
		if strings.TrimSpace(videoID) == "" {
			return service.TaskErrorWrapperLocal(fmt.Errorf("video_id is required"), "invalid_request", http.StatusBadRequest)
		}
		info.OriginTaskID = videoID
	}

	if info.OriginTaskID == "" {
		return nil
	}

	// 查找原始任务
	originTask, exist, err := model.GetByTaskId(info.UserId, info.OriginTaskID)
	if err != nil {
		return service.TaskErrorWrapper(err, "get_origin_task_failed", http.StatusInternalServerError)
	}
	if !exist {
		return service.TaskErrorWrapperLocal(errors.New("task_origin_not_exist"), "task_not_exist", http.StatusBadRequest)
	}

	// 从原始任务推导模型名称
	if info.OriginModelName == "" {
		if originTask.Properties.OriginModelName != "" {
			info.OriginModelName = originTask.Properties.OriginModelName
		} else if originTask.Properties.UpstreamModelName != "" {
			info.OriginModelName = originTask.Properties.UpstreamModelName
		} else {
			var taskData map[string]any
			_ = common.Unmarshal(originTask.Data, &taskData)
			if m, ok := taskData["model"].(string); ok && m != "" {
				info.OriginModelName = m
			}
		}
	}

	// 锁定到原始任务的渠道（重试时复用同一渠道，轮换 key）
	ch, err := model.GetChannelById(originTask.ChannelId, true)
	if err != nil {
		return service.TaskErrorWrapperLocal(err, "channel_not_found", http.StatusBadRequest)
	}
	if ch.Status != common.ChannelStatusEnabled {
		return service.TaskErrorWrapperLocal(errors.New("the channel of the origin task is disabled"), "task_channel_disable", http.StatusBadRequest)
	}
	info.LockedChannel = ch

	if originTask.ChannelId != info.ChannelId {
		key, _, newAPIError := ch.GetNextEnabledKey()
		if newAPIError != nil {
			return service.TaskErrorWrapper(newAPIError, "channel_no_available_key", newAPIError.StatusCode)
		}
		common.SetContextKey(c, constant.ContextKeyChannelKey, key)
		common.SetContextKey(c, constant.ContextKeyChannelType, ch.Type)
		common.SetContextKey(c, constant.ContextKeyChannelBaseUrl, ch.GetBaseURL())
		common.SetContextKey(c, constant.ContextKeyChannelId, originTask.ChannelId)

		info.ChannelBaseUrl = ch.GetBaseURL()
		info.ChannelId = originTask.ChannelId
		info.ChannelType = ch.Type
		info.ApiKey = key
	}

	// 提取 remix 参数（时长、分辨率 → OtherRatios）
	if info.Action == constant.TaskActionRemix {
		if originTask.PrivateData.BillingContext != nil {
			// 新的 remix 逻辑：直接从原始任务的 BillingContext 中提取 OtherRatios（如果存在）
			for s, f := range originTask.PrivateData.BillingContext.OtherRatios {
				info.PriceData.AddOtherRatio(s, f)
			}
		} else {
			// 旧的 remix 逻辑：直接从 task data 解析 seconds 和 size（如果存在）
			var taskData map[string]any
			_ = common.Unmarshal(originTask.Data, &taskData)
			secondsStr, _ := taskData["seconds"].(string)
			seconds, _ := strconv.Atoi(secondsStr)
			if seconds <= 0 {
				seconds = 4
			}
			// 历史任务数据可能包含未经校验的时长，作为计费乘数前必须钳制
			if seconds > relaycommon.MaxTaskDurationSeconds {
				seconds = relaycommon.MaxTaskDurationSeconds
			}
			sizeStr, _ := taskData["size"].(string)
			info.PriceData.AddOtherRatio("seconds", float64(seconds))
			info.PriceData.AddOtherRatio("size", 1)
			if sizeStr == "1792x1024" || sizeStr == "1024x1792" {
				info.PriceData.AddOtherRatio("size", 1.666667)
			}
		}
	}

	return nil
}

// ApplyChannelPin copies plugin-declared origin-task facts from the prepare
// context onto RelayInfo and, when the resolved pin retries on the same
// channel, writes LockedChannel. ResolveOriginTask is unchanged.
func ApplyChannelPin(c *gin.Context, info *relaycommon.RelayInfo) *dto.TaskError {
	if info == nil {
		return nil
	}
	if info.TaskRelayInfo == nil {
		info.TaskRelayInfo = &relaycommon.TaskRelayInfo{}
	}
	if tasks, ok := common.GetContextKeyType[[]*model.Task](c, constant.ContextKeyOriginTasks); ok {
		refs := make([]relaycommon.OriginTaskRef, 0, len(tasks))
		for _, task := range tasks {
			if task == nil {
				continue
			}
			refs = append(refs, relaycommon.OriginTaskRef{
				TaskID:         task.TaskID,
				UpstreamTaskID: task.GetUpstreamTaskID(),
				Action:         task.Action,
				Status:         string(task.Status),
				Data:           append([]byte(nil), task.Data...),
			})
		}
		info.OriginTasks = refs
	}
	pin, found, _ := service.GetChannelConstraints(c).ResolvedPin()
	if !found || pin.RetryMode != dto.PinRetrySameChannel {
		return nil
	}
	ch, err := model.CacheGetChannel(pin.ChannelId)
	if err != nil {
		return service.TaskErrorWrapperLocal(err, "origin_task_channel_disabled", http.StatusBadRequest)
	}
	if ch.Status != common.ChannelStatusEnabled {
		return service.TaskErrorWrapperLocal(errors.New("the channel of the origin task is disabled"), "origin_task_channel_disabled", http.StatusBadRequest)
	}
	info.LockedChannel = ch
	return nil
}

// ApplyOriginTaskAffinity is the compatibility name for ApplyChannelPin.
func ApplyOriginTaskAffinity(c *gin.Context, info *relaycommon.RelayInfo) *dto.TaskError {
	return ApplyChannelPin(c, info)
}

// RelayTaskSubmit 完成 task 提交的全部流程（每次尝试调用一次）：
// 刷新渠道元数据 → 确定 platform/adaptor → 验证请求 →
// 估算计费(EstimateBilling) → 计算价格 → 预扣费（重试时补足差额）→
// 构建/发送/解析上游请求 → 提交后计费调整(AdjustBillingOnSubmit)。
// 共享控制器编排负责未落库退款、最终额度预留、落库和结算。
func RelayTaskSubmit(c *gin.Context, info *relaycommon.RelayInfo) (*TaskSubmitResult, *dto.TaskError) {
	info.InitChannelMeta(c)

	// The attempt's late request plugins see the client body before it is
	// validated and priced; a changed body is decoded again.
	if changed, apiErr := requestplugin.TaskAttempt(c, info); apiErr != nil {
		return nil, requestplugin.TaskError(apiErr)
	} else if changed {
		if taskErr := middleware.RefreshTaskPluginRequest(c); taskErr != nil {
			return nil, taskErr
		}
	}

	// 1. 确定 platform → 创建适配器 → 验证请求
	platform := constant.TaskPlatform(c.GetString("platform"))
	if platform == "" {
		platform = GetTaskPlatform(c)
	}
	platform, adaptor := getTaskAdaptorForRequest(c, platform)
	if adaptor == nil {
		code, message := TaskPlatformUnavailableError(platform)
		return nil, service.TaskErrorWrapperLocal(errors.New(message), code, http.StatusBadRequest)
	}
	// buildSubmitRequest runs during validation and the unreleased plugin
	// contract exposes this host-generated id to that hook.
	if info.PublicTaskID == "" {
		info.PublicTaskID = model.GenerateTaskID()
	}
	adaptor.Init(info)
	// Plugin submit hooks run during ValidateRequestAndSetAction and cache the
	// upstream body. OriginModelName is already seeded on that line (protocol
	// resolved_task_model, legacy submit, or GenRelayInfo original_model), so
	// map before validation. The empty-name CoverTaskActionToModelName
	// synthesis happens after validate and cannot move; skip the late block
	// when early mapping ran so a chain is never applied twice.
	mappedBeforeValidate := info.OriginModelName != ""
	if mappedBeforeValidate {
		info.UpstreamModelName = info.OriginModelName
		if err := helper.ModelMappedHelper(c, info, nil); err != nil {
			return nil, service.TaskErrorWrapperLocal(err, "model_mapping_failed", http.StatusBadRequest)
		}
	}
	if taskErr := adaptor.ValidateRequestAndSetAction(c, info); taskErr != nil {
		return nil, taskErr
	}

	// 2. 确定模型名称
	modelName := info.OriginModelName
	if modelName == "" {
		modelName = service.CoverTaskActionToModelName(platform, info.Action)
	}

	if !mappedBeforeValidate {
		info.OriginModelName = modelName
		info.UpstreamModelName = modelName
		if err := helper.ModelMappedHelper(c, info, nil); err != nil {
			return nil, service.TaskErrorWrapperLocal(err, "model_mapping_failed", http.StatusBadRequest)
		}
	}

	// 4. 价格计算：基础模型价格。首次尝试正常定价；同一任务同渠道同计费模型
	//    的后续重试复用创建时冻结契约（含 settle_failed 后的重试），换渠道或
	//    换模型才重新定价。
	info.OriginModelName = modelName
	info.TieredBillingSnapshot = nil
	var priceData types.PriceData
	var err error
	pluginKey := c.GetString("task_plugin_key")
	pinnedValue, _ := c.Get(jsplugin.ContextKeyPinnedPlugin)
	pinnedPlugin, _ := pinnedValue.(jsplugin.PinnedPlugin)
	if pinnedPlugin.Plugin != nil {
		pluginKey = pinnedPlugin.Plugin.Meta.Key
	}
	channelType := common.GetContextKeyInt(c, constant.ContextKeyChannelType)
	channelBaseURL := common.GetContextKeyString(c, constant.ContextKeyChannelBaseUrl)
	deploymentID := ""
	if info.ChannelMeta != nil {
		channelType = info.ChannelType
		channelBaseURL = info.ChannelBaseUrl
		deploymentID = info.ChannelMeta.ChannelOtherSettings.DeploymentID
	}
	pricingIdentity := service.ChannelPricingIdentityForRequest(channelType, channelBaseURL, deploymentID, modelName)
	pricingIdentity.ChannelId = info.GetChannelID()
	helper.ApplyUpstreamGroupPricingIdentity(c, info, &pricingIdentity, modelName)
	channelPricing := model.ResolveEffectiveChannelPricingFor(pricingIdentity)
	// §9.2：先查任务创建时冻结的契约，再验证当前渠道价格。只要 task/channel/
	// billing model 身份仍一致，重试就必须沿用原快照；当前价格被下架、过期或
	// 切换到新版本，都不能在同一任务重试时反向改写它的计费基准。
	frozenPrice, frozenOK := service.LoadFrozenTaskPriceContract(info)
	if !frozenOK {
		if channelPricing.Exists && channelPricing.Reason != "" {
			return nil, service.TaskErrorWrapper(fmt.Errorf(
				"channel %d model %s pricing identity unmatched: %s", pricingIdentity.ChannelId, modelName, channelPricing.Reason,
			), "model_price_error", http.StatusBadRequest)
		}
		pricingMode := ""
		if info.ChannelMeta != nil {
			pricingMode = info.ChannelMeta.ChannelOtherSettings.PricingMode
		}
		if !channelPricing.Exists && model.ChannelScopedPricingRequired(pricingIdentity.ChannelId, pricingMode) {
			return nil, service.TaskErrorWrapper(fmt.Errorf(
				"channel %d model %s has no channel-scoped price", pricingIdentity.ChannelId, modelName,
			), "model_price_error", http.StatusBadRequest)
		}
	}
	if frozenOK {
		// 冻结契约连同当时的 GroupRatioInfo 一起恢复；不得再用当前请求的
		// 分组倍率覆盖，否则重试时折扣变化会改动结算金额（§9.2）。
		priceData = service.RestoreFrozenTaskPrice(info, frozenPrice)
	} else if channelPricing.Billable && channelPricing.Pricing.UsePerSecond {
		provider, supported := adaptor.(channel.TaskUsageFactsProvider)
		if !supported {
			return nil, service.TaskErrorWrapper(fmt.Errorf("task model %s does not provide usage facts for per-second pricing", modelName), "model_price_error", http.StatusBadRequest)
		}
		var facts map[string]any
		if validatedProvider, ok := adaptor.(channel.TaskValidatedUsageFactsProvider); ok {
			facts, err = validatedProvider.ExtractUsageFactsValidated(c, info)
			if err != nil {
				return nil, service.TaskErrorWrapperLocal(err, "plugin_usage_invalid", http.StatusBadRequest)
			}
		} else {
			facts = provider.ExtractUsageFacts(c, info)
		}
		cost, ok := perSecondTaskCost(facts, channelPricing.Pricing.PerSecondPrice)
		if !ok {
			return nil, service.TaskErrorWrapper(fmt.Errorf("task model %s has no duration for per-second pricing", modelName), "model_price_error", http.StatusBadRequest)
		}
		unitPrice := channelPricing.Pricing.PerSecondPrice
		info.ChannelPricingApplied = true
		info.ChannelPricingMode = channelPricing.Pricing.Mode
		info.ChannelPricingProvider = pricingIdentity.Provider
		info.ChannelPricingRegion = pricingIdentity.Region
		info.ChannelPricingDeployment = pricingIdentity.DeploymentId
		info.ChannelPricingPurchaseUSD = channelPricing.Pricing.PurchaseUSD
		info.ChannelPricingPurchaseVerified = channelPricing.Pricing.PurchaseVerified
		info.ChannelPricingPurchaseSource = channelPricing.Pricing.PurchaseSource
		info.ChannelPricingPurchaseVersion = channelPricing.Pricing.PurchaseVersion
		info.ChannelPricingPurchaseContract = channelPricing.Pricing.PurchaseContract
		info.ChannelPricingCurrency = channelPricing.Pricing.Currency
		info.ChannelPricingFXRate = channelPricing.Pricing.FXRate
		info.ChannelPricingVersion = channelPricing.Pricing.Version
		info.ChannelPricingReleaseID = channelPricing.Pricing.ReleaseID
		info.ChannelPricingSourceRunID = channelPricing.Pricing.SourceRunID
		info.ChannelPricingFXVersion = channelPricing.Pricing.FXVersion
		info.ChannelPricingBillingRuleVersion = channelPricing.Pricing.BillingRuleVersion
		if encoded, err := common.Marshal(channelPricing.Pricing); err == nil {
			info.ChannelPricingContractJSON = string(encoded)
		}
		helper.SetChannelPricingDimensions(info, channelPricing.Pricing.Dimensions)
		groupRatioInfo := helper.HandleGroupRatio(c, info)
		// 渠道售价（PerSecondUSD）已含渠道折扣，不重复乘上游折扣；经唯一入口
		// 做作用域与数值校验，数值与旧裸乘 groupRatio 完全一致（§4.3/§14）。
		effectiveGroupRatio, _, ratioErr := model.ComposeLayeredChannelPriceRatio(
			channelPriceRatioLayers(channelPricing.Pricing, groupRatioInfo.GroupRatio))
		if ratioErr != nil {
			return nil, service.TaskErrorWrapper(fmt.Errorf("invalid channel price group ratio: %w", ratioErr), "model_price_error", http.StatusBadRequest)
		}
		quota, clamp := common.QuotaRoundChecked(cost * common.QuotaPerUnit * effectiveGroupRatio)
		noteTaskQuotaClamp(info, clamp)
		priceData = types.PriceData{Quota: quota, QuotaToPreConsume: quota, GroupRatioInfo: groupRatioInfo}
		exprStr := "tier(\"base\", duration * " + strconv.FormatFloat(unitPrice, 'f', -1, 64) + ")"
		info.TieredBillingSnapshot = &billingexpr.BillingSnapshot{
			BillingMode: billing_setting.BillingModeTieredExpr,
			ModelName:   modelName, ExprString: exprStr,
			ExprHash:                  billingexpr.ExprHashString(exprStr),
			GroupRatio:                effectiveGroupRatio,
			EstimatedQuotaBeforeGroup: cost * common.QuotaPerUnit,
			EstimatedQuotaAfterGroup:  quota,
			QuotaPerUnit:              common.QuotaPerUnit,
			ExprVersion:               billingexpr.ExprVersion(exprStr),
			TaskUsageBilling:          true,
			UsageFacts:                facts,
		}
	} else if channelPricing.Billable && channelPricing.Pricing.UsePrice {
		provider, supported := adaptor.(channel.TaskUsageFactsProvider)
		if !supported {
			return nil, service.TaskErrorWrapper(fmt.Errorf("task model %s does not provide usage facts for per-request pricing", modelName), "model_price_error", http.StatusBadRequest)
		}
		var facts map[string]any
		if validatedProvider, ok := adaptor.(channel.TaskValidatedUsageFactsProvider); ok {
			facts, err = validatedProvider.ExtractUsageFactsValidated(c, info)
			if err != nil {
				return nil, service.TaskErrorWrapperLocal(err, "plugin_usage_invalid", http.StatusBadRequest)
			}
		} else {
			facts = provider.ExtractUsageFacts(c, info)
		}
		unitPrice := channelPricing.Pricing.ModelPrice
		count := 1.0
		exprBody := strconv.FormatFloat(unitPrice, 'f', -1, 64)
		if raw, ok := facts["image_count"]; ok {
			if value, parsed := raw.(float64); parsed && value > 0 {
				count = value
				exprBody = `u("image_count") * ` + exprBody
			}
		}
		info.ChannelPricingApplied = true
		info.ChannelPricingMode = channelPricing.Pricing.Mode
		info.ChannelPricingProvider = pricingIdentity.Provider
		info.ChannelPricingRegion = pricingIdentity.Region
		info.ChannelPricingDeployment = pricingIdentity.DeploymentId
		info.ChannelPricingPurchaseUSD = channelPricing.Pricing.PurchaseUSD
		info.ChannelPricingPurchaseVerified = channelPricing.Pricing.PurchaseVerified
		info.ChannelPricingPurchaseSource = channelPricing.Pricing.PurchaseSource
		info.ChannelPricingPurchaseVersion = channelPricing.Pricing.PurchaseVersion
		info.ChannelPricingPurchaseContract = channelPricing.Pricing.PurchaseContract
		info.ChannelPricingCurrency = channelPricing.Pricing.Currency
		info.ChannelPricingFXRate = channelPricing.Pricing.FXRate
		info.ChannelPricingVersion = channelPricing.Pricing.Version
		info.ChannelPricingReleaseID = channelPricing.Pricing.ReleaseID
		info.ChannelPricingSourceRunID = channelPricing.Pricing.SourceRunID
		info.ChannelPricingFXVersion = channelPricing.Pricing.FXVersion
		info.ChannelPricingBillingRuleVersion = channelPricing.Pricing.BillingRuleVersion
		if encoded, err := common.Marshal(channelPricing.Pricing); err == nil {
			info.ChannelPricingContractJSON = string(encoded)
		}
		helper.SetChannelPricingDimensions(info, channelPricing.Pricing.Dimensions)
		groupRatioInfo := helper.HandleGroupRatio(c, info)
		// 渠道按次售价（PerCallUSD）已含折扣；经唯一入口校验，不重复乘上游折扣。
		effectiveGroupRatio, _, ratioErr := model.ComposeLayeredChannelPriceRatio(
			channelPriceRatioLayers(channelPricing.Pricing, groupRatioInfo.GroupRatio))
		if ratioErr != nil {
			return nil, service.TaskErrorWrapper(fmt.Errorf("invalid channel price group ratio: %w", ratioErr), "model_price_error", http.StatusBadRequest)
		}
		quota, clamp := common.QuotaRoundChecked(unitPrice * count * common.QuotaPerUnit * effectiveGroupRatio)
		noteTaskQuotaClamp(info, clamp)
		priceData = types.PriceData{Quota: quota, QuotaToPreConsume: quota, GroupRatioInfo: groupRatioInfo}
		exprStr := "tier(\"channel\", " + exprBody + ")"
		info.TieredBillingSnapshot = &billingexpr.BillingSnapshot{
			BillingMode: billing_setting.BillingModeTieredExpr,
			ModelName:   modelName, ExprString: exprStr,
			ExprHash:                  billingexpr.ExprHashString(exprStr),
			GroupRatio:                effectiveGroupRatio,
			EstimatedQuotaBeforeGroup: unitPrice * count * common.QuotaPerUnit,
			EstimatedQuotaAfterGroup:  quota,
			QuotaPerUnit:              common.QuotaPerUnit,
			ExprVersion:               billingexpr.ExprVersion(exprStr),
			TaskUsageBilling:          true,
			UsageFacts:                facts,
		}
	} else if channelPricing.Billable && channelPricing.Pricing.BillingExpr != "" {
		exprStr := channelPricing.Pricing.BillingExpr
		provider, supported := adaptor.(channel.TaskUsageFactsProvider)
		if !supported {
			return nil, service.TaskErrorWrapper(fmt.Errorf("task model %s does not provide usage facts for tiered pricing", modelName), "model_price_error", http.StatusBadRequest)
		}
		var facts map[string]any
		if validatedProvider, ok := adaptor.(channel.TaskValidatedUsageFactsProvider); ok {
			facts, err = validatedProvider.ExtractUsageFactsValidated(c, info)
			if err != nil {
				return nil, service.TaskErrorWrapperLocal(err, "plugin_usage_invalid", http.StatusBadRequest)
			}
		} else {
			facts = provider.ExtractUsageFacts(c, info)
		}
		cost, trace, runErr := billingexpr.RunExprWithRequest(exprStr, billingexpr.TokenParams{}, billingexpr.RequestInputForUsage(facts))
		if runErr != nil || cost < 0 {
			if runErr == nil {
				runErr = fmt.Errorf("negative task expression result")
			}
			return nil, service.TaskErrorWrapper(runErr, "model_price_error", http.StatusBadRequest)
		}
		info.ChannelPricingApplied = true
		info.ChannelPricingMode = channelPricing.Pricing.Mode
		info.ChannelPricingProvider = pricingIdentity.Provider
		info.ChannelPricingRegion = pricingIdentity.Region
		info.ChannelPricingDeployment = pricingIdentity.DeploymentId
		info.ChannelPricingPurchaseUSD = channelPricing.Pricing.PurchaseUSD
		info.ChannelPricingPurchaseVerified = channelPricing.Pricing.PurchaseVerified
		info.ChannelPricingPurchaseSource = channelPricing.Pricing.PurchaseSource
		info.ChannelPricingPurchaseVersion = channelPricing.Pricing.PurchaseVersion
		info.ChannelPricingPurchaseContract = channelPricing.Pricing.PurchaseContract
		info.ChannelPricingCurrency = channelPricing.Pricing.Currency
		info.ChannelPricingFXRate = channelPricing.Pricing.FXRate
		info.ChannelPricingVersion = channelPricing.Pricing.Version
		info.ChannelPricingReleaseID = channelPricing.Pricing.ReleaseID
		info.ChannelPricingSourceRunID = channelPricing.Pricing.SourceRunID
		info.ChannelPricingFXVersion = channelPricing.Pricing.FXVersion
		info.ChannelPricingBillingRuleVersion = channelPricing.Pricing.BillingRuleVersion
		if encoded, err := common.Marshal(channelPricing.Pricing); err == nil {
			info.ChannelPricingContractJSON = string(encoded)
		}
		helper.SetChannelPricingDimensions(info, channelPricing.Pricing.Dimensions)
		groupRatioInfo := helper.HandleGroupRatio(c, info)
		// 渠道 BillingExpr 按渠道售价表达，已含折扣；经唯一入口校验，不重复乘。
		effectiveGroupRatio, _, ratioErr := model.ComposeLayeredChannelPriceRatio(
			channelPriceRatioLayers(channelPricing.Pricing, groupRatioInfo.GroupRatio))
		if ratioErr != nil {
			return nil, service.TaskErrorWrapper(fmt.Errorf("invalid channel price group ratio: %w", ratioErr), "model_price_error", http.StatusBadRequest)
		}
		quota, clamp := common.QuotaRoundChecked(cost * common.QuotaPerUnit * effectiveGroupRatio)
		noteTaskQuotaClamp(info, clamp)
		priceData = types.PriceData{Quota: quota, QuotaToPreConsume: quota, GroupRatioInfo: groupRatioInfo}
		info.TieredBillingSnapshot = &billingexpr.BillingSnapshot{
			BillingMode: billing_setting.BillingModeTieredExpr, ModelName: modelName,
			ExprString: exprStr, ExprHash: billingexpr.ExprHashString(exprStr),
			GroupRatio: effectiveGroupRatio, EstimatedQuotaBeforeGroup: cost * common.QuotaPerUnit,
			EstimatedQuotaAfterGroup: quota, EstimatedTier: trace.MatchedTier,
			QuotaPerUnit: common.QuotaPerUnit, ExprVersion: billingexpr.ExprVersion(exprStr),
			TaskUsageBilling: true, UsageFacts: facts,
		}
	} else {
		exprStr, exists := billing_setting.ResolveTaskBillingExpr(pluginKey, modelName, info.UpstreamModelName)
		useTiered := exists || billing_setting.GetBillingMode(modelName) == billing_setting.BillingModeTieredExpr
		if useTiered {
			provider, supported := adaptor.(channel.TaskUsageFactsProvider)
			if billingexpr.UsesFixedPricing(exprStr) {
				return nil, service.TaskErrorWrapper(fmt.Errorf("fixed pricing is not supported for task usage expressions"), "model_price_error", http.StatusBadRequest)
			}
			if !exists || !supported {
				return nil, service.TaskErrorWrapper(fmt.Errorf("task model %s has no usage expression or meter", modelName), "model_price_error", http.StatusBadRequest)
			}
			sharedModel := pinnedPlugin.Generation.SharedModel(modelName) || pinnedPlugin.Generation.SharedModel(info.UpstreamModelName)
			if sharedModel && pinnedPlugin.Plugin != nil {
				schema, _ := pinnedPlugin.Plugin.Meta.UsageForModels(info.UpstreamModelName, modelName)
				if !billing_setting.TaskExprCompatible(exprStr, schema) {
					return nil, service.TaskErrorWrapper(fmt.Errorf("task model %s pricing is not configured for plugin %s", modelName, pluginKey), "model_price_error", http.StatusBadRequest)
				}
			}
			var facts map[string]any
			if validatedProvider, ok := adaptor.(channel.TaskValidatedUsageFactsProvider); ok {
				facts, err = validatedProvider.ExtractUsageFactsValidated(c, info)
				if err != nil {
					return nil, service.TaskErrorWrapperLocal(err, "plugin_usage_invalid", http.StatusBadRequest)
				}
			} else {
				facts = provider.ExtractUsageFacts(c, info)
			}
			// 任务表达式只拿到用量事实，但按秒计费的表达式读的是 `duration`
			// 变量：不把插件汇报的秒数绑定回去，`duration` 恒为 0，表达式永远
			// 走自己的兜底秒数（wan3.0-video 的 `: 5`），高分辨率长视频会被按
			// 兜底价少收。见 billingexpr.RequestInputForUsage。
			cost, trace, runErr := billingexpr.RunExprWithRequest(exprStr, billingexpr.TokenParams{}, billingexpr.RequestInputForUsage(facts))
			if runErr != nil || cost < 0 {
				if runErr == nil {
					runErr = fmt.Errorf("negative task expression result")
				}
				return nil, service.TaskErrorWrapper(runErr, "model_price_error", http.StatusBadRequest)
			}
			groupRatioInfo := helper.HandleGroupRatio(c, info)
			// 渠道价按官方价×上游折扣反推；任务按秒/按张计费走表达式，折扣以倍率
			// 形式并入有效组倍率，结算快照沿用同一数值，避免预扣与结算口径漂移。
			// 两类倍率必须经 ComposeSaleQuotaRatio 显式声明作用域后再相乘：
			// 用户分组倍率属销售层，渠道折扣属上游层，同层相乘即重复应用，必须拒绝。
			usageIdentity := service.ChannelPricingIdentityForRequest(channelType, channelBaseURL, deploymentID, modelName)
			usageIdentity.ChannelId = info.ChannelId
			helper.ApplyUpstreamGroupPricingIdentity(c, info, &usageIdentity, modelName)
			userGroupRatio := groupRatioInfo.GroupRatio
			accountDiscountRatio := model.ResolveChannelUsageDiscountFor(usageIdentity)
			effectiveGroupRatio, ratioErr := model.ComposeLayeredSaleRatio(model.RatioLayers{
				UserGroupRatio:       &userGroupRatio,
				AccountDiscountRatio: &accountDiscountRatio,
			})
			if ratioErr != nil {
				// fail-closed：分层倍率非法（0/负数/NaN/Inf/同层重复）时拒绝计费，
				// 绝不静默回退到裸 group ratio——那等于绕过作用域校验继续扣费，
				// 违反方案 §4.3/§8.1。与上方首档表达式路径保持同一 fail-closed 语义。
				return nil, service.TaskErrorWrapper(
					fmt.Errorf("invalid layered task sale ratio: %w", ratioErr),
					"model_price_error", http.StatusBadRequest)
			}
			quota, clamp := common.QuotaRoundChecked(cost * common.QuotaPerUnit * effectiveGroupRatio)
			noteTaskQuotaClamp(info, clamp)
			priceData = types.PriceData{Quota: quota, QuotaToPreConsume: quota, GroupRatioInfo: groupRatioInfo}
			info.TieredBillingSnapshot = &billingexpr.BillingSnapshot{BillingMode: billing_setting.BillingModeTieredExpr, ModelName: modelName, ExprString: exprStr, ExprHash: billingexpr.ExprHashString(exprStr), GroupRatio: effectiveGroupRatio, EstimatedQuotaBeforeGroup: cost * common.QuotaPerUnit, EstimatedQuotaAfterGroup: quota, EstimatedTier: trace.MatchedTier, QuotaPerUnit: common.QuotaPerUnit, ExprVersion: billingexpr.ExprVersion(exprStr), TaskUsageBilling: true, UsageFacts: facts}
		} else {
			priceData, err = helper.ModelPriceHelperPerCall(c, info)
			if err != nil {
				return nil, service.TaskErrorWrapper(err, "model_price_error", http.StatusBadRequest)
			}
		}
	}
	info.PriceData = priceData

	// 5. 计费估算：让适配器根据用户请求提供 OtherRatios（时长、分辨率等）
	//    必须在 ModelPriceHelperPerCall 之后调用（它会重建 PriceData）。
	//    ResolveOriginTask 可能已在 remix 路径中预设了 OtherRatios，此处合并。
	if info.TieredBillingSnapshot == nil {
		var estimatedRatios map[string]float64
		if validatedProvider, ok := adaptor.(channel.TaskValidatedBillingProvider); ok {
			estimatedRatios, err = validatedProvider.EstimateBillingValidated(c, info)
			if err != nil {
				return nil, service.TaskErrorWrapperLocal(err, "plugin_usage_invalid", http.StatusBadRequest)
			}
		} else {
			estimatedRatios = adaptor.EstimateBilling(c, info)
		}
		if len(estimatedRatios) > 0 {
			for k, v := range estimatedRatios {
				info.PriceData.AddOtherRatio(k, v)
			}
		}
	}

	// 6. 将 OtherRatios 应用到基础额度（饱和转换，防止溢出成负数）
	if info.TieredBillingSnapshot == nil && !common.StringsContains(constant.TaskPricePatches, modelName) {
		quotaWithRatios := info.PriceData.ApplyOtherRatiosToFloat(float64(info.PriceData.Quota))
		quota, clamp := common.QuotaFromFloatChecked(quotaWithRatios)
		info.PriceData.Quota = quota
		noteTaskQuotaClamp(info, clamp)
	}

	// 7. 预扣费：首次尝试创建计费会话；重试时会话已存在，换到更贵的渠道要在
	//    发起上游请求前补足预扣，余额不足就不发请求。
	if info.Billing != nil || !info.PriceData.FreeModel {
		info.ForcePreConsume = true
		if apiErr := service.PreConsumeBilling(c, info.PriceData.Quota, info); apiErr != nil {
			return nil, service.TaskErrorFromAPIError(apiErr)
		}
	}

	// 8. 构建请求体
	requestBody, err := adaptor.BuildRequestBody(c, info)
	if err != nil {
		return nil, service.TaskErrorWrapper(err, "build_request_failed", http.StatusInternalServerError)
	}
	// The egress request plugins check the body the attempt sends; the
	// reservation of a stopped attempt is refunded.
	requestBody, apiErr := requestplugin.TaskEgress(c, info, requestBody)
	if apiErr != nil {
		return nil, requestplugin.TaskError(apiErr)
	}

	// 9. 发送请求
	resp, err := adaptor.DoRequest(c, info, requestBody)
	if err != nil {
		return nil, service.TaskErrorWrapper(err, "do_request_failed", http.StatusInternalServerError)
	}
	if resp == nil {
		return nil, service.TaskErrorWrapperLocal(errors.New("upstream returned an empty response"), "fail_to_fetch_task", http.StatusBadGateway)
	}
	defer resp.Body.Close()
	// Any 2xx is a successful submission: task APIs commonly answer 201 Created
	// or 202 Accepted, and parseSubmitResponse receives the exact status code.
	if resp.StatusCode/100 != 2 {
		responseBody, _ := common.ReadUpstreamBody(resp.Body)
		return nil, service.TaskErrorWrapper(fmt.Errorf("%s", string(responseBody)), "fail_to_fetch_task", resp.StatusCode)
	}

	// 10. Parse only. The controller presents the response after the durable
	// task barrier and billing settlement.
	parsed, taskErr := adaptor.ParseResponse(c, resp, info)
	if taskErr != nil {
		return nil, taskErr
	}
	if parsed == nil {
		return nil, service.TaskErrorWrapperLocal(errors.New("task adaptor returned an empty response"), "plugin_submit_response_invalid", http.StatusBadGateway)
	}

	// 11. 提交后计费调整：让适配器根据上游实际返回调整 OtherRatios
	finalQuota := info.PriceData.Quota
	if parsed.Immediate != nil && parsed.Immediate.Status == model.TaskStatusFailure {
		finalQuota = 0
	} else if snap := info.TieredBillingSnapshot; snap != nil {
		if parsed.Immediate != nil && parsed.Immediate.Status == model.TaskStatusSuccess && len(parsed.Immediate.UsageFacts) > 0 {
			settlement, facts, err := service.EvaluateTaskCompletionUsage(snap, parsed.Immediate.UsageFacts)
			if err != nil {
				logger.LogWarn(c, common.LogText("task immediate usage settlement failed; retaining reserved quota: %v", err))
			} else {
				finalQuota = settlement.ActualQuotaAfterGroup
				snap.UsageFacts = facts
				snap.EstimatedTier = settlement.MatchedTier
				noteTaskQuotaClamp(info, settlement.Clamp)
			}
		}
	} else {
		if adjustedRatios := adaptor.AdjustBillingOnSubmit(info, parsed.TaskData); len(adjustedRatios) > 0 {
			if adjustedQuota, ok := recalcQuotaFromRatios(info, adjustedRatios); ok {
				// 基于调整后的 ratios 重新计算 quota
				finalQuota = adjustedQuota
				info.PriceData.ReplaceOtherRatios(adjustedRatios)
				info.PriceData.Quota = finalQuota
			}
		}
	}

	info.PriceData.Quota = finalQuota

	return &TaskSubmitResult{
		UpstreamTaskID: parsed.UpstreamTaskID,
		TaskData:       parsed.TaskData,
		ClientResponse: parsed.ClientResponse,
		Platform:       platform,
		Quota:          finalQuota,
		Immediate:      parsed.Immediate,
		PluginState:    parsed.PluginState,
	}, nil
}

// recalcQuotaFromRatios 根据 adjustedRatios 重新计算 quota。
// 公式: baseQuota × ∏(ratio) — 其中 baseQuota 是不含 OtherRatios 的基础额度。
func recalcQuotaFromRatios(info *relaycommon.RelayInfo, ratios map[string]float64) (int, bool) {
	// 从 PriceData 获取不含 OtherRatios 的基础价格
	baseQuota := info.PriceData.RemoveOtherRatiosFromFloat(float64(info.PriceData.Quota))
	priceData := info.PriceData
	if !priceData.ReplaceOtherRatios(ratios) {
		return 0, false
	}
	// 应用新的 ratios
	result := priceData.ApplyOtherRatiosToFloat(baseQuota)
	quota, clamp := common.QuotaFromFloatChecked(result)
	noteTaskQuotaClamp(info, clamp)
	return quota, true
}

// noteTaskQuotaClamp records the first quota saturation event onto the task's
// RelayInfo so LogTaskConsumption can surface it on the submit log's
// admin_info. First non-nil clamp wins.
func noteTaskQuotaClamp(info *relaycommon.RelayInfo, clamp *common.QuotaClamp) {
	if clamp == nil || info == nil {
		return
	}
	if info.QuotaClamp == nil {
		info.QuotaClamp = clamp
	}
}

var fetchRespBuilders = map[int]func(c *gin.Context) (respBody []byte, taskResp *dto.TaskError){
	relayconstant.RelayModeVideoFetchByID: videoFetchByIDRespBodyBuilder,
}

func RelayTaskFetch(c *gin.Context, relayMode int) (taskResp *dto.TaskError) {
	respBuilder, ok := fetchRespBuilders[relayMode]
	if !ok {
		taskResp = service.TaskErrorWrapperLocal(errors.New("invalid_relay_mode"), "invalid_relay_mode", http.StatusBadRequest)
	}

	respBody, taskErr := respBuilder(c)
	if taskErr != nil {
		return taskErr
	}
	if len(respBody) == 0 {
		respBody = []byte("{\"code\":\"success\",\"data\":null}")
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	_, err := io.Copy(c.Writer, bytes.NewBuffer(respBody))
	if err != nil {
		taskResp = service.TaskErrorWrapper(err, "copy_response_body_failed", http.StatusInternalServerError)
		return
	}
	return
}

func videoFetchByIDRespBodyBuilder(c *gin.Context) (respBody []byte, taskResp *dto.TaskError) {
	taskId := c.Param("task_id")
	if taskId == "" {
		taskId = c.GetString("task_id")
	}
	userId := c.GetInt("id")

	originTask, exist, err := model.GetByTaskId(userId, taskId)
	if err != nil {
		taskResp = service.TaskErrorWrapper(err, "get_task_failed", http.StatusInternalServerError)
		return
	}
	if !exist || !originTask.ResultRetrievable() {
		taskResp = service.TaskErrorWrapperLocal(errors.New("task_not_exist"), "task_not_exist", http.StatusBadRequest)
		return
	}

	isOpenAIVideoAPI := strings.HasPrefix(c.Request.RequestURI, "/v1/videos/")

	// Gemini/Vertex 支持实时查询：用户 fetch 时直接从上游拉取最新状态
	if realtimeResp := tryRealtimeFetch(originTask, isOpenAIVideoAPI); len(realtimeResp) > 0 {
		respBody = realtimeResp
		return
	}

	// OpenAI Video API 格式: 走各 adaptor 的 ConvertToOpenAIVideo
	if isOpenAIVideoAPI {
		adaptor := GetTaskAdaptor(originTask.Platform)
		if adaptor == nil {
			taskResp = service.TaskErrorWrapperLocal(fmt.Errorf("invalid channel id: %d", originTask.ChannelId), "invalid_channel_id", http.StatusBadRequest)
			return
		}
		if converter, ok := adaptor.(channel.OpenAIVideoConverter); ok {
			openAIVideoData, err := converter.ConvertToOpenAIVideo(originTask)
			if err != nil {
				taskResp = service.TaskErrorWrapper(err, "convert_to_openai_video_failed", http.StatusInternalServerError)
				return
			}
			respBody = openAIVideoData
			return
		}
		taskResp = service.TaskErrorWrapperLocal(fmt.Errorf("not_implemented:%s", originTask.Platform), "not_implemented", http.StatusNotImplemented)
		return
	}

	// 通用 TaskDto 格式
	respBody, err = common.Marshal(dto.TaskResponse[any]{
		Code: "success",
		Data: TaskModel2Dto(originTask),
	})
	if err != nil {
		taskResp = service.TaskErrorWrapper(err, "marshal_response_failed", http.StatusInternalServerError)
	}
	return
}

// tryRealtimeFetch 尝试从上游实时拉取 Gemini/Vertex 任务状态。
// 仅当渠道类型为 Gemini 或 Vertex 时触发；其他渠道或出错时返回 nil。
// 当非 OpenAI Video API 时，还会构建自定义格式的响应体。
func tryRealtimeFetch(task *model.Task, isOpenAIVideoAPI bool) []byte {
	channelModel, err := model.GetChannelById(task.ChannelId, true)
	if err != nil {
		return nil
	}
	if channelModel.Type != constant.ChannelTypeVertexAi && channelModel.Type != constant.ChannelTypeGemini {
		return nil
	}

	baseURL := constant.GetChannelBaseURL(channelModel.Type)
	if channelModel.GetBaseURL() != "" {
		baseURL = channelModel.GetBaseURL()
	}
	proxy := channelModel.GetSetting().Proxy
	key := service.TaskPollKey(channelModel, &task.PrivateData)
	adaptor := GetTaskAdaptor(constant.TaskPlatform(strconv.Itoa(channelModel.Type)))
	if adaptor == nil {
		return nil
	}
	adaptor.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelType:     channelModel.Type,
		ChannelId:       channelModel.Id,
		ChannelBaseUrl:  baseURL,
		ApiKey:          key,
		ChannelSetting:  channelModel.GetSetting(),
		HeadersOverride: channelModel.GetHeaderOverride(),
	}})

	resp, err := adaptor.FetchTask(baseURL, key, task, proxy)
	if err != nil || resp == nil {
		return nil
	}
	defer resp.Body.Close()
	body, err := common.ReadUpstreamBody(resp.Body)
	if err != nil {
		return nil
	}

	ti, err := adaptor.ParseTaskResult(task, resp, body)
	if err != nil || ti == nil {
		return nil
	}

	snap := task.Snapshot()
	status := model.TaskStatus(ti.Status)
	finished := status == model.TaskStatusSuccess || status == model.TaskStatusFailure
	if finished && snap.Status != model.TaskStatusSuccess && snap.Status != model.TaskStatusFailure {
		// Finishing a task settles or refunds it. Let the poller record the
		// final status, as it does for every other task, so that happens once.
		upstreamID := task.GetUpstreamTaskID()
		_ = service.UpdateVideoTasks(context.Background(), task.Platform,
			map[int][]string{task.ChannelId: {upstreamID}}, map[string]*model.Task{upstreamID: task})
	} else {
		// 将上游最新状态更新到 task
		if ti.Status != "" {
			task.Status = status
		}
		if ti.Progress != "" {
			task.Progress = ti.Progress
		}
		if strings.HasPrefix(ti.Url, "data:") {
			// data: URI — kept in Data, not ResultURL
		} else if ti.Url != "" {
			task.PrivateData.ResultURL = ti.Url
		} else if task.Status == model.TaskStatusSuccess {
			// No URL from adaptor — construct proxy URL using public task ID
			task.PrivateData.ResultURL = taskcommon.BuildProxyURL(task.TaskID)
		}

		if !snap.Equal(task.Snapshot()) {
			_, _ = task.UpdateWithStatus(snap.Status)
		}
	}

	// OpenAI Video API 由调用者的 ConvertToOpenAIVideo 分支处理
	if isOpenAIVideoAPI {
		return nil
	}

	// 非 OpenAI Video API: 构建自定义格式响应
	format := detectVideoFormat(body)
	out := map[string]any{
		"error":    nil,
		"format":   format,
		"metadata": nil,
		"status":   mapTaskStatusToSimple(task.Status),
		"task_id":  task.TaskID,
		"url":      task.GetResultURL(),
	}
	respBody, _ := common.Marshal(dto.TaskResponse[any]{
		Code: "success",
		Data: out,
	})
	return respBody
}

// detectVideoFormat 从 Gemini/Vertex 原始响应中探测视频格式
func detectVideoFormat(rawBody []byte) string {
	var raw map[string]any
	if err := common.Unmarshal(rawBody, &raw); err != nil {
		return "mp4"
	}
	respObj, ok := raw["response"].(map[string]any)
	if !ok {
		return "mp4"
	}
	vids, ok := respObj["videos"].([]any)
	if !ok || len(vids) == 0 {
		return "mp4"
	}
	v0, ok := vids[0].(map[string]any)
	if !ok {
		return "mp4"
	}
	mt, ok := v0["mimeType"].(string)
	if !ok || mt == "" || strings.Contains(mt, "mp4") {
		return "mp4"
	}
	return mt
}

// mapTaskStatusToSimple 将内部 TaskStatus 映射为简化状态字符串
func mapTaskStatusToSimple(status model.TaskStatus) string {
	switch status {
	case model.TaskStatusSuccess:
		return "succeeded"
	case model.TaskStatusFailure:
		return "failed"
	case model.TaskStatusQueued, model.TaskStatusSubmitted:
		return "queued"
	default:
		return "processing"
	}
}

func TaskModel2Dto(task *model.Task) *dto.TaskDto {
	return &dto.TaskDto{
		ID:         task.ID,
		CreatedAt:  task.CreatedAt,
		UpdatedAt:  task.UpdatedAt,
		TaskID:     task.TaskID,
		Platform:   string(task.Platform),
		UserId:     task.UserId,
		Group:      task.Group,
		ChannelId:  task.ChannelId,
		Quota:      task.Quota,
		Action:     constant.NormalizeTaskAction(task.Action),
		Status:     string(task.Status),
		FailReason: task.FailReason,
		ResultURL:  task.GetResultURL(),
		SubmitTime: task.SubmitTime,
		StartTime:  task.StartTime,
		FinishTime: task.FinishTime,
		Progress:   task.Progress,
		Properties: task.Properties,
		Username:   task.Username,
		Data:       task.Data,
	}
}

// perSecondTaskCost converts plugin usage facts into a per-second task cost.
// Missing or non-positive durations are rejected instead of silently charging 0.
func perSecondTaskCost(facts map[string]any, unitPrice float64) (float64, bool) {
	if unitPrice <= 0 {
		return 0, false
	}
	input := billingexpr.RequestInputForUsage(facts)
	if input.Duration == nil || *input.Duration <= 0 {
		return 0, false
	}
	return *input.Duration * unitPrice, true
}

// channelPriceRatioLayers merges the stored four-layer declarations with the
// request's live user-group ratio. Older rows have no stored layer, so the
// request ratio remains authoritative and the numeric result is unchanged.
func channelPriceRatioLayers(pricing *model.ChannelBillingPricing, userGroupRatio float64) model.RatioLayers {
	layers := model.RatioLayers{}
	if pricing != nil {
		layers = pricing.RatioLayers
	}
	if layers.UserGroupRatio == nil {
		value := userGroupRatio
		layers.UserGroupRatio = &value
	}
	return layers
}

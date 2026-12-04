package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/middleware"
	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relay/helper"
	"github.com/uter-ai/uter/relaykit/types"
	"github.com/uter-ai/uter/service"
)

// 测试替身只替换外部副作用与探测入口；真实生产路径保持默认实现。
var (
	resolveFallbackModelForRelay   = service.ResolveFallbackModel
	applyModelFallbackForAttempt   = applyModelFallbackToAttempt
	recordPolicyFailureForFallback = service.RecordPolicyFailure
)

func relayFormatSupportsModelFallback(format types.RelayFormat) bool {
	switch format {
	case types.RelayFormatOpenAI, types.RelayFormatClaude, types.RelayFormatOpenAIResponses:
		return true
	default:
		return false
	}
}

func selectedChannelKeyIndex(c *gin.Context) int {
	if !common.GetContextKeyBool(c, constant.ContextKeyChannelIsMultiKey) {
		return 0
	}
	return common.GetContextKeyInt(c, constant.ContextKeyChannelMultiKeyIndex)
}

// applyModelFallbackToAttempt rewrites the client body and the relay identity
// to the replacement model, then reprices and reserves the replacement before
// the next upstream attempt. A failed reprice is fail-closed: the caller must
// surface that error instead of sending an unpriced request.
func applyModelFallbackToAttempt(
	c *gin.Context,
	info *relaycommon.RelayInfo,
	decision service.ModelFallbackDecision,
) *types.NewAPIError {
	if info == nil || decision.ReplacementModel == "" {
		return types.NewError(errors.New("invalid model fallback decision"), types.ErrorCodeGetChannelFailed, types.ErrOptionWithSkipRetry())
	}
	if err := replaceRequestBodyModel(c, decision.ReplacementModel); err != nil {
		return types.NewErrorWithStatusCode(err, types.ErrorCodeInvalidRequest, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
	}

	service.RecordModelFallbackState(info, decision)
	// The old snapshot belongs to the requested model. Rebuild it from the
	// replacement's own price contract before reserving the delta.
	info.TieredBillingSnapshot = nil
	info.BillingRequestInput = nil
	meta := &types.TokenCountMeta{}
	priceData, err := helper.ModelPriceHelper(c, info, info.GetEstimatePromptTokens(), meta)
	if err != nil {
		return types.NewErrorWithStatusCode(err, types.ErrorCodeModelPriceError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
	}
	if priceData.FreeModel {
		return nil
	}
	if info.Billing != nil {
		if err := info.Billing.Reserve(priceData.QuotaToPreConsume); err != nil {
			return types.NewErrorWithStatusCode(err, types.ErrorCodeUpdateDataError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
		}
		info.FinalPreConsumedQuota = info.Billing.GetPreConsumedQuota()
		return nil
	}
	return service.PreConsumeBilling(c, priceData.QuotaToPreConsume, info)
}

func replaceRequestBodyModel(c *gin.Context, modelName string) error {
	storage, err := common.GetBodyStorage(c)
	if err != nil {
		return err
	}
	raw, err := storage.Bytes()
	if err != nil {
		return err
	}
	if !gjson.ValidBytes(raw) {
		return errors.New("request body is not valid JSON")
	}
	updated, err := sjson.SetBytes(raw, "model", modelName)
	if err != nil {
		return err
	}
	return common.ReplaceRequestBody(c, updated)
}

// maybeApplyModelFallback performs at most one same-channel replacement. It is
// called only after an upstream model-unavailable error and before the normal
// retry decision, so a model substitution never widens the token's channel
// binding or jumps to a different channel.
func maybeApplyModelFallback(
	c *gin.Context,
	info *relaycommon.RelayInfo,
	channel *model.Channel,
	relayErr *types.NewAPIError,
) (service.ModelFallbackDecision, bool, *types.NewAPIError) {
	if info == nil || channel == nil || relayErr == nil {
		return service.ModelFallbackDecision{}, false, nil
	}
	if info.ModelFallbackApplied || !relayFormatSupportsModelFallback(info.RelayFormat) {
		return service.ModelFallbackDecision{}, false, nil
	}
	if c.Writer != nil && c.Writer.Size() > 0 {
		return service.ModelFallbackDecision{}, false, nil
	}
	if !service.IsModelUnavailableError(relayErr) {
		return service.ModelFallbackDecision{}, false, nil
	}
	decision, ok := resolveFallbackModelForRelay(
		c.Request.Context(),
		channel,
		selectedChannelKeyIndex(c),
		info.OriginModelName,
	)
	if !ok {
		return service.ModelFallbackDecision{}, false, nil
	}
	if apiErr := applyModelFallbackForAttempt(c, info, decision); apiErr != nil {
		return service.ModelFallbackDecision{}, false, apiErr
	}
	recordPolicyFailureForFallback(c, channel.Id, relayErr, service.PolicyDecision{
		Action: "retry",
		Reason: "model_fallback",
		Source: "channel",
	})
	return decision, true, nil
}

// setupForcedChannel reuses the already selected channel for the replacement
// attempt. It must not call the channel selector again: another channel could
// violate the token's channel binding and make the substitution a cross-channel
// route.
func setupForcedChannel(c *gin.Context, info *relaycommon.RelayInfo, channel *model.Channel) *types.NewAPIError {
	if channel == nil {
		return types.NewError(errors.New("fallback channel is nil"), types.ErrorCodeGetChannelFailed, types.ErrOptionWithSkipRetry())
	}
	info.PriceData.GroupRatioInfo = helper.HandleGroupRatio(c, info)
	service.RequestPolicy(c).BeginAttempt(channel, info.UsingGroup)
	if setupErr := middleware.SetupContextForSelectedChannel(c, channel, info.OriginModelName); setupErr != nil {
		return setupErr
	}
	return nil
}

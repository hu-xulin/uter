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
package service

import (
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/types"
)

// FrozenTaskPriceContract 是任务重试时复用的已冻结价格契约。
//
// 方案 §9.2 要求预扣与结算遵循同一份价格契约。任务首次尝试时快照尚不
// 存在，定价走正常路径；重试时若渠道与计费模型都没变，必须复用创建时
// 冻结的契约，而不是按当前渠道行重新取价——否则一次价格变更就会让同一
// 任务的预扣与结算落在两份不同契约上。
type FrozenTaskPriceContract struct {
	Quota             int
	PreConsumedQuota  int64
	ChannelID         int
	ModelName         string
	BillingMode       string
	BillingExpression string
	ExpressionHash    string
	PriceContract     string
	PurchaseContract  string
	// PricingDimensionsJSON is the frozen price-condition identity of the
	// task's first attempt. A retry must reuse the same declaration.
	PricingDimensionsJSON string
	UsageSemantic         string
	GroupRatio            float64
	Currency              string
	FXRate                float64
	PriceSource           string
	PricingVersion        string
	ReleaseID             string
	SourceRunID           string
	FXVersion             string
	BillingRuleVersion    string
	PurchaseUSD           *model.Money
	PurchaseVerified      bool
	PurchaseSource        string
	PurchaseVersion       string
	UserPricingRatio      float64
}

// LoadFrozenTaskPriceContract 读取同一任务在同一渠道同一计费模型上已冻结的
// 价格契约。
//
// 只有以下条件全部成立才返回 true：
//   - 任务有持久化 task id；
//   - 快照存在且仍处于 pending（已结算/已退款的凭证不得再参与定价）；
//   - 快照渠道与本次尝试渠道一致（换渠道必须重新定价并补足预扣）；
//   - 快照模型与本次计费模型一致；
//   - 存在可执行的表达式或价格契约，且预扣额度为正。
//
// 任何一项不成立都返回 false，由调用方走正常重新定价路径——这是"复用"
// 而不是"降级"，不会把缺失契约当成零价。
func LoadFrozenTaskPriceContract(info *relaycommon.RelayInfo) (FrozenTaskPriceContract, bool) {
	if info == nil || model.DB == nil {
		return FrozenTaskPriceContract{}, false
	}
	taskID := taskIDForLog(info)
	modelName := info.GetBillingModelName()
	if modelName == "" {
		modelName = info.OriginModelName
	}
	if strings.TrimSpace(taskID) == "" || strings.TrimSpace(modelName) == "" {
		return FrozenTaskPriceContract{}, false
	}
	// §9.2：重试会换新的 request id，不能用它找创建时快照。按持久 task id +
	// 计费渠道 + 计费模型取最早一条可重试快照，即任务首次落库时冻结的契约。
	// pending 是尚未结算的首次尝试；settle_failed 是结算失败后重试的正常起点。
	// 两者都必须复用创建时价格，否则一次调价会让预扣与最终结算落在不同契约上。
	snapshot, err := model.GetBillingPriceSnapshotForTaskRetry(taskID, info.GetChannelID(), modelName)
	if err != nil || snapshot == nil {
		return FrozenTaskPriceContract{}, false
	}
	if status := strings.ToLower(strings.TrimSpace(snapshot.SettleStatus)); status != "" &&
		status != model.BillingSnapshotStatusPending &&
		status != model.BillingSnapshotStatusSettleFailed {
		return FrozenTaskPriceContract{}, false
	}
	if snapshot.ChannelId != info.GetChannelID() {
		return FrozenTaskPriceContract{}, false
	}
	if strings.TrimSpace(snapshot.ModelName) != "" &&
		!strings.EqualFold(strings.TrimSpace(snapshot.ModelName), strings.TrimSpace(modelName)) {
		return FrozenTaskPriceContract{}, false
	}
	expression := strings.TrimSpace(snapshot.BillingExpression)
	contract := strings.TrimSpace(snapshot.PriceContract)
	if expression == "" && contract == "" {
		return FrozenTaskPriceContract{}, false
	}
	if snapshot.PreConsumedQuota <= 0 {
		return FrozenTaskPriceContract{}, false
	}
	return FrozenTaskPriceContract{
		Quota:                 int(snapshot.PreConsumedQuota),
		PreConsumedQuota:      snapshot.PreConsumedQuota,
		ChannelID:             snapshot.ChannelId,
		ModelName:             snapshot.ModelName,
		BillingMode:           snapshot.BillingMode,
		BillingExpression:     expression,
		ExpressionHash:        snapshot.BillingExpressionHash,
		PriceContract:         contract,
		PurchaseContract:      snapshot.PurchaseContract,
		PricingDimensionsJSON: strings.TrimSpace(snapshot.PricingDimensions),
		UsageSemantic:         snapshot.UsageSemantic,
		GroupRatio:            snapshot.GroupRatio,
		Currency:              snapshot.Currency,
		FXRate:                snapshot.FXRate,
		PriceSource:           snapshot.PriceSource,
		PricingVersion:        snapshot.PricingVersion,
		ReleaseID:             snapshot.ReleaseID,
		SourceRunID:           snapshot.SourceRunID,
		FXVersion:             snapshot.FXVersion,
		BillingRuleVersion:    snapshot.BillingRuleVersion,
		PurchaseUSD:           snapshot.PurchaseUSD,
		PurchaseVerified:      snapshot.PurchaseVerified,
		PurchaseSource:        snapshot.PurchaseSource,
		PurchaseVersion:       snapshot.PurchaseVersion,
		UserPricingRatio:      snapshot.UserPricingRatio,
	}, true
}

// RestoreFrozenTaskPrice 把冻结契约写回 RelayInfo，并返回可直接用于预扣的
// PriceData。它同时重建内存中的 tiered 结算快照，保证结算路径读到的
// 表达式与创建时完全一致。
func RestoreFrozenTaskPrice(info *relaycommon.RelayInfo, frozen FrozenTaskPriceContract) types.PriceData {
	if info == nil {
		return types.PriceData{}
	}
	groupRatio := frozen.GroupRatio
	if groupRatio <= 0 {
		groupRatio = 1
	}
	info.ChannelPricingApplied = true
	if frozen.BillingMode != "" {
		info.ChannelPricingMode = frozen.BillingMode
	}
	info.ChannelPricingContractJSON = frozen.PriceContract
	info.ChannelPricingPurchaseContract = frozen.PurchaseContract
	info.ChannelPricingDimensionsJSON = frozen.PricingDimensionsJSON
	info.ChannelPricingCurrency = frozen.Currency
	info.ChannelPricingFXRate = frozen.FXRate
	info.ChannelPricingVersion = frozen.PricingVersion
	info.ChannelPricingReleaseID = frozen.ReleaseID
	info.ChannelPricingSourceRunID = frozen.SourceRunID
	info.ChannelPricingFXVersion = frozen.FXVersion
	info.ChannelPricingBillingRuleVersion = frozen.BillingRuleVersion
	// §9.2：采购成本凭证与用户倍率同样属于创建时冻结契约。重试不得用当前
	// 渠道行或当前用户策略重算这些字段，否则同一任务会在不同尝试间出现
	// 不同的毛利口径。
	info.ChannelPricingPurchaseUSD = nil
	if frozen.PurchaseUSD != nil {
		purchaseUSD := frozen.PurchaseUSD.Float64()
		info.ChannelPricingPurchaseUSD = &purchaseUSD
	}
	info.ChannelPricingPurchaseVerified = frozen.PurchaseVerified
	info.ChannelPricingPurchaseSource = frozen.PurchaseSource
	info.ChannelPricingPurchaseVersion = frozen.PurchaseVersion
	info.UserPricingRatio = frozen.UserPricingRatio
	info.BillingUsageSemantic = frozen.UsageSemantic
	if frozen.BillingExpression != "" {
		beforeGroup := float64(frozen.Quota) / groupRatio
		info.TieredBillingSnapshot = &billingexpr.BillingSnapshot{
			BillingMode:               frozen.BillingMode,
			ModelName:                 frozen.ModelName,
			ExprString:                frozen.BillingExpression,
			ExprHash:                  frozen.ExpressionHash,
			GroupRatio:                groupRatio,
			EstimatedQuotaBeforeGroup: beforeGroup,
			EstimatedQuotaAfterGroup:  frozen.Quota,
			QuotaPerUnit:              common.QuotaPerUnit,
			TaskUsageBilling:          true,
		}
	}
	// §9.2：PriceData 冻结同一份 GroupRatioInfo。调用方不得再用当前分组倍率
	// 覆盖它，否则重试时折扣变化会改变结算金额，违背"冻结契约"语义。
	return types.PriceData{
		Quota:             frozen.Quota,
		QuotaToPreConsume: frozen.Quota,
		GroupRatioInfo: types.GroupRatioInfo{
			GroupRatio:        groupRatio,
			GroupSpecialRatio: groupRatio,
			HasSpecialRatio:   false,
		},
	}
}

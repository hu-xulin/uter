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
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"gorm.io/gorm"
)

// PurchaseCostAuditChannelConfirm 是渠道级采购合同确认的审计动作名。
// 与单模型确认区分，便于审计时回答「这次是整渠道一次确认还是逐个模型确认」。
const PurchaseCostAuditChannelConfirm = "CHANNEL_MANUAL_CONFIRM"

// 渠道级确认的逐行结果状态。
const (
	ChannelPurchaseConfirmConfirmed = "CONFIRMED"
	ChannelPurchaseConfirmSkipped   = "SKIPPED"
)

// 渠道级确认的跳过原因码，供管理端逐项展示，不允许静默跳过。
const (
	ChannelPurchaseSkipNoMirror    = "no_purchase_mirror"
	ChannelPurchaseSkipUnparsable  = "purchase_mirror_unparsable"
	ChannelPurchaseSkipModeMissing = "purchase_mode_missing"
	ChannelPurchaseSkipNotEligible = "purchase_not_eligible"
	ChannelPurchaseSkipAuthInvalid = "purchase_authorization_invalid"
)

// ChannelPurchaseCostConfirmItem 是渠道级确认中单个价格行的结果。每一行都必须
// 出现在结果里（确认或跳过），不能只返回成功项，否则运营无法判断哪些模型没生效。
type ChannelPurchaseCostConfirmItem struct {
	RowID         int64  `json:"row_id"`
	ModelKey      string `json:"model_key"`
	Status        string `json:"status"`
	Verified      bool   `json:"verified"`
	PrimaryAmount string `json:"primary_amount,omitempty"`
	Reason        string `json:"reason,omitempty"`
}

// ChannelPurchaseCostConfirmResult 是渠道级确认的完整结果。
type ChannelPurchaseCostConfirmResult struct {
	ChannelId      int                              `json:"channel_id"`
	EvidenceID     string                           `json:"evidence_id"`
	EffectiveFrom  int64                            `json:"effective_from"`
	EffectiveUntil int64                            `json:"effective_until"`
	ConfirmedCount int                              `json:"confirmed_count"`
	SkippedCount   int                              `json:"skipped_count"`
	AuditID        string                           `json:"audit_id"`
	Items          []ChannelPurchaseCostConfirmItem `json:"items"`
}

// ChannelPurchaseCostConfirm 是一次渠道级人工采购合同确认的输入。
//
// 采购合同按渠道统一：同一渠道（如整个 uter.api / xxapi.ai 渠道）的采购口径
// 相同——按渠道价采购、按上游渠道规则计价，因此不需要逐个模型判断合同是否
// 成立。但每个模型的金额仍来自它自己的渠道价镜像，绝不跨模型复制金额。
// 因此这里把「证据、授权、生效窗口」做成渠道级参数，把「金额」保留为逐行取值。
type ChannelPurchaseCostConfirm struct {
	ChannelId      int
	OperatorID     int64
	EvidenceID     string
	EvidenceHash   string
	Authorization  string
	EffectiveFrom  int64
	EffectiveUntil int64
	// ModelNames 为空表示该渠道全部带采购镜像的价格行。
	ModelNames []string
	Authorize  func(operatorID int) bool
	// ChannelScope 复用调用方注入的真实权限体系，不自建第二套。
	ChannelScope func(operatorID int, channelID int) bool
}

// ConfirmChannelPurchaseCostWithAudit 在一个事务内把整条渠道的采购合同确认为
// MANUAL_CONFIRMED。
//
// 与 ConfirmManualPurchaseCostWithAudit 的差别只在「范围」：后者一次只确认一个
// 模型，运营必须逐模型重复同一份证据与授权；本函数一次覆盖整渠道，写入的是同一
// evidence_id/evidence_hash/authorization，逐行只提升状态与验证时间。
//
// 严格性不放松：
//   - 每一行仍独立通过 IsPurchaseCostEligibleForProfit 与来源授权校验，
//     任一维度不合格就跳过并给出原因码，不会被渠道级确认带过去；
//   - 金额仍取该行自己的渠道价镜像，不从其他模型复制；
//   - 没有任何一行可确认时整体回滚并返回错误，避免「确认了但没生效」；
//   - 成本写入与审计写入同事务，任一步失败都不留半成品。
func ConfirmChannelPurchaseCostWithAudit(in ChannelPurchaseCostConfirm) (*ChannelPurchaseCostConfirmResult, error) {
	if in.ChannelId <= 0 || in.OperatorID <= 0 {
		return nil, errors.New("invalid channel purchase cost identity")
	}
	if in.Authorize != nil && !in.Authorize(int(in.OperatorID)) {
		return nil, ErrPurchaseCostPermissionDenied
	}
	if in.ChannelScope != nil && !in.ChannelScope(int(in.OperatorID), in.ChannelId) {
		return nil, ErrPurchaseCostChannelScopeDenied
	}
	if strings.TrimSpace(in.EvidenceID) == "" || strings.TrimSpace(in.EvidenceHash) == "" {
		return nil, ErrPurchaseCostEvidenceRequired
	}
	if strings.TrimSpace(in.Authorization) == "" {
		return nil, fmt.Errorf("channel purchase cost authorization invalid: %w", errCostAuthorizationMissing)
	}
	now := time.Now().Unix()
	from := in.EffectiveFrom
	if from <= 0 {
		from = now
	}
	until := in.EffectiveUntil
	if until <= 0 {
		until = from + 365*24*3600
	}
	if until <= from {
		return nil, errors.New("purchase cost effective window is empty")
	}
	allowed := make(map[string]struct{}, len(in.ModelNames))
	for _, name := range in.ModelNames {
		if key := strings.TrimSpace(name); key != "" {
			allowed[key] = struct{}{}
		}
	}

	result := &ChannelPurchaseCostConfirmResult{
		ChannelId:      in.ChannelId,
		EvidenceID:     strings.TrimSpace(in.EvidenceID),
		EffectiveFrom:  from,
		EffectiveUntil: until,
		Items:          make([]ChannelPurchaseCostConfirmItem, 0, 16),
	}
	auditID := common.NewRequestId()

	err := DB.Transaction(func(tx *gorm.DB) error {
		// 事务内用 tx 读取，避免单连接驱动（SQLite）下与事务争用连接而死锁。
		var rows []ChannelModelPricing
		if err := tx.Where("channel_id = ?", in.ChannelId).Order("id asc").Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return gorm.ErrRecordNotFound
		}
		var confirmedJSON []string
		for i := range rows {
			row := &rows[i]
			modelKey := strings.TrimSpace(row.ModelName)
			if len(allowed) > 0 {
				if _, ok := allowed[modelKey]; !ok {
					continue
				}
			}
			item := ChannelPurchaseCostConfirmItem{RowID: row.Id, ModelKey: modelKey}
			existing := ParseChannelPurchaseCost(row.PurchasePricing)
			if existing == nil {
				item.Status = ChannelPurchaseConfirmSkipped
				if strings.TrimSpace(row.PurchasePricing) == "" {
					item.Reason = ChannelPurchaseSkipNoMirror
				} else {
					item.Reason = ChannelPurchaseSkipUnparsable
				}
				result.Items = append(result.Items, item)
				continue
			}
			if strings.TrimSpace(existing.Pricing.Mode) == "" {
				item.Status = ChannelPurchaseConfirmSkipped
				item.Reason = ChannelPurchaseSkipModeMissing
				result.Items = append(result.Items, item)
				continue
			}
			item.PrimaryAmount = existing.Pricing.PrimaryAmountString()
			// 保留该行自己的渠道价镜像，只提升状态与证据；金额绝不跨模型复制。
			cost := *existing
			cost.Status = PurchaseCostManualConfirmed
			cost.Verified = true
			cost.EvidenceID = strings.TrimSpace(in.EvidenceID)
			cost.EvidenceHash = strings.TrimSpace(in.EvidenceHash)
			cost.Authorization = strings.TrimSpace(in.Authorization) // git-sec-allow: struct_field_reference_not_literal_secret,owner=lincolnhu,expires=2026-12-31
			cost.VerifiedAt = now
			cost.EffectiveFrom = from
			cost.EffectiveUntil = until
			cost.UpdatedAt = now
			record := cost.EligibilityRecord(modelKey)
			if reason := PurchaseCostEligibilityReason(record, now); reason != "" {
				item.Status = ChannelPurchaseConfirmSkipped
				item.Reason = ChannelPurchaseSkipNotEligible + ":" + reason
				result.Items = append(result.Items, item)
				continue
			}
			if err := ValidatePurchaseCostAuthorization(record); err != nil {
				item.Status = ChannelPurchaseConfirmSkipped
				item.Reason = ChannelPurchaseSkipAuthInvalid + ":" + err.Error()
				result.Items = append(result.Items, item)
				continue
			}
			encoded, err := common.Marshal(cost)
			if err != nil {
				return err
			}
			before := strings.TrimSpace(row.PurchasePricing)
			row.PurchasePricing = string(encoded)
			markUnversionedChannelPricingChange(row)
			if err := tx.Model(&ChannelModelPricing{}).Where("id = ?", row.Id).Updates(map[string]any{
				"purchase_pricing":     row.PurchasePricing,
				"pricing_version":      row.PricingVersion,
				"release_id":           "",
				"source_run_id":        "",
				"fx_version":           "",
				"billing_rule_version": "",
				"updated_at":           now,
			}).Error; err != nil {
				return err
			}
			item.Status = ChannelPurchaseConfirmConfirmed
			item.Verified = true
			result.Items = append(result.Items, item)
			result.ConfirmedCount++
			confirmedJSON = append(confirmedJSON, fmt.Sprintf(`{"model_key":%q,"row_id":%d,"primary_amount":%q,"before":%q}`,
				modelKey, row.Id, item.PrimaryAmount, before))
		}
		if result.ConfirmedCount == 0 {
			// 全部跳过：整体回滚，绝不留「确认动作成功但没有任何行生效」的状态。
			return fmt.Errorf("no purchase cost row could be confirmed on channel %d", in.ChannelId)
		}
		audit := PurchaseCostAudit{
			AuditID:       auditID,
			OperatorID:    in.OperatorID,
			ChannelID:     int64(in.ChannelId),
			ModelKey:      "",
			Dimension:     "",
			ConditionKey:  "",
			Action:        PurchaseCostAuditChannelConfirm,
			BeforeValue:   "",
			AfterValue:    "[" + strings.Join(confirmedJSON, ",") + "]",
			EvidenceID:    result.EvidenceID,
			Authorization: strings.TrimSpace(in.Authorization), // git-sec-allow: struct_field_reference_not_literal_secret,owner=lincolnhu,expires=2026-12-31
			CreatedAt:     now,
		}
		if err := tx.Create(&audit).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	result.SkippedCount = len(result.Items) - result.ConfirmedCount
	result.AuditID = auditID
	for _, item := range result.Items {
		if item.Status == ChannelPurchaseConfirmConfirmed {
			invalidateChannelPricingCache(in.ChannelId, item.ModelKey)
		}
	}
	InvalidateCacheDimension(CacheDimPurchaseCost)
	InvalidatePricingCache()
	return result, nil
}

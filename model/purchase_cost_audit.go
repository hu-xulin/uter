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

var (
	// ErrPurchaseCostChannelScopeDenied 表示操作者无权管理该渠道。
	ErrPurchaseCostChannelScopeDenied = errors.New("purchase cost channel scope denied")
	// ErrPurchaseCostEvidenceRequired 表示人工确认缺少证据引用。
	ErrPurchaseCostEvidenceRequired = errors.New("purchase cost evidence reference is required")
)

// ManualPurchaseCostConfirm 是一次人工成本确认的输入。Authorization 是授权依据
// （非令牌原文），EvidenceID/EvidenceHash 指向可追溯凭证，OperatorID 来自服务端
// 身份（禁止信任前端传入的身份）。
type ManualPurchaseCostConfirm struct {
	Identity      ChannelPricingIdentity
	Cost          ChannelPurchaseCost
	OperatorID    int64
	ChannelScope  func(operatorID int, channelID int) bool
	Authorize     func(operatorID int) bool
	Action        string
	BeforeValue   string
	EvidenceID    string
	Authorization string
}

// ConfirmManualPurchaseCostWithAudit 在单一事务内写入人工确认成本与审计记录。
// 任一步失败都整体回滚：成本写入失败不留成功审计，审计写入失败也不留成本变更。
//
// 服务端强制：
//   - operator/channel 身份有效且通过授权与渠道范围回调；
//   - 成本必须是显式 MANUAL_CONFIRMED 且通过最低资格与来源授权校验；
//   - 证据引用必填。
//
// canManageChannel / hasPermission 由调用方注入真实权限体系（authz），本函数
// 不自建第二套权限系统，也不信任前端身份。
func ConfirmManualPurchaseCostWithAudit(in ManualPurchaseCostConfirm) error {
	if in.OperatorID <= 0 || in.Identity.ChannelId <= 0 || strings.TrimSpace(in.Cost.Pricing.Mode) == "" {
		return errors.New("invalid manual purchase cost identity")
	}
	if in.Authorize != nil && !in.Authorize(int(in.OperatorID)) {
		return ErrPurchaseCostPermissionDenied
	}
	if in.ChannelScope != nil && !in.ChannelScope(int(in.OperatorID), in.Identity.ChannelId) {
		return ErrPurchaseCostChannelScopeDenied
	}
	if strings.TrimSpace(in.EvidenceID) == "" || strings.TrimSpace(in.Cost.EvidenceHash) == "" {
		return ErrPurchaseCostEvidenceRequired
	}
	cost := in.Cost
	cost.Status = PurchaseCostManualConfirmed
	cost.Verified = true
	cost.EvidenceID = strings.TrimSpace(in.EvidenceID)
	cost.Authorization = strings.TrimSpace(in.Authorization) // git-sec-allow: struct_field_reference_not_literal_secret,owner=lincolnhu,expires=2026-12-31
	if cost.VerifiedAt <= 0 {
		cost.VerifiedAt = time.Now().Unix()
	}
	now := cost.VerifiedAt
	if !IsPurchaseCostEligibleForProfit(cost.EligibilityRecord(in.Identity.ModelName), now) {
		return fmt.Errorf("manual purchase cost not eligible: %s",
			PurchaseCostEligibilityReason(cost.EligibilityRecord(in.Identity.ModelName), now))
	}
	if err := ValidatePurchaseCostAuthorization(cost.EligibilityRecord(in.Identity.ModelName)); err != nil {
		return fmt.Errorf("manual purchase cost authorization invalid: %w", err)
	}
	action := strings.TrimSpace(in.Action)
	if action == "" {
		action = PurchaseCostAuditManualConfirm
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		identity := normalizePricingIdentity(in.Identity)
		// 事务内必须用 tx 读取，不能用全局 DB 的 GetChannelModelPricingFor：
		// 后者在单连接驱动（如 SQLite）下会与当前事务争用连接而死锁，
		// 也让"读取旧值 → 写成本 → 写审计"无法保证原子一致。
		var rows []ChannelModelPricing
		if err := tx.Where("channel_id = ? AND model_name = ?", identity.ChannelId, identity.ModelName).
			Find(&rows).Error; err != nil {
			return err
		}
		row, _ := selectChannelPricingRow(rows, identity)
		if row == nil {
			return gorm.ErrRecordNotFound
		}
		cost.UpdatedAt = time.Now().Unix()
		encoded, err := common.Marshal(cost)
		if err != nil {
			return err
		}
		before := strings.TrimSpace(in.BeforeValue)
		if before == "" {
			before = strings.TrimSpace(row.PurchasePricing)
		}
		// 成本合同已进入本行价格内容，必须先写回内存再计算版本；否则
		// 新成本会带着旧 PricingVersion 结算，发布绑定也随之失效。
		row.PurchasePricing = string(encoded)
		markUnversionedChannelPricingChange(row)
		updates := map[string]any{
			"purchase_pricing":     string(encoded),
			"pricing_version":      row.PricingVersion,
			"release_id":           "",
			"source_run_id":        "",
			"fx_version":           "",
			"billing_rule_version": "",
			"updated_at":           cost.UpdatedAt,
		}
		if err := tx.Model(&ChannelModelPricing{}).Where("id = ?", row.Id).Updates(updates).Error; err != nil {
			return err
		}
		audit := PurchaseCostAudit{
			AuditID:       common.NewRequestId(),
			OperatorID:    in.OperatorID,
			ChannelID:     int64(identity.ChannelId),
			ModelKey:      strings.TrimSpace(identity.ModelName),
			Dimension:     "",
			ConditionKey:  strings.TrimSpace(identity.Dimensions.ConditionKey),
			Action:        action,
			BeforeValue:   before,
			AfterValue:    string(encoded),
			EvidenceID:    cost.EvidenceID,
			Authorization: cost.Authorization,
			CreatedAt:     time.Now().Unix(),
		}
		if err := tx.Create(&audit).Error; err != nil {
			return err
		}
		return nil
	})
}

// ErrPurchaseCostPermissionDenied 表示操作者缺少人工确认权限。
var ErrPurchaseCostPermissionDenied = errors.New("purchase cost permission denied")

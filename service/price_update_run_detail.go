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
	"sort"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// PriceUpdateEvidenceView 是一次运行可展示的逐维证据。账号标识、授权串与
// Key 明文一律不进入该视图；只展示证据键、来源与摘要。
type PriceUpdateEvidenceView struct {
	ModelID                    string `json:"model_id"`
	DimensionKey               string `json:"dimension_key"`
	OfficialEvidenceID         string `json:"official_evidence_id,omitempty"`
	OfficialDimension          string `json:"official_dimension,omitempty"`
	OfficialTierKey            string `json:"official_tier_key,omitempty"`
	OfficialSourceType         string `json:"official_source_type,omitempty"`
	OfficialSourceURL          string `json:"official_source_url,omitempty"`
	OfficialRawHash            string `json:"official_raw_hash,omitempty"`
	OfficialFetchedAt          int64  `json:"official_fetched_at,omitempty"`
	OfficialStatus             string `json:"official_status,omitempty"`
	HasOfficialEvidence        bool   `json:"has_official_evidence"`
	PurchaseEvidenceID         string `json:"purchase_evidence_id,omitempty"`
	PurchaseEvidenceHash       string `json:"purchase_evidence_hash,omitempty"`
	PurchaseStatus             string `json:"purchase_status,omitempty"`
	PurchaseSource             string `json:"purchase_source,omitempty"`
	PurchaseVerifiedAt         int64  `json:"purchase_verified_at,omitempty"`
	HasPurchaseEvidence        bool   `json:"has_purchase_evidence"`
	OfficialVerificationStatus string `json:"official_verification_status,omitempty"`
}

// PriceUpdateCalculationView 展示 B2B（官方/渠道报价）到 B2C（售价）的
// 逐维计算输入。所有金额取自已持久化价格行，前端不重新推导价格。
type PriceUpdateCalculationView struct {
	ModelID        string `json:"model_id"`
	DimensionKey   string `json:"dimension_key"`
	Currency       string `json:"currency,omitempty"`
	Unit           string `json:"unit,omitempty"`
	OfficialInput  string `json:"official_input_usd,omitempty"`
	OfficialOutput string `json:"official_output_usd,omitempty"`
	ChannelInput   string `json:"channel_input_usd,omitempty"`
	ChannelOutput  string `json:"channel_output_usd,omitempty"`
	SaleInput      string `json:"sale_input_usd,omitempty"`
	SaleOutput     string `json:"sale_output_usd,omitempty"`
	PurchaseInput  string `json:"purchase_input_usd,omitempty"`
	PurchaseOutput string `json:"purchase_output_usd,omitempty"`
	RuleVersion    string `json:"rule_version,omitempty"`
	PricingVersion string `json:"pricing_version,omitempty"`
	SaleSource     string `json:"sale_source,omitempty"`
}

// PriceUpdateRunDetail 是管理 UI 解释一次自动更新的完整依据。
type PriceUpdateRunDetail struct {
	Run            model.PriceUpdateRun         `json:"run"`
	Snapshot       *model.PriceUpdateSnapshot   `json:"snapshot,omitempty"`
	Changes        []model.PriceChange          `json:"changes"`
	Evidence       []PriceUpdateEvidenceView    `json:"evidence"`
	Calculation    []PriceUpdateCalculationView `json:"calculation"`
	ImpactedModels []string                     `json:"impacted_models"`
	Risks          []string                     `json:"risks"`
}

func moneyString(value *model.Money) string {
	if value == nil {
		return ""
	}
	return value.String()
}

func firstTier(view *model.ChannelOfficialPricing) *model.ChannelPricingTier {
	if view == nil || len(view.Tiers) == 0 {
		return nil
	}
	return &view.Tiers[0]
}

func priceChangeRatio(oldValue, newValue string) string {
	oldDec, oldErr := decimal.NewFromString(oldValue)
	newDec, newErr := decimal.NewFromString(newValue)
	if oldErr != nil || newErr != nil || oldDec.IsZero() {
		return ""
	}
	return newDec.Sub(oldDec).Div(oldDec).String()
}

func changesFromSyncSummary(runID string, createdAt int64, summary ChannelPricingSyncSummary) []model.PriceChange {
	changes := make([]model.PriceChange, 0)
	for _, item := range summary.PriceChanges {
		if createdAt > 0 && item.ChangedAt+1 < createdAt {
			continue
		}
		for _, dimension := range []struct {
			name string
			old  *float64
			new  *float64
		}{
			{"input", item.OldInputUSD, item.NewInputUSD},
			{"output", item.OldOutputUSD, item.NewOutputUSD},
		} {
			if dimension.old == nil || dimension.new == nil {
				continue
			}
			oldRaw := decimal.NewFromFloat(*dimension.old).String()
			newRaw := decimal.NewFromFloat(*dimension.new).String()
			changeType := model.ChangePriceIncreased
			if newDec, err := decimal.NewFromString(newRaw); err == nil {
				if oldDec, oldErr := decimal.NewFromString(oldRaw); oldErr == nil && newDec.LessThan(oldDec) {
					changeType = model.ChangePriceDecreased
				}
			}
			changes = append(changes, model.PriceChange{
				RunID:       runID,
				ModelID:     item.ModelName,
				Dimension:   dimension.name,
				OldValue:    oldRaw,
				NewValue:    newRaw,
				ChangeType:  changeType,
				ChangeRatio: priceChangeRatio(oldRaw, newRaw),
			})
		}
	}
	for _, name := range summary.ModelAdded {
		changes = append(changes, model.PriceChange{
			RunID: runID, ModelID: name, ChangeType: model.ChangeModelAdded,
		})
	}
	for _, name := range summary.ModelRemoved {
		changes = append(changes, model.PriceChange{
			RunID: runID, ModelID: name, ChangeType: model.ChangeModelRemoved,
		})
	}
	sort.SliceStable(changes, func(i, j int) bool {
		if changes[i].ModelID != changes[j].ModelID {
			return changes[i].ModelID < changes[j].ModelID
		}
		return changes[i].Dimension < changes[j].Dimension
	})
	return changes
}

// GetPriceUpdateRunDetail 从真实运行记录与已持久化价格证据拼装详情。
// 没有任何证据时返回空数组与明确风险，禁止前端自行推算或补造数据。
func GetPriceUpdateRunDetail(runID string) (PriceUpdateRunDetail, error) {
	detail := PriceUpdateRunDetail{
		Changes:        []model.PriceChange{},
		Evidence:       []PriceUpdateEvidenceView{},
		Calculation:    []PriceUpdateCalculationView{},
		ImpactedModels: []string{},
		Risks:          []string{},
	}
	run, err := model.GetPriceUpdateRun(model.DB, strings.TrimSpace(runID))
	if err != nil {
		return detail, err
	}
	detail.Run = *run
	if snapshot, snapshotErr := run.DecodeSnapshot(); snapshotErr == nil {
		detail.Snapshot = &snapshot
	} else {
		detail.Risks = append(detail.Risks, "SNAPSHOT_UNREADABLE")
	}
	if run.FailedStage != "" || run.ErrorCode != "" {
		detail.Risks = append(detail.Risks, "FAILED_STAGE:"+run.FailedStage+"/"+run.ErrorCode)
	}

	summary := GetChannelPricingSyncSummary(run.ChannelID)
	detail.Changes = changesFromSyncSummary(run.RunID, run.CreatedAt, summary)

	rows, listErr := model.ListChannelModelPricing(run.ChannelID)
	if listErr != nil {
		return detail, listErr
	}
	if len(rows) > 200 {
		rows = rows[:200]
	}
	impacted := make(map[string]bool)
	for _, change := range detail.Changes {
		impacted[change.ModelID] = true
	}
	for _, row := range rows {
		view := PriceUpdateEvidenceView{
			ModelID:      row.ModelName,
			DimensionKey: row.PricingDimensionKey,
		}
		var official model.ChannelOfficialPricing
		if common.UnmarshalJsonStr(row.NormalizedPricing, &official) == nil {
			view.OfficialVerificationStatus = official.VerificationStatus
			for _, evidence := range official.Evidence {
				view.HasOfficialEvidence = true
				view.OfficialEvidenceID = evidence.EvidenceKey
				view.OfficialDimension = string(evidence.Dimension)
				view.OfficialTierKey = evidence.TierKey
				view.OfficialSourceType = evidence.SourceType
				view.OfficialSourceURL = evidence.SourceURL
				view.OfficialRawHash = evidence.RawHash
				view.OfficialFetchedAt = evidence.FetchedAt
				view.OfficialStatus = string(evidence.Status)
				break
			}
		}
		var cost model.ChannelPurchaseCost
		if common.UnmarshalJsonStr(row.PurchasePricing, &cost) == nil {
			view.HasPurchaseEvidence = cost.EvidenceID != "" || cost.EvidenceHash != ""
			view.PurchaseEvidenceID = cost.EvidenceID
			view.PurchaseEvidenceHash = cost.EvidenceHash
			view.PurchaseStatus = string(cost.TruthStatus())
			view.PurchaseSource = cost.Source
			view.PurchaseVerifiedAt = cost.VerifiedAt
		}
		detail.Evidence = append(detail.Evidence, view)
		if !view.HasOfficialEvidence {
			detail.Risks = append(detail.Risks, "OFFICIAL_EVIDENCE_MISSING:"+row.ModelName)
		}
		if !view.HasPurchaseEvidence {
			detail.Risks = append(detail.Risks, "PURCHASE_EVIDENCE_MISSING:"+row.ModelName)
		}

		calc := PriceUpdateCalculationView{
			ModelID:        row.ModelName,
			DimensionKey:   row.PricingDimensionKey,
			Currency:       row.Currency,
			Unit:           row.PricingUnit,
			PricingVersion: row.PricingVersion,
		}
		if detail.Snapshot != nil {
			calc.RuleVersion = detail.Snapshot.PricingRuleVersion
		}
		tier := firstTier(&official)
		if tier != nil {
			calc.OfficialInput = moneyString(tier.InputPerMillionUSD)
			calc.OfficialOutput = moneyString(tier.OutputPerMillionUSD)
		}
		if official.ChannelPrice != nil {
			calc.ChannelInput = moneyString(official.ChannelPrice.InputPerMillionUSD)
			calc.ChannelOutput = moneyString(official.ChannelPrice.OutputPerMillionUSD)
		}
		var sale model.ChannelInternalPricing
		if common.UnmarshalJsonStr(row.InternalPricing, &sale) == nil {
			calc.SaleInput = moneyString(sale.InputUSDPerMillion)
			calc.SaleOutput = moneyString(sale.OutputUSDPerMillion)
			calc.SaleSource = sale.Source
		}
		calc.PurchaseInput = moneyString(cost.Pricing.InputUSDPerMillion)
		calc.PurchaseOutput = moneyString(cost.Pricing.OutputUSDPerMillion)
		detail.Calculation = append(detail.Calculation, calc)
	}
	for modelID := range impacted {
		detail.ImpactedModels = append(detail.ImpactedModels, modelID)
	}
	sort.Strings(detail.ImpactedModels)
	sort.Strings(detail.Risks)
	return detail, nil
}

package service

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

const (
	// ChannelPricingWriteVerifyPrefix 保存每次落库前二次验证的报告，便于审计。
	ChannelPricingWriteVerifyPrefix  = "ChannelPricingWriteVerify:"
	channelPricingWriteVerifyTimeout = 30 * time.Second
)

// PricingWriteRejection 是一条未通过二次验证、禁止落库的价格。
type PricingWriteRejection struct {
	ModelName string `json:"model_name"`
	Identity  string `json:"identity,omitempty"`
	// Kind 取 "official" / "channel" / "catalog"，标明是哪一路比对失败。
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
}

// PricingWriteVerification 是官方价/渠道价落库前的二次验证报告。
type PricingWriteVerification struct {
	ChannelID  int                     `json:"channel_id"`
	VerifiedAt time.Time               `json:"verified_at"`
	Passed     []string                `json:"passed"`
	Rejected   []PricingWriteRejection `json:"rejected"`
}

// pricingWriteFingerprint 只含可计费字段，忽略 Source/FetchedAt/NeedsReview
// 等元数据。同一份上游报价经两次独立抓取必须产生完全相同的指纹；任何差异
// 都说明抓取期间价格不稳定，必须在落库前拦下。
type pricingWriteFingerprint struct {
	Official string `json:"official,omitempty"`
	Channel  string `json:"channel,omitempty"`
}

func pricingWriteIdentity(record model.ChannelOfficialPricingRecord) string {
	return strings.Join([]string{
		strconv.Itoa(record.ChannelId), record.Provider, record.Region,
		record.DeploymentId, record.ModelName,
	}, "|")
}

func marshalPricingWritePart(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(raw)
}

// pricingWriteFingerprintOf 从 NormalizedPricing 解析出官方价、渠道价两部分
// 的可比对指纹——这正是随后驱动销售价计算的那份数据。第二个返回值表示记录
// 是否携带任何可计费价格；纯 needs_review 占位行无需比对，也不应被闸门拦下。
func pricingWriteFingerprintOf(record model.ChannelOfficialPricingRecord) (pricingWriteFingerprint, bool) {
	var normalized model.ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(record.NormalizedPricing, &normalized); err != nil {
		return pricingWriteFingerprint{}, false
	}
	official := marshalPricingWritePart(struct {
		Unit        string                     `json:"unit,omitempty"`
		Tiers       []model.ChannelPricingTier `json:"tiers,omitempty"`
		BillingMode string                     `json:"billing_mode,omitempty"`
		BillingExpr string                     `json:"billing_expr,omitempty"`
		PriceKind   string                     `json:"price_kind,omitempty"`
	}{
		Unit: normalized.Unit, Tiers: normalized.Tiers,
		BillingMode: normalized.BillingMode,
		BillingExpr: strings.TrimSpace(normalized.BillingExpr),
		PriceKind:   normalized.PriceKind,
	})
	channel := marshalPricingWritePart(struct {
		Price         *model.ChannelPricingTier  `json:"price,omitempty"`
		Tiers         []model.ChannelPricingTier `json:"tiers,omitempty"`
		DiscountRatio *float64                   `json:"discount_ratio,omitempty"`
	}{
		Price: normalized.ChannelPrice, Tiers: normalized.ChannelPriceTiers,
		DiscountRatio: normalized.DiscountRatio,
	})
	hasOfficial := len(normalized.Tiers) > 0 || strings.TrimSpace(normalized.BillingExpr) != ""
	hasChannel := normalized.ChannelPrice != nil || len(normalized.ChannelPriceTiers) > 0 || normalized.DiscountRatio != nil
	return pricingWriteFingerprint{Official: official, Channel: channel}, hasOfficial || hasChannel
}

// VerifyPricingRecordsBeforeWrite 在官方价/渠道价落库前做二次验证。
//
// refetch 必须用**新的 context** 重新抓取上游（绕开操作级缓存），并按与本次
// 同步完全相同的规则生成 records。闸门分别比对：
//   - 官方价（Tiers / BillingExpr / PriceKind）→ 与厂商官网目录的二次抓取结果比对；
//   - 渠道价（ChannelPrice / ChannelPriceTiers / DiscountRatio）→ 与上游渠道的二次抓取结果比对。
//
// 只有两个来源都一致的记录才允许落库。抓取失败、超时、模型在二次抓取中缺失、
// 任一价格指纹不一致，一律 fail-closed：该记录不落库并进入 rejected。
func VerifyPricingRecordsBeforeWrite(
	ctx context.Context,
	channelID int,
	records []model.ChannelOfficialPricingRecord,
	refetch func(context.Context) ([]model.ChannelOfficialPricingRecord, error),
) PricingWriteVerification {
	report := PricingWriteVerification{
		ChannelID:  channelID,
		VerifiedAt: time.Now().UTC(),
		Passed:     make([]string, 0, len(records)),
		Rejected:   make([]PricingWriteRejection, 0),
	}
	rejectAll := func(kind, reason string) {
		for _, record := range records {
			report.Rejected = append(report.Rejected, PricingWriteRejection{
				ModelName: record.ModelName, Identity: pricingWriteIdentity(record),
				Kind: kind, Reason: reason,
			})
		}
	}
	if refetch == nil {
		rejectAll("catalog", "verification refetch is not configured; fail-closed")
		return report
	}
	if ctx == nil {
		ctx = context.Background()
	}
	verifyCtx, cancel := context.WithTimeout(ctx, channelPricingWriteVerifyTimeout)
	defer cancel()
	fresh, err := refetch(verifyCtx)
	if err != nil {
		rejectAll("catalog", "fresh upstream verification fetch failed: "+err.Error())
		return report
	}
	freshByID := make(map[string]pricingWriteFingerprint, len(fresh))
	for _, record := range fresh {
		if fp, ok := pricingWriteFingerprintOf(record); ok {
			freshByID[pricingWriteIdentity(record)] = fp
		}
	}
	for _, record := range records {
		fp, hasPrice := pricingWriteFingerprintOf(record)
		if !hasPrice {
			// 没有可计费价格（纯 needs_review 占位）无需比对，原样通过。
			report.Passed = append(report.Passed, pricingWriteIdentity(record))
			continue
		}
		identity := pricingWriteIdentity(record)
		freshFp, ok := freshByID[identity]
		if !ok {
			report.Rejected = append(report.Rejected, PricingWriteRejection{
				ModelName: record.ModelName, Identity: identity,
				Kind: "catalog", Reason: "model missing from fresh upstream verification fetch",
			})
			continue
		}
		mismatch := ""
		if fp.Official != "" && fp.Official != freshFp.Official {
			mismatch = "official"
		} else if fp.Channel != "" && fp.Channel != freshFp.Channel {
			mismatch = "channel"
		}
		if mismatch != "" {
			report.Rejected = append(report.Rejected, PricingWriteRejection{
				ModelName: record.ModelName, Identity: identity,
				Kind: mismatch, Reason: mismatch + " price changed between sync fetch and verification fetch",
			})
			continue
		}
		report.Passed = append(report.Passed, identity)
	}
	return report
}

// pricingRecordsChanged 判断本次抓取是否带来了任何可计费价格变化，与落库前的
// 已存快照逐行比对。读库失败时按"有变化"处理，让后续回查闸门 fail-closed。
func pricingRecordsChanged(channelID int, records []model.ChannelOfficialPricingRecord) bool {
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return true
	}
	stored := make(map[string]pricingWriteFingerprint, len(rows))
	for _, row := range rows {
		record := model.ChannelOfficialPricingRecord{
			ChannelId: row.ChannelId, Provider: row.Provider, Region: row.Region,
			DeploymentId: row.DeploymentId, ModelName: row.ModelName,
			NormalizedPricing: row.NormalizedPricing,
		}
		if fp, ok := pricingWriteFingerprintOf(record); ok {
			stored[pricingWriteIdentity(record)] = fp
		}
	}
	for _, record := range records {
		fp, ok := pricingWriteFingerprintOf(record)
		if !ok {
			continue
		}
		previous, exists := stored[pricingWriteIdentity(record)]
		if !exists || previous != fp {
			return true
		}
	}
	return false
}

// PassedRecords 返回通过验证、可安全落库的记录，保持原顺序与身份。
func (v PricingWriteVerification) PassedRecords(records []model.ChannelOfficialPricingRecord) []model.ChannelOfficialPricingRecord {
	allowed := make(map[string]bool, len(v.Passed))
	for _, identity := range v.Passed {
		allowed[identity] = true
	}
	out := make([]model.ChannelOfficialPricingRecord, 0, len(records))
	for _, record := range records {
		if allowed[pricingWriteIdentity(record)] {
			out = append(out, record)
		}
	}
	return out
}

// VerifyAndFilterPricingRecords 是落库前的统一闸门：先做二次验证，持久化报告，
// 再只返回通过验证的记录。任何被拒绝的记录都不会进入写入列表，因此错误价
// 不会落到渠道价格表，更不会被自动重算成销售价。
func VerifyAndFilterPricingRecords(
	ctx context.Context,
	channelID int,
	records []model.ChannelOfficialPricingRecord,
	refetch func(context.Context) ([]model.ChannelOfficialPricingRecord, error),
) []model.ChannelOfficialPricingRecord {
	if len(records) == 0 {
		return nil
	}
	// Only a price change needs a second opinion. Re-fetching an unchanged
	// catalogue on every poll doubles upstream load and can turn a transient
	// read error into a needless skipped sync.
	if !pricingRecordsChanged(channelID, records) {
		return records
	}
	report := VerifyPricingRecordsBeforeWrite(ctx, channelID, records, refetch)
	PersistPricingWriteVerification(channelID, report)
	if len(report.Rejected) > 0 {
		rejected := make([]string, 0, len(report.Rejected))
		for _, item := range report.Rejected {
			rejected = append(rejected, item.ModelName+"/"+item.Kind+": "+item.Reason)
		}
		common.SysError(common.LogText(
			"channel %d pricing write verification rejected %d/%d records: %s",
			channelID, len(report.Rejected), len(records), strings.Join(rejected, "; "),
		))
	}
	return report.PassedRecords(records)
}

// PersistPricingWriteVerification 保存验证报告供审计；保存失败只记日志，
// 不影响已经 fail-closed 的写入决策。
func PersistPricingWriteVerification(channelID int, report PricingWriteVerification) {
	encoded, err := json.Marshal(report)
	if err != nil {
		return
	}
	if err := model.UpdateOption(ChannelPricingWriteVerifyPrefix+strconv.Itoa(channelID), string(encoded)); err != nil {
		common.SysError(common.LogText("persist pricing write verification channel %d failed: %s", channelID, err.Error()))
	}
}

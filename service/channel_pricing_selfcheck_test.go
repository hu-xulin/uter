package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

func selfCheckMoney(value float64) *model.Money {
	money := model.MoneyFromFloat(value)
	return &money
}

type selfCheckTierValues struct {
	Input  float64
	Output float64
}

func selfCheckTier(values selfCheckTierValues, name string) *model.ChannelPricingTier {
	return &model.ChannelPricingTier{
		RangeName:           name,
		Unit:                "per_1m_token",
		InputPerMillionUSD:  selfCheckMoney(values.Input),
		OutputPerMillionUSD: selfCheckMoney(values.Output),
	}
}

func selfCheckRecord(t *testing.T, normalized model.ChannelOfficialPricing, internal model.ChannelInternalPricing) model.ChannelOfficialPricingRecord {
	t.Helper()
	normalizedRaw, err := json.Marshal(normalized)
	require.NoError(t, err)
	internalRaw, err := json.Marshal(internal)
	require.NoError(t, err)
	return model.ChannelOfficialPricingRecord{
		ChannelId:         2001,
		Provider:          "uterroute",
		ModelName:         "self-check-model",
		ConditionKey:      "upstream_group:test",
		NormalizedPricing: string(normalizedRaw),
		InternalPricing:   string(internalRaw),
	}
}

func selfCheckFlatFixture(
	t *testing.T,
	original selfCheckTierValues,
	ratio float64,
	channelSale selfCheckTierValues,
	uterSale selfCheckTierValues,
) model.ChannelOfficialPricingRecord {
	t.Helper()
	return selfCheckRecord(t, model.ChannelOfficialPricing{
		Unit:                 "per_1m_token",
		CardOriginalPrice:    selfCheckTier(original, "card_original"),
		ChannelOriginalPrice: selfCheckTier(original, "card_original"),
		ChannelPrice:         selfCheckTier(channelSale, "channel"),
		DiscountRatio:        &ratio,
	}, model.ChannelInternalPricing{
		Mode:                "per_1m_token",
		Note:                "batch: channel discount_plus 0.1000",
		InputUSDPerMillion:  selfCheckMoney(uterSale.Input),
		OutputUSDPerMillion: selfCheckMoney(uterSale.Output),
	})
}

func TestVerifyChannelPricingRecordSelfConsistencyFlat(t *testing.T) {
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)

	t.Run("正确行", func(t *testing.T) {
		record := selfCheckFlatFixture(t,
			selfCheckTierValues{Input: 5, Output: 25}, 0.6,
			selfCheckTierValues{Input: 3, Output: 15},
			selfCheckTierValues{Input: 3.5, Output: 17.5},
		)
		verdict := VerifyChannelPricingRecordSelfConsistency(record, now)
		require.Equal(t, ChannelPricingSelfCheckCorrect, verdict.Status)
		require.True(t, verdict.Checked)
		require.Empty(t, verdict.Reasons)
	})

	t.Run("上游高倍率分组按 r+0.1 自洽时不是硬错误", func(t *testing.T) {
		record := selfCheckFlatFixture(t,
			selfCheckTierValues{Input: 10, Output: 50}, 1.2,
			selfCheckTierValues{Input: 12, Output: 60},
			selfCheckTierValues{Input: 13, Output: 65},
		)
		verdict := VerifyChannelPricingRecordSelfConsistency(record, now)
		require.Equal(t, ChannelPricingSelfCheckCorrect, verdict.Status)
		require.Contains(t, verdict.Warnings, "high_channel_discount_ratio")
		require.Empty(t, verdict.Reasons)
	})

	t.Run("卡片原价与渠道原价错配", func(t *testing.T) {
		record := selfCheckFlatFixture(t,
			selfCheckTierValues{Input: 5, Output: 25}, 0.6,
			selfCheckTierValues{Input: 3, Output: 15},
			selfCheckTierValues{Input: 3.5, Output: 17.5},
		)
		var normalized model.ChannelOfficialPricing
		require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &normalized))
		normalized.CardOriginalPrice = selfCheckTier(selfCheckTierValues{Input: 7, Output: 25}, "card_original")
		record = selfCheckRecord(t, normalized, model.ChannelInternalPricing{
			Mode:                "per_1m_token",
			Note:                "batch: channel discount_plus 0.1000",
			InputUSDPerMillion:  selfCheckMoney(3.5),
			OutputUSDPerMillion: selfCheckMoney(17.5),
		})
		verdict := VerifyChannelPricingRecordSelfConsistency(record, now)
		require.Equal(t, ChannelPricingSelfCheckIncorrect, verdict.Status)
		require.Contains(t, verdict.Reasons, "official_basis_mismatch")
	})

	t.Run("渠道售价公式不匹配", func(t *testing.T) {
		record := selfCheckFlatFixture(t,
			selfCheckTierValues{Input: 5, Output: 25}, 0.6,
			selfCheckTierValues{Input: 2.9, Output: 15},
			selfCheckTierValues{Input: 3.5, Output: 17.5},
		)
		verdict := VerifyChannelPricingRecordSelfConsistency(record, now)
		require.Equal(t, ChannelPricingSelfCheckIncorrect, verdict.Status)
		require.Contains(t, verdict.Reasons, "channel_sale_formula_mismatch")
	})

	t.Run("优特售价加点错误", func(t *testing.T) {
		record := selfCheckFlatFixture(t,
			selfCheckTierValues{Input: 5, Output: 25}, 0.6,
			selfCheckTierValues{Input: 3, Output: 15},
			selfCheckTierValues{Input: 3.6, Output: 17.5},
		)
		verdict := VerifyChannelPricingRecordSelfConsistency(record, now)
		require.Equal(t, ChannelPricingSelfCheckIncorrect, verdict.Status)
		require.Contains(t, verdict.Reasons, "uter_sale_formula_mismatch")
	})

	t.Run("折扣非正", func(t *testing.T) {
		record := selfCheckFlatFixture(t,
			selfCheckTierValues{Input: 5, Output: 25}, 0,
			selfCheckTierValues{Input: 0, Output: 0},
			selfCheckTierValues{Input: 0.5, Output: 2.5},
		)
		verdict := VerifyChannelPricingRecordSelfConsistency(record, now)
		require.Equal(t, ChannelPricingSelfCheckIncorrect, verdict.Status)
		require.Contains(t, verdict.Reasons, "invalid_channel_discount_ratio")
	})

	t.Run("没有批次规则备注的历史售价链不套用本公式", func(t *testing.T) {
		record := selfCheckFlatFixture(t,
			selfCheckTierValues{Input: 5, Output: 25}, 0.6,
			selfCheckTierValues{Input: 3, Output: 15},
			selfCheckTierValues{Input: 3, Output: 15},
		)
		var internal model.ChannelInternalPricing
		require.NoError(t, json.Unmarshal([]byte(record.InternalPricing), &internal))
		internal.Note = ""
		ratio := 0.6
		record = selfCheckRecord(t, model.ChannelOfficialPricing{
			Unit:                 "per_1m_token",
			CardOriginalPrice:    selfCheckTier(selfCheckTierValues{Input: 5, Output: 25}, "card_original"),
			ChannelOriginalPrice: selfCheckTier(selfCheckTierValues{Input: 5, Output: 25}, "card_original"),
			ChannelPrice:         selfCheckTier(selfCheckTierValues{Input: 3, Output: 15}, "channel"),
			DiscountRatio:        &ratio,
		}, internal)
		verdict := VerifyChannelPricingRecordSelfConsistency(record, now)
		require.Equal(t, ChannelPricingSelfCheckNotApplicable, verdict.Status)
	})

	t.Run("非 Uter-Router 不套用本公式", func(t *testing.T) {
		record := selfCheckFlatFixture(t,
			selfCheckTierValues{Input: 5, Output: 25}, 0.6,
			selfCheckTierValues{Input: 3, Output: 15},
			selfCheckTierValues{Input: 3.5, Output: 17.5},
		)
		record.Provider = "other-provider"
		verdict := VerifyChannelPricingRecordSelfConsistency(record, now)
		require.Equal(t, ChannelPricingSelfCheckNotApplicable, verdict.Status)
		require.False(t, verdict.Checked)
	})
}

func TestVerifyChannelPricingRecordSelfConsistencyExpressions(t *testing.T) {
	const timeExpr = `((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11) ? tier("discount", p * 2 + c * 10) : tier("peak", p * 4 + c * 20)`
	const internalTimeExpr = `((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11) ? tier("discount", p * 1.4 + c * 7) : tier("peak", p * 2.8 + c * 14)`
	ratio := 0.6

	makeRecord := func(t *testing.T, channelInput, channelOutput float64) model.ChannelOfficialPricingRecord {
		t.Helper()
		return selfCheckRecord(t, model.ChannelOfficialPricing{
			Unit:                 "per_1m_token",
			BillingExpr:          timeExpr,
			CardOriginalPrice:    selfCheckTier(selfCheckTierValues{Input: 4, Output: 20}, "card_original"),
			ChannelOriginalPrice: selfCheckTier(selfCheckTierValues{Input: 4, Output: 20}, "card_original"),
			ChannelPrice:         selfCheckTier(selfCheckTierValues{Input: channelInput, Output: channelOutput}, "channel"),
			DiscountRatio:        &ratio,
		}, model.ChannelInternalPricing{
			Mode:        "tiered_expr",
			Note:        "batch: channel discount_plus 0.1000",
			BillingExpr: internalTimeExpr,
		})
	}

	t.Run("12 月命中 peak 档", func(t *testing.T) {
		verdict := VerifyChannelPricingRecordSelfConsistency(
			makeRecord(t, 2.4, 12),
			time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC),
		)
		require.Equal(t, ChannelPricingSelfCheckCorrect, verdict.Status)
		require.Empty(t, verdict.Reasons)
	})

	t.Run("11 月命中 discount 档", func(t *testing.T) {
		verdict := VerifyChannelPricingRecordSelfConsistency(
			makeRecord(t, 2.4, 12),
			time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		)
		require.Equal(t, ChannelPricingSelfCheckCorrect, verdict.Status)
		require.Empty(t, verdict.Reasons)
	})
}

func TestSelfCheckRejectsMalformedInternalPricing(t *testing.T) {
	record := selfCheckFlatFixture(t,
		selfCheckTierValues{Input: 5, Output: 25}, 0.6,
		selfCheckTierValues{Input: 3, Output: 15},
		selfCheckTierValues{Input: 3.5, Output: 17.5},
	)
	record.InternalPricing = `{"billing_expr":`
	verdict := VerifyChannelPricingRecordSelfConsistency(
		record, time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC),
	)
	require.Equal(t, ChannelPricingSelfCheckIncorrect, verdict.Status)
	require.Contains(t, verdict.Reasons, "malformed_internal_pricing")
}

func TestWriteVerifyRejectsSelfCheckFailure(t *testing.T) {
	valid := selfCheckFlatFixture(t,
		selfCheckTierValues{Input: 5, Output: 25}, 0.6,
		selfCheckTierValues{Input: 3, Output: 15},
		selfCheckTierValues{Input: 3.5, Output: 17.5},
	)
	invalid := selfCheckFlatFixture(t,
		selfCheckTierValues{Input: 5, Output: 25}, 0.6,
		selfCheckTierValues{Input: 3, Output: 15},
		selfCheckTierValues{Input: 3.6, Output: 17.5},
	)
	invalid.ModelName = "bad-sale"
	refetch := func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
		return []model.ChannelOfficialPricingRecord{valid, invalid}, nil
	}
	report := VerifyPricingRecordsBeforeWrite(
		context.Background(), 2001, []model.ChannelOfficialPricingRecord{valid, invalid}, refetch,
	)
	require.Len(t, report.Rejected, 1)
	require.Equal(t, "selfcheck", report.Rejected[0].Kind)
	require.Equal(t, "bad-sale", report.Rejected[0].ModelName)
	require.Len(t, report.Passed, 1)
}

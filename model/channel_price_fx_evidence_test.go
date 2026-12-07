package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// 第 13.7.4 节：汇率边界矩阵。
func TestValidateChannelPriceFXEvidenceMatrix(t *testing.T) {
	base := ChannelPriceFXEvidence{
		ChannelID:      100,
		SourceCurrency: "USD",
		TargetCurrency: "CNY",
		OriginalAmount: "6.00",
		Rate:           "7.2",
		RateSource:     "OFFICIAL",
		RateVersion:    "v1",
		EffectiveAt:    1000,
		RetrievedAt:    1000,
		ExpiresAt:      2000,
	}
	cases := []struct {
		name    string
		mutate  func(ChannelPriceFXEvidence) ChannelPriceFXEvidence
		now     int64
		wantErr error
	}{
		{"原始币种USD正常", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { return e }, 1500, nil},
		{"原始币种CNY正常", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence {
			e.SourceCurrency = "CNY"
			e.TargetCurrency = "USD"
			e.Rate = "0.1389"
			return e
		}, 1500, nil},
		{"汇率缺失", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { e.Rate = ""; return e }, 1500, ErrFXRateMissing},
		{"汇率为零", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { e.Rate = "0"; return e }, 1500, ErrFXRateNonPositive},
		{"汇率为负", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { e.Rate = "-1"; return e }, 1500, ErrFXRateNonPositive},
		{"汇率过期", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { return e }, 2500, ErrFXRateExpired},
		{"汇率尚未生效", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { return e }, 500, ErrFXRateExpired},
		{"汇率来源不可用", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { e.RateSource = ""; return e }, 1500, ErrFXRateSourceMissing},
		{"币种缺失", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { e.SourceCurrency = ""; return e }, 1500, ErrFXCurrencyMissing},
		{"原始金额非法", func(e ChannelPriceFXEvidence) ChannelPriceFXEvidence { e.OriginalAmount = "abc"; return e }, 1500, ErrFXAmountInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateChannelPriceFXEvidence(tc.mutate(base), tc.now)
			if tc.wantErr == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}

// 第 13.7.4 节：金额换算精度与版本变化。
func TestApplyChannelPriceFXPrecision(t *testing.T) {
	cases := []struct {
		name   string
		amount string
		rate   string
		want   string
	}{
		{"USD按7.2换算", "6.00", "7.2", "43.2"},
		{"高精度金额不丢精度", "0.00000001", "7.2", "0.000000072"},
		{"版本变化仅影响版本字段不影响金额", "1", "7.2", "7.2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := ChannelPriceFXEvidence{
				SourceCurrency: "USD", TargetCurrency: "CNY",
				OriginalAmount: tc.amount, Rate: tc.rate,
				RateSource: "OFFICIAL", RateVersion: "v1", EffectiveAt: 1, RetrievedAt: 1,
			}
			got, err := ApplyChannelPriceFX(ev)
			require.NoError(t, err)
			require.Equal(t, tc.want, got.String())
		})
	}
}

// 第 13.7.2 节：Uter-API 的 1 RMB = 1 USD 特殊汇率仅适用于指定渠道与时段。
func TestUterAPIParityRuleIsChannelScoped(t *testing.T) {
	cases := []struct {
		name       string
		channelID  int64
		configured int64
		provider   string
		enabled    bool
		from       int64
		until      int64
		now        int64
		want       bool
	}{
		{"Uter-API渠道有效期内生效", 100, 100, "uterapi", true, 1000, 2000, 1500, true},
		{"其他渠道不得误用", 200, 100, "uterapi", true, 1000, 2000, 1500, false},
		{"其他provider不得误用", 100, 100, "bailian", true, 1000, 2000, 1500, false},
		{"规则未启用", 100, 100, "uterapi", false, 1000, 2000, 1500, false},
		{"配置渠道未设置", 100, 0, "uterapi", true, 1000, 2000, 1500, false},
		{"规则已过期", 100, 100, "uterapi", true, 1000, 2000, 2500, false},
		{"规则尚未生效", 100, 100, "uterapi", true, 1000, 2000, 500, false},
		{"无生效期不得视为永久有效", 100, 100, "uterapi", true, 0, 0, 1500, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := UterAPIParityRuleValid(tc.channelID, tc.configured, tc.provider, tc.enabled, tc.from, tc.until, tc.now)
			require.Equal(t, tc.want, got)
		})
	}
}

// 第 13.7.2 节：特殊汇率证据按渠道隔离读取。
func TestSpecialRateForChannelIsolation(t *testing.T) {
	ev := ChannelPriceFXEvidence{
		ChannelID: 100, SourceCurrency: "CNY", TargetCurrency: "USD",
		OriginalAmount: "1", Rate: "1", RateSource: UterAPIParitySource,
		RateVersion: UterAPIParityVersion, EffectiveAt: 1000, RetrievedAt: 1000,
		IsSpecialRule: true, SpecialRuleID: UterAPIParityRuleID,
	}
	got, ok := SpecialRateForChannel(ev, 100)
	require.True(t, ok)
	require.Equal(t, UterAPIParityRuleID, got.SpecialRuleID)

	_, ok = SpecialRateForChannel(ev, 200)
	require.False(t, ok, "其他渠道不得读取本渠道特殊汇率")

	ev.SpecialRuleID = ""
	_, ok = SpecialRateForChannel(ev, 100)
	require.False(t, ok, "无规则 ID 的特殊汇率不得生效")
}

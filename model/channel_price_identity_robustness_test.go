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
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/pkg/billingexpr"
	billing_setting "github.com/uter-ai/uter/setting/billing_setting"
)

// 本文件锁定「表达式占位价劫持」事故链的读侧守卫，并覆盖定价展示契约的
// 极端/边界输入。全部为纯函数或隔离内存库，不访问生产库。

func TestChannelPricePreferredMatrix(t *testing.T) {
	abs := func(usd float64) channelInternalPrice {
		return channelInternalPrice{quotaType: 0, inputUSD: usd}
	}
	expr := channelInternalPrice{quotaType: 4, inputUSD: 1, billingExpr: `tier("x", p*1)`}

	tests := []struct {
		name      string
		candidate channelInternalPrice
		previous  channelInternalPrice
		want      bool
	}{
		{name: "absolute beats expression placeholder", candidate: abs(6.6), previous: expr, want: true},
		{name: "expression never beats absolute", candidate: expr, previous: abs(6.6), want: false},
		{name: "lower absolute wins", candidate: abs(3.3), previous: abs(6.6), want: true},
		{name: "higher absolute loses", candidate: abs(9.9), previous: abs(6.6), want: false},
		{name: "equal absolute keeps incumbent", candidate: abs(6.6), previous: abs(6.6), want: false},
		{name: "two expressions keep incumbent", candidate: expr, previous: expr, want: false},
		{name: "expression with smaller placeholder still loses", candidate: channelInternalPrice{quotaType: 4, inputUSD: 0.01}, previous: abs(0.1), want: false},
		{name: "zero absolute beats expression", candidate: abs(0), previous: expr, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, channelPricePreferred(tc.candidate, tc.previous))
		})
	}
}

func TestChannelPriceDisplayViewNeverLeaksInternalMode(t *testing.T) {
	t.Run("tiered expr stays quota 0 on wire with expr fields", func(t *testing.T) {
		view := channelPriceDisplayView("m", channelInternalPrice{
			quotaType:   4,
			billingExpr: `tier("base", p*5 + c*10)`,
			status:      ChannelPricingStatusConfigured,
		})
		require.Equal(t, 0, view.QuotaType, "internal mode 4 must not leak")
		require.Equal(t, billing_setting.BillingModeTieredExpr, view.BillingMode)
		require.NotEmpty(t, view.BillingExpr)
	})

	t.Run("review-only row carries no billable price", func(t *testing.T) {
		view := channelPriceDisplayView("m", channelInternalPrice{
			quotaType: -1,
			status:    ChannelPricingStatusNeedsReview,
		})
		require.Equal(t, -1, view.QuotaType)
	})

	t.Run("per-minute and per-second keep their wire types", func(t *testing.T) {
		require.Equal(t, 2, channelPriceDisplayView("m", channelInternalPrice{quotaType: 2, perSecondUSD: 0.02}).QuotaType)
		require.Equal(t, 3, channelPriceDisplayView("m", channelInternalPrice{quotaType: 3, perMinuteUSD: 1.2}).QuotaType)
	})
}

// TestTieredExprComparableInputUSDMatrix locks the expression-price parsing
// used to pick the cheapest channel. It enumerates real expression shapes,
// spacing variants, boundary values and non-comparable expressions.
func TestTieredExprComparableInputUSDMatrix(t *testing.T) {
	type parseCase struct {
		name    string
		expr    string
		wantUSD float64
		wantOK  bool
	}
	cases := []parseCase{
		{
			name:    "canonical tier spaces",
			expr:    `len <= 272000 ? tier("0_272k", p * 0.132 + c * 0.792 + cr * 0.0132 + cc * 0.165) : tier("long", p * 0.264 + c * 1.188)`,
			wantUSD: 0.132,
			wantOK:  true,
		},
		{
			name:    "no spaces",
			expr:    `tier("x", p*1.5+c*6)`,
			wantUSD: 1.5,
			wantOK:  true,
		},
		{
			name:    "parenthesized coefficient",
			expr:    `tier("x", p *(0.07) + c *(0.42))`,
			wantUSD: 0.07,
			wantOK:  true,
		},
		{
			name:    "first tier wins over long context",
			expr:    `tier("short", p * 1 + c * 6) : tier("long", p * 2 + c * 9)`,
			wantUSD: 1,
			wantOK:  true,
		},
		{
			name:    "zero coefficient not comparable",
			expr:    `tier("x", p * 0 + c * 0)`,
			wantUSD: 0,
			wantOK:  false,
		},
		{
			name:    "per-second expression has no token coefficient",
			expr:    `tier("720P", (duration) * 0.06268654)`,
			wantUSD: 0,
			wantOK:  false,
		},
		{
			name:    "per-request expression has no token coefficient",
			expr:    `tier("x", fixed * 2.5)`,
			wantUSD: 0,
			wantOK:  false,
		},
		{
			name:    "empty expression",
			expr:    ``,
			wantUSD: 0,
			wantOK:  false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tieredExprComparableInputUSD(tc.expr)
			assert.Equal(t, tc.wantOK, ok, "ok")
			assert.InDelta(t, tc.wantUSD, got, 1e-12, "comparable input USD")
		})
	}
}

// TestExpressionSummaryForPricing keeps a complex expression intact on the
// wire instead of collapsing it to one coefficient, and gates lowest-price
// comparison on the full expression semantics.
func TestExpressionSummaryForPricing(t *testing.T) {
	tests := []struct {
		name           string
		expression     string
		wantStatus     string
		wantComparable bool
		wantFixed      bool
		wantRequest    bool
		wantTask       bool
		wantUnit       string
		wantTierCount  int
	}{
		{
			name: "plain token tier", expression: `tier("base", p * 2)`,
			wantStatus: billingexpr.ExpressionExecutable, wantComparable: true,
			wantUnit: string(billingexpr.BillingUnitToken), wantTierCount: 1,
		},
		{
			name: "output token dimension is not hidden", expression: `tier("base", p * 2 + c * 10)`,
			wantStatus: billingexpr.ExpressionExecutable, wantComparable: true,
			wantUnit: string(billingexpr.BillingUnitToken), wantTierCount: 1,
		},
		{
			name: "fixed request fee is not a token price", expression: `tier("request", fixed(0.02))`,
			wantStatus: billingexpr.ExpressionExecutable, wantComparable: false, wantFixed: true,
			wantUnit: string(billingexpr.BillingUnitRequest), wantTierCount: 1,
		},
		{
			name: "request condition blocks comparison", expression: `tier("base", p * 2) * (param("service_tier") == "fast" ? 2 : 1)`,
			wantStatus: billingexpr.ExpressionExecutable, wantComparable: false, wantRequest: true,
			wantUnit: string(billingexpr.BillingUnitToken), wantTierCount: 1,
		},
		{
			name: "duration expression is not token price", expression: `tier("video", duration * 0.05)`,
			wantStatus: billingexpr.ExpressionExecutable, wantComparable: false,
			wantTierCount: 1,
		},
		{
			name: "task usage needs schema context", expression: `tier("base", u("seconds") * 0.05)`,
			wantStatus: billingexpr.ExpressionExecutable, wantComparable: false, wantTask: true,
			wantTierCount: 1,
		},
		{
			name: "multi tier token keeps first tier comparison", expression: `len <= 1000 ? tier("short", p * 2) : tier("long", p * 4)`,
			wantStatus: billingexpr.ExpressionExecutable, wantComparable: true,
			wantUnit: string(billingexpr.BillingUnitToken), wantTierCount: 2,
		},
		{
			name: "invalid expression cannot be published", expression: `tier("base", p * )`,
			wantStatus: billingexpr.ExpressionUnsupported, wantComparable: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			summary := expressionSummaryForPricing(tc.expression)
			require.NotNil(t, summary)
			assert.Equal(t, tc.wantStatus, summary.Status)
			assert.Equal(t, tc.wantComparable, summary.Comparable)
			assert.Equal(t, tc.wantFixed, summary.HasFixedPrice)
			assert.Equal(t, tc.wantRequest, summary.HasRequestRules)
			assert.Equal(t, tc.wantTask, summary.HasTaskUsage)
			assert.Equal(t, tc.wantUnit, summary.BillingUnit)
			assert.Len(t, summary.TierLabels, tc.wantTierCount)
			if summary.Status == billingexpr.ExpressionExecutable {
				assert.Equal(t, billingexpr.ExprHashString(strings.TrimSpace(tc.expression)), summary.ExpressionHash)
			}
		})
	}
}

// TestChannelPricePreferredCheapestExpressionRow reproduces the plaza bug:
// all candidate rows are tiered expressions. Before the fix every row used the
// inputUSD=1 placeholder so the incumbent (database order) won and the most
// expensive channel was shown with a bogus markup badge. Now the real first
// tier coefficient decides.
func TestChannelPricePreferredCheapestExpressionRow(t *testing.T) {
	type rowCase struct {
		name       string
		candidate  channelInternalPrice
		previous   channelInternalPrice
		wantSwitch bool
	}
	exprRow := func(expr string, comparable float64, ok bool) channelInternalPrice {
		row := channelInternalPrice{quotaType: 4, inputUSD: 1, billingExpr: expr}
		if ok {
			row.inputUSD = comparable
			row.exprComparable = true
		}
		return row
	}
	cases := []rowCase{
		{
			name:       "cheaper expression replaces expensive incumbent",
			candidate:  exprRow(`tier("x", p * 0.14 + c * 0.84)`, 0.14, true),
			previous:   exprRow(`tier("x", p * 2 + c * 12)`, 2, true),
			wantSwitch: true,
		},
		{
			name:       "expensive expression does not replace cheap incumbent",
			candidate:  exprRow(`tier("x", p * 2 + c * 12)`, 2, true),
			previous:   exprRow(`tier("x", p * 0.14 + c * 0.84)`, 0.14, true),
			wantSwitch: false,
		},
		{
			name:       "equal expression keeps incumbent",
			candidate:  exprRow(`tier("x", p * 1 + c * 6)`, 1, true),
			previous:   exprRow(`tier("x", p * 1 + c * 6)`, 1, true),
			wantSwitch: false,
		},
		{
			name:       "non-comparable expression never replaces incumbent",
			candidate:  exprRow(`tier("720P", (duration) * 0.06)`, 1, false),
			previous:   exprRow(`tier("x", p * 2 + c * 12)`, 2, true),
			wantSwitch: false,
		},
		{
			name:       "absolute price still beats expression row",
			candidate:  channelInternalPrice{quotaType: 0, inputUSD: 6.6},
			previous:   exprRow(`tier("x", p * 0.14 + c * 0.84)`, 0.14, true),
			wantSwitch: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantSwitch, channelPricePreferred(tc.candidate, tc.previous))
		})
	}
}

// TestChannelPricePreferredRejectsIncomparableAmounts locks the P1 rule that
// inputUSD is only comparable inside one currency/unit/dimension/tier/region/
// deployment identity. Cross-unit bare amounts must never win a "lowest price"
// comparison, and the fallback must be deterministic so database row order
// cannot change the plaza result.
func TestChannelPricePreferredRejectsIncomparableAmounts(t *testing.T) {
	row := func(id int, quotaType int, usd float64, currency, region, deployment string) channelInternalPrice {
		return channelInternalPrice{
			channelID: id, quotaType: quotaType, inputUSD: usd,
			currency: currency, region: region, deploymentID: deployment,
		}
	}
	perToken := row(1, 0, 5, "USD", "", "")
	perCall := row(2, 1, 0.01, "USD", "", "")
	perSecond := row(3, 2, 0.001, "USD", "", "")
	perMinute := row(4, 3, 0.5, "USD", "", "")
	cnyToken := row(5, 0, 0.1, "CNY", "", "")
	beijing := row(6, 0, 9, "USD", "cn-beijing", "")
	singapore := row(7, 0, 1, "USD", "ap-southeast-1", "")

	tests := []struct {
		name      string
		candidate channelInternalPrice
		previous  channelInternalPrice
		want      bool
	}{
		{name: "per-call higher ID loses despite smaller amount", candidate: perCall, previous: perToken, want: false},
		{name: "per-token lower ID wins despite larger amount", candidate: perToken, previous: perCall, want: true},
		{name: "per-second lower ID wins", candidate: perSecond, previous: perMinute, want: true},
		{name: "per-minute higher ID loses", candidate: perMinute, previous: perSecond, want: false},
		// internal_pricing amounts are already USD-denominated after the FX
		// conversion; `currency` is only the upstream quote's source currency.
		// A cheaper CNY-sourced row must therefore win on the real amount.
		{name: "CNY-sourced cheaper amount wins", candidate: cnyToken, previous: perToken, want: true},
		{name: "CNY-sourced dearer amount loses", candidate: row(5, 0, 9, "CNY", "", ""), previous: perToken, want: false},
		{name: "cheaper quote from another region wins", candidate: singapore, previous: beijing, want: true},
		{name: "dearer quote from another region loses", candidate: beijing, previous: singapore, want: false},
		{name: "same dimension lower amount wins", candidate: row(8, 0, 2, "USD", "", ""), previous: perToken, want: true},
		{name: "same dimension higher amount loses", candidate: row(9, 0, 8, "USD", "", ""), previous: perToken, want: false},
		{name: "incomparable rows fall back to lower channel ID", candidate: row(0, 4, 1, "USD", "", ""), previous: row(1, 4, 1, "USD", "", ""), want: true},
		{name: "incomparable rows keep lower channel ID incumbent", candidate: perCall, previous: row(1, 0, 1, "USD", "", ""), want: false},
		{name: "zero amount is not a comparable price", candidate: row(2, 0, 0, "USD", "", ""), previous: perToken, want: false},
		// Cross-unit decisions use the fixed unit rank, never the channel ID:
		// a per-call row must lose to a per-token incumbent even when its ID is
		// lower and its raw number is smaller.
		{name: "lower-ID per-call candidate loses to per-token incumbent", candidate: row(0, 1, 99, "USD", "", ""), previous: perToken, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, channelPricePreferred(tc.candidate, tc.previous))
		})
	}
}

// TestLoadChannelInternalPricesKeepsIncomparableRowsStable exercises the full
// DB-backed path with randomized row order. The cheapest raw float across
// DIFFERENT units (per-call $0.01, per-second $0.001) must not become the
// plaza's "lowest price". The CNY-sourced per-token row is a different case:
// its amount is already USD after the FX conversion, so it legitimately wins
// on price (0.1 < 5) and the chosen unit stays per-token.
func TestLoadChannelInternalPricesKeepsIncomparableRowsStable(t *testing.T) {
	setupChannelModelPricingDB(t)

	internal := func(mode string, field string, usd float64) string {
		pricing := ChannelInternalPricing{Mode: mode, Source: "test"}
		amount := MoneyFromFloatPtr(&usd)
		switch field {
		case "input":
			pricing.InputUSDPerMillion = amount
			pricing.OutputUSDPerMillion = amount
		case "call":
			pricing.PerCallUSD = amount
		case "second":
			pricing.PerSecondUSD = amount
		default:
			t.Fatalf("unsupported field %q", field)
		}
		encoded, err := common.Marshal(pricing)
		require.NoError(t, err)
		return string(encoded)
	}

	records := []ChannelOfficialPricingRecord{
		{ChannelId: 11, Provider: "test", ModelName: "mixed", Currency: "USD", InternalPricing: internal(ChannelPricingModePerMillionTokens, "input", 5), Source: "test"},
		{ChannelId: 12, Provider: "test", ModelName: "mixed", Currency: "USD", InternalPricing: internal(ChannelPricingModePerCall, "call", 0.01), Source: "test"},
		{ChannelId: 13, Provider: "test", ModelName: "mixed", Currency: "USD", InternalPricing: internal(ChannelPricingModePerSecond, "second", 0.001), Source: "test"},
		{ChannelId: 14, Provider: "test", ModelName: "mixed", Currency: "CNY", InternalPricing: internal(ChannelPricingModePerMillionTokens, "input", 0.1), Source: "test"},
	}
	abilities := []AbilityWithChannel{
		{Ability: Ability{ChannelId: 11, Model: "mixed", Enabled: true}, ChannelName: "token", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 12, Model: "mixed", Enabled: true}, ChannelName: "call", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 13, Model: "mixed", Enabled: true}, ChannelName: "second", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 14, Model: "mixed", Enabled: true}, ChannelName: "cny", ChannelStatus: common.ChannelStatusEnabled},
	}

	orders := [][]ChannelOfficialPricingRecord{
		records,
		{records[3], records[2], records[1], records[0]},
		{records[2], records[0], records[3], records[1]},
	}
	for _, order := range orders {
		require.NoError(t, DB.Exec("DELETE FROM channel_model_pricing").Error)
		_, err := UpsertChannelOfficialPricing(order)
		require.NoError(t, err)
		InvalidatePricingCache()

		best, _, byChannelID, _ := loadChannelInternalPrices(abilities)
		// Channels are isolated: every channel keeps its own amount.
		require.InDelta(t, 0.1, byChannelID["mixed"][14].inputUSD, 1e-9)
		require.InDelta(t, 5, byChannelID["mixed"][11].inputUSD, 1e-9)
		// The compatibility representative is the lowest channel ID, never the
		// cheapest amount: cross-channel prices are not comparable.
		require.Equal(t, 11, best["mixed"].channelID, "representative must be chosen by channel ID")
		require.Equal(t, 0, best["mixed"].quotaType)
	}
}

// TestLoadChannelInternalPricesPreservesRegionDeploymentIdentity verifies that
// two rows for the same channel ID but different upstream identities are not
// folded into one display entry.
func TestLoadChannelInternalPricesPreservesRegionDeploymentIdentity(t *testing.T) {
	setupChannelModelPricingDB(t)

	encoded, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(float64Ptr(1)),
		OutputUSDPerMillion: MoneyFromFloatPtr(float64Ptr(4)),
		Source:              "test",
	})
	require.NoError(t, err)
	internal := string(encoded)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		{ChannelId: 21, Provider: "test", Region: "cn-beijing", ModelName: "regional", Currency: "USD", InternalPricing: internal, Source: "test"},
		{ChannelId: 21, Provider: "test", Region: "ap-southeast-1", DeploymentId: "d2", ModelName: "regional", Currency: "USD", InternalPricing: internal, Source: "test"},
	})
	require.NoError(t, err)
	InvalidatePricingCache()

	_, _, _, byIdentity := loadChannelInternalPrices([]AbilityWithChannel{
		{Ability: Ability{ChannelId: 21, Model: "regional", Enabled: true}, ChannelName: "region-channel", ChannelStatus: common.ChannelStatusEnabled},
	})
	require.Len(t, byIdentity["regional"], 2, "same channel ID with two upstream identities must stay distinct")

	entries := buildChannelPricesByIdentity(byIdentity["regional"])
	var regions []string
	for _, entry := range entries {
		require.Equal(t, 21, entry.ChannelID)
		regions = append(regions, entry.Region)
		require.NotEmpty(t, entry.ComparisonScope, "display must expose the price comparison scope")
	}
	assert.ElementsMatch(t, []string{"cn-beijing", "ap-southeast-1"}, regions)
}

func TestApplyChannelPriceDisplayCarriesComparisonScope(t *testing.T) {
	pricing := Pricing{}
	applied := applyChannelPriceDisplay(&pricing, PricingChannelPrice{
		QuotaType:       0,
		ModelRatio:      0.1,
		CompletionRatio: 1,
		ComparisonScope: "USD per_1m_token",
	})
	require.True(t, applied)
	require.Equal(t, "USD per_1m_token", pricing.PriceComparisonScope,
		"plaza must know which dimension its lowest comparable price belongs to")
}

func TestLoadChannelInternalPricesIgnoresMalformedAndDisabledRows(t *testing.T) {
	setupChannelModelPricingDB(t)

	// 构造 1 个启用渠道 + 1 个禁用渠道，各带一条价格行。
	enabledRatio, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(float64Ptr(10)),
		OutputUSDPerMillion: MoneyFromFloatPtr(float64Ptr(50)),
	})
	require.NoError(t, err)

	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		{ChannelId: 101, Provider: "uterroute", ModelName: "enabled-m", Currency: "USD",
			InternalPricing: string(enabledRatio), Source: "uterroute-official"},
		{ChannelId: 102, Provider: "uterroute", ModelName: "disabled-m", Currency: "USD",
			InternalPricing: string(enabledRatio), Source: "uterroute-official"},
	})
	require.NoError(t, err)
	InvalidatePricingCache()

	abilities := []AbilityWithChannel{
		{Ability: Ability{ChannelId: 101, Model: "enabled-m", Enabled: true}, ChannelName: "启用渠道", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 102, Model: "disabled-m", Enabled: true}, ChannelName: "禁用渠道", ChannelStatus: 0},
	}
	best, byChannel, _, _ := loadChannelInternalPrices(abilities)
	require.Contains(t, best, "enabled-m", "enabled channel price must load")
	require.NotContains(t, best, "disabled-m", "disabled channel must not contribute a price")
	require.Contains(t, byChannel, "enabled-m")
	require.NotContains(t, byChannel, "disabled-m")
}

// TestChannelPricesStayIsolatedPerChannel locks the 2026-12-02 product rule:
// "官方价全局唯一，渠道价跟着渠道走，不同渠道的渠道价各自独立，不可比较".
//
// MiniMax-M2.5 exists on two channels with different purchase prices and
// different rules:
//   - 优特-精选 (1402): $0.3150/M   (discount_plus 0.1 on its own basis)
//   - 优特-百炼 (1403): $0.2519/M   (official × 0.8)
//
// The plaza must render one card per channel and never collapse them into a
// single "lowest price". This test guards the read side: each channel keeps
// its OWN amount in byChannelID, and the compatibility `best` value is chosen
// by channel ID, never by which channel happens to be cheaper.
func TestChannelPricesStayIsolatedPerChannel(t *testing.T) {
	setupChannelModelPricingDB(t)

	million := func(input, output float64) string {
		encoded, err := common.Marshal(ChannelInternalPricing{
			Mode:                ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:  MoneyFromFloatPtr(&input),
			OutputUSDPerMillion: MoneyFromFloatPtr(&output),
			Source:              "test",
		})
		require.NoError(t, err)
		return string(encoded)
	}
	uterRoute := ChannelOfficialPricingRecord{
		ChannelId: 1402, Provider: "uterroute", ModelName: "MiniMax-M2.5",
		Currency: "USD", InternalPricing: million(0.315, 1.26), Source: "test",
	}
	bailian := ChannelOfficialPricingRecord{
		ChannelId: 1403, Provider: "alibaba-bailian", Region: "cn-beijing",
		ModelName: "MiniMax-M2.5", Currency: "CNY",
		InternalPricing: million(0.2519, 1.0075), Source: "test",
	}
	abilities := []AbilityWithChannel{
		{Ability: Ability{ChannelId: 1402, Model: "MiniMax-M2.5", Enabled: true}, ChannelName: "优特-精选", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 1403, Model: "MiniMax-M2.5", Enabled: true}, ChannelName: "优特-百炼", ChannelStatus: common.ChannelStatusEnabled},
	}

	for _, order := range [][]ChannelOfficialPricingRecord{
		{uterRoute, bailian},
		{bailian, uterRoute},
	} {
		require.NoError(t, DB.Exec("DELETE FROM channel_model_pricing").Error)
		_, err := UpsertChannelOfficialPricing(order)
		require.NoError(t, err)
		InvalidatePricingCache()

		best, _, byChannelID, _ := loadChannelInternalPrices(abilities)
		perChannel := byChannelID["MiniMax-M2.5"]
		require.Len(t, perChannel, 2, "each channel must keep its own row")
		require.InDelta(t, 0.315, perChannel[1402].inputUSD, 1e-9,
			"优特-精选 must keep its own sale price")
		require.InDelta(t, 0.2519, perChannel[1403].inputUSD, 1e-9,
			"优特-百炼 must keep its own sale price, never overwritten by another channel")

		// Compatibility default: deterministic by channel ID, NOT "cheapest".
		require.Equal(t, 1402, best["MiniMax-M2.5"].channelID,
			"the representative row must be chosen by channel ID, never by price")
	}
}

// TestBestChannelPreferredNeverComparesAcrossChannels locks that the
// compatibility representative ignores the amount entirely when the two rows
// belong to different channels, and still prefers the cheapest tier inside one
// channel.
func TestBestChannelPreferredNeverComparesAcrossChannels(t *testing.T) {
	cheapOtherChannel := channelInternalPrice{channelID: 9, quotaType: 0, inputUSD: 0.01}
	dearIncumbent := channelInternalPrice{channelID: 2, quotaType: 0, inputUSD: 99}
	require.False(t, bestChannelPreferred(cheapOtherChannel, dearIncumbent),
		"a cheaper amount on another channel must not win: channels are not comparable")

	sameChannelHighTier := channelInternalPrice{channelID: 2, quotaType: 0, inputUSD: 5}
	sameChannelLowTier := channelInternalPrice{channelID: 2, quotaType: 0, inputUSD: 1}
	require.True(t, bestChannelPreferred(sameChannelLowTier, sameChannelHighTier),
		"inside one channel the cheapest tier still represents the row")
}

// TestChannelPriceChoiceIsIndependentOfDatabaseRowOrder 是审计报告第七节
// 点名要求的随机化回归：同一模型在 1380(优特-精选)/1381(优特-百炼)/GPT-Pro
// 同时存在时，反复打乱数据库行顺序，逐渠道价格与展示代表行必须完全一致。
// 任一顺序下结果漂移都说明渠道选择仍在依赖数据库遍历顺序。
func TestChannelPriceChoiceIsIndependentOfDatabaseRowOrder(t *testing.T) {
	setupChannelModelPricingDB(t)

	million := func(input float64) string {
		output := input * 4
		encoded, err := common.Marshal(ChannelInternalPricing{
			Mode:                ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:  MoneyFromFloatPtr(&input),
			OutputUSDPerMillion: MoneyFromFloatPtr(&output),
			Source:              "test",
		})
		require.NoError(t, err)
		return string(encoded)
	}
	const modelName = "mixed"
	records := []ChannelOfficialPricingRecord{
		{ChannelId: 1380, Provider: "test", ModelName: modelName, Currency: "USD", InternalPricing: million(0.243), Source: "test"},
		{ChannelId: 1381, Provider: "test", ModelName: modelName, Currency: "USD", InternalPricing: million(0.216), Source: "test"},
		{ChannelId: 2201, Provider: "test", ModelName: modelName, Currency: "USD", InternalPricing: million(1.5), Source: "test"},
	}
	abilities := []AbilityWithChannel{
		{Ability: Ability{ChannelId: 1380, Model: modelName, Enabled: true}, ChannelName: "uter-prime", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 1381, Model: modelName, Enabled: true}, ChannelName: "uter-bailian", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 2201, Model: modelName, Enabled: true}, ChannelName: "gpt-pro", ChannelStatus: common.ChannelStatusEnabled},
	}
	type snapshot struct {
		bestID int
		prices map[int]float64
	}
	read := func() snapshot {
		best, _, byChannelID, _ := loadChannelInternalPrices(abilities)
		prices := make(map[int]float64, len(byChannelID[modelName]))
		for id, row := range byChannelID[modelName] {
			prices[id] = row.inputUSD
		}
		return snapshot{bestID: best[modelName].channelID, prices: prices}
	}
	var want snapshot
	for iteration := 0; iteration < 12; iteration++ {
		order := append([]ChannelOfficialPricingRecord(nil), records...)
		rand.New(rand.NewSource(int64(iteration))).Shuffle(len(order), func(i, j int) {
			order[i], order[j] = order[j], order[i]
		})
		require.NoError(t, DB.Exec("DELETE FROM channel_model_pricing").Error)
		_, err := UpsertChannelOfficialPricing(order)
		require.NoError(t, err)
		InvalidatePricingCache()

		got := read()
		if iteration == 0 {
			want = got
		}
		assert.Equal(t, want, got, "database row order must not change channel selection")
	}
	// 代表行按 channel ID 确定性选出，绝不因为 1381/2201 价格更低而切换。
	assert.Equal(t, 1380, want.bestID)
	assert.InDelta(t, 0.243, want.prices[1380], 1e-9)
	assert.InDelta(t, 0.216, want.prices[1381], 1e-9)
	assert.InDelta(t, 1.5, want.prices[2201], 1e-9)
}

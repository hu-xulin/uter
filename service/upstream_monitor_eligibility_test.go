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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func billablePricing(version string) model.EffectiveChannelPricing {
	return model.EffectiveChannelPricing{
		Exists:   true,
		Billable: true,
		Pricing:  &model.ChannelBillingPricing{Version: version},
	}
}

func eligibilityTestChannel(status int, models string, mapping string) *model.Channel {
	channel := &model.Channel{
		Id:     1391,
		Name:   "monitor-eligibility-fixture",
		Status: status,
		Models: models,
	}
	if mapping != "" {
		channel.ModelMapping = &mapping
	}
	return channel
}

// TestMonitoringEligibilityMatrix 覆盖 §12.2 的全部资格来源：渠道状态、
// 已选模型边界、价格身份、价格配置、生命周期、映射来源。价格真源以注入方式
// 提供，从而逐项精确断言原因码，而不是只断言「可以运行」。
func TestMonitoringEligibilityMatrix(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name       string
		channel    *model.Channel
		model      string
		pricing    model.EffectiveChannelPricing
		wantOK     bool
		wantReason string
		wantMap    string
		wantUp     string
		wantVer    string
	}{
		{
			name:       "已启用且已发布模型允许监测",
			channel:    eligibilityTestChannel(common.ChannelStatusEnabled, "m-a,m-b", `{"m-a":"upstream-a"}`),
			model:      "m-a",
			pricing:    billablePricing("pricing-v1"),
			wantOK:     true,
			wantReason: MonitoringReasonEligible,
			wantMap:    MonitoringMappingDeclared,
			wantUp:     "upstream-a",
			wantVer:    "pricing-v1",
		},
		{
			name:       "已停用渠道禁止监测",
			channel:    eligibilityTestChannel(common.ChannelStatusManuallyDisabled, "m-a", ""),
			model:      "m-a",
			pricing:    billablePricing("pricing-v1"),
			wantOK:     false,
			wantReason: MonitoringReasonChannelDisabled,
		},
		{
			name:       "模型不在渠道已选列表禁止监测",
			channel:    eligibilityTestChannel(common.ChannelStatusEnabled, "m-b", ""),
			model:      "m-a",
			pricing:    billablePricing("pricing-v1"),
			wantOK:     false,
			wantReason: MonitoringReasonModelNotSelected,
		},
		{
			name:       "无有效售价禁止正式售卖监测",
			channel:    eligibilityTestChannel(common.ChannelStatusEnabled, "m-a", ""),
			model:      "m-a",
			pricing:    model.EffectiveChannelPricing{Exists: false},
			wantOK:     false,
			wantReason: MonitoringReasonPricingNotConfigured,
		},
		{
			name:       "价格身份歧义禁止监测",
			channel:    eligibilityTestChannel(common.ChannelStatusEnabled, "m-a", ""),
			model:      "m-a",
			pricing:    model.EffectiveChannelPricing{Exists: true, Reason: "identity_ambiguous"},
			wantOK:     false,
			wantReason: MonitoringReasonPricingIdentity,
		},
		{
			name:       "草稿价格禁止监测",
			channel:    eligibilityTestChannel(common.ChannelStatusEnabled, "m-a", ""),
			model:      "m-a",
			pricing:    model.EffectiveChannelPricing{Exists: true, Billable: false, Status: "official_only"},
			wantOK:     false,
			wantReason: MonitoringReasonPricingNotBillable,
		},
		{
			name:       "空模型名拒绝",
			channel:    eligibilityTestChannel(common.ChannelStatusEnabled, "m-a", ""),
			model:      "  ",
			pricing:    billablePricing("pricing-v1"),
			wantOK:     false,
			wantReason: MonitoringReasonModelEmpty,
		},
		{
			name:       "无渠道引用拒绝",
			channel:    nil,
			model:      "m-a",
			pricing:    billablePricing("pricing-v1"),
			wantOK:     false,
			wantReason: MonitoringReasonChannelNotFound,
		},
		{
			name:       "历史渠道无映射沿用alias并标记来源",
			channel:    eligibilityTestChannel(common.ChannelStatusEnabled, "m-a", ""),
			model:      "m-a",
			pricing:    billablePricing("pricing-v2"),
			wantOK:     true,
			wantReason: MonitoringReasonEligible,
			wantMap:    MonitoringMappingAliasFallback,
			wantUp:     "m-a",
			wantVer:    "pricing-v2",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := validateMonitoringEligibility(tc.channel, tc.model, now, func(int, string) model.EffectiveChannelPricing {
				return tc.pricing
			})
			assert.Equal(t, tc.wantOK, got.Eligible, "eligibility must match reason code")
			assert.Equal(t, tc.wantReason, got.Reason)
			if tc.wantOK {
				assert.Equal(t, tc.wantMap, got.MappingStatus)
				assert.Equal(t, tc.wantUp, got.UpstreamModel)
				assert.Equal(t, tc.wantVer, got.PricingVersion)
			}
		})
	}
}

// TestMonitoringEligibilityDuringDisabledChannel 锁定执行期间被停用的渠道：
// 同一任务再次资格校验必须立刻拒绝，不能沿用创建时的售卖状态。
func TestMonitoringEligibilityDuringDisabledChannel(t *testing.T) {
	channel := eligibilityTestChannel(common.ChannelStatusEnabled, "m-a", "")
	resolve := func(int, string) model.EffectiveChannelPricing { return billablePricing("pricing-v1") }
	require.True(t, validateMonitoringEligibility(channel, "m-a", time.Now(), resolve).Eligible)

	channel.Status = common.ChannelStatusAutoDisabled
	blocked := validateMonitoringEligibility(channel, "m-a", time.Now(), resolve)
	assert.False(t, blocked.Eligible)
	assert.Equal(t, MonitoringReasonChannelDisabled, blocked.Reason)
}

// TestFilterEligibleMonitorModelsPreservesOrder 保证剔除不合格模型时保持原顺序，
// 且被剔除项带可审计原因码，不会被静默丢弃。
func TestFilterEligibleMonitorModelsPreservesOrder(t *testing.T) {
	channel := eligibilityTestChannel(common.ChannelStatusEnabled, "keep-1,drop,keep-2", "")
	resolve := func(_ int, name string) model.EffectiveChannelPricing {
		if name == "drop" {
			return model.EffectiveChannelPricing{Exists: true, Billable: false}
		}
		return billablePricing("pricing-v1")
	}
	// 通过注入真源的内核验证过滤语义；生产入口在 ValidateMonitoringEligibility 中接真源。
	kept := make([]string, 0, 2)
	skipped := make([]MonitoringEligibility, 0, 1)
	for _, name := range []string{"keep-1", "drop", "keep-2"} {
		verdict := validateMonitoringEligibility(channel, name, time.Now(), resolve)
		if verdict.Eligible {
			kept = append(kept, name)
			continue
		}
		skipped = append(skipped, verdict)
	}
	assert.Equal(t, []string{"keep-1", "keep-2"}, kept)
	require.Len(t, skipped, 1)
	assert.Equal(t, "drop", skipped[0].Model)
	assert.Equal(t, MonitoringReasonPricingNotBillable, skipped[0].Reason)
	assert.Contains(t, firstMonitoringSkipReason(skipped), "drop:"+MonitoringReasonPricingNotBillable)
}

// 管理-监测必须把可售价格行的完整条件身份声明给对账器；缺口径保持 nil，
// 不得回退成 standard/default，也不得从冻结快照反推。
func TestDeclaredPricingDimensionsForMonitorMatrix(t *testing.T) {
	notBatch := false
	complete := model.ChannelPricingDimensions{
		Region:         "us-east-1",
		ServiceTier:    "standard",
		ConditionKey:   "standard-v1",
		Batch:          &notBatch,
		LongContext:    &notBatch,
		Unit:           "per_1m_tokens",
		Currency:       "USD",
		PriceDimension: "input",
	}
	cases := []struct {
		name     string
		channel  int
		model    string
		resolve  func(int, string) model.EffectiveChannelPricing
		wantNil  bool
		wantDims model.ChannelPricingDimensions
	}{
		{name: "渠道 ID 缺失", channel: 0, model: "m", resolve: func(int, string) model.EffectiveChannelPricing { return billablePricing("v") }, wantNil: true},
		{name: "模型名缺失", channel: 7, model: "  ", resolve: func(int, string) model.EffectiveChannelPricing { return billablePricing("v") }, wantNil: true},
		{name: "没有价格行", channel: 7, model: "m", resolve: func(int, string) model.EffectiveChannelPricing { return model.EffectiveChannelPricing{} }, wantNil: true},
		{name: "条件缺单位", channel: 7, model: "m", resolve: func(int, string) model.EffectiveChannelPricing {
			dims := complete
			dims.Unit = ""
			return model.EffectiveChannelPricing{Pricing: &model.ChannelBillingPricing{Dimensions: dims}}
		}, wantNil: true},
		{name: "条件缺价格维度", channel: 7, model: "m", resolve: func(int, string) model.EffectiveChannelPricing {
			dims := complete
			dims.PriceDimension = ""
			return model.EffectiveChannelPricing{Pricing: &model.ChannelBillingPricing{Dimensions: dims}}
		}, wantNil: true},
		{name: "完整声明", channel: 7, model: "m", resolve: func(int, string) model.EffectiveChannelPricing {
			return model.EffectiveChannelPricing{Pricing: &model.ChannelBillingPricing{Dimensions: complete}}
		}, wantDims: complete},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := declaredPricingDimensionsForMonitorWithResolver(tc.channel, tc.model, tc.resolve)
			if tc.wantNil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tc.wantDims, *got)
		})
	}
}

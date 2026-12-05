package service

import (
	"encoding/json"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/types"
	"gorm.io/gorm"
)

func structPriceData(c5m, c1h, c12h float64) types.PriceData {
	return types.PriceData{CacheCreation5mRatio: c5m, CacheCreation1hRatio: c1h, CacheCreation12hRatio: c12h}
}

func TestCompleteFrozenCacheWriteRatios(t *testing.T) {
	cases := []struct {
		name     string
		contract string
		info     *relaycommon.RelayInfo
		want     map[string]float64
		absent   []string
	}{
		{
			name:     "ratio contract missing all split ratios gets backfilled",
			contract: `{"mode":"per_1m_token","model_ratio":0.3,"cache_creation_ratio":1.25}`,
			info:     &relaycommon.RelayInfo{PriceData: structPriceData(1.25, 2.5, 5)},
			want:     map[string]float64{"cache_creation_ratio_5m": 1.25, "cache_creation_ratio_1h": 2.5, "cache_creation_ratio_12h": 5},
		},
		{
			name:     "existing operator value is never overwritten",
			contract: `{"mode":"per_1m_token","cache_creation_ratio_5m":9.9}`,
			info:     &relaycommon.RelayInfo{PriceData: structPriceData(1.25, 2.5, 5)},
			want:     map[string]float64{"cache_creation_ratio_5m": 9.9, "cache_creation_ratio_1h": 2.5, "cache_creation_ratio_12h": 5},
		},
		{
			name:     "expression contract untouched",
			contract: `{"billing_expr":"tier(\"base\", p * 1)","model_ratio":0.3}`,
			info:     &relaycommon.RelayInfo{PriceData: structPriceData(1.25, 2.5, 5)},
			want:     map[string]float64{},
			absent:   []string{"cache_creation_ratio_5m", "cache_creation_ratio_1h", "cache_creation_ratio_12h"},
		},
		{
			name:     "non-positive derived ratios are not frozen",
			contract: `{"mode":"per_1m_token","model_ratio":0.3}`,
			info:     &relaycommon.RelayInfo{PriceData: structPriceData(0, 0, 0)},
			want:     map[string]float64{},
			absent:   []string{"cache_creation_ratio_5m", "cache_creation_ratio_1h", "cache_creation_ratio_12h"},
		},
		{
			name:     "nil info leaves contract unchanged",
			contract: `{"mode":"per_1m_token","model_ratio":0.3}`,
			info:     nil,
			want:     map[string]float64{},
			absent:   []string{"cache_creation_ratio_5m", "cache_creation_ratio_1h", "cache_creation_ratio_12h"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := completeFrozenCacheWriteRatios(tc.contract, tc.info)
			fields := map[string]json.RawMessage{}
			require.NoError(t, json.Unmarshal([]byte(got), &fields))
			for key, want := range tc.want {
				value, ok := fields[key]
				require.True(t, ok, "missing %s", key)
				var number float64
				require.NoError(t, json.Unmarshal(value, &number))
				assert.Equal(t, want, number, "%s", key)
			}
			for _, key := range tc.absent {
				_, ok := fields[key]
				assert.False(t, ok, "%s must be absent", key)
			}
		})
	}
}

func TestCompleteFrozenCacheWriteRatiosReplayContract(t *testing.T) {
	info := &relaycommon.RelayInfo{PriceData: structPriceData(1.25, 2.5, 5)}
	frozen := completeFrozenCacheWriteRatios(`{"mode":"per_1m_token","model_ratio":0.3,"completion_ratio":5,"cache_ratio":0.1,"cache_creation_ratio":1.25}`, info)
	pricing, err := decodeFrozenRatioPricingContract(frozen)
	require.NoError(t, err)
	require.NotNil(t, pricing.CacheCreationRatio5m)
	require.NotNil(t, pricing.CacheCreationRatio1h)
	require.NotNil(t, pricing.CacheCreationRatio12h)
	assert.Equal(t, 1.25, *pricing.CacheCreationRatio5m)
	assert.Equal(t, 2.5, *pricing.CacheCreationRatio1h)
	assert.Equal(t, 5.0, *pricing.CacheCreationRatio12h)
}

func TestRecordBillingPriceSnapshotFreezesCacheWriteRatios(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}, &model.BillingFinancialLedger{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	info := &relaycommon.RelayInfo{
		RequestId:                  "req-cache-ratio-backfill",
		OriginModelName:            "claude-sonnet-5",
		ChannelPricingApplied:      true,
		ChannelPricingMode:         model.ChannelPricingModePerMillionTokens,
		ChannelPricingContractJSON: `{"mode":"per_1m_token","model_ratio":0.3,"completion_ratio":5,"cache_ratio":0.1,"cache_creation_ratio":1.25}`,
		FinalPreConsumedQuota:      18,
		SettledQuota:               17,
		SettlementRecorded:         true,
		BillingUsageBreakdown:      map[string]any{"prompt_tokens": 2, "completion_tokens": 3, "cache_creation_5m_tokens": 31, "cache_read_tokens": 3},
		BillingUsageSemantic:       model.UsageSemanticAnthropic,
	}
	info.ChannelMeta = &relaycommon.ChannelMeta{ChannelId: 1442}
	info.PriceData = structPriceData(1.25, 2.5, 5)

	RecordBillingPriceSnapshot(info, nil)

	got, err := model.GetBillingPriceSnapshot("req-cache-ratio-backfill", "", "claude-sonnet-5")
	require.NoError(t, err)
	assert.Contains(t, got.PriceContract, `"cache_creation_ratio_5m":1.25`)
	assert.Contains(t, got.PriceContract, `"cache_creation_ratio_1h":2.5`)
	assert.Contains(t, got.PriceContract, `"cache_creation_ratio_12h":5`)
	assert.NotEmpty(t, got.PriceContractHash)
}

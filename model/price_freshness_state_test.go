package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestResolvePriceFreshnessMatrix 覆盖验证状态 × 是否存在历史可信版本，
// 锁定 §9.2 三分状态的唯一判定：只有 VERIFIED 是 CURRENT_VERIFIED；
// 过期数据只有在真的存在 last-known-good 时才允许 LAST_KNOWN_GOOD。
func TestResolvePriceFreshnessMatrix(t *testing.T) {
	cases := []struct {
		name      string
		status    PriceVerificationStatus
		knownGood bool
		want      PriceFreshnessState
	}{
		{"新鲜已验证", PriceVerificationVerified, false, PriceFreshnessCurrentVerified},
		{"新鲜已验证且有历史", PriceVerificationVerified, true, PriceFreshnessCurrentVerified},
		{"过期且有历史可信版本", PriceVerificationStale, true, PriceFreshnessLastKnownGood},
		{"过期且无历史版本", PriceVerificationStale, false, PriceFreshnessStale},
		{"需人工复核永不兜底", PriceVerificationNeedsReview, true, PriceFreshnessStale},
		{"证据不足永不兜底", PriceVerificationUnverifiedValue, true, PriceFreshnessStale},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ResolvePriceFreshness(tc.status, tc.knownGood))
		})
	}
}

func TestPriceFreshnessCapabilities(t *testing.T) {
	assert.True(t, PriceFreshnessCurrentVerified.CanPublish())
	assert.False(t, PriceFreshnessLastKnownGood.CanPublish(), "历史可信版本不得作为当前价发布")
	assert.False(t, PriceFreshnessStale.CanPublish())

	assert.True(t, PriceFreshnessCurrentVerified.CanSettle())
	assert.True(t, PriceFreshnessLastKnownGood.CanSettle(), "方案 §9.2 允许按既有安全策略用最后已知正确版本兜底")
	assert.False(t, PriceFreshnessStale.CanSettle())
}

func TestParsePriceFreshnessStateFailsClosed(t *testing.T) {
	assert.Equal(t, PriceFreshnessCurrentVerified, ParsePriceFreshnessState("current_verified"))
	assert.Equal(t, PriceFreshnessLastKnownGood, ParsePriceFreshnessState(" LAST_KNOWN_GOOD "))
	assert.Equal(t, PriceFreshnessStale, ParsePriceFreshnessState("CURRENT"), "旧的 CURRENT 值不得被当成当前已验证")
	assert.Equal(t, PriceFreshnessStale, ParsePriceFreshnessState(""))
	assert.Equal(t, PriceFreshnessStale, ParsePriceFreshnessState("UNKNOWN"))
}

// TestOfficialSyncMarksLastKnownGoodAfterTTL 验证过期同步不会把历史可信版本
// 直接降成 STALE，也不会继续冒充 CURRENT_VERIFIED。
func TestOfficialSyncMarksLastKnownGoodAfterTTL(t *testing.T) {
	setupOfficialEvidenceDB(t)
	record := officialEvidenceRecord("official", "qwen-freshness", "qwen", 2)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	fresh := readOfficialEvidenceView(t, "qwen-freshness")
	assert.Equal(t, string(PriceFreshnessCurrentVerified), fresh.FreshnessState,
		"新鲜且已验证的同步必须是 CURRENT_VERIFIED")

	// 同一条记录在 TTL 之后再次同步同一价格：来源仍可信，但抓取时间已过期。
	expired := officialEvidenceRecord("official", "qwen-freshness", "qwen", 2)
	expired.FetchedAt = time.Now().Add(-2 * officialEvidenceFreshnessTTL).Unix()
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(expired.NormalizedPricing), &view))
	view.FetchedAt = expired.FetchedAt
	require.NoError(t, func() error {
		encoded, err := json.Marshal(&view)
		if err != nil {
			return err
		}
		expired.NormalizedPricing = string(encoded)
		return nil
	}())
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{expired})
	require.NoError(t, err)

	stale := readOfficialEvidenceView(t, "qwen-freshness")
	assert.Equal(t, string(PriceVerificationStale), stale.VerificationStatus)
	assert.Equal(t, string(PriceFreshnessLastKnownGood), stale.FreshnessState,
		"存在历史已验证版本时，过期快照必须降为 LAST_KNOWN_GOOD 而不是 STALE")
}

// TestOfficialSyncWithoutHistoryStaysStale 证明从未验证过的过期数据不能被
// 包装成 LAST_KNOWN_GOOD。
func TestOfficialSyncWithoutHistoryStaysStale(t *testing.T) {
	setupOfficialEvidenceDB(t)
	record := officialEvidenceRecord("official", "qwen-no-history", "qwen", 2)
	record.FetchedAt = time.Now().Add(-2 * officialEvidenceFreshnessTTL).Unix()
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(record.NormalizedPricing), &view))
	view.FetchedAt = record.FetchedAt
	require.NoError(t, func() error {
		encoded, err := json.Marshal(&view)
		if err != nil {
			return err
		}
		record.NormalizedPricing = string(encoded)
		return nil
	}())
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	stale := readOfficialEvidenceView(t, "qwen-no-history")
	assert.Equal(t, string(PriceVerificationStale), stale.VerificationStatus)
	assert.Equal(t, string(PriceFreshnessStale), stale.FreshnessState,
		"没有历史可信版本时只能是 STALE")
}

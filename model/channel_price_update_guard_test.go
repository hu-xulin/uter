package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func confirmedVerification() UpstreamAccountVerificationResult {
	return UpstreamAccountVerificationResult{
		Stage: UpstreamStagePriceConfirmed, IdentityTrusted: true,
		AccountID: "acct-a", HTTPStatus: 200,
	}
}

func baseCandidate(retrievedAt int64) ChannelPriceUpdateCandidate {
	return ChannelPriceUpdateCandidate{
		AccountFingerprint: "fp-a", UterModelKey: "model-a", UpstreamModelKey: "upstream-a",
		Dimension: "input", BillingUnit: "per_1m_token", ConditionKey: "standard",
		Amount: "6.00", Currency: "USD", EvidenceHash: "abc123",
		RetrievedAt: retrievedAt, PricingVersion: "v1",
	}
}

// 第 13.8.4 节：安全更新 15 场景矩阵。
func TestCanApplyChannelPriceUpdateMatrix(t *testing.T) {
	current := baseCandidate(1000)
	cases := []struct {
		name     string
		current  ChannelPriceUpdateCandidate
		incoming ChannelPriceUpdateCandidate
		wantErr  error
	}{
		{"1-新价格正常更新", current, baseCandidate(1100), nil},
		{"2-首次写入无当前记录", ChannelPriceUpdateCandidate{}, baseCandidate(1100), nil},
		{"3-账号身份变化拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.AccountFingerprint = "fp-b" }), ErrChannelAccountMismatch},
		{"4-模型映射变化拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.UterModelKey = "model-b" }), ErrChannelModelMismatch},
		{"5-计费维度变化拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.Dimension = "output" }), ErrChannelDimensionMismatch},
		{"6-计费单位变化拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.BillingUnit = "per_1k_token" }), ErrChannelBillingUnitMismatch},
		{"7-条件键变化拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.ConditionKey = "premium" }), ErrChannelDimensionMismatch},
		{"8-上游返回空价格拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.Amount = "" }), ErrChannelPriceMissing},
		{"9-非法金额拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.Amount = "abc" }), ErrChannelPriceInvalid},
		{"10-负金额拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.Amount = "-1" }), ErrChannelPriceInvalid},
		{"11-证据哈希缺失拒绝", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.EvidenceHash = "" }), ErrChannelPriceInvalid},
		{"12-旧任务晚于新任务返回拒绝", current, baseCandidate(900), ErrChannelPriceStale},
		{"13-相同时间允许幂等覆盖", current, baseCandidate(1000), nil},
		{"14-零金额是有效价格", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.Amount = "0" }), nil},
		{"15-上游模型变化不单独拒绝（仅Uter模型身份是硬约束）", current, mutateCandidate(baseCandidate(1100), func(c *ChannelPriceUpdateCandidate) { c.UpstreamModelKey = "upstream-b" }), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CanApplyChannelPriceUpdate(tc.current, tc.incoming)
			if tc.wantErr == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}

func mutateCandidate(c ChannelPriceUpdateCandidate, fn func(*ChannelPriceUpdateCandidate)) ChannelPriceUpdateCandidate {
	fn(&c)
	return c
}

// 第 13.8.2 节：失败时安全降级动作矩阵。
func TestDecideChannelPriceUpdateMatrix(t *testing.T) {
	cases := []struct {
		name    string
		outcome UpstreamFetchOutcome
		verify  UpstreamAccountVerificationResult
		hasOld  bool
		delta   string
		want    ChannelPriceUpdateAction
	}{
		{"新价格成功且证据有效", UpstreamFetchOK, confirmedVerification(), false, "1.1", ChannelPriceActionPublish},
		{"上游请求失败有历史价格", UpstreamFetchTimeout, confirmedVerification(), true, "", ChannelPriceActionKeepStale},
		{"上游请求失败无历史价格", UpstreamFetchTimeout, confirmedVerification(), false, "", ChannelPriceActionReject},
		{"上游返回空数据", UpstreamFetchErrorObject, confirmedVerification(), true, "", ChannelPriceActionKeepStale},
		{"认证失败有历史价格", UpstreamFetchUnauthorized, confirmedVerification(), true, "", ChannelPriceActionKeepStale},
		{"权限不足无历史价格", UpstreamFetchForbidden, confirmedVerification(), false, "", ChannelPriceActionReject},
		{"限流有历史价格", UpstreamFetchRateLimited, confirmedVerification(), true, "", ChannelPriceActionKeepStale},
		{"身份未确认有历史价格", UpstreamFetchOK, UpstreamAccountVerificationResult{Stage: UpstreamStagePriceAccessible, IdentityTrusted: true}, true, "", ChannelPriceActionKeepStale},
		{"身份不可信无历史价格", UpstreamFetchOK, UpstreamAccountVerificationResult{Stage: UpstreamStagePriceConfirmed, IdentityTrusted: false}, false, "", ChannelPriceActionReject},
		{"新价格大幅上涨", UpstreamFetchOK, confirmedVerification(), false, "2.5", ChannelPriceActionReview},
		{"新价格大幅下降", UpstreamFetchOK, confirmedVerification(), false, "0.3", ChannelPriceActionReview},
		{"小幅波动正常发布", UpstreamFetchOK, confirmedVerification(), false, "1.2", ChannelPriceActionPublish},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DecideChannelPriceUpdate(tc.outcome, tc.verify, tc.hasOld, tc.delta)
			require.Equal(t, tc.want, got)
			if got != ChannelPriceActionPublish && got != ChannelPriceActionReview {
				require.Equal(t, PriceVerificationUnverifiedValue, ToPriceVerificationStatus(ChannelPriceStatusUnavailable))
			}
		})
	}
}

// 第 13.8.1 节：状态映射到既有状态机，禁止第二套状态体系。
func TestChannelPriceStatusMapping(t *testing.T) {
	cases := []struct {
		status ChannelPriceStatus
		want   PriceVerificationStatus
	}{
		{ChannelPriceStatusVerified, PriceVerificationVerified},
		{ChannelPriceStatusStale, PriceVerificationStale},
		{ChannelPriceStatusNeedsReview, PriceVerificationNeedsReview},
		{ChannelPriceStatusUnavailable, PriceVerificationUnverifiedValue},
		{ChannelPriceStatusInvalid, PriceVerificationUnverifiedValue},
		{ChannelPriceStatusIdentityMismatch, PriceVerificationUnverifiedValue},
		{ChannelPriceStatusDimensionMismatch, PriceVerificationUnverifiedValue},
		{ChannelPriceStatusNotConfigured, PriceVerificationUnverifiedValue},
	}
	for _, tc := range cases {
		t.Run(string(tc.status), func(t *testing.T) {
			require.Equal(t, tc.want, ToPriceVerificationStatus(tc.status))
		})
	}
}

// 第 13.10.2 节：幂等键必须完整表达价格身份，不能只用模型名。
func TestChannelPriceSyncIdentityCompleteness(t *testing.T) {
	base := ChannelPriceSyncIdentity{
		ChannelID: 100, AccountIdentity: "fp-a", UpstreamModel: "m1",
		Dimension: "input", ConditionKey: "standard", BillingUnit: "per_1m_token",
	}
	cases := []struct {
		name   string
		mutate func(ChannelPriceSyncIdentity) ChannelPriceSyncIdentity
	}{
		{"账号不同键不同", func(id ChannelPriceSyncIdentity) ChannelPriceSyncIdentity { id.AccountIdentity = "fp-b"; return id }},
		{"维度不同键不同", func(id ChannelPriceSyncIdentity) ChannelPriceSyncIdentity { id.Dimension = "output"; return id }},
		{"条件不同键不同", func(id ChannelPriceSyncIdentity) ChannelPriceSyncIdentity { id.ConditionKey = "premium"; return id }},
		{"单位不同键不同", func(id ChannelPriceSyncIdentity) ChannelPriceSyncIdentity { id.BillingUnit = "per_1k_token"; return id }},
		{"渠道不同键不同", func(id ChannelPriceSyncIdentity) ChannelPriceSyncIdentity { id.ChannelID = 200; return id }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NotEqual(t, base.Key(), tc.mutate(base).Key())
		})
	}
	require.Equal(t, base.Key(), base.Key(), "相同身份键必须稳定")
}

// 第 13.11 节：价格类型身份隔离与证据缓存键隔离。
func TestPriceKindEvidenceIsolation(t *testing.T) {
	identity := "100\x00fp-a\x00m1\x00input"
	keys := map[ChannelPriceKind]string{
		PriceKindOfficial: EvidenceCacheKey(PriceKindOfficial, identity),
		PriceKindChannel:  EvidenceCacheKey(PriceKindChannel, identity),
		PriceKindUterB2B:  EvidenceCacheKey(PriceKindUterB2B, identity),
		PriceKindUterB2C:  EvidenceCacheKey(PriceKindUterB2C, identity),
	}
	seen := make(map[string]ChannelPriceKind)
	for kind, key := range keys {
		if prior, dup := seen[key]; dup {
			t.Fatalf("价格类型 %s 与 %s 共用了缓存键", prior, kind)
		}
		seen[key] = kind
	}
	require.Len(t, seen, 4)
}

// 第 13.11.1 节：公开价格来源不得证明渠道采购价。
func TestOfficialSourceCannotProveChannelPrice(t *testing.T) {
	cases := []struct {
		source string
		want   bool
	}{
		{"models.dev", true},
		{"LiteLLM", true},
		{"official_website", true},
		{"provider_site", true},
		{"CHANNEL_CATALOG", false},
		{"upstream_account_api", false},
	}
	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			require.Equal(t, tc.want, IsOfficialSourceForChannelPrice(tc.source))
		})
	}
}

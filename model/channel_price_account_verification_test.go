package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// 第 13.3.4 节：分层账号验证 13 场景矩阵。
func TestClassifyUpstreamFetchMatrix(t *testing.T) {
	cases := []struct {
		name       string
		httpStatus int
		errObject  bool
		timeout    bool
		want       UpstreamFetchOutcome
		publish    bool
	}{
		{"有效账号凭证-200成功", 200, false, false, UpstreamFetchOK, true},
		{"HTTP200但返回错误对象", 200, true, false, UpstreamFetchErrorObject, false},
		{"HTTP401认证失败", 401, false, false, UpstreamFetchUnauthorized, false},
		{"HTTP403权限不足", 403, false, false, UpstreamFetchForbidden, false},
		{"HTTP429限流退避", 429, false, false, UpstreamFetchRateLimited, false},
		{"HTTP500上游异常", 500, false, false, UpstreamFetchServerError, false},
		{"HTTP503上游异常", 503, false, false, UpstreamFetchServerError, false},
		{"超时", 0, false, true, UpstreamFetchTimeout, false},
		{"状态为零非超时", 0, false, false, UpstreamFetchTimeout, false},
		{"HTTP302重定向不算成功", 302, false, false, UpstreamFetchInvalid, false},
		{"HTTP400非法请求", 400, false, false, UpstreamFetchInvalid, false},
		{"HTTP404接口不存在", 404, false, false, UpstreamFetchInvalid, false},
		{"HTTP201非价格接口成功态", 201, false, false, UpstreamFetchOK, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyUpstreamFetch(tc.httpStatus, tc.errObject, tc.timeout)
			require.Equal(t, tc.want, got)
			require.Equal(t, tc.publish, FetchOutcomeAllowsPublish(got))
		})
	}
}

// 第 13.3.1 节：五阶段严格单调，禁止跳级/回退。
func TestCanAdvanceVerificationStageMatrix(t *testing.T) {
	cases := []struct {
		name    string
		from    UpstreamAccountStage
		to      UpstreamAccountStage
		wantErr error
	}{
		{"认证→账号识别", UpstreamStageAuthenticated, UpstreamStageAccountIdentified, nil},
		{"账号识别→模型权限", UpstreamStageAccountIdentified, UpstreamStageModelAccessible, nil},
		{"模型权限→价格权限", UpstreamStageModelAccessible, UpstreamStagePriceAccessible, nil},
		{"价格权限→价格确认", UpstreamStagePriceAccessible, UpstreamStagePriceConfirmed, nil},
		{"停留同阶段", UpstreamStageAuthenticated, UpstreamStageAuthenticated, nil},
		{"禁止跳过账号识别直达模型权限", UpstreamStageAuthenticated, UpstreamStageModelAccessible, ErrVerificationStageSkip},
		{"禁止从未认证直达价格确认", UpstreamStageUnauthenticated, UpstreamStagePriceConfirmed, ErrVerificationStageSkip},
		{"禁止阶段回退", UpstreamStagePriceConfirmed, UpstreamStageAuthenticated, ErrVerificationStageRegress},
		{"未知阶段", UpstreamAccountStage("UNKNOWN"), UpstreamStageAuthenticated, ErrVerificationUnknownStage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CanAdvanceVerificationStage(tc.from, tc.to)
			if tc.wantErr == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}

// 第 13.3 节：发布门禁——身份不可信或阶段未到 PRICE_CONFIRMED 均不可发布。
func TestPublishRequiresConfirmedTrustedIdentity(t *testing.T) {
	cases := []struct {
		name    string
		result  UpstreamAccountVerificationResult
		canPub  bool
		wantErr error
	}{
		{
			name:    "已确认且身份可信可发布",
			result:  UpstreamAccountVerificationResult{Stage: UpstreamStagePriceConfirmed, IdentityTrusted: true},
			canPub:  true,
			wantErr: nil,
		},
		{
			name:    "HTTP200但仅认证阶段不可发布",
			result:  UpstreamAccountVerificationResult{Stage: UpstreamStageAuthenticated, IdentityTrusted: true, HTTPStatus: 200},
			canPub:  false,
			wantErr: ErrPriceNotConfirmed,
		},
		{
			name:    "身份接口不可用降级为待验证",
			result:  UpstreamAccountVerificationResult{Stage: UpstreamStagePriceAccessible, IdentityTrusted: false},
			canPub:  false,
			wantErr: ErrIdentityNotTrusted,
		},
		{
			name:    "价格可读但未确认不可发布",
			result:  UpstreamAccountVerificationResult{Stage: UpstreamStagePriceAccessible, IdentityTrusted: true},
			canPub:  false,
			wantErr: ErrPriceNotConfirmed,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.canPub, tc.result.CanPublishPrice())
			err := RequireConfirmedPrice(tc.result)
			if tc.wantErr == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}

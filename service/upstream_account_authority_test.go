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
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func withUpstreamAuthorityVerifier(t *testing.T, verifier upstreamAccountAuthorityVerifierFunc) {
	t.Helper()
	previous := upstreamAccountAuthorityVerifier
	upstreamAccountAuthorityVerifier = verifier
	t.Cleanup(func() { upstreamAccountAuthorityVerifier = previous })
}

func TestServerUpstreamAccountAuthorityUsesOnlyServerVerifier(t *testing.T) {
	verified := decimal.NewFromFloat(0.004)
	cases := []struct {
		name      string
		ids       []string
		verifier  upstreamAccountAuthorityVerifierFunc
		wantGrant bool
	}{
		{
			name: "no request id never calls the verifier",
			ids:  []string{"", "  "},
			verifier: func(int, []string) (UpstreamAccountAuthority, error) {
				t.Fatal("verifier must not run without a request id")
				return UpstreamAccountAuthority{}, nil
			},
		},
		{
			name: "verifier error is fail-closed",
			ids:  []string{"req-1"},
			verifier: func(int, []string) (UpstreamAccountAuthority, error) {
				return UpstreamAccountAuthority{}, errors.New("upstream bill access failed")
			},
		},
		{
			name: "verifier without authority is fail-closed",
			ids:  []string{"req-1"},
			verifier: func(int, []string) (UpstreamAccountAuthority, error) {
				return UpstreamAccountAuthority{BalanceDeltaUSD: verified}, nil
			},
		},
		{
			name: "deduplicated ids reach the verifier",
			ids:  []string{"req-1", " req-1 ", "req-2"},
			verifier: func(_ int, ids []string) (UpstreamAccountAuthority, error) {
				assert.Equal(t, []string{"req-1", "req-2"}, ids)
				return UpstreamAccountAuthority{
					HasAuthority:    true,
					BalanceDeltaUSD: verified,
					Evidence:        upstreamAccountAuthorityEvidence,
					VerifiedAt:      123,
				}, nil
			},
			wantGrant: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withUpstreamAuthorityVerifier(t, tc.verifier)
			got := serverUpstreamAccountAuthority(7, tc.ids)
			assert.Equal(t, tc.wantGrant, got.HasAuthority)
			if !tc.wantGrant {
				assert.True(t, got.BalanceDeltaUSD.IsZero())
				assert.Empty(t, got.Evidence)
				assert.Zero(t, got.VerifiedAt)
				return
			}
			assert.Equal(t, "0.004", got.BalanceDeltaUSD.String())
			assert.Equal(t, upstreamAccountAuthorityEvidence, got.Evidence)
			assert.Equal(t, int64(123), got.VerifiedAt)
		})
	}
}

func TestVerifyUpstreamAccountAuthorityLiveFailsClosedBeforeNetwork(t *testing.T) {
	_, err := verifyUpstreamAccountAuthorityLive(0, []string{"req-1"})
	require.Error(t, err)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "not-an-uter-api-channel", Type: 58}
	require.NoError(t, db.Create(&channel).Error)
	_, err = verifyUpstreamAccountAuthorityLive(channel.Id, []string{"req-1"})
	require.Error(t, err)
}

func TestUpstreamAccountBaseURLHostBoundary(t *testing.T) {
	cases := []struct {
		name    string
		login   string
		api     string
		want    string
		wantErr bool
	}{
		{name: "official host", login: "https://xxapi.ai/login", api: "https://xxapi.ai", want: "https://xxapi.ai"},
		{name: "official subdomain", login: "https://console.xxapi.ai/", api: "https://console.xxapi.ai", want: "https://console.xxapi.ai"},
		{name: "http is rejected", login: "http://xxapi.ai/login", wantErr: true},
		{name: "lookalike suffix is rejected", login: "https://xxapi.ai.evil.com/login", wantErr: true},
		{name: "lookalike prefix is rejected", login: "https://evil-xxapi.ai/login", wantErr: true},
		{name: "embedded credentials are rejected", login: "https://user:pass@xxapi.ai/login", wantErr: true},
		{name: "api host mismatch is rejected", login: "https://xxapi.ai/login", api: "https://api.xxapi.ai", wantErr: true},
		{name: "api lookalike is rejected", login: "https://xxapi.ai/login", api: "https://xxapi.ai.evil.com", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := upstreamAccountBaseURL(tc.login, tc.api)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestUpstreamAccountResponseParsing(t *testing.T) {
	data, ok := upstreamAccountSuccessData([]byte(`{"success":true,"data":{"token":"test-token"}}`))
	require.True(t, ok)
	assert.JSONEq(t, `{"token":"test-token"}`, string(data))

	data, ok = upstreamAccountSuccessData([]byte(`{"code":0,"data":{"token":"test-token"}}`))
	require.True(t, ok)
	assert.Equal(t, "test-token", upstreamAccountToken(data))

	_, ok = upstreamAccountSuccessData([]byte(`{"success":false,"data":"rejected"}`))
	assert.False(t, ok)
	_, ok = upstreamAccountSuccessData([]byte(`{"code":2,"data":"rejected"}`))
	assert.False(t, ok)
	_, ok = upstreamAccountSuccessData([]byte(`not-json`))
	assert.False(t, ok)

	for _, tc := range []struct {
		name string
		raw  string
		want string
	}{
		{name: "string token", raw: `" test-token "`, want: "test-token"},
		{name: "token field", raw: `{"token":"test-token"}`, want: "test-token"},
		{name: "access token field", raw: `{"access_token":"test-token"}`, want: "test-token"},
		{name: "empty token", raw: `{"accessToken":"   "}`, want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, upstreamAccountToken(common.RawMessage(tc.raw)))
		})
	}

	rows := upstreamAccountUsageRows(common.RawMessage(`{"data":[{"request_id":"req-1","quota":100}]}`))
	require.Len(t, rows, 1)
	assert.Equal(t, "req-1", rows[0]["request_id"])
	assert.Empty(t, upstreamAccountUsageRows(common.RawMessage(`not-json`)))
}

func TestUpstreamAccountMatchingQuotaRequiresEveryIdentity(t *testing.T) {
	rows := []map[string]any{
		{"request_id": "req-1", "quota": json.Number("100")},
		{"billingLineId": "line-1", "quota": "50.5"},
		{"requestId": "req-unrelated", "quota": 999},
	}
	got, err := upstreamAccountMatchingQuota(rows, []string{"req-1", "line-1"})
	require.NoError(t, err)
	assert.Equal(t, "150.5", got.String())

	_, err = upstreamAccountMatchingQuota(rows, []string{"req-absent"})
	require.Error(t, err)

	_, err = upstreamAccountMatchingQuota([]map[string]any{
		{"request_id": "req-1", "quota": -1},
	}, []string{"req-1"})
	require.Error(t, err)
}

type upstreamAuthorityRoundTrip func(*http.Request) (*http.Response, error)

func (f upstreamAuthorityRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func upstreamAuthorityResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestUpstreamAccountHelpersCarryBearerOnlyAfterLogin(t *testing.T) {
	var calls []string
	client := &http.Client{Transport: upstreamAuthorityRoundTrip(func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.URL.Path)
		if !strings.HasPrefix(req.URL.String(), "https://xxapi.ai") {
			return nil, errors.New("unexpected upstream target")
		}
		authorization := req.Header.Get("Authorization")
		switch req.URL.Path {
		case "/api/user/login/encryption-key":
			if authorization != "" {
				return nil, errors.New("encryption-key lookup must not replay a token")
			}
			return upstreamAuthorityResponse(`{"success":true,"data":{"enabled":false}}`), nil
		case "/api/user/login":
			if authorization != "" {
				return nil, errors.New("login must not replay a token")
			}
			return upstreamAuthorityResponse(`{"success":true,"data":{"token":"test-token"}}`), nil
		case "/api/user/self":
			if authorization != "Bearer test-token" {
				return nil, errors.New("identity check is missing the bearer token")
			}
			return upstreamAuthorityResponse(`{"success":true,"data":{"id":1,"username":"configured-user"}}`), nil
		case "/api/status":
			if authorization != "Bearer test-token" {
				return nil, errors.New("status check is missing the bearer token")
			}
			return upstreamAuthorityResponse(`{"success":true,"data":{"quota_per_unit":500000}}`), nil
		case "/api/log/self":
			if authorization != "Bearer test-token" {
				return nil, errors.New("usage ledger is missing the bearer token")
			}
			return upstreamAuthorityResponse(`{"success":true,"data":{"data":[{"request_id":"req-1","quota":125000}]}}`), nil
		default:
			return nil, errors.New("unexpected upstream path")
		}
	})}

	token, err := upstreamAccountLogin(client, "https://xxapi.ai", "configured-user", "test-password")
	require.NoError(t, err)
	assert.Equal(t, "test-token", token)
	require.NoError(t, upstreamAccountVerifySelf(client, "https://xxapi.ai", token, "configured-user"))
	quotaPerUnit, err := upstreamAccountQuotaPerUnit(client, "https://xxapi.ai", token)
	require.NoError(t, err)
	assert.Equal(t, "500000", quotaPerUnit.String())
	rows, err := upstreamAccountUsageLogs(client, "https://xxapi.ai", token)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	quota, err := upstreamAccountMatchingQuota(rows, []string{"req-1"})
	require.NoError(t, err)
	assert.Equal(t, "125000", quota.String())
	assert.Equal(t, []string{
		"/api/user/login/encryption-key", "/api/user/login",
		"/api/user/self", "/api/status", "/api/log/self",
	}, calls)
}

func TestCostVerificationAuthorityHasNoRequestBodyPath(t *testing.T) {
	source, err := os.ReadFile("upstream_invoice.go")
	require.NoError(t, err)
	for _, fn := range []string{"verifyImportedInvoiceCost", "costVerificationFromMonitorEvidence"} {
		body := goFunctionBody(string(source), fn)
		require.NotEmpty(t, body, fn)
		assert.Contains(t, body, "serverUpstreamAccountAuthority(")
		assert.NotContains(t, body, "hasAuthority := false")
		assert.NotContains(t, body, "req.CostVerificationAuthorized")
		assert.NotContains(t, body, "invoice.BalanceDeltaUSD")
	}

	authoritySource, err := os.ReadFile("upstream_account_authority.go")
	require.NoError(t, err)
	assert.Contains(t, string(authoritySource), "UterAPIChannelProviderCredentials()")
	assert.Contains(t, string(authoritySource), "UterClaudeChannelProviderCredentials()")
	assert.Contains(t, string(authoritySource), "UterGPTChannelProviderCredentials()")
	assert.NotContains(t, string(authoritySource), "UterAPIFamilyChannelProviderCredentials")
	assert.Contains(t, string(authoritySource), "upstreamAccountLogin(")
	assert.Contains(t, string(authoritySource), "loginUpstreamConsole(")
	assert.Contains(t, string(authoritySource), "/api/log/self")
	assert.NotContains(t, string(authoritySource), "sk-")
	assert.NotContains(t, string(authoritySource), `"password": password`)

	// Each resolver sources credentials exclusively from its own server-side
	// channel-provider settings. There is no family fallback.
	resolverSource, err := os.ReadFile("channel_provider_credentials.go")
	require.NoError(t, err)
	for fn, want := range map[string]string{
		"UterAPIChannelProviderCredentials":    "SubscriptionChannelProviderCredentials()",
		"UterClaudeChannelProviderCredentials": "ChannelProviderUterClaudePrefix",
		"UterGPTChannelProviderCredentials":    "ChannelProviderUterGPTPrefix",
	} {
		resolverBody := goFunctionBody(string(resolverSource), fn)
		require.NotEmpty(t, resolverBody, fn)
		assert.Contains(t, resolverBody, want)
		assert.NotContains(t, resolverBody, "sk-")
		assert.NotContains(t, resolverBody, `"password":`)
	}

	engineSource, err := os.ReadFile("channel_cost_verification.go")
	require.NoError(t, err)
	assert.Contains(t, string(engineSource), "if !in.HasAuthority")
	assert.Contains(t, string(engineSource), "BLOCKED: AUTHORIZATION_REQUIRED")
}

// goFunctionBody returns one top-level function body for the static guard above.
// It is deliberately syntax-local: braces inside struct tags and string literals
// do not appear in the two guarded functions.
func goFunctionBody(source, name string) string {
	start := strings.Index(source, "func "+name+"(")
	if start < 0 {
		return ""
	}
	open := strings.IndexByte(source[start:], '{')
	if open < 0 {
		return ""
	}
	open += start
	depth := 0
	for i := open; i < len(source); i++ {
		switch source[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return source[open+1 : i]
			}
		}
	}
	return ""
}

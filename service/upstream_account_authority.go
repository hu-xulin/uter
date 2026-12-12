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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

const (
	upstreamAccountAuthorityTimeout   = 15 * time.Second
	upstreamAccountAuthorityMaxPages  = 20
	upstreamAccountAuthorityPageSize  = 100
	upstreamAccountAuthorityMaxBody   = 1 << 20
	upstreamAccountAuthorityEvidence  = "xxapi.ai:/api/user/self+/api/log/self"
	upstreamAccountAuthorityErrPrefix = "upstream account authority verification failed"
)

// UpstreamAccountAuthority is the server-side result of proving that this
// process holds real upstream account credentials and can read the real usage
// ledger. It carries no credential, token, cookie or response body: only the
// derived balance delta and a non-secret evidence label.
type UpstreamAccountAuthority struct {
	HasAuthority    bool
	BalanceDeltaUSD decimal.Decimal
	Evidence        string
	VerifiedAt      int64
}

type upstreamAccountAuthorityVerifierFunc func(channelID int, requestIDs []string) (UpstreamAccountAuthority, error)

// upstreamAccountAuthorityVerifier is injectable so tests can drive the cost
// verification matrix without contacting a real supplier account. Production
// always uses the live verifier, which reads credentials from server options.
var upstreamAccountAuthorityVerifier upstreamAccountAuthorityVerifierFunc = verifyUpstreamAccountAuthorityLive

func serverUpstreamAccountAuthority(channelID int, requestIDs []string) UpstreamAccountAuthority {
	ids := upstreamAuthorityRequestIDs(requestIDs)
	if len(ids) == 0 {
		return UpstreamAccountAuthority{}
	}
	authority, err := upstreamAccountAuthorityVerifier(channelID, ids)
	if err != nil || !authority.HasAuthority {
		return UpstreamAccountAuthority{}
	}
	return authority
}

func upstreamAuthorityRequestIDs(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// verifyUpstreamAccountAuthorityLive is the only production verifier. It
// deliberately accepts no caller-supplied credential, account flag or amount:
// the credential source is the server-side Uter subscription settings and the
// balance delta is recomputed from the upstream usage ledger for the same
// request/billing ids.
func verifyUpstreamAccountAuthorityLive(channelID int, requestIDs []string) (UpstreamAccountAuthority, error) {
	if channelID <= 0 {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: missing channel", upstreamAccountAuthorityErrPrefix)
	}
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil || !isUterAPICreditUSDChannel(channel) {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: channel is not an Uter-API account", upstreamAccountAuthorityErrPrefix)
	}
	credentials := ChannelProviderCredentials{}
	switch channel.Type {
	case constant.ChannelTypeUterAPI:
		credentials = UterAPIChannelProviderCredentials()
	case constant.ChannelTypeUterClaude:
		credentials = UterClaudeChannelProviderCredentials()
	case constant.ChannelTypeUterGPT:
		credentials = UterGPTChannelProviderCredentials()
	default:
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: unsupported Uter channel type", upstreamAccountAuthorityErrPrefix)
	}
	username := strings.TrimSpace(credentials.Username)
	password := decryptStoredChannelProviderSecret(credentials.Password)
	if username == "" || password == "" {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: server-side account credentials are incomplete", upstreamAccountAuthorityErrPrefix)
	}
	baseURL, err := upstreamAccountBaseURL(credentials.LoginURL, credentials.APIURL)
	if err != nil {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: invalid configured upstream endpoint", upstreamAccountAuthorityErrPrefix)
	}
	client := newUpstreamHTTPClient(upstreamAccountAuthorityTimeout)

	token, err := upstreamAccountLogin(client, baseURL, username, password)
	if err != nil {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: account login failed", upstreamAccountAuthorityErrPrefix)
	}
	if err := upstreamAccountVerifySelf(client, baseURL, token, username); err != nil {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: account identity could not be verified", upstreamAccountAuthorityErrPrefix)
	}
	quotaPerUnit, err := upstreamAccountQuotaPerUnit(client, baseURL, token)
	if err != nil {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: account quota basis is unavailable", upstreamAccountAuthorityErrPrefix)
	}
	rows, err := upstreamAccountUsageLogs(client, baseURL, token)
	if err != nil {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: usage ledger cannot be read", upstreamAccountAuthorityErrPrefix)
	}
	totalQuota, err := upstreamAccountMatchingQuota(rows, requestIDs)
	if err != nil {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: request was not found in the real usage ledger", upstreamAccountAuthorityErrPrefix)
	}
	factor, err := currentUterAPICreditUSDToRealUSDFactor()
	if err != nil {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: credit exchange rate is invalid", upstreamAccountAuthorityErrPrefix)
	}
	balanceDelta := totalQuota.Div(quotaPerUnit).Mul(factor)
	if balanceDelta.IsNegative() {
		return UpstreamAccountAuthority{}, fmt.Errorf("%s: negative balance delta", upstreamAccountAuthorityErrPrefix)
	}
	return UpstreamAccountAuthority{
		HasAuthority:    true,
		BalanceDeltaUSD: balanceDelta,
		Evidence:        upstreamAccountAuthorityEvidence,
		VerifiedAt:      time.Now().Unix(),
	}, nil
}

func upstreamAccountBaseURL(loginURL, apiURL string) (string, error) {
	raw := strings.TrimSpace(loginURL)
	if raw == "" {
		raw = strings.TrimSpace(apiURL)
	}
	parsed, err := validateUpstreamEndpoint(raw)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(parsed.Scheme, "https") {
		return "", errors.New("upstream account endpoint must use https")
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if !MatchesUpstreamHost(host, "xxapi.ai") {
		return "", errors.New("upstream account endpoint is not the configured supplier")
	}
	if strings.TrimSpace(apiURL) != "" {
		apiParsed, err := validateUpstreamEndpoint(apiURL)
		if err != nil {
			return "", err
		}
		apiHost := strings.ToLower(strings.TrimSuffix(apiParsed.Hostname(), "."))
		if !MatchesUpstreamHost(apiHost, "xxapi.ai") {
			return "", errors.New("upstream API endpoint is not the configured supplier")
		}
		if !strings.EqualFold(apiHost, host) {
			return "", errors.New("upstream console and API hosts differ")
		}
	}
	parsed.Path = ""
	parsed.RawPath = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""
	parsed.User = nil
	return strings.TrimSuffix(parsed.String(), "/"), nil
}

func upstreamAccountDoJSON(client *http.Client, method, endpoint string, payload any, token string) ([]byte, error) {
	if client == nil {
		return nil, errors.New("http client is unavailable")
	}
	var body io.Reader
	if payload != nil {
		encoded, err := common.Marshal(payload)
		if err != nil {
			return nil, errors.New("request cannot be encoded")
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, endpoint, body)
	if err != nil {
		return nil, errors.New("request cannot be created")
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("upstream request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("upstream endpoint returned HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, upstreamAccountAuthorityMaxBody))
	if err != nil {
		return nil, errors.New("upstream response cannot be read")
	}
	return raw, nil
}

func upstreamAccountSuccessData(raw []byte) (common.RawMessage, bool) {
	var envelope struct {
		Success *bool             `json:"success"`
		Code    common.RawMessage `json:"code"`
		Data    common.RawMessage `json:"data"`
	}
	if err := common.Unmarshal(raw, &envelope); err != nil {
		return nil, false
	}
	if envelope.Success != nil {
		return envelope.Data, *envelope.Success
	}
	var code any
	if len(envelope.Code) == 0 || common.Unmarshal(envelope.Code, &code) != nil {
		return nil, false
	}
	switch value := code.(type) {
	case float64:
		return envelope.Data, value == 0 || value == 1
	case string:
		return envelope.Data, value == "0" || value == "1"
	case bool:
		return envelope.Data, value
	default:
		return nil, false
	}
}

func upstreamAccountToken(data common.RawMessage) string {
	var token string
	if common.Unmarshal(data, &token) == nil {
		return strings.TrimSpace(token)
	}
	var fields map[string]common.RawMessage
	if common.Unmarshal(data, &fields) != nil {
		return ""
	}
	for _, key := range []string{"token", "access_token", "accessToken"} {
		raw := fields[key]
		if len(raw) == 0 {
			continue
		}
		if common.Unmarshal(raw, &token) == nil && strings.TrimSpace(token) != "" {
			return strings.TrimSpace(token)
		}
	}
	return ""
}

// upstreamAccountLogin delegates to the repository's single upstream console
// login implementation. New API consoles may require the encrypted-login
// contract (password_encrypted + encryption_key_id); sending a plaintext
// password there is rejected as "Invalid parameters". No password or returned
// token is logged or persisted here.
func upstreamAccountLogin(client *http.Client, baseURL, username, password string) (string, error) {
	base, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || base.Scheme == "" || base.Host == "" {
		return "", errors.New("login endpoint is invalid")
	}
	_, token, err := loginUpstreamConsole(context.Background(), client, base, username, password)
	if err != nil || strings.TrimSpace(token) == "" {
		return "", errors.New("login rejected")
	}
	return strings.TrimSpace(token), nil
}

func upstreamAccountVerifySelf(client *http.Client, baseURL, token, configuredUsername string) error {
	raw, err := upstreamAccountDoJSON(client, http.MethodGet, baseURL+"/api/user/self", nil, token)
	if err != nil {
		return err
	}
	data, ok := upstreamAccountSuccessData(raw)
	if !ok {
		return errors.New("account identity response rejected")
	}
	var fields map[string]common.RawMessage
	if common.Unmarshal(data, &fields) != nil {
		return errors.New("account identity response is malformed")
	}
	username := upstreamAccountRawString(fields["username"])
	if username == "" {
		return errors.New("account identity is missing username")
	}
	if configuredUsername != "" && !strings.EqualFold(username, strings.TrimSpace(configuredUsername)) {
		return errors.New("account identity does not match configured credentials")
	}
	return nil
}

func upstreamAccountQuotaPerUnit(client *http.Client, baseURL, token string) (decimal.Decimal, error) {
	raw, err := upstreamAccountDoJSON(client, http.MethodGet, baseURL+"/api/status", nil, token)
	if err != nil {
		return decimal.Zero, err
	}
	data, ok := upstreamAccountSuccessData(raw)
	if !ok {
		return decimal.Zero, errors.New("status response rejected")
	}
	var fields map[string]common.RawMessage
	if common.Unmarshal(data, &fields) != nil {
		return decimal.Zero, errors.New("status response is malformed")
	}
	quotaPerUnit := upstreamAccountRawFloat(fields["quota_per_unit"])
	if quotaPerUnit <= 0 || math.IsNaN(quotaPerUnit) || math.IsInf(quotaPerUnit, 0) {
		return decimal.Zero, errors.New("quota per unit is invalid")
	}
	return decimal.NewFromFloat(quotaPerUnit), nil
}

func upstreamAccountUsageLogs(client *http.Client, baseURL, token string) ([]map[string]any, error) {
	rows := make([]map[string]any, 0, upstreamAccountAuthorityPageSize)
	for page := 1; page <= upstreamAccountAuthorityMaxPages; page++ {
		endpoint := baseURL + "/api/log/self?p=" + strconv.Itoa(page) + "&size=" + strconv.Itoa(upstreamAccountAuthorityPageSize)
		raw, err := upstreamAccountDoJSON(client, http.MethodGet, endpoint, nil, token)
		if err != nil {
			return nil, err
		}
		data, ok := upstreamAccountSuccessData(raw)
		if !ok {
			return nil, errors.New("usage ledger response rejected")
		}
		pageRows := upstreamAccountUsageRows(data)
		if len(pageRows) == 0 {
			break
		}
		rows = append(rows, pageRows...)
		if len(pageRows) < upstreamAccountAuthorityPageSize {
			break
		}
	}
	if len(rows) == 0 {
		return nil, errors.New("usage ledger is empty")
	}
	return rows, nil
}

func upstreamAccountUsageRows(data common.RawMessage) []map[string]any {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var rows []map[string]any
	if common.Unmarshal(data, &rows) == nil {
		return rows
	}
	var fields map[string]common.RawMessage
	if common.Unmarshal(data, &fields) != nil {
		return nil
	}
	for _, key := range []string{"data", "items", "logs", "list", "records"} {
		raw := fields[key]
		if len(raw) == 0 {
			continue
		}
		if common.Unmarshal(raw, &rows) == nil && len(rows) > 0 {
			return rows
		}
	}
	return nil
}

func upstreamAccountMatchingQuota(rows []map[string]any, requestIDs []string) (decimal.Decimal, error) {
	wanted := make(map[string]struct{}, len(requestIDs))
	for _, id := range requestIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			wanted[id] = struct{}{}
		}
	}
	if len(wanted) == 0 {
		return decimal.Zero, errors.New("no request id to verify")
	}
	found := make(map[string]struct{}, len(wanted))
	total := decimal.Zero
	for _, row := range rows {
		id := upstreamAccountFirstString(row, "request_id", "requestId", "upstream_request_id", "billing_line_id", "billingLineId")
		if id == "" {
			continue
		}
		if _, ok := wanted[id]; !ok {
			continue
		}
		quota, ok := upstreamAccountDecimal(row["quota"])
		if !ok || quota.IsNegative() {
			return decimal.Zero, errors.New("usage ledger quota is invalid")
		}
		total = total.Add(quota)
		found[id] = struct{}{}
	}
	for id := range wanted {
		if _, ok := found[id]; !ok {
			return decimal.Zero, errors.New("request not found in usage ledger")
		}
	}
	return total, nil
}

func upstreamAccountFirstString(row map[string]any, keys ...string) string {
	for _, key := range keys {
		value, ok := row[key]
		if !ok {
			continue
		}
		switch typed := value.(type) {
		case string:
			if strings.TrimSpace(typed) != "" {
				return strings.TrimSpace(typed)
			}
		case json.Number:
			if strings.TrimSpace(typed.String()) != "" {
				return strings.TrimSpace(typed.String())
			}
		}
	}
	return ""
}

func upstreamAccountRawString(raw common.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value string
	if common.Unmarshal(raw, &value) == nil {
		return strings.TrimSpace(value)
	}
	return ""
}

func upstreamAccountRawFloat(raw common.RawMessage) float64 {
	if len(raw) == 0 {
		return 0
	}
	var value float64
	if common.Unmarshal(raw, &value) != nil {
		return 0
	}
	return value
}

func upstreamAccountDecimal(value any) (decimal.Decimal, bool) {
	switch typed := value.(type) {
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return decimal.Zero, false
		}
		return decimal.NewFromFloat(typed), true
	case json.Number:
		parsed, err := decimal.NewFromString(typed.String())
		return parsed, err == nil
	case string:
		parsed, err := decimal.NewFromString(strings.TrimSpace(typed))
		return parsed, err == nil
	case int:
		return decimal.NewFromInt(int64(typed)), true
	case int64:
		return decimal.NewFromInt(typed), true
	default:
		return decimal.Zero, false
	}
}

package service

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/uter-ai/uter/constant"
)

// This file implements the SECONDARY upstream discovery path: logging into an
// upstream gateway's web console with a username/password to cross-check the
// model list and price table that the PRIMARY API Key + base_url path returns.
//
// Security invariants (do not relax):
//   - The login URL is validated against the SSRF policy before every request,
//     including redirects (GetSSRFProtectedHTTPClient installs the redirect
//     guard). Private/loopback/link-local targets are rejected by default.
//   - Every request has a hard timeout and a bounded response body.
//   - The password is never written to logs, error strings, or responses.

const (
	upstreamConsoleTimeout      = 12 * time.Second
	upstreamConsoleMaxBodyBytes = 8 << 20 // 8 MiB
)

var (
	ErrUpstreamConsoleURL   = errors.New("invalid upstream console URL")
	ErrUpstreamConsoleLogin = errors.New("upstream console login failed")
)

// Console status values. The login path is ALWAYS secondary to the primary
// API Key + base_url discovery. When credentials are absent or login fails,
// status tells the caller to fall back to the primary path unchanged.
const (
	ConsoleStatusSuccess       = "success"
	ConsoleStatusNotConfigured = "not_configured"
	ConsoleStatusLoginFailed   = "login_failed"
	// ConsoleStatusUnsupported means the configured site has a different
	// account protocol. The primary API Key path stays authoritative.
	ConsoleStatusUnsupported = "unsupported"
)

const (
	bailianConsoleUnsupportedMessage = "Alibaba Bailian console uses Alibaba Cloud account login, which is not compatible with this console-login protocol. Use API Key + workspace endpoint as the source of truth."
	unsupportedConsoleChannelMessage = "This channel type does not use the New API style console login protocol. Use API Key + base URL as the source of truth."
)

// upstreamConsoleCatalogProtocolSupported is the single source of truth for
// the secondary console-login parser. Only Uter relay gateways expose the
// /api/user/login + /api/models + /api/pricing contract this collector speaks.
// Dedicated pricing channels such as Bailian must fail closed by channel type
// even when their saved login URL happens to look like a gateway console.
func upstreamConsoleCatalogProtocolSupported(channelType int) bool {
	return constant.IsUterRelayProtocolChannelType(channelType)
}

// UpstreamConsoleCatalog is the result of a secondary login-based fetch. It is
// intentionally read-only: it never mutates channel pricing. Operators compare
// it with the primary path and apply changes explicitly.
type UpstreamConsoleCatalog struct {
	Status          string                 `json:"status"`
	LoginSucceeded  bool                   `json:"login_succeeded"`
	FallbackPrimary bool                   `json:"fallback_primary"`
	Models          []string               `json:"models"`
	Prices          []UpstreamConsolePrice `json:"prices"`
	Warnings        []string               `json:"warnings,omitempty"`
}

// UpstreamConsolePrice is one price row discovered from the console. Fields are
// kept generic because upstream gateways expose price tables in several shapes.
type UpstreamConsolePrice struct {
	Model       string  `json:"model"`
	InputPrice  float64 `json:"input_price,omitempty"`
	OutputPrice float64 `json:"output_price,omitempty"`
	Currency    string  `json:"currency,omitempty"`
	Raw         any     `json:"raw,omitempty"`
}

type upstreamPasswordEncryption struct {
	Enabled   bool   `json:"enabled"`
	KID       string `json:"kid"`
	PublicKey string `json:"public_key"`
}

type upstreamPasswordEncryptionResponse struct {
	Success bool                       `json:"success"`
	Data    upstreamPasswordEncryption `json:"data"`
}

const (
	upstreamEncryptionKeyPath  = "/api/user/login/encryption-key"
	upstreamPasswordV2Label    = "password-v2"
	upstreamPasswordV2AesBytes = 32
	upstreamPasswordV2IVBytes  = 12
)

// FetchUpstreamConsoleCatalog logs into loginURL when channelType uses the
// New API style gateway console and reads the model + price catalogue.
// password is plaintext in memory only (decrypted by the caller).
func FetchUpstreamConsoleCatalog(ctx context.Context, channelType int, loginURL, username, password string) (UpstreamConsoleCatalog, error) {
	result := UpstreamConsoleCatalog{
		Status: ConsoleStatusNotConfigured,
		Models: []string{}, Prices: []UpstreamConsolePrice{},
	}

	// No credentials configured: this is not an error. The caller keeps the
	// primary API Key + base_url result as the single source of truth.
	if strings.TrimSpace(loginURL) == "" || strings.TrimSpace(username) == "" || password == "" {
		return result, nil
	}

	// Reject by channel type before touching the network. URL-based checks are
	// still kept below as a legacy fallback, but protocol ownership must not be
	// guessed from a saved login URL.
	if constant.IsBailianCustomWizardChannelType(channelType) {
		result.Status = ConsoleStatusUnsupported
		result.Warnings = append(result.Warnings, bailianConsoleUnsupportedMessage)
		return result, nil
	}
	if !upstreamConsoleCatalogProtocolSupported(channelType) {
		result.Status = ConsoleStatusUnsupported
		result.Warnings = append(result.Warnings, unsupportedConsoleChannelMessage)
		return result, nil
	}

	base, err := normalizeUpstreamConsoleBaseURL(loginURL)
	if err != nil {
		return result, fmt.Errorf("%w: %v", ErrUpstreamConsoleURL, err)
	}
	// Alibaba Bailian's website is an Alibaba Cloud account/SSO console, not a
	// New API console. POST /api/user/login can never succeed there; report the
	// unsupported protocol instead of mislabelling it as a bad password.
	if IsBailianConsoleURL(base.String()) {
		result.Status = ConsoleStatusUnsupported
		result.Warnings = append(result.Warnings, bailianConsoleUnsupportedMessage)
		return result, nil
	}

	// Fail closed: apply the same SSRF policy used for arbitrary user URLs.
	if err := ValidateSSRFProtectedFetchURL(base.String()); err != nil {
		result.Status = ConsoleStatusLoginFailed
		return result, fmt.Errorf("%w: blocked by SSRF policy", ErrUpstreamConsoleURL)
	}

	client := GetSSRFProtectedHTTPClient()
	requestCtx, cancel := context.WithTimeout(ctx, upstreamConsoleTimeout)
	defer cancel()

	cookies, token, err := loginUpstreamConsole(requestCtx, client, base, username, password)
	if err != nil {
		result.Status = ConsoleStatusLoginFailed
		return result, err
	}
	result.LoginSucceeded = true
	result.Status = ConsoleStatusSuccess

	// Models from the console. Authorization header is added when a token is
	// available; session cookies always travel with the request.
	models, warn := fetchConsoleModels(requestCtx, client, base, cookies, token)
	result.Models = models
	if warn != "" {
		result.Warnings = append(result.Warnings, warn)
	}

	prices, warn := fetchConsolePrices(requestCtx, client, base, cookies, token)
	result.Prices = prices
	if warn != "" {
		result.Warnings = append(result.Warnings, warn)
	}

	return result, nil
}

// normalizeUpstreamConsoleBaseURL accepts only absolute http(s) URLs and drops
// any path/query/fragment so endpoints are appended from a clean origin.
func normalizeUpstreamConsoleBaseURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("empty URL")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, errors.New("malformed URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("unsupported scheme")
	}
	if parsed.Host == "" {
		return nil, errors.New("missing host")
	}
	// Reject embedded credentials to avoid accidental credential leakage in URLs.
	if parsed.User != nil {
		return nil, errors.New("embedded credentials are not allowed")
	}
	clean := &url.URL{Scheme: parsed.Scheme, Host: parsed.Host}
	return clean, nil
}

// fetchUpstreamPasswordEncryption discovers whether the console requires the
// newer encrypted-login contract. A missing or disabled endpoint keeps the
// legacy plaintext path, so existing New API-compatible consoles are unaffected.
func fetchUpstreamPasswordEncryption(ctx context.Context, client *http.Client, base *url.URL) (upstreamPasswordEncryption, error) {
	endpoint := base.ResolveReference(&url.URL{Path: upstreamEncryptionKeyPath}).String()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return upstreamPasswordEncryption{}, nil
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return upstreamPasswordEncryption{}, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return upstreamPasswordEncryption{}, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, upstreamConsoleMaxBodyBytes))
	if err != nil || len(body) == 0 {
		return upstreamPasswordEncryption{}, nil
	}
	var parsed upstreamPasswordEncryptionResponse
	if err := json.Unmarshal(body, &parsed); err != nil || !parsed.Success || !parsed.Data.Enabled {
		return upstreamPasswordEncryption{}, nil
	}
	if strings.TrimSpace(parsed.Data.KID) == "" || strings.TrimSpace(parsed.Data.PublicKey) == "" {
		return upstreamPasswordEncryption{}, fmt.Errorf("%w: invalid password encryption key", ErrUpstreamConsoleLogin)
	}
	return parsed.Data, nil
}

// loginUpstreamConsole performs a new-api style JSON login and collects both
// session cookies and a bearer token. Consoles that publish an encryption key
// receive an RSA-OAEP (or hybrid AES-GCM) password envelope instead of plaintext.
// It returns no password-derived error text.
func loginUpstreamConsole(ctx context.Context, client *http.Client, base *url.URL, username, password string) ([]*http.Cookie, string, error) {
	encryption, err := fetchUpstreamPasswordEncryption(ctx, client, base)
	if err != nil {
		return nil, "", err
	}
	loginPayload := map[string]string{"username": username}
	if encryption.Enabled {
		encrypted, err := encryptUpstreamPassword(password, encryption.PublicKey, encryption.KID)
		if err != nil {
			return nil, "", fmt.Errorf("%w: password encryption error", ErrUpstreamConsoleLogin)
		}
		loginPayload["password_encrypted"] = encrypted
		loginPayload["encryption_key_id"] = encryption.KID
	} else {
		loginPayload["password"] = password
	}
	endpoint := base.ResolveReference(&url.URL{Path: "/api/user/login", RawQuery: "turnstile="}).String()
	payload, err := json.Marshal(loginPayload)
	if err != nil {
		return nil, "", fmt.Errorf("%w: request encode error", ErrUpstreamConsoleLogin)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, "", fmt.Errorf("%w: request build error", ErrUpstreamConsoleLogin)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		// Do not include the URL (it may carry a host) or any credential.
		return nil, "", fmt.Errorf("%w: upstream unreachable", ErrUpstreamConsoleLogin)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, upstreamConsoleMaxBodyBytes))
	if err != nil {
		return nil, "", fmt.Errorf("%w: response read error", ErrUpstreamConsoleLogin)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("%w: upstream returned status %d", ErrUpstreamConsoleLogin, resp.StatusCode)
	}

	var parsed struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    any    `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, "", fmt.Errorf("%w: invalid login response", ErrUpstreamConsoleLogin)
	}
	if !parsed.Success {
		return nil, "", fmt.Errorf("%w: credentials rejected", ErrUpstreamConsoleLogin)
	}
	token := extractToken(parsed.Data)
	return resp.Cookies(), token, nil
}

// encryptUpstreamPassword mirrors the login contract used by newer New API
// consoles: RSA-OAEP/SHA-256 for short passwords, and a "password-v2" hybrid
// envelope for passwords longer than the OAEP plaintext limit.
func encryptUpstreamPassword(password, publicKeyPEM, keyID string) (string, error) {
	block, _ := pem.Decode([]byte(publicKeyPEM))
	if block == nil {
		return "", errors.New("missing PEM block")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", err
	}
	pub, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return "", errors.New("not an RSA public key")
	}
	plain := []byte(password)
	if len(plain) <= pub.Size()-66 {
		encrypted, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, plain, nil)
		if err != nil {
			return "", err
		}
		return base64.StdEncoding.EncodeToString(encrypted), nil
	}

	aesKey := make([]byte, upstreamPasswordV2AesBytes)
	iv := make([]byte, upstreamPasswordV2IVBytes)
	if _, err := rand.Read(aesKey); err != nil {
		return "", err
	}
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}
	label := []byte(upstreamPasswordV2Label)
	wrappedKey, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, aesKey, label)
	if err != nil {
		return "", err
	}
	blockCipher, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(blockCipher)
	if err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, iv, plain, []byte(upstreamPasswordV2Label+":"+keyID))
	return strings.Join([]string{
		upstreamPasswordV2Label,
		base64.StdEncoding.EncodeToString(wrappedKey),
		base64.StdEncoding.EncodeToString(iv),
		base64.StdEncoding.EncodeToString(sealed),
	}, "."), nil
}

// extractToken accepts the common new-api login shapes: a bare string token or
// an object with a token field.
func extractToken(data any) string {
	switch value := data.(type) {
	case string:
		return strings.TrimSpace(value)
	case map[string]any:
		for _, key := range []string{"token", "access_token", "session", "jwt"} {
			if raw, ok := value[key].(string); ok {
				return strings.TrimSpace(raw)
			}
		}
	}
	return ""
}

func fetchConsoleModels(ctx context.Context, client *http.Client, base *url.URL, cookies []*http.Cookie, token string) ([]string, string) {
	endpoint := base.ResolveReference(&url.URL{Path: "/api/models"}).String()
	body, err := consoleGET(ctx, client, endpoint, cookies, token)
	if err != nil {
		return []string{}, "model list unavailable from console"
	}
	models := parseConsoleModels(body)
	if len(models) == 0 {
		return []string{}, "console returned no models"
	}
	return models, ""
}

func fetchConsolePrices(ctx context.Context, client *http.Client, base *url.URL, cookies []*http.Cookie, token string) ([]UpstreamConsolePrice, string) {
	endpoint := base.ResolveReference(&url.URL{Path: "/api/pricing"}).String()
	body, err := consoleGET(ctx, client, endpoint, cookies, token)
	if err != nil {
		return []UpstreamConsolePrice{}, "price table unavailable from console"
	}
	prices := parseConsolePrices(body)
	if len(prices) == 0 {
		return []UpstreamConsolePrice{}, "console returned no prices"
	}
	return prices, ""
}

func consoleGET(ctx context.Context, client *http.Client, endpoint string, cookies []*http.Cookie, token string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, upstreamConsoleMaxBodyBytes))
}

// parseConsoleModels accepts either {"data":[...]} or a bare array, where
// entries are strings or objects carrying a model/id/name field.
func parseConsoleModels(body []byte) []string {
	var payload any
	if err := json.Unmarshal(body, &payload); err != nil {
		return []string{}
	}
	root := payload
	if obj, ok := payload.(map[string]any); ok {
		if data, exists := obj["data"]; exists {
			root = data
		}
	}
	items, ok := root.([]any)
	if !ok {
		return []string{}
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, item := range items {
		var name string
		switch value := item.(type) {
		case string:
			name = value
		case map[string]any:
			for _, key := range []string{"model", "model_name", "id", "name"} {
				if raw, ok := value[key].(string); ok {
					name = raw
					break
				}
			}
		}
		name = strings.TrimSpace(name)
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// parseConsolePrices accepts {"data":[...]} or a bare array of price rows with
// a model identifier and optional numeric input/output price fields.
func parseConsolePrices(body []byte) []UpstreamConsolePrice {
	var payload any
	if err := json.Unmarshal(body, &payload); err != nil {
		return []UpstreamConsolePrice{}
	}
	root := payload
	if obj, ok := payload.(map[string]any); ok {
		if data, exists := obj["data"]; exists {
			root = data
		}
	}
	items, ok := root.([]any)
	if !ok {
		return []UpstreamConsolePrice{}
	}
	out := make([]UpstreamConsolePrice, 0, len(items))
	for _, item := range items {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		var model string
		for _, key := range []string{"model", "model_name", "name", "id"} {
			if raw, ok := row[key].(string); ok {
				model = strings.TrimSpace(raw)
				if model != "" {
					break
				}
			}
		}
		if model == "" {
			continue
		}
		out = append(out, UpstreamConsolePrice{
			Model:       model,
			InputPrice:  numberField(row, "input_price", "prompt_price", "model_price"),
			OutputPrice: numberField(row, "output_price", "completion_price"),
			Currency:    stringField(row, "currency"),
			Raw:         row,
		})
	}
	return out
}

func numberField(row map[string]any, keys ...string) float64 {
	for _, key := range keys {
		switch value := row[key].(type) {
		case float64:
			return value
		case json.Number:
			if parsed, err := value.Float64(); err == nil {
				return parsed
			}
		case string:
			var parsed float64
			if _, err := fmt.Sscanf(value, "%f", &parsed); err == nil {
				return parsed
			}
		}
	}
	return 0
}

func stringField(row map[string]any, key string) string {
	if value, ok := row[key].(string); ok {
		return strings.TrimSpace(value)
	}
	return ""
}

package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
)

// BailianAllowPrivateEndpoints is the explicit opt-in that authorises a
// self-hosted Bailian-compatible endpoint on a private address. Default deny:
// an administrator must set this option before any private IP is reachable.
const BailianAllowPrivateEndpoints = "BailianAllowPrivateEndpoints"

// allowedBailianCustomPorts are the only ports a non-official custom endpoint
// may use, even when private endpoints are authorised.
var allowedBailianCustomPorts = map[string]bool{"80": true, "443": true, "8080": true, "8443": true}

// bailianOfficialEndpoint reports whether the host is an official preset
// endpoint. These are https-only and need no private-IP opt-in.
func bailianOfficialEndpoint(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if host == "dashscope.aliyuncs.com" || host == "dashscope-intl.aliyuncs.com" ||
		host == bailianUSDashScopeHost || host == bailianHKDashScopeHost {
		return true
	}
	return MatchesUpstreamHost(host, "aliyuncs.com", "alibabacloud.com")
}

// isPrivateUpstreamIP covers RFC1918, loopback, link-local, CGNAT, unique-local
// and unspecified addresses for both IPv4 and IPv6.
func isPrivateUpstreamIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}

// validateBailianCustomEndpoint guards every Bailian HTTP request entry. It
// distinguishes three endpoint classes: official presets (https + allowlisted
// ports), administrator custom public endpoints (https + public IP only), and
// explicitly authorised self-hosted endpoints (private IP allowed only when
// BailianAllowPrivateEndpoints is set). DNS rebinding and metadata addresses
// stay blocked in every class.
func validateBailianCustomEndpoint(raw string) (*url.URL, error) {
	parsed, err := validateUpstreamEndpoint(raw)
	if err != nil {
		return nil, err
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	port := parsed.Port()
	if port == "" {
		if strings.EqualFold(parsed.Scheme, "https") {
			port = "443"
		} else {
			port = "80"
		}
	}
	official := bailianOfficialEndpoint(host)
	selfHostedAuthorised := strings.EqualFold(
		strings.TrimSpace(common.GetOption(BailianAllowPrivateEndpoints)), "true",
	)
	if !official {
		if !strings.EqualFold(parsed.Scheme, "https") && !selfHostedAuthorised {
			return nil, errors.New("custom Bailian endpoint must use https unless a private self-hosted endpoint is authorised")
		}
		// An authorised self-hosted endpoint may use a non-standard port; an
		// ordinary administrator custom endpoint is restricted to the allowlist.
		if !selfHostedAuthorised && !allowedBailianCustomPorts[port] {
			return nil, fmt.Errorf("custom Bailian endpoint port %q is not allowed", port)
		}
	}
	// Literal IP checks are applied up front; hostnames are re-checked after
	// resolution in safeUpstreamDialContext (DNS rebinding defence).
	if ip := net.ParseIP(host); ip != nil {
		if isBlockedUpstreamHost(host) {
			return nil, fmt.Errorf("Bailian endpoint host %q is a blocked address", host)
		}
		if isPrivateUpstreamIP(ip) &&
			!strings.EqualFold(strings.TrimSpace(common.GetOption(BailianAllowPrivateEndpoints)), "true") {
			return nil, fmt.Errorf("Bailian endpoint host %q is a private address; authorise self-hosted endpoints to allow it", host)
		}
	}
	return parsed, nil
}

// MatchesUpstreamHost reports whether raw points at one of the allowed domains
// or a subdomain of them. Matching is done on the parsed hostname so lookalike
// lookalike hosts never match.
func MatchesUpstreamHost(raw string, domains ...string) bool {
	host := upstreamHostname(raw)
	if host == "" {
		return false
	}
	for _, domain := range domains {
		domain = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
		if domain == "" {
			continue
		}
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

// IsUterRouteHost reports whether the channel address belongs to UterRoute.
func IsUterRouteHost(raw string) bool {
	host := UterRouteUpstreamHost()
	if host == "" {
		return false
	}
	return MatchesUpstreamHost(raw, host)
}

// IsUterRouteEndpoint requires the full configured origin (scheme + host +
// port), not just the hostname. Host-only matching would let a manual sync
// aimed at the same loopback host but an arbitrary local port be treated as
// the configured upstream.
func IsUterRouteEndpoint(raw string) bool {
	configured := strings.TrimSpace(UterRouteUpstreamBaseURL())
	if configured == "" || strings.TrimSpace(raw) == "" {
		return false
	}
	parse := func(value string) (*url.URL, bool) {
		if !strings.Contains(value, "://") {
			value = "https://" + value
		}
		parsed, err := url.Parse(strings.TrimSpace(value))
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return nil, false
		}
		return parsed, true
	}
	want, ok := parse(configured)
	if !ok {
		return false
	}
	got, ok := parse(raw)
	if !ok {
		return false
	}
	return strings.EqualFold(want.Scheme, got.Scheme) &&
		strings.EqualFold(strings.TrimSuffix(want.Host, "."), strings.TrimSuffix(got.Host, "."))
}

// IsUterAPIHost reports whether the channel address belongs to Uter-API.
func IsUterAPIHost(raw string) bool {
	host := UterAPIUpstreamHost()
	if host == "" {
		return false
	}
	return MatchesUpstreamHost(raw, host)
}

// IsUterOwnedPricingChannel is the single source of truth for the question
// "must this channel never be priced by the generic New API /api/pricing sync?"
//
// Uter.ai, Uter-API and Uter Route are Uter's own upstream contracts. Their
// prices carry model-group discount context that the generic document does not
// have; letting the generic sync write "newapi:/api/pricing" rows for them
// creates two contradictory price paths. The channel-type check is
// authoritative so a channel cannot escape by pointing at a lookalike host;
// the host checks cover legacy channels created before the dedicated types
// existed. Every sync gate MUST call this function instead of maintaining its
// own type/host list.
func IsUterOwnedPricingChannel(channelType int, baseURL string) bool {
	if constant.IsUterRelayProtocolChannelType(channelType) {
		return true
	}
	return IsUterRouteHost(baseURL) || IsUterAPIHost(baseURL)
}

// IsBailianHost reports whether the channel address is a DashScope or Model
// Studio endpoint. The bare aliyuncs.com host is deliberately not included: it
// serves no model API and must be normalised to dashscope.aliyuncs.com first.
// IsCustomPricingChannel is the pricing-layer source of truth. Uter-API and
// Uter Route are dedicated channel types; Uter-Bailian (68) is the only channel
// that keeps the Bailian catalogue. None of these may fall through to the
// generic New API /api/pricing display or sync semantics.
func IsCustomPricingChannel(channelType int, baseURL string) bool {
	if constant.IsCustomPricingChannelType(channelType) {
		return true
	}
	return IsBailianChannelContext(channelType, baseURL)
}

// IsBailianChannelContext is the single source of truth for whether a channel
// uses Uter's Bailian (Model Studio) custom catalogue/pricing/sync semantics.
// Only the dedicated Uter-Bailian type (68) qualifies. Legacy Ali (17) was
// reverted to upstream new-api semantics, and host-based detection is fully
// disabled: pointing any other type at a DashScope/Model Studio endpoint must
// never silently re-enable the Bailian pricing path.
func IsBailianChannelContext(channelType int, _ string) bool {
	return constant.IsBailianCustomWizardChannelType(channelType)
}

func IsBailianHost(raw string) bool {
	host := upstreamHostname(raw)
	switch host {
	case "dashscope.aliyuncs.com", "dashscope-intl.aliyuncs.com", "dashscope-us.aliyuncs.com":
		return true
	}
	return strings.HasSuffix(host, ".maas.aliyuncs.com")
}

// manualUpstreamProviderForHost maps well-known vendor hosts to their manual
// pricing capability descriptor. It uses exact-or-subdomain matching so
// lookalike domains never inherit a provider's capabilities.
func manualUpstreamProviderForHost(baseURL string) string {
	switch {
	case MatchesUpstreamHost(baseURL, "openai.com"):
		return "openai"
	case MatchesUpstreamHost(baseURL, "anthropic.com"):
		return "anthropic"
	case MatchesUpstreamHost(baseURL, "generativelanguage.googleapis.com"):
		return "google-gemini"
	case MatchesUpstreamHost(baseURL, "openai.azure.com"):
		return "microsoft-azure"
	case MatchesUpstreamHost(baseURL, "amazonaws.com"):
		return "aws-bedrock"
	case MatchesUpstreamHost(baseURL, "tencentcloudapi.com"):
		return "tencent-hunyuan"
	case MatchesUpstreamHost(baseURL, "volces.com"):
		return "volcengine"
	case MatchesUpstreamHost(baseURL, UterAPIUpstreamHost()):
		return "uterapi"
	default:
		return ""
	}
}

func upstreamHostname(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
}

// validateUpstreamEndpoint guards every outbound pricing request. Channel base
// URLs are operator input, so a saved value must not be able to reach cloud
// metadata services or use a non-HTTP scheme.
func validateUpstreamRedirect(origin, target *url.URL) error {
	if origin == nil || target == nil {
		return errors.New("upstream redirect has no URL")
	}
	if !strings.EqualFold(
		strings.TrimSuffix(origin.Hostname(), "."),
		strings.TrimSuffix(target.Hostname(), "."),
	) {
		return errors.New("upstream redirect changed host")
	}
	// Go replays Authorization on same-host redirects. An HTTPS-to-HTTP
	// downgrade would put the upstream API key on the wire in clear text.
	if strings.EqualFold(origin.Scheme, "https") && !strings.EqualFold(target.Scheme, "https") {
		return errors.New("upstream redirect downgraded https to http")
	}
	if effectiveUpstreamPort(origin) != effectiveUpstreamPort(target) {
		return errors.New("upstream redirect changed port")
	}
	_, err := validateUpstreamEndpoint(target.String())
	return err
}

func effectiveUpstreamPort(parsed *url.URL) string {
	if parsed == nil {
		return ""
	}
	if port := parsed.Port(); port != "" {
		return port
	}
	if strings.EqualFold(parsed.Scheme, "https") {
		return "443"
	}
	if strings.EqualFold(parsed.Scheme, "http") {
		return "80"
	}
	return ""
}

// ValidateProbeBaseURL guards operator-supplied probe endpoints. It reuses the
// project's upstream URL contract so an unsaved draft cannot send a paid probe
// to an opaque URL, an embedded-credential URL, or a metadata endpoint.
func ValidateProbeBaseURL(raw string) error {
	_, err := validateUpstreamEndpoint(raw)
	return err
}

func validateUpstreamEndpoint(raw string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("invalid upstream URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("upstream URL must use http or https")
	}
	if parsed.Host == "" {
		return nil, errors.New("upstream URL has no host")
	}
	if parsed.User != nil {
		return nil, errors.New("upstream URL must not embed credentials")
	}
	if isBlockedUpstreamHost(parsed.Hostname()) {
		// Downstream contracts (and operators) look for "blocked address";
		// keep that wording stable.
		return nil, fmt.Errorf("upstream host %q is a blocked address", parsed.Hostname())
	}
	return parsed, nil
}

// isBlockedUpstreamHost blocks cloud instance-metadata endpoints and addresses
// that cannot be a real upstream. Private ranges stay usable so self-hosted
// gateways on a LAN keep working.
func isBlockedUpstreamHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	switch host {
	case "", "metadata", "metadata.google.internal", "instance-data", "instance-data.ec2.internal":
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	// Alibaba Cloud's metadata service lives in the carrier-grade NAT range.
	if ip.Equal(net.ParseIP("100.100.100.200")) {
		return true
	}
	return false
}

// newUpstreamHTTPClient returns a client for upstream pricing documents. The
// dialer re-checks the resolved addresses (DNS rebinding) and redirects may not
// change the host.
func newUpstreamHTTPClient(timeout time.Duration) *http.Client {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           safeUpstreamDialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: upstreamGuardTransport{next: transport},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many upstream redirects")
			}
			return validateUpstreamRedirect(via[0].URL, req.URL)
		},
	}
}

func safeUpstreamDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	resolved, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, candidate := range resolved {
		if isBlockedUpstreamHost(candidate.IP.String()) {
			return nil, fmt.Errorf("upstream host %q resolves to a blocked address", host)
		}
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return dialer.DialContext(ctx, network, address)
}

// upstreamGuardTransport validates the destination before any proxy or dial
// runs. DialContext alone is not enough: with HTTP_PROXY configured the dialer
// only sees the proxy host, so a metadata IP literal would otherwise bypass the
// guard and hit the network.
type upstreamGuardTransport struct {
	next http.RoundTripper
}

func (t upstreamGuardTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, errors.New("upstream request has no URL")
	}
	if _, err := validateUpstreamEndpoint(req.URL.String()); err != nil {
		return nil, err
	}
	return t.next.RoundTrip(req)
}

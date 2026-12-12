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
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// UterAPIUpstreamURLOption stores the operational endpoint for Uter-API. It is
// deployment configuration rather than source code, so the white-labelled
// codebase never names the supplier. Existing Uter-API channels keep working
// when the option is unset because their base URL is reused.
const UterAPIUpstreamURLOption = "UterAPIUpstreamBaseURL"

// UterAPIUpstreamBaseURL returns the configured endpoint. An empty result
// means creation must stop until an administrator configures the option.
func UterAPIUpstreamBaseURL() string {
	value := strings.TrimSpace(common.GetOption(UterAPIUpstreamURLOption))
	if value == "" {
		return ""
	}
	if !strings.Contains(value, "://") {
		value = "https://" + value
	}
	return strings.TrimRight(value, "/")
}

// UterAPIUpstreamHost exposes only the host for provider detection.
func UterAPIUpstreamHost() string {
	base := UterAPIUpstreamBaseURL()
	if base == "" {
		return ""
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return ""
	}
	return parsed.Hostname()
}

// UterAPIEffectiveBaseURL is the single resolution of the Uter-API discovery
// endpoint. System Settings → Channels stores the API address per provider;
// the legacy option remains a fallback for deployments that have not migrated.
// Group listing, model discovery and the creation wizard must all use this
// function or a settings-only deployment ends up with an empty group list.
func UterAPIEffectiveBaseURL() string {
	return UterAPIUpstreamBaseURLForChannel()
}

// UterAPIUpstreamBaseURLForChannel is the isolated endpoint resolver for
// 优特-API only.
func UterAPIUpstreamBaseURLForChannel() string {
	if value := strings.TrimSpace(UterAPIChannelProviderCredentials().APIURL); value != "" {
		return value
	}
	return UterAPIUpstreamBaseURL()
}

// UterClaudeUpstreamBaseURLForChannel is the isolated endpoint resolver for
// 优特-Claude only.
func UterClaudeUpstreamBaseURLForChannel() string {
	if value := strings.TrimSpace(UterClaudeChannelProviderCredentials().APIURL); value != "" {
		return value
	}
	return UterAPIUpstreamBaseURL()
}

// UterGPTUpstreamBaseURLForChannel is the isolated endpoint resolver for
// 优特-GPT only.
func UterGPTUpstreamBaseURLForChannel() string {
	if value := strings.TrimSpace(UterGPTChannelProviderCredentials().APIURL); value != "" {
		return value
	}
	return UterAPIUpstreamBaseURL()
}

// UterAPIEffectiveBaseURLForProvider selects one explicit channel resolver.
// There is no family fallback: an unknown provider has no endpoint.
func UterAPIEffectiveBaseURLForProvider(providerID string) string {
	switch providerID {
	case UterClaudeProviderID:
		return UterClaudeUpstreamBaseURLForChannel()
	case UterGPTProviderID:
		return UterGPTUpstreamBaseURLForChannel()
	case UterAPIProviderID:
		return UterAPIUpstreamBaseURLForChannel()
	default:
		return ""
	}
}

func uterapiPricingURL() string {
	base := UterAPIEffectiveBaseURL()
	if base == "" {
		return ""
	}
	return base + "/api/pricing"
}

// UterAPIGroup is one upstream billing group. A key belongs to exactly one group
// and the group multiplier decides the actual price and visible models.
type UterAPIGroup struct {
	Key   string  `json:"key"`
	Name  string  `json:"name"`
	Ratio float64 `json:"ratio"`
}

// FetchUterAPIGroups reads only 优特-API's billing groups.
func FetchUterAPIGroups(ctx context.Context) ([]UterAPIGroup, error) {
	base := UterAPIUpstreamBaseURLForChannel()
	if base == "" {
		return nil, errors.New("Uter-API upstream endpoint is not configured")
	}
	pricingURL := strings.TrimRight(base, "/") + "/api/pricing"
	payload, err := fetchCachedUterAPIPricingPayload(ctx, pricingURL, "")
	if err != nil {
		return nil, err
	}
	return uterapiGroupsFromPayload(payload), nil
}

// FetchUterClaudeGroups reads only 优特-Claude's billing groups.
func FetchUterClaudeGroups(ctx context.Context) ([]UterAPIGroup, error) {
	base := UterClaudeUpstreamBaseURLForChannel()
	if base == "" {
		return nil, errors.New("Uter-Claude upstream endpoint is not configured")
	}
	pricingURL := strings.TrimRight(base, "/") + "/api/pricing"
	payload, err := fetchCachedUterAPIPricingPayload(ctx, pricingURL, "")
	if err != nil {
		return nil, err
	}
	return uterapiGroupsFromPayload(payload), nil
}

// FetchUterGPTGroups reads only 优特-GPT's billing groups.
func FetchUterGPTGroups(ctx context.Context) ([]UterAPIGroup, error) {
	base := UterGPTUpstreamBaseURLForChannel()
	if base == "" {
		return nil, errors.New("Uter-GPT upstream endpoint is not configured")
	}
	pricingURL := strings.TrimRight(base, "/") + "/api/pricing"
	payload, err := fetchCachedUterAPIPricingPayload(ctx, pricingURL, "")
	if err != nil {
		return nil, err
	}
	return uterapiGroupsFromPayload(payload), nil
}

func uterapiGroupsFromPayload(payload *GenericPricingPayload) []UterAPIGroup {
	if payload == nil {
		return nil
	}
	groups := make([]UterAPIGroup, 0, len(payload.GroupRatio))
	for key, ratio := range payload.GroupRatio {
		name := key
		if display, ok := payload.GroupDisplay[key]; ok && strings.TrimSpace(display.Name) != "" {
			name = strings.TrimSpace(display.Name)
		}
		groups = append(groups, UterAPIGroup{Key: key, Name: name, Ratio: ratio})
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Ratio != groups[j].Ratio {
			return groups[i].Ratio < groups[j].Ratio
		}
		return groups[i].Key < groups[j].Key
	})
	return groups
}

func fetchUterAPIPricingPayload(ctx context.Context, baseURL, apiKey string) (*GenericPricingPayload, error) {
	endpoint, err := uterapiPricingEndpointFor(baseURL)
	if err != nil {
		return nil, err
	}
	if _, err := validateUpstreamEndpoint(endpoint); err != nil {
		return nil, err
	}
	requestCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	}
	req.Header.Set("Accept", "application/json")
	client := newUpstreamHTTPClient(20 * time.Second)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("Uter-API pricing returned status %d", res.StatusCode)
	}
	// 所有 xxapi 抓取入口统一走规范化读取器（方案 §7.3）：typed view、
	// 行级原文、文档级原文与文档指纹一次读取同时产出，禁止旁路裸解码。
	parsed, err := parseGenericPricingPayload(body)
	if err != nil {
		return nil, fmt.Errorf("Uter-API pricing payload is not usable: %w", err)
	}
	if err := attachGenericDocumentMirror(parsed.Payload, parsed); err != nil {
		return nil, err
	}
	// 每份文档按实际抓取密钥的不可逆摘要隔离（方案 §4.3）。放在抓取入口
	// 而非批量循环，确保健康子集降级、二次校验等旁路同样带指纹。
	parsed.Payload.DocumentKeyFingerprint = uterAPIKeyFingerprint(apiKey)
	return parsed.Payload, nil
}

// uterapiPricingEndpointFor resolves /api/pricing at the site root, stripping a
// pasted /v1 suffix.
func uterapiPricingEndpointFor(baseURL string) (string, error) {
	base := strings.TrimSpace(baseURL)
	if base == "" {
		base = UterAPIEffectiveBaseURL()
	}
	if base == "" {
		return "", errors.New("Uter-API upstream endpoint is not configured")
	}
	if !strings.Contains(base, "://") {
		base = "https://" + base
	}
	parsed, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || parsed.Host == "" {
		return "", errors.New("Invalid Uter-API base URL")
	}
	parsed.Path = strings.TrimSuffix(parsed.Path, "/v1")
	parsed.RawQuery = ""
	if strings.HasSuffix(strings.TrimRight(parsed.Path, "/"), "/api/pricing") {
		return strings.TrimRight(parsed.String(), "/"), nil
	}
	return parsed.String() + "/api/pricing", nil
}

// AuthorizedUterAPIModels intersects the models every enabled key can call
// with the models the selected upstream billing group is allowed to use. Group
// membership comes from each pricing entry's enable_groups — never from model
// name prefixes. A model whose group membership cannot be confirmed is excluded
// so it cannot silently inherit another group's multiplier.
func AuthorizedUterAPIModels(ctx context.Context, baseURL, group string, keys []string, discovered []string) ([]string, error) {
	keys = normalizeUterAPIKeys(keys)
	if len(keys) == 0 {
		return nil, errors.New("Uter-API channel has no usable API key")
	}
	_, _, allowed, err := fetchUterAPIAuthorizedCatalog(ctx, baseURL, group, keys)
	if err != nil {
		return nil, err
	}
	wanted := make(map[string]bool, len(discovered))
	for _, name := range discovered {
		if name = strings.TrimSpace(name); name != "" {
			wanted[name] = true
		}
	}
	out := make([]string, 0, len(wanted))
	for name := range wanted {
		if allowed[name] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}

// SyncUterAPIChannelPricing is the creation-time path: it derives the default
// sale price after the group discount and credit-dollar conversion. The
// provider identity is fixed to channel 64; callers cannot pass another
// channel's identity into this entry.
func SyncUterAPIChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, float64, string, error) {
	written, _, ratio, groupName, err := syncUterAPIChannelPricing(ctx, channel, group, true, true, UterAPIProviderID)
	return written, ratio, groupName, err
}

// RefreshUterAPIChannelPricing is the recurring/manual refresh path. It keeps
// the official and channel quotes current without re-deriving a sale price on
// every poll; a configured pricing schedule remains the only automatic writer.
func RefreshUterAPIChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, []string, float64, string, error) {
	return syncUterAPIChannelPricing(ctx, channel, group, false, false, UterAPIProviderID)
}

// ReverifyUterAPIChannelPricing is the post-edit re-verification path. Unlike a
// periodic refresh it must re-derive the channel sale price after credentials,
// endpoint, served models or redirect aliases changed: the previous AUTO price
// was authorized under the old inputs and cannot be trusted. Re-derivation is
// safe for operator/batch/approved prices because UpsertChannelOfficialPricing
// keeps those owners untouched. Authorization is checked strictly across every
// enabled key, matching the creation gate, so a replacement key that lost a
// group or model cannot re-enable the channel.
func ReverifyUterAPIChannelPricing(ctx context.Context, channel *model.Channel, group string) (int, error) {
	written, _, _, _, err := syncUterAPIChannelPricing(ctx, channel, group, true, false, UterAPIProviderID)
	return written, err
}

// refreshUterCatalogChannelPricingForLegacy preserves the billing identity of
// pre-brand channels that still reach the Uter catalogue by Base URL. It is
// deliberately unexported and is not used by channels 64/66/67: those own a
// compile-time-bound entry. Channel 65 never enters this kernel at all.
func refreshUterCatalogChannelPricingForLegacy(
	ctx context.Context,
	channel *model.Channel,
	group string,
	providerID string,
) (int, []string, float64, string, error) {
	return syncUterAPIChannelPricing(ctx, channel, group, false, false, providerID)
}

func syncUterAPIChannelPricing(
	ctx context.Context,
	channel *model.Channel,
	group string,
	deriveSalePrice bool,
	verify bool,
	providerID string,
) (int, []string, float64, string, error) {
	if channel == nil {
		return 0, nil, 0, "", errors.New("channel is required")
	}
	// Every dedicated entry passes a compile-time identity into this shared
	// kernel. An empty identity is a programming error and must fail closed
	// rather than quietly falling back to channel 64's provider.
	resolvedProvider := strings.TrimSpace(providerID)
	if resolvedProvider == "" {
		return 0, nil, 0, "", errors.New("Uter catalog pricing requires a fixed provider identity")
	}
	release, acquired, lockErr := acquireChannelPricingSyncLock(channel.Id)
	if lockErr != nil {
		return 0, nil, 0, "", lockErr
	}
	if !acquired {
		return 0, nil, 0, "", ErrPricingSyncInProgress
	}
	defer release()

	// P0-1: capture the durable price-version base BEFORE any network fetch, in
	// the same way as every other auto-sync source. The versioned commit CAS
	// compares against this value; reading it at commit time would let a slow
	// task overwrite a newer version. The authorization identity keeps its own,
	// independent CAS below.
	durableBase, baseErr := CaptureUterRoutePricingBase(channel.Id)
	if baseErr != nil {
		return 0, nil, 0, "", baseErr
	}
	now := time.Now().UTC()
	// The persisted channel row is the sole authority for endpoint, enabled
	// credentials, model selection and mapping. Callers may pass a masked
	// channel projection; using its Key while freezing identity from the DB
	// could fetch prices with one account and commit them under another.
	scopeChannel, scopeErr := model.GetChannelByIDForPricing(channel.Id, true)
	if scopeErr != nil {
		return 0, nil, 0, "", fmt.Errorf("load authoritative Uter-API channel %d: %w", channel.Id, scopeErr)
	}
	if scopeChannel == nil {
		return 0, nil, 0, "", fmt.Errorf("authoritative Uter-API channel %d not found", channel.Id)
	}
	scopeEndpoint := scopeChannel.GetBaseURL()
	scopeKeys := enabledUterAPIKeys(scopeChannel)
	if len(scopeKeys) == 0 {
		return 0, nil, 0, "", errors.New("Uter-API channel has no usable API key")
	}
	startScope := BeginPricingSync(
		channel.Id, resolvedProvider, scopeEndpoint, scopeKeys, group, now.Unix(),
	)
	var payloads []*GenericPricingPayload
	var ratio float64
	var allowed map[string]bool
	var visible []string
	var err error
	if deriveSalePrice {
		// Creation and automatic model adoption must prove every enabled key
		// can serve the model before a billable price is derived.
		payloads, ratio, allowed, err = fetchUterAPIAuthorizedCatalog(ctx, scopeEndpoint, group, scopeKeys, resolvedProvider)
		if err == nil {
			visible, err = discoverUterAPIModelIDsForProvider(ctx, scopeEndpoint, scopeKeys, payloads, resolvedProvider)
		}
	} else {
		// An established channel may refresh from a recorded healthy subset,
		// but only when that subset still agrees on authorization and models.
		payloads, ratio, allowed, visible, err = fetchUterAPIRefreshCatalogWithKeyHealth(
			ctx, channel.Id, scopeEndpoint, group, scopeKeys, now, resolvedProvider,
		)
	}
	if err != nil {
		return 0, nil, 0, "", err
	}
	payload := payloads[0]
	groupName := strings.TrimSpace(group)
	if display, ok := payload.GroupDisplay[group]; ok && strings.TrimSpace(display.Name) != "" {
		groupName = strings.TrimSpace(display.Name)
	}

	var mapping map[string]string
	if raw := strings.TrimSpace(scopeChannel.GetModelMapping()); raw != "" {
		_ = common.UnmarshalJsonStr(raw, &mapping)
	}
	upstreamName := func(requestName string) string {
		if resolved, cyclic := followUterRouteModelMapping(mapping, requestName); !cyclic && resolved != "" {
			return resolved
		}
		return requestName
	}

	// Re-check group authorization on every refresh. A model that lost its
	// enable_groups declaration must not keep a discounted, auto-derived price.
	servedModels := scopeChannel.GetModels()
	authorizedServed := make([]string, 0, len(servedModels))
	unauthorized := make([]string, 0)
	servedUpstream := make(map[string]bool, len(servedModels))
	for _, requestName := range servedModels {
		upstream := upstreamName(requestName)
		servedUpstream[upstream] = true
		if allowed[upstream] {
			authorizedServed = append(authorizedServed, requestName)
		} else {
			unauthorized = append(unauthorized, requestName)
		}
	}
	if len(unauthorized) > 0 {
		if _, markErr := model.MarkChannelPricingNeedsReviewForModels(
			channel.Id, unauthorized, "Uter-API group authorization removed",
		); markErr != nil {
			common.SysError(common.LogText("mark Uter-API unauthorized pricing failed: channel_id=%d, error=%v", channel.Id, markErr))
		}
		AppendUterAPIObservabilityEvent(
			UterAPIEventAuthorizationRemoved, "warn", channel.Id,
			strings.Join(unauthorized, ","),
			fmt.Sprintf("%d served model(s) lost Uter-API group authorization; auto prices parked for review", len(unauthorized)),
			now,
		)
	}
	if len(authorizedServed) == 0 && deriveSalePrice {
		// Creation-time adoption only: a draft has no operator-selected model
		// boundary yet, so the authorized catalogue is the initial selection.
		// Refresh paths must still fail closed on an empty selection.
		for _, name := range visible {
			if allowed[name] {
				authorizedServed = append(authorizedServed, name)
			}
		}
	}
	if len(authorizedServed) == 0 {
		return 0, nil, ratio, groupName, errors.New("no channel model is authorized for the selected Uter-API group")
	}

	discovered := make([]string, 0)
	for _, name := range visible {
		// UterRoute's public catalogue reports the full authorised model set
		// (including models already selected on the channel) so the create
		// wizard can list them. Uter-API keeps the original "new only" return.
		if allowed[name] && (resolvedProvider == "uterroute" || !servedUpstream[name]) {
			discovered = append(discovered, name)
		}
	}
	sort.Strings(discovered)
	if len(discovered) > 0 {
		AppendUterAPIObservabilityEvent(
			UterAPIEventModelDiscovered, "info", channel.Id,
			strings.Join(discovered, ","),
			fmt.Sprintf("%d authorized Uter-API model(s) discovered upstream", len(discovered)),
			now,
		)
	}

	// Uter-API is an independent provider and must never write a generic
	// newapi-compatible row. Resolve aliases through model_mapping so a
	// redirected channel still prices the request name the relay bills against.
	quota := uterCatalogQuotaPerUnitForProvider(resolvedProvider, genericQuotaPerUnit(GenericPricingEntry{}, payload))
	records := GenericChannelPricingRecordsWithMapping(
		channel.Id, authorizedServed, payload.Data, now,
		quota, deriveSalePrice, resolvedProvider, scopeChannel.GetModelMapping(),
	)
	if len(records) == 0 {
		return 0, discovered, ratio, groupName, errors.New("no pricing entries matched the channel models")
	}
	// P0-1 CAS: re-derive the live authorization from a freshly loaded channel
	// and reject a stale task BEFORE any billable write. The key set, upstream
	// group or endpoint may have been changed by an admin while this task was
	// fetching; writing under the old identity would bill the new credentials
	// at an old quote. The per-channel lock above serializes same-channel syncs.
	liveChannel, liveErr := model.GetChannelByIDForPricing(channel.Id, true)
	if liveErr != nil || liveChannel == nil {
		return 0, discovered, ratio, groupName, fmt.Errorf("reload channel %d for pricing identity: %w", channel.Id, liveErr)
	}
	// The caller's group is authoritative for this task. Do not re-read the
	// channel->group option here: it is a shared map keyed by channel id and a
	// freshly inserted channel can inherit a value from a previous slot/test,
	// producing a false "authorization changed". Group changes that matter are
	// caught by the version CAS below (a newer commit moves BaseVersion).
	liveGroup := group
	if identityErr := AssertPricingIdentityCurrent(
		channel.Id, resolvedProvider, liveChannel.GetBaseURL(),
		enabledUterAPIKeys(liveChannel), liveGroup, startScope,
	); identityErr != nil {
		AppendUterAPIObservabilityEvent(
			UterAPIEventSyncFailed, "error", channel.Id, group,
			identityErr.Error(), now,
		)
		return 0, discovered, ratio, groupName, identityErr
	}

	// P0-04: the billing group is NOT written here any more. It is committed in
	// the SAME transaction as the derived price rows and the identity version
	// (see CommitPricingSyncWithIdentityAndOptions below), so a new group can
	// never go live against old prices, and a price-write failure rolls the
	// group back with it. We only compute its option value now (a read), which
	// must happen before the write transaction opens on SQLite.
	groupOptionValue, groupOptErr := GenericUpstreamBillingGroupOptionValue(channel.Id, group)
	if groupOptErr != nil {
		return 0, discovered, ratio, groupName, fmt.Errorf("build Uter-API billing group option: %w", groupOptErr)
	}
	if ratio != 1 {
		for i := range records {
			applyGroupRatioToRecord(&records[i], group, ratio)
		}
	}
	// The upstream quotes credit dollars (¥1 buys $1 of balance). Convert the
	// channel price into real USD before persisting it; official reference
	// tiers stay untouched. A bad rate aborts the sync instead of writing a
	// misleading price.
	if err := applyUterAPICreditExchangeRateForProvider(records, resolvedProvider); err != nil {
		return 0, discovered, ratio, groupName, err
	}
	// Second verification before any billable write: re-fetch the authorized
	// Uter-API catalogue in a brand-new context (the caller may carry an
	// operation-level cache holding the snapshot under test), rebuild the same
	// rows including group ratio and credit exchange rate, then compare every
	// official and channel price. A mismatched row is dropped and never becomes
	// a sale price.
	verified := VerifyAndFilterPricingRecords(context.Background(), channel.Id, records,
		func(vctx context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			// Use the side-effect-free fetch path. The refresh variant writes
			// key-health state and observability events, which must not be
			// duplicated by a verification probe. A refresh may legitimately
			// run on a healthy key subset; probing with a degraded key would
			// fail for auth reasons and look like a price mismatch.
			verifyKeys := scopeKeys
			if health := loadUterAPIKeyHealth(channel.Id); len(health) > 0 {
				healthy := make([]string, 0, len(scopeKeys))
				for _, key := range scopeKeys {
					if state, ok := health[uterAPIKeyFingerprint(key)]; ok && state.Status == uterAPIKeyHealthy {
						healthy = append(healthy, key)
					}
				}
				if len(healthy) > 0 {
					verifyKeys = healthy
				}
			}
			freshPayloads, freshErr := fetchUterAPIPricingPayloads(vctx, scopeEndpoint, verifyKeys)
			if freshErr != nil {
				return nil, freshErr
			}
			freshRatio, freshErr := validateUterAPIGroupConsistencyForProvider(freshPayloads, group, resolvedProvider)
			if freshErr != nil {
				return nil, freshErr
			}
			freshAllowed := authorizedUterAPIModelSetForProvider(freshPayloads, group, resolvedProvider)
			if len(freshPayloads) == 0 || freshPayloads[0] == nil {
				return nil, errors.New("Uter-API verification returned no pricing payload")
			}
			freshAuthorized := make([]string, 0, len(authorizedServed))
			for _, name := range authorizedServed {
				if freshAllowed[upstreamName(name)] {
					freshAuthorized = append(freshAuthorized, name)
				}
			}
			fresh := GenericChannelPricingRecordsWithMapping(
				channel.Id, freshAuthorized, freshPayloads[0].Data, now,
				uterCatalogQuotaPerUnitForProvider(resolvedProvider, genericQuotaPerUnit(GenericPricingEntry{}, freshPayloads[0])),
				deriveSalePrice, resolvedProvider, scopeChannel.GetModelMapping(),
			)
			if freshRatio != 1 {
				for i := range fresh {
					applyGroupRatioToRecord(&fresh[i], group, freshRatio)
				}
			}
			if err := applyUterAPICreditExchangeRateForProvider(fresh, resolvedProvider); err != nil {
				return nil, err
			}
			return fresh, nil
		})
	if len(verified) == 0 && len(records) > 0 {
		return 0, discovered, ratio, groupName,
			fmt.Errorf("all %d Uter-API price records failed second verification; nothing written", len(records))
	}
	// P0-03/P0-04: price rows, the identity version and the billing-group option
	// are committed in ONE transaction under a compare-and-swap on the identity
	// captured at task start. A stale task (rotated key / changed group / newer
	// commit) writes nothing; a partial write rolls everything back. Only the
	// records that passed second verification (verified) reach the store, the
	// identity digest and the purchase-cost contract.
	// Cross-check runs BEFORE the transaction (its baseline lookup needs a
	// separate connection and would deadlock a held SQLite writer).
	model.ApplyOfficialCrossCheckForChannelPricing(verified)
	// The group cost contract is part of the same verified candidate. Attach it
	// before the single transaction and before the digest so a cost change can
	// never publish under an identity digest from the previous contract.
	// The purchase contract must use the SAME factor as the channel price —
	// credit dollars → real USD including 充值成本率 — otherwise procurement
	// is understated by the surcharge and the pricing rules diverge.
	if err := attachUterAPICreditGroupPurchaseCostForProvider(channel.Id, group, payload, verified, scopeChannel.GetModelMapping(), resolvedProvider); err != nil {
		return 0, discovered, ratio, groupName, err
	}
	// P0-03: re-read the channel RIGHT BEFORE the commit so a key rotation or
	// endpoint change that happened during the fetch is observed by the CAS.
	// Using the channel loaded before verification would let a task fetched
	// under old credentials write prices under the new credential identity.
	commitChannel, commitErr := model.GetChannelByIDForPricing(channel.Id, true)
	if commitErr != nil || commitChannel == nil {
		return 0, discovered, ratio, groupName,
			fmt.Errorf("reload channel %d for pricing commit: %w", channel.Id, commitErr)
	}
	// 方案 §7.6 单一判定源：规范化行级原文（recordDigest 内）+ 文档指纹。
	// 顶层 group_ratio / vendors / supported_endpoint 等单独变化时行级 digest
	// 不变，若不一并混入文档指纹，整批会被误判为「无变化」而跳过重算。
	documentDigest := xxapiDocumentDigestKey(payloads)
	recordDigests := make([]string, 0, len(verified))
	for _, record := range verified {
		recordDigests = append(recordDigests, recordDigest(record)+"#doc:"+documentDigest)
	}
	// 文档快照、价格行、变更历史在同一次版本事务提交（方案 §7.7）。
	// 快照按 provider + 不可逆密钥摘要隔离，任一密钥失败即整批 fail-closed。
	documentSnapshotOptions, snapshotErr := xxapiBuildDocumentSnapshotOptions(
		resolvedProvider, payloads, now.Unix(),
	)
	if snapshotErr != nil {
		return 0, discovered, ratio, groupName, snapshotErr
	}
	catalogModels := append([]string(nil), authorizedServed...)
	// P0-1: Uter-API now commits through the SAME versioned release path as the
	// other auto-sync sources. The authorization CAS and the billing-group
	// option are injected as an IdentityCommit hook that runs inside the single
	// activation transaction, so identity, group option, price rows and the
	// PricingRelease ledger become visible atomically. A rejected CAS or a
	// stale base rolls the whole batch back and leaves the previous ACTIVE
	// version untouched — no more direct UpsertChannelOfficialPricing bypass.
	identityHook := func(tx *gorm.DB) (map[string]string, error) {
		identity, err := CommitPricingSyncWithIdentityAndOptions(
			tx, startScope, commitChannel.GetBaseURL(), enabledUterAPIKeys(commitChannel), group,
			catalogModels, recordDigests, now.Unix(), nil, nil,
		)
		if err != nil {
			return nil, err
		}
		// 文档快照与身份 CAS、价格行、发布账本共用同一写事务。
		merged := make(map[string]string, len(documentSnapshotOptions)+2)
		for key, value := range documentSnapshotOptions {
			merged[key] = value
		}
		merged[channelPricingIdentityKey(channel.Id)] = string(mustMarshalIdentity(identity))
		merged[GenericUpstreamBillingGroupKey] = groupOptionValue
		return merged, nil
	}
	committed, commitErr := CommitAutomaticPricingVersionWithOptions(
		channel.Id,
		resolvedProvider+"-catalog",
		automaticPricingVersionLabel(resolvedProvider+"-catalog", now),
		durableBase,
		verified,
		catalogModels,
		AutomaticPricingCommitOptions{
			IdentityCommit: identityHook,
			ForceRewrite:   deriveSalePrice,
			SourceRunID:    priceUpdateRunIDFromContext(ctx),
		},
	)
	if commitErr != nil {
		return 0, discovered, ratio, groupName, commitErr
	}
	written := committed
	// UterRoute used to be synced by the dedicated path, which pruned auto rows
	// left by an earlier generic sync. Keep that invariant after the engine
	// switch: a stale "newapi-compatible" row would duplicate every model at
	// the undiscounted base price in the editor's fetched-price table.
	if resolvedProvider == "uterroute" {
		if _, keptRows, delErr := model.DeleteAutoDerivedPricingForOtherProvider(channel.Id, "uterroute"); delErr != nil {
			common.SysError(common.LogText("prune generic uterroute pricing rows failed: channel_id=%d, error=%v", channel.Id, delErr))
		} else if keptRows > 0 {
			common.SysLog(common.LogText("kept %d manually priced rows under other providers for uterroute channel %d", keptRows, channel.Id))
		}
	}
	// Option values were published by ActivatePricingVersion after commit;
	// invalidate the derived caches against the now-current option snapshot.
	model.InvalidateChannelPricingWriteCaches(verified, channel.Id)

	// P1-3.1: the model lifecycle uses the FULL authorized catalogue
	// (authorizedServed), never the price records. A model that is still served
	// and authorized but has no public quote stays visible; it must not be
	// disabled just because no price row was derived for it.
	if len(catalogModels) > 0 {
		_, _, _, _ = model.ApplyChannelLifecycleSnapshot(channel.Id, catalogModels, time.Now().Unix(), model.ChannelModelMissingDisableThreshold)
	}
	// Verification belongs to the operation boundary, not the sync kernel.
	// A scheduled refresh still has to apply its pricing schedule afterwards,
	// so it verifies once at the end of that cycle instead.
	if verify {
		verifyResult, verifyErr := AutoVerifyChannelPricingWithContext(ctx, channel.Id)
		if verifyFailure := ChannelPricingVerificationFailure(verifyResult, verifyErr); verifyFailure != nil {
			return written, discovered, ratio, groupName, verifyFailure
		}
	}
	return written, discovered, ratio, groupName, nil
}

// applyGroupRatioToRecord applies the group multiplier to the executable channel
// price and records the group/ratio on the normalized quote for audit.
func applyGroupRatioToRecord(record *model.ChannelOfficialPricingRecord, group string, ratio float64) {
	if record == nil || ratio <= 0 || ratio == 1 {
		return
	}
	if strings.TrimSpace(record.InternalPricing) != "" {
		var internal model.ChannelInternalPricing
		if common.UnmarshalJsonStr(record.InternalPricing, &internal) == nil &&
			strings.TrimSpace(internal.BillingExpr) != "" {
			expr := fmt.Sprintf("(%s) * %s", strings.TrimSpace(internal.BillingExpr), strconv.FormatFloat(ratio, 'f', -1, 64))
			if NormalizeUpstreamExpression(expr).Executable {
				internal.BillingExpr = expr
				source := strings.TrimSpace(record.Source)
				if source == "" {
					source = "uterapi:/api/pricing"
				}
				internal.Source = fmt.Sprintf("%s#group=%s", source, group)
				if encoded, err := common.Marshal(internal); err == nil {
					record.InternalPricing = string(encoded)
				}
			}
		}
	}
	var official model.ChannelOfficialPricing
	if common.UnmarshalJsonStr(record.NormalizedPricing, &official) == nil {
		// The channel quote is the UPSTREAM price under this discount group,
		// never the operator sale price. Use the official upstream expression
		// as the base; the internal expression already carries Uter's markup
		// and would contaminate the quote (e.g. 10 -> 11 before the discount).
		// Only the provider-published expression is a valid source for the
		// upstream quote. InternalPricing may be a sale expression derived from
		// the official reference; using it here would overwrite a real ChannelPrice
		// with an official-list-derived amount.
		quoteExpr := official.BillingExpr
		if official.Source == officialReferencePricingSource && len(official.Tiers) > 0 &&
			strings.TrimSpace(quoteExpr) != "" && uterAPIExpressionIsAliasQuote(quoteExpr, official.Tiers[0]) {
			// The upstream catalogue may publish an alias under another model's
			// expression (GPT-luna carries the sol p*5 coefficients while the
			// gated reference says 0.2). For such placeholders the discounted
			// quote comes from the reference tier, not the borrowed expression.
			tier := scaledOfficialReferenceTier(official.Tiers[0], ratio)
			tier.RangeName = "channel"
			official.ChannelPrice = &tier
			// 方案 §4.4：别名价格由官方参考价 × 倍率推导，必须标记
			// DERIVED_FROM_OFFICIAL + UNVERIFIED。该值写入 ChannelPrice（渠道
			// 报价字段）而非 Tiers（官方价字段），其 PriceKind 已由上游归类为
			// UPSTREAM_QUOTE。只打标记，不改价格数值与 NeedsReview，避免影响计费。
			official.Derivation = model.PriceDerivationDerivedFromOfficial
			official.VerificationStatus = string(model.PriceVerificationUnverifiedValue)
		} else if quoteExpr != "" {
			setChannelPriceFromExpression(&official, quoteExpr, ratio)
		} else if official.ChannelPrice != nil {
			// Ratio-only catalogue rows have no executable expression. Their
			// upstream quote was already separated into ChannelPrice by
			// rewriteGatewayOfficialPrice; scale that quote directly rather than
			// substituting the vendor's official tier (or leaving it undiscounted).
			tier := scaledOfficialReferenceTier(*official.ChannelPrice, ratio)
			tier.RangeName = "channel"
			official.ChannelPrice = &tier
		}
		official.DiscountGroup = group
		official.DiscountRatio = &ratio
		if encoded, err := common.Marshal(official); err == nil {
			record.NormalizedPricing = string(encoded)
		}
	}
}

// uterAPIExpressionIsAliasQuote reports whether the row's billing expression is
// a placeholder borrowed from another model instead of the model's own upstream
// quote. The gated official reference and the expression describe the same
// native price basis, so their input coefficients stay within 2x of each other;
// a wider gap (GPT-luna: sol's p*5 against a 0.2 reference, 25x) means the
// expression text belongs to the alias's base model and must not drive the
// channel quote.
func uterAPIExpressionIsAliasQuote(expr string, reference model.ChannelPricingTier) bool {
	units, ok := uterRouteOfficialUnitPrices(expr)
	if !ok || units.Input <= 0 {
		return true
	}
	officialInput := 0.0
	if reference.InputPerMillionUSD != nil {
		officialInput = reference.InputPerMillionUSD.Float64()
	}
	if officialInput <= 0 {
		return true
	}
	ratio := units.Input / officialInput
	return ratio < 0.5 || ratio > 2
}

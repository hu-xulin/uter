package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/types"
	"github.com/uter-ai/uter/setting/ratio_setting"
)

// 模型替换只对运营显式授权的两个渠道开放。这里的名称是渠道名白名单，不是
// 渠道类型，也不是模型名；其余渠道继续遵守模型保真锁，绝不跨模型改写。
const (
	ChannelNameClaudeBasic = "Claude-Basic"
	ChannelNameClaudePro   = "Claude-Pro"
)

var channelNamesWithModelFallback = map[string]struct{}{
	ChannelNameClaudeBasic: {},
	ChannelNameClaudePro:   {},
}

const (
	modelFallbackCacheTTL         = 10 * time.Minute
	modelFallbackNegativeCacheTTL = 2 * time.Minute
	modelFallbackProbeTimeout     = 3 * time.Second
	modelFallbackMaxModels        = 200
)

// ChannelModelFallbackAllowed reports whether a channel name is inside the
// narrowly authorized fallback whitelist.
func ChannelModelFallbackAllowed(channelName string) bool {
	_, ok := channelNamesWithModelFallback[strings.TrimSpace(channelName)]
	return ok
}

// IsModelUnavailableError is the only error shape that may trigger a scoped
// model fallback. It deliberately excludes auth, rate-limit, transient and
// content errors: those must keep the existing channel retry / stop policy.
func IsModelUnavailableError(err *types.NewAPIError) bool {
	if err == nil {
		return false
	}
	if err.GetErrorCode() == types.ErrorCodeModelNotFound {
		return true
	}
	if err.StatusCode != 400 && err.StatusCode != 404 {
		return false
	}
	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"model_not_found",
		"model not found",
		"model does not exist",
		"unknown model",
		"invalid model",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

// ModelFallbackDecision is an auditable, same-channel replacement decision.
// It never carries credentials.
type ModelFallbackDecision struct {
	ChannelID        int      `json:"channel_id"`
	ChannelName      string   `json:"channel_name"`
	RequestedModel   string   `json:"requested_model"`
	ReplacementModel string   `json:"replacement_model"`
	Price            float64  `json:"price"`
	PriceSource      string   `json:"price_source"`
	ProbeSource      string   `json:"probe_source"`
	AvailableModels  []string `json:"available_models,omitempty"`
	Reason           string   `json:"reason,omitempty"`
}

type modelFallbackCacheKey struct {
	channelID   int
	keyIndex    int
	baseURLHash string
	modelsHash  string
}

type modelFallbackCacheEntry struct {
	advertised map[string]struct{}
	error      string
	fetchedAt  time.Time
}

var (
	modelFallbackCacheMu sync.RWMutex
	modelFallbackCache   = map[modelFallbackCacheKey]modelFallbackCacheEntry{}
	modelFallbackGroup   singleflight.Group
)

// ResetModelFallbackCacheForTest clears the process-local availability cache.
// It exists only for tests; production callers must not use it to force probes.
func ResetModelFallbackCacheForTest() {
	modelFallbackCacheMu.Lock()
	modelFallbackCache = map[modelFallbackCacheKey]modelFallbackCacheEntry{}
	modelFallbackCacheMu.Unlock()
}

// ResolveFallbackModel finds the cheapest channel-configured model that the
// same upstream channel currently advertises. The probe is a read-only
// GET /v1/models call, so it spends no generation tokens. Failure is always
// fail-closed: no advertised list means no replacement.
func ResolveFallbackModel(
	ctx context.Context,
	channel *model.Channel,
	keyIndex int,
	requestedModel string,
) (ModelFallbackDecision, bool) {
	if channel == nil || !ChannelModelFallbackAllowed(channel.Name) {
		return ModelFallbackDecision{}, false
	}
	requestedModel = strings.TrimSpace(requestedModel)
	if requestedModel == "" {
		return ModelFallbackDecision{}, false
	}
	endpoint, err := ChannelEndpoint(channel.Id, keyIndex)
	if err != nil {
		return ModelFallbackDecision{}, false
	}
	return resolveFallbackModelWithEndpoint(ctx, channel, keyIndex, endpoint, requestedModel)
}

func resolveFallbackModelWithEndpoint(
	ctx context.Context,
	channel *model.Channel,
	keyIndex int,
	endpoint *ResolvedUpstreamEndpoint,
	requestedModel string,
) (ModelFallbackDecision, bool) {
	if channel == nil || endpoint == nil {
		return ModelFallbackDecision{}, false
	}
	if err := ValidateProbeBaseURL(endpoint.BaseURL); err != nil {
		return ModelFallbackDecision{}, false
	}

	candidates := normalizeFallbackCandidates(endpoint.Models, requestedModel)
	if len(candidates) == 0 {
		return ModelFallbackDecision{}, false
	}
	advertised, probeSource, ok := fetchModelFallbackAvailability(ctx, channel, keyIndex, endpoint, candidates)
	if !ok {
		return ModelFallbackDecision{}, false
	}

	type pricedCandidate struct {
		model  string
		price  float64
		source string
		rank   int
	}
	priced := make([]pricedCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if !modelAdvertisedAsAvailable(advertised, endpoint.ModelMapping, candidate) {
			continue
		}
		price := fallbackModelPriceResolver(channel.Id, candidate)
		if price.value <= 0 {
			// An unpriced replacement must never become a silent free ride.
			continue
		}
		priced = append(priced, pricedCandidate{
			model:  candidate,
			price:  price.value,
			source: price.source,
			rank:   price.rank,
		})
	}
	if len(priced) == 0 {
		return ModelFallbackDecision{}, false
	}
	sort.Slice(priced, func(i, j int) bool {
		if priced[i].price != priced[j].price {
			return priced[i].price < priced[j].price
		}
		if priced[i].rank != priced[j].rank {
			return priced[i].rank < priced[j].rank
		}
		return priced[i].model < priced[j].model
	})
	available := make([]string, 0, len(priced))
	for _, item := range priced {
		available = append(available, item.model)
	}
	winner := priced[0]
	return ModelFallbackDecision{
		ChannelID:        channel.Id,
		ChannelName:      channel.Name,
		RequestedModel:   requestedModel,
		ReplacementModel: winner.model,
		Price:            winner.price,
		PriceSource:      winner.source,
		ProbeSource:      probeSource,
		AvailableModels:  available,
		Reason:           "cheapest_available_same_channel_model",
	}, true
}

func normalizeFallbackCandidates(models []string, requested string) []string {
	seen := map[string]struct{}{
		strings.ToLower(strings.TrimSpace(requested)): {},
	}
	result := make([]string, 0, len(models))
	for _, raw := range models {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, name)
		if len(result) >= modelFallbackMaxModels {
			break
		}
	}
	return result
}

func fallbackCacheKeyFor(channel *model.Channel, keyIndex int, endpoint *ResolvedUpstreamEndpoint, candidates []string) modelFallbackCacheKey {
	baseSum := sha256.Sum256([]byte(endpoint.BaseURL + "\x00" + endpoint.APIKey))
	modelsSum := sha256.Sum256([]byte(strings.Join(candidates, "\n")))
	return modelFallbackCacheKey{
		channelID:   channel.Id,
		keyIndex:    keyIndex,
		baseURLHash: hex.EncodeToString(baseSum[:]),
		modelsHash:  hex.EncodeToString(modelsSum[:]),
	}
}

func fetchModelFallbackAvailability(
	ctx context.Context,
	channel *model.Channel,
	keyIndex int,
	endpoint *ResolvedUpstreamEndpoint,
	candidates []string,
) (map[string]struct{}, string, bool) {
	cacheKey := fallbackCacheKeyFor(channel, keyIndex, endpoint, candidates)
	now := time.Now()
	if cached, ok := loadModelFallbackCache(cacheKey, now); ok {
		if cached.error != "" {
			return nil, "", false
		}
		return cached.advertised, "cache", true
	}

	groupKey := fmt.Sprintf("%d/%d/%s/%s", cacheKey.channelID, cacheKey.keyIndex, cacheKey.baseURLHash, cacheKey.modelsHash)
	value, _, _ := modelFallbackGroup.Do(groupKey, func() (any, error) {
		if cached, ok := loadModelFallbackCache(cacheKey, time.Now()); ok {
			return cached, nil
		}
		probeCtx, cancel := context.WithTimeout(ctx, modelFallbackProbeTimeout)
		defer cancel()
		cfg := UpstreamProbeConfig{
			BaseURL:      endpoint.BaseURL,
			APIKey:       endpoint.APIKey,
			Model:        candidates[0],
			Protocol:     UpstreamProtocolForChannel(channel.Type),
			Timeout:      modelFallbackProbeTimeout,
			ChannelID:    channel.Id,
			KeyIndex:     keyIndex,
			ChannelGroup: channel.Group,
		}
		ids, err := upstreamFetchModels(probeCtx, cfg)
		entry := modelFallbackCacheEntry{fetchedAt: time.Now()}
		if err != nil {
			entry.error = compactProbeError(err)
		} else {
			entry.advertised = map[string]struct{}{}
			for _, id := range ids {
				if id = strings.TrimSpace(id); id != "" {
					entry.advertised[strings.ToLower(id)] = struct{}{}
				}
			}
		}
		storeModelFallbackCache(cacheKey, entry)
		return entry, nil
	})
	entry, ok := value.(modelFallbackCacheEntry)
	if !ok || entry.error != "" {
		return nil, "", false
	}
	return entry.advertised, "models_endpoint", true
}

func loadModelFallbackCache(key modelFallbackCacheKey, now time.Time) (modelFallbackCacheEntry, bool) {
	modelFallbackCacheMu.RLock()
	entry, ok := modelFallbackCache[key]
	modelFallbackCacheMu.RUnlock()
	if !ok {
		return modelFallbackCacheEntry{}, false
	}
	ttl := modelFallbackCacheTTL
	if entry.error != "" {
		ttl = modelFallbackNegativeCacheTTL
	}
	if now.Sub(entry.fetchedAt) >= ttl {
		return modelFallbackCacheEntry{}, false
	}
	return entry, true
}

func storeModelFallbackCache(key modelFallbackCacheKey, entry modelFallbackCacheEntry) {
	modelFallbackCacheMu.Lock()
	modelFallbackCache[key] = entry
	modelFallbackCacheMu.Unlock()
}

func modelAdvertisedAsAvailable(advertised map[string]struct{}, mapping map[string]string, candidate string) bool {
	if _, ok := advertised[strings.ToLower(strings.TrimSpace(candidate))]; ok {
		return true
	}
	upstream := strings.TrimSpace(upstreamModelName(mapping, candidate))
	_, ok := advertised[strings.ToLower(upstream)]
	return ok
}

type fallbackModelPrice struct {
	value  float64
	source string
	rank   int
}

// fallbackModelPriceResolver is injectable in tests so ranking stays
// deterministic without mutating global pricing settings.
var fallbackModelPriceResolver = resolveFallbackModelPrice

func resolveFallbackModelPrice(channelID int, modelName string) fallbackModelPrice {
	effective := model.ResolveEffectiveChannelPricingFor(model.ChannelPricingIdentity{
		ChannelId: channelID,
		ModelName: modelName,
	})
	if effective.Billable && effective.Pricing != nil {
		pricing := effective.Pricing
		if pricing.UsePrice && pricing.ModelPrice > 0 {
			return fallbackModelPrice{value: pricing.ModelPrice, source: "channel_model_price", rank: 0}
		}
		if !pricing.UsePrice && pricing.ModelRatio > 0 {
			return fallbackModelPrice{value: pricing.ModelRatio, source: "channel_model_ratio", rank: 1}
		}
	}
	if price, ok := ratio_setting.GetModelPrice(modelName, false); ok && price > 0 {
		return fallbackModelPrice{value: price, source: "global_model_price", rank: 2}
	}
	if ratio, ok, _ := ratio_setting.GetModelRatio(modelName); ok && ratio > 0 {
		return fallbackModelPrice{value: ratio, source: "global_model_ratio", rank: 3}
	}
	return fallbackModelPrice{}
}

// RecordModelFallbackState keeps the client's original model for audit while
// making the replacement the authoritative routing and billing identity.
func RecordModelFallbackState(info *relaycommon.RelayInfo, decision ModelFallbackDecision) {
	if info == nil || decision.ReplacementModel == "" {
		return
	}
	if info.ClientModelName == "" {
		info.ClientModelName = info.OriginModelName
	}
	info.ModelFallbackApplied = true
	info.ModelFallbackFrom = decision.RequestedModel
	info.ModelFallbackTo = decision.ReplacementModel
	info.ModelFallbackChannelID = decision.ChannelID
	info.ModelFallbackPriceSource = decision.PriceSource
	info.ModelFallbackProbeSource = decision.ProbeSource
	info.OriginModelName = decision.ReplacementModel
	info.BillingModelName = decision.ReplacementModel
	if info.ChannelMeta != nil {
		info.ChannelMeta.UpstreamModelName = ""
		info.ChannelMeta.IsModelMapped = false
	}
}

package service

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/uter-ai/uter/constant"
)

// UterAPIProviderID is the compile-time provider identity for channel 64
// (Uter-API). It is bound by the dedicated writer entry so callers cannot
// redirect another channel's price rows by passing a runtime provider id.
const UterAPIProviderID = "uterapi"

// UterBailianProviderID is the isolated provider identity for channel 68
// (Uter-Bailian). Channel 68 is a fully independent channel: it shares no
// provider identity with legacy Ali channel 17 (which was reverted to upstream
// new-api semantics and no longer consumes the Bailian catalogue) nor with any
// third-party channel. There is deliberately no compatibility alias here.
const UterBailianProviderID = "uterbailian"

// UpstreamFetchConfig carries the credentials a provider adapter may need.
// UterRoute's public pricing needs none; Bailian uses the channel key.
type UpstreamFetchConfig struct {
	BaseURL   string
	APIKey    string
	ChannelID int
}

// UpstreamProviderAdapter is the common contract for upstream catalogs.
// Fetch returns the provider-specific payload (*UpstreamSnapshot for
// UterRoute, *BailianCatalog for Bailian) so adapters never force different
// price models into one lossy structure.
type UpstreamProviderAdapter interface {
	Descriptor() UpstreamProvider
	Fetch(ctx context.Context, cfg UpstreamFetchConfig) (any, error)
}

// ProviderAdapter 是方案 §5.1 要求对外可见的统一契约名。保留旧名作为别名，
// 既让 UterRoute / Bailian / UterAPI / Manual 四类适配器成为显式类型体系，
// 又不改变既有分流与注册行为。
type ProviderAdapter = UpstreamProviderAdapter

// 四类具体适配器使用导出的类型名，便于注册表快照和静态断言审计；它们只是
// 现有内部实现的别名，不复制任何取数逻辑。
type (
	UterRouteProviderAdapter = uterRouteAdapter
	BailianProviderAdapter   = bailianAdapter
	UterAPIProviderAdapter   = uterapiAdapter
	ManualProviderAdapter    = manualProviderAdapter
)

var (
	_ ProviderAdapter = UterRouteProviderAdapter{}
	_ ProviderAdapter = BailianProviderAdapter{}
	_ ProviderAdapter = UterAPIProviderAdapter{}
	_ ProviderAdapter = ManualProviderAdapter{}
)

var upstreamAdapters = map[string]UpstreamProviderAdapter{}

func registerUpstreamAdapter(adapter UpstreamProviderAdapter) {
	if adapter == nil {
		return
	}
	upstreamAdapters[adapter.Descriptor().ID] = adapter
}

func init() {
	registerUpstreamAdapter(uterRouteAdapter{})
	registerUpstreamAdapter(bailianAdapter{})
	registerUpstreamAdapter(uterapiAdapter{})
	registerUpstreamAdapter(brandedUterAPIAdapter{
		id: "uterclaude", name: "Uter-Claude", channelType: constant.ChannelTypeUterClaude,
	})
	registerUpstreamAdapter(brandedUterAPIAdapter{
		id: "utergpt", name: "Uter-GPT", channelType: constant.ChannelTypeUterGPT,
	})
	for _, provider := range manualPricingProviders {
		registerUpstreamAdapter(manualProviderAdapter{provider: provider})
	}
}

// FetchUpstreamModelNames normalizes each provider's own catalog shape into
// model IDs for completeness checks. Adapters keep their provider-specific
// payloads; only this audit view is uniform.
func FetchUpstreamModelNames(ctx context.Context, providerID string, cfg UpstreamFetchConfig) ([]string, error) {
	payload, err := FetchUpstreamCatalog(ctx, providerID, cfg)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0)
	switch catalog := payload.(type) {
	case *UpstreamSnapshot:
		for _, item := range catalog.Models {
			name := strings.TrimSpace(item.ModelName)
			if name == "" {
				name = strings.TrimSpace(item.UpstreamModelID)
			}
			if name != "" {
				names = append(names, name)
			}
		}
	case *BailianCatalog:
		for _, item := range catalog.Models {
			if name := strings.TrimSpace(item.Model); name != "" {
				names = append(names, name)
			}
		}
	case *GenericPricingPayload:
		names = append(names, GenericModelNames(catalog.Data)...)
	default:
		return nil, errors.New("provider does not expose a normalized model catalog")
	}
	seen := make(map[string]struct{}, len(names))
	unique := names[:0]
	for _, name := range names {
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		unique = append(unique, name)
	}
	sort.Strings(unique)
	return unique, nil
}

// UpstreamProviders lists registered adapters with their real capabilities.
func UpstreamProviders() []UpstreamProvider {
	providers := make([]UpstreamProvider, 0, len(upstreamAdapters))
	for _, adapter := range upstreamAdapters {
		providers = append(providers, adapter.Descriptor())
	}
	sort.Slice(providers, func(i, j int) bool { return providers[i].ID < providers[j].ID })
	return providers
}

// FetchUpstreamCatalog dispatches to the registered provider adapter.
func FetchUpstreamCatalog(ctx context.Context, providerID string, cfg UpstreamFetchConfig) (any, error) {
	adapter, ok := upstreamAdapters[providerID]
	if !ok {
		return nil, errors.New("unknown upstream provider")
	}
	return adapter.Fetch(ctx, cfg)
}

// ProviderAdapterSnapshot 返回注册表快照，供审计与测试确认四类适配器都在位；
// 返回副本避免调用方改写生产注册表。
func ProviderAdapterSnapshot() map[string]ProviderAdapter {
	out := make(map[string]ProviderAdapter, len(upstreamAdapters))
	for id, adapter := range upstreamAdapters {
		out[id] = adapter
	}
	return out
}

// ProviderAdapterFor 返回指定 provider 的适配器。未注册时 fail-closed。
func ProviderAdapterFor(providerID string) (ProviderAdapter, bool) {
	adapter, ok := upstreamAdapters[strings.TrimSpace(providerID)]
	return adapter, ok
}

type uterRouteAdapter struct{}

func (uterRouteAdapter) Descriptor() UpstreamProvider {
	return UpstreamProvider{
		ID: "uterroute", Name: "UterRoute",
		PricingURL:          uterRoutePricingPageURL(),
		ModelsURL:           uterRouteModelsPageURL(),
		AuthType:            "pricing_public_models_api_key",
		SourceDocumentation: uterRoutePricingPageURL(),
		SyncFrequency:       "scheduler 1m; channel cadence model 6h / official 24h / channel 1h",
		Capabilities: UpstreamProviderCapabilities{
			ModelDiscovery:      capability(CapabilitySupported, "GET /v1/models with the channel key"),
			ModelMetadata:       capability(CapabilityPartial, "model IDs and endpoint types; specs come from the metadata catalog"),
			OfficialPricing:     capability(CapabilityPartial, "public ratios, or absolute prices from the full sync snapshot"),
			ChannelPricing:      capability(CapabilityPartial, "group ratios and discounts; per-model ratios are reviewable"),
			DiscountInformation: capability(CapabilitySupported, "group_ratio and group_group_ratio"),
			RegionPricing:       capability(CapabilityUnsupported, "no region-scoped pricing"),
			TieredPricing:       capability(CapabilityPartial, "billing_expr parsed; unparsable tiers stay needs_review"),
			MediaPricing:        capability(CapabilityPartial, "per-call media prices when model_price is published"),
			ScheduledSync:       capability(CapabilitySupported, "background catalog sync"),
			TokenPricing:        capability(CapabilityPartial, "ratios by default; absolute USD only when the snapshot carries it"),
			ImagePricing:        capability(CapabilityPartial, "per-call model_price"),
			VideoPricing:        capability(CapabilityPartial, "per-second billing expressions"),
			AudioPricing:        capability(CapabilityPartial, "audio prices only when the pricing document publishes them"),
			PerCallPricing:      capability(CapabilityPartial, "model_price"),
			PerSecondPricing:    capability(CapabilityPartial, "duration billing expressions"),
			PerMinutePricing:    capability(CapabilityUnsupported, "no per-minute unit"),
			DeploymentPricing:   capability(CapabilityUnsupported, "no deployment dimension"),
		},
	}
}

func (uterRouteAdapter) Fetch(ctx context.Context, cfg UpstreamFetchConfig) (any, error) {
	return FetchUterRouteUpstream(ctx, cfg.BaseURL)
}

type bailianAdapter struct{}

func (bailianAdapter) Descriptor() UpstreamProvider {
	return UpstreamProvider{
		ID: UterBailianProviderID, Name: "阿里云百炼",
		PricingURL: bailianOfficialPricingPageURL, ModelsURL: "/api/v1/models",
		AuthType:            "api_key",
		SourceDocumentation: "/api/v1/models; " + bailianOfficialPricingPageURL,
		SyncFrequency:       "scheduler 1m; channel cadence model 6h / official 24h / channel 1h",
		Capabilities: UpstreamProviderCapabilities{
			ModelDiscovery:      capability(CapabilitySupported, "paginated /api/v1/models"),
			ModelMetadata:       capability(CapabilitySupported, "catalog metadata and capabilities"),
			OfficialPricing:     capability(CapabilitySupported, "official Model Studio catalog prices with regions and units"),
			ChannelPricing:      capability(CapabilitySupported, "Bailian catalog channel quote with regions and units"),
			DiscountInformation: capability(CapabilityUnsupported, "no supplier discount feed"),
			RegionPricing:       capability(CapabilitySupported, "region comes from the workspace endpoint"),
			TieredPricing:       capability(CapabilityPartial, "price ranges are preserved and flagged for review"),
			MediaPricing:        capability(CapabilityPartial, "image/video/audio price items when present"),
			ScheduledSync:       capability(CapabilitySupported, "background catalog sync"),
			TokenPricing:        capability(CapabilitySupported, "channel catalog token prices"),
			ImagePricing:        capability(CapabilitySupported, "per-image channel catalog items"),
			VideoPricing:        capability(CapabilitySupported, "video channel catalog items; per-second when published"),
			AudioPricing:        capability(CapabilitySupported, "audio channel catalog items when present"),
			PerCallPricing:      capability(CapabilitySupported, "per-call channel catalog items"),
			PerSecondPricing:    capability(CapabilitySupported, "per-second channel catalog items"),
			PerMinutePricing:    capability(CapabilitySupported, "per-minute channel catalog items; normalized to seconds for billing"),
			DeploymentPricing:   capability(CapabilitySupported, "deployment price estimation via /api/deployments/price-estimation"),
		},
	}
}

func (bailianAdapter) Fetch(ctx context.Context, cfg UpstreamFetchConfig) (any, error) {
	return FetchBailianCatalog(ctx, cfg.BaseURL, cfg.APIKey)
}

// uterapiAdapter reads Uter-API's dedicated pricing document. Although the
// transport shape is shared with Uter's gateway relay, the document is not a
// generic New API catalogue: the channel key identifies the billing group and
// must be forwarded so an authenticated deployment resolves the same quote.
type uterapiAdapter struct{}

func (uterapiAdapter) Descriptor() UpstreamProvider {
	base := UterAPIUpstreamBaseURL()
	pricingURL := uterapiPricingURL()
	modelsURL := ""
	if base != "" {
		modelsURL = base + "/v1/models"
	}
	return UpstreamProvider{
		ID: "uterapi", Name: "Uter-API",
		PricingURL: pricingURL, ModelsURL: modelsURL,
		AuthType:            "channel_key",
		SourceDocumentation: pricingURL,
		SyncFrequency:       "manual and channel cadence",
		Capabilities: UpstreamProviderCapabilities{
			ModelDiscovery:      capability(CapabilitySupported, "models embedded in /api/pricing"),
			ModelMetadata:       capability(CapabilityPartial, "pricing rows cover ids, groups and endpoint types"),
			OfficialPricing:     capability(CapabilityUnsupported, "publishes gateway quotes, not vendor list prices"),
			ChannelPricing:      capability(CapabilitySupported, "group ratio applied to the gateway quote"),
			DiscountInformation: capability(CapabilitySupported, "group_ratio and group_display"),
			RegionPricing:       capability(CapabilityUnsupported, "no region dimension"),
			TieredPricing:       capability(CapabilityPartial, "billing_expr preserved; unsupported shapes stay ratio-only"),
			MediaPricing:        capability(CapabilityPartial, "image/video expressions when published"),
			ScheduledSync:       capability(CapabilitySupported, "channel price cadence"),
			TokenPricing:        capability(CapabilitySupported, "input/output/cache from billing_expr or ratios"),
			ImagePricing:        capability(CapabilityPartial, "image_count expressions when published"),
			VideoPricing:        capability(CapabilityPartial, "per-second expressions when published"),
			AudioPricing:        capability(CapabilityPartial, "when the upstream publishes it"),
			PerCallPricing:      capability(CapabilitySupported, "fixed per-request expressions"),
			PerSecondPricing:    capability(CapabilityPartial, "duration expressions when published"),
			PerMinutePricing:    capability(CapabilityUnsupported, "no per-minute unit"),
			DeploymentPricing:   capability(CapabilityUnsupported, "no deployment dimension"),
		},
	}
}

func (uterapiAdapter) Fetch(ctx context.Context, cfg UpstreamFetchConfig) (any, error) {
	return fetchUterAPIPricingPayload(ctx, cfg.BaseURL, cfg.APIKey)
}

// brandedUterAPIAdapter reuses the Uter-API pricing payload shape for the two
// independent brands, but resolves the catalogue endpoint from that brand's
// own System Settings group. It never falls back to the legacy Uter-API URL.
type brandedUterAPIAdapter struct {
	id          string
	name        string
	channelType int
}

func (a brandedUterAPIAdapter) Descriptor() UpstreamProvider {
	descriptor := uterapiAdapter{}.Descriptor()
	base := ""
	switch a.channelType {
	case constant.ChannelTypeUterClaude:
		base = UterClaudeUpstreamBaseURLForChannel()
	case constant.ChannelTypeUterGPT:
		base = UterGPTUpstreamBaseURLForChannel()
	}
	pricingURL := ""
	modelsURL := ""
	if base != "" {
		base = strings.TrimRight(base, "/")
		pricingURL = base + "/api/pricing"
		modelsURL = base + "/v1/models"
	}
	descriptor.ID = a.id
	descriptor.Name = a.name
	descriptor.PricingURL = pricingURL
	descriptor.ModelsURL = modelsURL
	descriptor.SourceDocumentation = pricingURL
	return descriptor
}

func (a brandedUterAPIAdapter) Fetch(ctx context.Context, cfg UpstreamFetchConfig) (any, error) {
	return fetchUterAPIPricingPayload(ctx, cfg.BaseURL, cfg.APIKey)
}

// manualPricingProviders have no supplier-level price API that Uter may call
// with a channel credential. They stay registered so the UI can state that
// pricing is manual instead of presenting a fake sync success.
var manualPricingProviders = []UpstreamProvider{
	{ID: "openai", Name: "OpenAI", AuthType: "api_key", Capabilities: manualCapabilities("OpenAI")},
	{ID: "anthropic", Name: "Anthropic", AuthType: "api_key", Capabilities: manualCapabilities("Anthropic")},
	{ID: "google-gemini", Name: "Google Gemini", AuthType: "api_key", Capabilities: manualCapabilities("Google Gemini")},
	{ID: "microsoft-azure", Name: "Microsoft Azure", AuthType: "api_key", Capabilities: manualCapabilities("Azure OpenAI")},
	{ID: "aws-bedrock", Name: "AWS Bedrock", AuthType: "aws_sigv4", Capabilities: manualCapabilities("AWS Bedrock")},
	{ID: "tencent-hunyuan", Name: "腾讯云", AuthType: "api_key", Capabilities: manualCapabilities("腾讯云")},
	{ID: "volcengine", Name: "火山引擎", AuthType: "api_key", Capabilities: manualCapabilities("火山引擎")},
}

func manualCapabilities(name string) UpstreamProviderCapabilities {
	return UpstreamProviderCapabilities{
		ModelDiscovery:      capability(CapabilitySupported, name+" model list comes from the channel adapter"),
		ModelMetadata:       capability(CapabilityPartial, "official metadata may need manual import"),
		OfficialPricing:     capability(CapabilityManualOnly, "no authorized supplier price API"),
		ChannelPricing:      capability(CapabilityManualOnly, "enter the contracted quote manually"),
		DiscountInformation: capability(CapabilityManualOnly, "contract discount must be entered manually"),
		RegionPricing:       capability(CapabilityNeedsConfiguration, "region-specific price requires manual input"),
		TieredPricing:       capability(CapabilityManualOnly, "tiered prices must be entered as an operator rule"),
		MediaPricing:        capability(CapabilityManualOnly, "media prices must be entered manually"),
		ScheduledSync:       capability(CapabilityUnsupported, "no price source to schedule"),
		TokenPricing:        capability(CapabilityManualOnly, "enter token prices manually"),
		ImagePricing:        capability(CapabilityManualOnly, "enter image prices manually"),
		VideoPricing:        capability(CapabilityManualOnly, "enter video prices manually"),
		AudioPricing:        capability(CapabilityManualOnly, "enter audio prices manually"),
		PerCallPricing:      capability(CapabilityManualOnly, "enter per-call prices manually"),
		PerSecondPricing:    capability(CapabilityManualOnly, "enter per-second prices manually"),
		PerMinutePricing:    capability(CapabilityManualOnly, "enter per-minute prices manually"),
		DeploymentPricing:   capability(CapabilityManualOnly, "enter deployment prices manually"),
	}
}

type manualProviderAdapter struct {
	provider UpstreamProvider
}

func (m manualProviderAdapter) Descriptor() UpstreamProvider { return m.provider }

func (m manualProviderAdapter) Fetch(context.Context, UpstreamFetchConfig) (any, error) {
	return nil, errors.New("this provider has no authorized price API; enter its prices manually")
}

package service

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// BailianRegion is one official Model Studio region. The regional host is what
// carries a workspace; the generic DashScope host is only a fallback for the
// catalog endpoint, never the channel's configured Base URL.
type BailianRegion string

const (
	BailianRegionBeijing     BailianRegion = "cn-beijing"
	BailianRegionSingapore   BailianRegion = "ap-southeast-1"
	BailianRegionHongKong    BailianRegion = "cn-hongkong"
	BailianRegionGermany     BailianRegion = "eu-central-1"
	BailianRegionJapan       BailianRegion = "ap-northeast-1"
	BailianRegionUS          BailianRegion = "us-east-1"
	BailianRegionUnspecified BailianRegion = ""

	// bailianCatalogSource marks prices synced from Alibaba's Model Studio
	// channel catalog; these are supplier quotes, not vendor list prices.
	bailianCatalogSource = "bailian-channel"
)

var bailianRegionHostSuffix = map[BailianRegion]string{
	BailianRegionBeijing:   "cn-beijing.maas.aliyuncs.com",
	BailianRegionSingapore: "ap-southeast-1.maas.aliyuncs.com",
	BailianRegionHongKong:  "cn-hongkong.maas.aliyuncs.com",
	BailianRegionGermany:   "eu-central-1.maas.aliyuncs.com",
	BailianRegionJapan:     "ap-northeast-1.maas.aliyuncs.com",
	BailianRegionUS:        "us-east-1.maas.aliyuncs.com",
}

// BailianWorkspaceBaseURL builds the workspace-scoped Model Studio host. The
// compatible-mode Base URL adds /compatible-mode/v1; the catalog uses
// /api/v1/models on the same host.
func BailianWorkspaceBaseURL(region BailianRegion, workspaceID string) (string, error) {
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return "", fmt.Errorf("bailian workspace ID is empty")
	}
	suffix, ok := bailianRegionHostSuffix[region]
	if !ok {
		return "", fmt.Errorf("unsupported bailian region %q", region)
	}
	if strings.ContainsAny(workspaceID, "/ :?#&") {
		return "", fmt.Errorf("bailian workspace ID contains invalid characters")
	}
	return "https://" + workspaceID + "." + suffix, nil
}

// ParseBailianWorkspace reads the workspace ID and region back out of a
// workspace-scoped Base URL. Generic DashScope hosts are not workspace scope
// and return ok=false.
func ParseBailianWorkspace(baseURL string) (workspaceID string, region BailianRegion, ok bool) {
	parsed, err := url.Parse(normalizeBailianBaseURL(baseURL))
	if err != nil {
		return "", "", false
	}
	host := strings.ToLower(parsed.Hostname())
	for candidate, suffix := range bailianRegionHostSuffix {
		if strings.HasSuffix(host, "."+suffix) {
			prefix := strings.TrimSuffix(host, "."+suffix)
			if prefix != "" && !strings.Contains(prefix, ".") {
				return prefix, candidate, true
			}
		}
		if host == suffix {
			return "", candidate, true
		}
	}
	if strings.Contains(host, "dashscope-us.aliyuncs.com") {
		return "", BailianRegionUS, true
	}
	if strings.Contains(host, "dashscope-intl.aliyuncs.com") {
		return "", BailianRegionSingapore, true
	}
	if strings.Contains(host, "dashscope.aliyuncs.com") {
		return "", BailianRegionBeijing, true
	}
	return "", "", false
}

// IsBailianConsoleURL reports whether raw points at the Alibaba Cloud Bailian
// web console. That console uses Alibaba Cloud account/SSO login and a region
// path such as /cn-beijing/model/market; it is NOT a Model Studio API endpoint
// and must never be copied into a channel's Base URL.
func IsBailianConsoleURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "bailian.console.aliyun.com" || host == "bailian.console.alibabacloud.com"
}

// BailianRegionOf returns the region a base URL belongs to. An unknown host
// stays UNKNOWN instead of silently becoming Beijing: a wrong region also picks
// the wrong currency and price identity.
func BailianRegionOf(baseURL string) BailianRegion {
	_, region, ok := ParseBailianWorkspace(baseURL)
	if ok && region != "" {
		return region
	}
	return BailianRegionUnspecified
}

// BailianReferencePrice is the normalized, reference-only view of one official
// price item. It never feeds ModelRatio or ModelPrice.
type BailianReferencePrice struct {
	Provider           string        `json:"provider"`
	Model              string        `json:"model"`
	Region             BailianRegion `json:"region,omitempty"`
	Currency           string        `json:"currency"`
	SourceCurrency     string        `json:"source_currency,omitempty"`
	NormalizedCurrency string        `json:"normalized_currency,omitempty"`
	CurrencyInferred   bool          `json:"currency_inferred"`
	PriceType          string        `json:"price_type"`
	PriceName          string        `json:"price_name,omitempty"`
	Price              string        `json:"price"`
	PriceValue         float64       `json:"price_value"`
	Unit               string        `json:"unit"`
	RawUnit            string        `json:"raw_unit"`
	RangeName          string        `json:"range_name"`
	TimeBand           string        `json:"time_band,omitempty"`
	Source             string        `json:"source"`
	FetchedAt          time.Time     `json:"fetched_at"`
}

// NormalizeBailianPrices flattens the official nested ranges into one stable
// reference list while keeping every raw field. Unknown units or unparsable
// numbers are preserved and marked instead of being dropped or guessed.
func NormalizeBailianPrices(catalog *BailianCatalog) []BailianReferencePrice {
	if catalog == nil {
		return nil
	}
	out := make([]BailianReferencePrice, 0, len(catalog.Models)*4)
	for _, item := range catalog.Models {
		for _, priceRange := range item.Prices {
			for _, price := range priceRange.Prices {
				unit, ok := normalizeBailianPriceUnit(price.PriceUnit)
				value, parseErr := strconv.ParseFloat(strings.TrimSpace(price.Price), 64)
				currency, inferred := bailianCurrencyForRegion(catalog.Region)
				if price.Currency != "" {
					currency = strings.ToUpper(strings.TrimSpace(price.Currency))
					inferred = false
				}
				if !ok {
					unit = strings.TrimSpace(price.PriceUnit)
				}
				normalizedCurrency := ""
				if currency != "" {
					normalizedCurrency = "USD"
				}
				source := price.Source
				if source == "" {
					source = bailianCatalogSource
				}
				normalized := BailianReferencePrice{
					Provider:           item.InferenceProvider,
					Model:              item.Model,
					Region:             catalog.Region,
					Currency:           currency,
					SourceCurrency:     currency,
					NormalizedCurrency: normalizedCurrency,
					CurrencyInferred:   inferred,
					PriceType:          price.Type,
					PriceName:          price.PriceName,
					Price:              price.Price,
					Unit:               unit,
					RawUnit:            price.PriceUnit,
					RangeName:          priceRange.RangeName,
					TimeBand:           price.TimeBand,
					Source:             source,
					FetchedAt:          catalog.FetchedAt,
				}
				if parseErr == nil {
					normalized.PriceValue = value
				}
				out = append(out, normalized)
			}
		}
	}
	return out
}

func bailianCurrencyForRegion(region BailianRegion) (string, bool) {
	switch region {
	case BailianRegionBeijing, BailianRegionHongKong:
		return "CNY", true
	case BailianRegionSingapore, BailianRegionJapan, BailianRegionGermany, BailianRegionUS:
		// The official response does not carry a currency field. International
		// regions are quoted in USD; flag the inference for operator review.
		return "USD", true
	default:
		// Unknown region: do not infer a currency.
		return "", false
	}
}

// normalizeBailianPriceUnit maps the Chinese unit strings the API returns onto
// stable machine-readable units. Unknown units return ok=false.
func normalizeBailianPriceUnit(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "每百万tokens", "每百万 tokens", "per 1m tokens", "per million tokens":
		return "per_1m_tokens", true
	case "每千tokens", "每千 tokens", "per 1k tokens", "per thousand tokens":
		return "per_1k_tokens", true
	case "每张", "per image":
		return "per_image", true
	case "每秒", "per second":
		return "per_second", true
	case "每分钟", "per minute":
		return "per_minute", true
	case "每次", "次", "per call", "per request":
		return "per_call", true
	case "每万字符", "per 10k characters", "per 10k chars":
		return "per_10k_chars", true
	default:
		return "", false
	}
}

// bailianTokenPriceType reports price rows whose amount is denominated per
// token even when the help page writes the dimension as a plain currency unit
// such as "元". It deliberately does not include task-plugin price types whose
// unit is the media itself (image, video, audio duration).
func bailianTokenPriceType(priceType string) bool {
	switch strings.ToLower(strings.TrimSpace(priceType)) {
	case "input_token", "input_tokens", "text_input", "text_input_token",
		"thinking_text_input_token", "mt_character_input_token",
		"embedding_token", "translate_audio_input_token",
		"omni_no_audio_input_token", "audio_text_input_token",
		"tts_input_token", "asr_input_token", "omni_input_token",
		"output_token", "output_tokens", "text_output",
		"translate_multi_text_output_token", "omni_no_audio_output_token",
		"audio_text_output_token", "omni_output_token", "purein_text_output_token",
		"thinking_purein_text_output_token", "thinking_input_token",
		"thinking_output_token", "multiin_text_output_token",
		"thinking_multiin_text_output_token", "vision_input_token",
		"translate_vision_input_token", "mt_image_input_token",
		"embedding_image_token", "thinking_vision_input_token",
		"mt_audio_input_token", "audio_input_token", "omni_audio_input_token",
		"thinking_audio_input_token", "audio_output_token", "omni_audio_output_token",
		"multi_output_token", "translate_multi_output_token",
		"input_token_cache", "omni_input_token_cache",
		"thinking_input_token_cache", "thinking_input_token_cache_read":
		return true
	default:
		return false
	}
}

// bailianCurrencyUnit marks a help-page price cell that names only the
// currency. A token price row with such a cell is per million tokens; a
// per-call or per-image row keeps its own dimension.
func bailianCurrencyUnit(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "元", "人民币", "cny", "yuan", "美元", "usd", "$":
		return true
	default:
		return false
	}
}

// bailianPerUnitBillingUnit lists non-token units the relay can bill directly.
// per_10k_chars is intentionally excluded here: TTS rows convert it to a
// per-million-token price in their dedicated branch.
func bailianPerUnitBillingUnit(unit string) bool {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "per_image", "per_second", "per_minute", "per_call":
		return true
	default:
		return false
	}
}

// BailianMetadata maps one official record onto Uter's metadata vocabulary.
// Only facts the official record actually asserts are filled; the merge layer
// treats empty values as "unknown" and never overwrites local content.
func BailianMetadata(item BailianModel) model.MetadataValues {
	contextLength := intFromAny(item.ModelInfo["context_window"])
	maxOutput := intFromAny(item.ModelInfo["max_output_tokens"])
	inputModalities := bailianModalities(item.InferenceMetadata["request_modality"])
	outputModalities := bailianModalities(item.InferenceMetadata["response_modality"])
	tags := make([]string, 0, len(item.Capabilities)+len(item.Features))
	tags = append(tags, item.Capabilities...)
	tags = append(tags, item.Features...)
	tags = uniqueSortedStrings(tags)
	endpoints := "openai"
	if encoded, err := common.Marshal([]string{"openai"}); err == nil {
		endpoints = string(encoded)
	}
	return model.MetadataValues{
		Description:      strings.TrimSpace(item.Description),
		Vendor:           bailianVendorName(item),
		Endpoints:        endpoints,
		NameRule:         model.NameRuleExact,
		Status:           1,
		ContextLength:    contextLength,
		MaxOutputTokens:  maxOutput,
		ReleaseDate:      bailianReleaseDate(item.PublishedTime),
		InputModalities:  inputModalities,
		OutputModalities: outputModalities,
		Tags:             strings.Join(tags, ","),
	}
}

// BailianCatalogMetadata indexes the official catalog by model name and by
// unambiguous official alias. Ambiguous aliases are not indexed: a name that
// can point at two catalog rows must stay unresolved instead of silently
// inheriting the wrong metadata or price.
func BailianCatalogMetadata(catalog *BailianCatalog) map[string]model.MetadataValues {
	out := make(map[string]model.MetadataValues)
	if catalog == nil {
		return out
	}
	for _, item := range catalog.Models {
		values := BailianMetadata(item)
		if err := model.ValidateMetadataValues(values); err != nil {
			values.Endpoints = ""
		}
		out[item.Model] = values
	}
	_, byAlias := bailianCatalogIndex(catalog)
	for alias, items := range byAlias {
		if len(items) == 1 {
			out[alias] = out[items[0].Model]
		}
	}
	return out
}

// bailianCatalogIndex builds exact-name and alias indexes. Alias entries that
// resolve to several distinct catalog models are retained so callers can fail
// closed instead of guessing which price the operator meant.
func bailianCatalogIndex(catalog *BailianCatalog) (map[string]BailianModel, map[string][]BailianModel) {
	byName := make(map[string]BailianModel)
	byAlias := make(map[string][]BailianModel)
	if catalog == nil {
		return byName, byAlias
	}
	for _, item := range catalog.Models {
		name := strings.TrimSpace(item.Model)
		if name == "" {
			continue
		}
		byName[name] = item
		alias := strings.TrimSpace(item.ModelAlias)
		if alias == "" || alias == name {
			continue
		}
		seen := false
		for _, existing := range byAlias[alias] {
			if existing.Model == item.Model {
				seen = true
				break
			}
		}
		if !seen {
			byAlias[alias] = append(byAlias[alias], item)
		}
	}
	return byName, byAlias
}

func resolveBailianCatalogItem(name string, byName map[string]BailianModel, byAlias map[string][]BailianModel) (BailianModel, bool) {
	if item, ok := byName[name]; ok {
		return item, true
	}
	if items := byAlias[name]; len(items) == 1 {
		return items[0], true
	}
	return resolveBailianCatalogAlias(name, byName)
}

func catalogModelCount(catalog *BailianCatalog) int {
	if catalog == nil {
		return 0
	}
	return len(catalog.Models)
}

// BailianCatalogVendors returns the vendor rows the catalog needs.
func BailianCatalogVendors(catalog *BailianCatalog) map[string]model.Vendor {
	out := make(map[string]model.Vendor)
	if catalog == nil {
		return out
	}
	for _, item := range catalog.Models {
		name := bailianVendorName(item)
		if name == "" {
			continue
		}
		out[name] = model.Vendor{Name: name, Description: "Alibaba Model Studio", Status: 1}
	}
	return out
}

// BailianApplyResult reports what applying the catalog changed. Reference
// prices are counted, never written into billing configuration.
type BailianApplyResult struct {
	ChannelModels    int                           `json:"channel_models"`
	CatalogModels    int                           `json:"catalog_models"`
	MatchedModels    int                           `json:"matched_models"`
	UnmatchedModels  []string                      `json:"unmatched_models"`
	Metadata         *model.AutoFillMetadataResult `json:"metadata"`
	ReferencePrices  int                           `json:"reference_prices"`
	ConflictedModels []string                      `json:"conflicted_models"`
}

// ApplyBailianCatalog fills metadata for the intersection of the channel's
// actual model list and the official catalog. Official models the channel does
// not serve are never added to the channel; blank fields only are filled.
func ApplyBailianCatalog(catalog *BailianCatalog, channelModels []string) (*BailianApplyResult, error) {
	result := &BailianApplyResult{
		ChannelModels:   len(channelModels),
		CatalogModels:   catalogModelCount(catalog),
		UnmatchedModels: []string{},
		ReferencePrices: len(NormalizeBailianPrices(catalog)),
	}
	metadata := BailianCatalogMetadata(catalog)
	byName, byAlias := bailianCatalogIndex(catalog)
	// A channel may serve a canonical name, an official alias, or a wrapped
	// spelling (cmaas- prefix, vendor scope, trailing date). Index the canonical
	// metadata under each served spelling so the apply step and the status
	// panel count the same set of models instead of disagreeing per endpoint.
	fillMetadata := make(map[string]model.MetadataValues, len(metadata))
	for key, value := range metadata {
		fillMetadata[key] = value
	}
	matched := make([]string, 0, len(channelModels))
	for _, rawName := range channelModels {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		if _, ok := fillMetadata[name]; ok {
			matched = append(matched, name)
			continue
		}
		if item, ok := resolveBailianCatalogItem(name, byName, byAlias); ok {
			if values, exists := metadata[item.Model]; exists {
				fillMetadata[name] = values
				matched = append(matched, name)
				continue
			}
		}
		result.UnmatchedModels = append(result.UnmatchedModels, rawName)
	}
	sort.Strings(result.UnmatchedModels)
	sort.Strings(matched)
	result.MatchedModels = len(matched)
	if len(matched) == 0 {
		result.Metadata = &model.AutoFillMetadataResult{CreatedModels: []string{}, UpdatedModels: []string{}}
		return result, nil
	}
	fill, err := model.AutoFillOfficialMetadata(matched, fillMetadata, BailianCatalogVendors(catalog))
	if err != nil {
		return result, err
	}
	result.Metadata = fill
	return result, nil
}

// BailianPricingRecords builds one channel-scoped price record for every
// requested model. The official help page is the authoritative source: for
// Alibaba-owned models its price is the vendor list price, while third-party
// models resold by Bailian publish a channel price. Only models the channel
// actually serves are written; the untouched source payload is preserved.
func BailianPricingRecords(catalog *BailianCatalog, channelModels []string) []model.ChannelOfficialPricingRecord {
	if catalog == nil || len(channelModels) == 0 {
		return nil
	}
	if catalog.Region == BailianRegionUnspecified {
		// Region controls both the price identity and the source currency.
		// Without it no formal price record can be produced.
		return nil
	}
	byName, byAlias := bailianCatalogIndex(catalog)
	rate := operation_setting.USDExchangeRate
	if rate <= 0 {
		rate = operation_setting.DefaultUSDExchangeRate
	}
	records := make([]model.ChannelOfficialPricingRecord, 0, len(channelModels))
	seen := make(map[string]bool, len(channelModels))
	for _, rawName := range channelModels {
		name := strings.TrimSpace(rawName)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		item, ok := resolveBailianCatalogItem(name, byName, byAlias)
		if !ok {
			// The help-center price document is authoritative even for models
			// the inference-provider-scoped catalog API omits. Third-party
			// models resold by Bailian (MiniMax, Kimi, GLM, ...) publish a
			// channel quote there; synthesize the price-bearing row instead of
			// dropping the model as unmatched.
			if ranges, pageOk := catalog.officialPagePriceRanges(name); pageOk {
				item = BailianModel{Model: name, Prices: ranges}
				ok = true
			}
		}
		if !ok {
			if !isBailianTaskPluginModel(name) {
				continue
			}
			// A plugin-declared model can be callable even when neither the
			// catalog nor the help page publishes a price. Keep an explicit
			// review row instead of silently dropping the model: operators can
			// see why no price was adopted.
			item = BailianModel{
				Model:             name,
				InferenceProvider: "aliyun-bailian",
			}
		}
		raw, err := common.Marshal(item)
		if err != nil {
			continue
		}
		normalized := bailianOfficialPricing(item, catalog.Region, rate, catalog.FetchedAt.Unix())
		encoded, err := common.Marshal(normalized)
		if err != nil {
			continue
		}
		records = append(records, model.ChannelOfficialPricingRecord{
			ChannelId: catalog.ChannelID,
			Provider:  "alibaba-bailian",
			// The official catalog provider (qwen, wan, happyhorse, ...) is the
			// model family the operator sees. InferenceProvider is always
			// aliyun-bailian and must only be a fallback, otherwise every family
			// collapses into one indistinguishable value.
			ModelProvider:     firstNonEmpty(item.Provider, item.InferenceProvider, "aliyun-bailian"),
			Region:            string(catalog.Region),
			ModelName:         name,
			Currency:          normalized.Currency,
			OfficialPricing:   string(raw),
			NormalizedPricing: string(encoded),
			Source:            normalized.Source,
			FetchedAt:         catalog.FetchedAt.Unix(),
		})
	}
	return records
}

// SeedBailianInternalPricing adopts synced catalog prices as explicit sale
// prices for models that have exactly one unambiguous price. It runs
// automatically after every catalog sync; operator, batch and scheduled prices
// are preserved unless overwrite is set.
func SeedBailianInternalPricing(channelID int, models []string, overwrite bool) (int, int, error) {
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return 0, 0, err
	}
	wanted := make(map[string]bool, len(models))
	for _, name := range models {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			wanted[trimmed] = true
		}
	}
	seeded, skipped := 0, 0
	for _, row := range rows {
		if len(wanted) > 0 && !wanted[row.ModelName] {
			continue
		}
		if !overwrite && strings.TrimSpace(row.InternalPricing) != "" &&
			!model.ChannelInternalPricingIsAutoDerived(row.InternalPricing) {
			// Operator/batch prices are protected. A previous automatic price
			// is refreshed so the current default markup takes effect.
			skipped++
			continue
		}
		var view model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(row.NormalizedPricing, &view); err != nil {
			skipped++
			continue
		}
		encoded := bailianInternalPricing(view)
		if encoded == "" {
			// deepseek-v4-pro is a documented single-price model: Alibaba's
			// official pricing page lists 12/24 CNY per million tokens with no
			// peak/offpeak schedule. The catalog snapshot wrongly merges in
			// deepseek-v4-pro-0813's peak/offpeak prices (9/27, 4.5/13.5), so
			// the generic parser sees three bands and parks the row. Use only
			// the standard tier — the one the official page assigns to this
			// model id. Fail closed if that tier is absent or incomplete.
			if decoded := bailianDeepSeekV4ProStandardPricing(row.ModelName, view); decoded != "" {
				encoded = decoded
			}
		}
		if encoded == "" {
			skipped++
			continue
		}
		var internal model.ChannelInternalPricing
		if err := common.UnmarshalJsonStr(encoded, &internal); err != nil {
			skipped++
			continue
		}
		if !applyDefaultSaleMarkup(&internal) {
			skipped++
			continue
		}
		if err := model.SetChannelInternalPricingFor(model.ChannelPricingIdentity{
			ChannelId: channelID, Provider: row.Provider, Region: row.Region,
			DeploymentId: row.DeploymentId, ModelName: row.ModelName,
		}, internal); err != nil {
			skipped++
			continue
		}
		seeded++
	}
	return seeded, skipped, nil
}

// bailianDeepSeekV4ProStandardPricing returns the standard-tier sale price for
// deepseek-v4-pro, whose catalog snapshot erroneously carries another model's
// peak/offpeak quotes. Alibaba's official model-pricing page lists this model
// id at a flat 12/24 CNY per million tokens (no busy/idle schedule); the
// peak/offpeak rows in the snapshot belong to deepseek-v4-pro-0813. Only the
// standard, unbanded tier is authoritative here. Every other model, and any
// snapshot without a complete standard tier, stays fail-closed.
func bailianDeepSeekV4ProStandardPricing(modelName string, view model.ChannelOfficialPricing) string {
	if !strings.EqualFold(strings.TrimSpace(modelName), "deepseek-v4-pro") {
		return ""
	}
	var standard *model.ChannelPricingTier
	for i := range view.ChannelPriceTiers {
		tier := &view.ChannelPriceTiers[i]
		if bailianTimeBand(tier.TimeBand) == "standard" {
			standard = tier
			break
		}
	}
	if standard == nil || standard.Unit != "per_1m_tokens" && standard.Unit != "per_1m_token" {
		return ""
	}
	if !exprMoneyPositive(standard.InputPerMillionUSD) || !exprMoneyPositive(standard.OutputPerMillionUSD) {
		return ""
	}
	internal := model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  standard.InputPerMillionUSD,
		OutputUSDPerMillion: standard.OutputPerMillionUSD,
		CacheUSDPerMillion:  standard.CachePerMillionUSD,
		Source:              bailianCatalogSource,
		UpdatedAt:           view.FetchedAt,
	}
	encoded, err := common.Marshal(internal)
	if err != nil {
		return ""
	}
	return string(encoded)
}

// BailianCrossCheckRejudgeSkip records why one candidate row was not restored.
type BailianCrossCheckRejudgeSkip struct {
	Model  string `json:"model"`
	Reason string `json:"reason"`
}

// BailianCrossCheckRejudgeResult is the auditable outcome of a narrow data
// remediation. It never includes rows that were not positively identified as
// the known official-list/markup comparison error.
type BailianCrossCheckRejudgeResult struct {
	Scanned    int                            `json:"scanned"`
	Eligible   int                            `json:"eligible"`
	Rejudged   []string                       `json:"rejudged"`
	WouldApply []string                       `json:"would_apply,omitempty"`
	Skipped    []BailianCrossCheckRejudgeSkip `json:"skipped,omitempty"`
}

// bailianCrossCheckInputDisagreementReason is the review reason written by the
// old cross-check when an authoritative Bailian list price was compared with
// Uter's sale-price billing expression. Only this exact reason is remediable.
const bailianCrossCheckInputDisagreementReason = "official input price disagrees with Uter synchronized pricing"

// RejudgeBailianOfficialListCrossCheck repairs rows that the old cross-check
// wrongly parked in needs_review. It is intentionally narrow:
//   - exact channel and exact review reason;
//   - authoritative vendor list price with an official URL and raw amount;
//   - no remaining independent review reason;
//   - the sale price must still be derivable by the normal Bailian path.
//
// With apply=false it is a read-only preview. With apply=true it clears only
// the erroneous review marker, rebuilds the auto-derived sale price including
// the default markup, and returns the row to configured. Operator, batch and
// approved prices are never candidates because needs_review rows have no such
// surviving internal price.
func RejudgeBailianOfficialListCrossCheck(channelID int, apply bool) (BailianCrossCheckRejudgeResult, error) {
	result := BailianCrossCheckRejudgeResult{}
	if channelID <= 0 {
		return result, fmt.Errorf("channel id is required")
	}
	if model.DB == nil {
		return result, fmt.Errorf("pricing database is not initialized")
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return result, err
	}
	result.Scanned = len(rows)
	for _, row := range rows {
		if row.PricingStatus != model.ChannelPricingStatusNeedsReview {
			continue
		}
		var view model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(row.NormalizedPricing, &view); err != nil {
			continue
		}
		if !view.NeedsReview || !model.IsAuthoritativeOfficialList(view) {
			continue
		}
		found := false
		remaining := make([]string, 0, len(view.ReviewReasons))
		for _, reason := range view.ReviewReasons {
			if strings.TrimSpace(reason) == bailianCrossCheckInputDisagreementReason {
				found = true
				continue
			}
			if trimmed := strings.TrimSpace(reason); trimmed != "" {
				remaining = append(remaining, trimmed)
			}
		}
		if !found || len(remaining) > 0 {
			continue
		}
		result.Eligible++
		clean := view
		clean.NeedsReview = false
		clean.ReviewReasons = nil
		encoded := bailianInternalPricing(clean)
		if encoded == "" {
			result.Skipped = append(result.Skipped, BailianCrossCheckRejudgeSkip{
				Model: row.ModelName, Reason: "no executable price can be derived",
			})
			continue
		}
		var internal model.ChannelInternalPricing
		if err := common.UnmarshalJsonStr(encoded, &internal); err != nil {
			result.Skipped = append(result.Skipped, BailianCrossCheckRejudgeSkip{
				Model: row.ModelName, Reason: "malformed derived price",
			})
			continue
		}
		if !applyDefaultSaleMarkup(&internal) {
			result.Skipped = append(result.Skipped, BailianCrossCheckRejudgeSkip{
				Model: row.ModelName, Reason: "default sale markup could not be applied",
			})
			continue
		}
		if !apply {
			result.WouldApply = append(result.WouldApply, row.ModelName)
			continue
		}
		// Clear the stale review marker first. If the subsequent sale-price
		// write fails, the row stays fail-closed in needs_review instead of
		// being billable while still carrying a review reason.
		if err := model.UpdateChannelOfficialPricingView(channelID, row.ModelName, clean); err != nil {
			result.Skipped = append(result.Skipped, BailianCrossCheckRejudgeSkip{
				Model: row.ModelName, Reason: "official view update failed: " + err.Error(),
			})
			continue
		}
		identity := model.ChannelPricingIdentity{
			ChannelId:    row.ChannelId,
			Provider:     row.Provider,
			Region:       row.Region,
			DeploymentId: row.DeploymentId,
			ModelName:    row.ModelName,
		}
		if err := model.SetChannelInternalPricingFor(identity, internal); err != nil {
			result.Skipped = append(result.Skipped, BailianCrossCheckRejudgeSkip{
				Model: row.ModelName, Reason: "sale price write failed: " + err.Error(),
			})
			continue
		}
		result.Rejudged = append(result.Rejudged, row.ModelName)
	}
	return result, nil
}

// BailianSeenChannelModels returns the channel's served model names that the
// latest complete catalog actually contains. Alias matches count as present;
// names absent from the catalog are left out so lifecycle tracking can age them.
func BailianSeenChannelModels(catalog *BailianCatalog, channelModels []string) []string {
	if catalog == nil || len(channelModels) == 0 {
		return nil
	}
	byName, byAlias := bailianCatalogIndex(catalog)
	seen := make([]string, 0, len(channelModels))
	dedupe := make(map[string]bool, len(channelModels))
	for _, rawName := range channelModels {
		name := strings.TrimSpace(rawName)
		if name == "" || dedupe[name] {
			continue
		}
		// The catalog API omits many third-party models that the operator-
		// authorized help-center price document still publishes (MiniMax,
		// Kimi, GLM, ...). BailianPricingRecords keeps those rows, so the
		// lifecycle snapshot must count them as seen too; otherwise a complete
		// price document still ages them into DISABLED and parity reports a
		// false "model is no longer active upstream".
		if _, ok := resolveBailianCatalogItem(name, byName, byAlias); ok {
			seen = append(seen, name)
			dedupe[name] = true
			continue
		}
		if _, ok := catalog.officialPagePriceRanges(name); ok {
			seen = append(seen, name)
			dedupe[name] = true
		}
	}
	return seen
}

// resolveBailianCatalogAlias matches channel model names that differ from the
// catalog only by a known envelope: the `cmaas-` prefix, a vendor scope before
// `/`, or a trailing date. It never guesses by substring.
func resolveBailianCatalogAlias(name string, byName map[string]BailianModel) (BailianModel, bool) {
	candidates := []string{name}
	if strings.HasPrefix(name, "cmaas-") {
		candidates = append(candidates, strings.TrimPrefix(name, "cmaas-"))
	}
	if index := strings.LastIndex(name, "/"); index >= 0 && index+1 < len(name) {
		candidates = append(candidates, name[index+1:])
	}
	if match := bailianVersionSuffixPattern.FindStringSubmatch(name); len(match) == 2 {
		candidates = append(candidates, match[1])
	}
	for _, candidate := range candidates[1:] {
		if item, ok := byName[candidate]; ok {
			return item, true
		}
	}
	return BailianModel{}, false
}

var bailianVersionSuffixPattern = regexp.MustCompile(`^(.+?)-\d{4}(?:-\d{2}){0,2}$`)

// bailianOutputNotApplicable reports whether the published price types show a
// model without an output-token dimension, so a missing output price means N/A
// rather than an incomplete quote.
func bailianOutputNotApplicable(tier model.ChannelPricingTier) bool {
	for _, rawType := range tier.RawPriceTypes {
		lower := strings.ToLower(rawType)
		for _, marker := range []string{"tts", "audio", "voice", "embedding", "rerank", "image"} {
			if strings.Contains(lower, marker) {
				return true
			}
		}
	}
	return false
}

// bailianInternalPricing builds the channel's default sale price from the
// Bailian official catalog price. A single executable tier becomes a flat
// price; multiple token tiers become a tiered billing expression so
// context-length pricing is preserved instead of being flattened. Per-character
// TTS prices are already normalized to per-1M-token. Shapes that cannot be
// represented (separate audio dimensions, conflicting per-call prices, multiple
// time bands) return "" and stay review-only.
func bailianInternalPricing(normalized model.ChannelOfficialPricing) string {
	// Context-length ranges are preservable through a tiered expression. The
	// implicit cache-hit price is the default for cache tokens because implicit
	// caching applies automatically; the explicit cache-hit price stays visible
	// in the official view for operators whose traffic marks cache_control
	// explicitly. The 5-minute cache-creation price is the default when the
	// catalog also publishes a 1-hour price. Every other review reason means at
	// least one dimension (time band, thinking/vision modality, conflicting
	// unit, missing price) cannot be represented by one executable price.
	// Executable task-plugin expressions can represent a few dimensions the
	// plain review gate cannot: a multi-range image row is billable when the
	// plugin reports image_count / output_image_type, and a clean peak/offpeak
	// pair is billable through the hour(Asia/Shanghai) expression. Only those
	// exact reasons may be waived, and only when the matching expression was
	// actually built. Every other review reason keeps the row fail-closed.
	imageExpr := bailianImageTaskExpressionWithInput(normalized)
	videoExpr := bailianVideoTaskExpression(normalized.ComponentPrices)
	// A clean peak/offpeak pair is executable through the same Asia/Shanghai
	// hour expression the parser already emits for two-band models. Bailian's
	// catalog can additionally publish an unbanded quote duplicating the peak
	// price ("unsupported time band combination"); when only the two distinct
	// bands survive in the normalized tiers, that duplicate is harmless and
	// the pair stays billable rather than parking the whole row in review.
	bandExpr := ""
	if imageExpr == "" && videoExpr == "" {
		allTiers := append(append([]model.ChannelPricingTier{}, normalized.Tiers...), normalized.ChannelPriceTiers...)
		if bailianCleanPeakOffPeak(allTiers) {
			// Drop the unbanded row that merely repeats peak; the two-band
			// expression builder accepts exactly peak and offpeak.
			twoBands := make([]model.ChannelPricingTier, 0, 2)
			for _, tier := range allTiers {
				if bailianTimeBand(tier.TimeBand) != "standard" {
					twoBands = append(twoBands, tier)
				}
			}
			bandExpr = bailianTierExpression(twoBands)
		}
	}
	// Waivable reasons, paired with the expression that earns the waiver.
	waived := map[string]bool{
		// Multiple ranges are representable by the tiered expressions already
		// emitted below (image/task) or by bailianTierExpression for token
		// context ladders — the latter is checked at the end, so keep this
		// reason waivable in general as before.
		"multiple price ranges":                              true,
		"mixed price units across tiers need manual pricing": imageExpr != "" || videoExpr != "",
		"context tier ranges could not be parsed":            imageExpr != "" || videoExpr != "",
		// Written by the official-price parser only when no expression could
		// be derived at that time. Now that an exact task expression exists,
		// waive it — but only when an expression was actually built, so a
		// genuinely unpriceable row still stays fail-closed.
		"no executable price can be derived": imageExpr != "" || videoExpr != "",
		"unsupported time band combination":  bandExpr != "",
	}
	for _, reason := range normalized.ReviewReasons {
		if !waived[reason] {
			// Includes every non-waivable reason (e.g. "catalog lists no price")
			// and waivable reasons whose expression could not be built.
			return ""
		}
	}
	if imageExpr != "" {
		internal := model.ChannelInternalPricing{
			Mode: model.ChannelPricingModeTieredExpr, BillingExpr: imageExpr,
			Source: bailianCatalogSource, UpdatedAt: normalized.FetchedAt,
		}
		encoded, err := common.Marshal(internal)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
	if videoExpr != "" {
		internal := model.ChannelInternalPricing{
			Mode: model.ChannelPricingModeTieredExpr, BillingExpr: videoExpr,
			Source: bailianCatalogSource, UpdatedAt: normalized.FetchedAt,
		}
		encoded, err := common.Marshal(internal)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
	tiers := normalized.ChannelPriceTiers
	if len(tiers) == 0 && normalized.ChannelPrice != nil {
		tiers = []model.ChannelPricingTier{*normalized.ChannelPrice}
	}
	if len(tiers) == 0 {
		tiers = normalized.Tiers
	}
	if len(tiers) == 0 {
		return ""
	}
	if len(tiers) == 1 && !bailianTierNeedsExpression(tiers[0]) {
		tier := tiers[0]
		internal := model.ChannelInternalPricing{Source: bailianCatalogSource, UpdatedAt: normalized.FetchedAt}
		switch tier.Unit {
		// The official values are normalized to USD per 1M tokens even when the
		// catalog quoted "每千tokens"; the unit label keeps the raw unit, so
		// both labels must be accepted here.
		case "per_1m_token", "per_1m_tokens", "per_1k_token", "per_1k_tokens":
			if tier.InputPerMillionUSD == nil || !tier.InputPerMillionUSD.Decimal().IsPositive() {
				return ""
			}
			internal.Mode = model.ChannelPricingModePerMillionTokens
			internal.InputUSDPerMillion = tier.InputPerMillionUSD
			if tier.OutputPerMillionUSD == nil {
				if !bailianOutputNotApplicable(tier) {
					// Missing output price is not free: without it the token
					// sale price is incomplete and must stay review-only.
					return ""
				}
				// Audio synthesis, embeddings and image models have no output
				// token dimension; zero here is N/A, not a missing price.
				zero := model.MoneyFromFloat(0)
				internal.OutputUSDPerMillion = &zero
			} else {
				internal.OutputUSDPerMillion = tier.OutputPerMillionUSD
			}
			internal.CacheUSDPerMillion = tier.CachePerMillionUSD
			if tier.CreateCachePerMillionUSD != nil && tier.CreateCachePerMillionUSD.Decimal().IsPositive() {
				internal.CreateCacheUSDPerMillion = tier.CreateCachePerMillionUSD
			}
			if tier.AudioInputPerMillionUSD != nil && tier.AudioInputPerMillionUSD.Decimal().IsPositive() {
				internal.AudioInputUSDPerMillion = tier.AudioInputPerMillionUSD
			}
			if tier.AudioOutputPerMillionUSD != nil && tier.AudioOutputPerMillionUSD.Decimal().IsPositive() {
				internal.AudioOutputUSDPerMillion = tier.AudioOutputPerMillionUSD
			}
		case "per_image", "per_call":
			if tier.PerUnitUSD == nil || !tier.PerUnitUSD.Decimal().IsPositive() {
				return ""
			}
			internal.Mode = model.ChannelPricingModePerCall
			internal.PerCallUSD = tier.PerUnitUSD
		case "per_second":
			if tier.PerUnitUSD == nil || !tier.PerUnitUSD.Decimal().IsPositive() {
				return ""
			}
			internal.Mode = model.ChannelPricingModePerSecond
			internal.PerSecondUSD = tier.PerUnitUSD
		case "per_minute":
			if tier.PerUnitUSD == nil || !tier.PerUnitUSD.Decimal().IsPositive() {
				return ""
			}
			internal.Mode = model.ChannelPricingModePerMinute
			internal.PerMinuteUSD = tier.PerUnitUSD
		default:
			return ""
		}
		encoded, err := common.Marshal(internal)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
	if expr := bailianTierExpression(tiers); expr != "" {
		internal := model.ChannelInternalPricing{
			Mode:        model.ChannelPricingModeTieredExpr,
			BillingExpr: expr,
			Source:      bailianCatalogSource,
			UpdatedAt:   normalized.FetchedAt,
		}
		encoded, err := common.Marshal(internal)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
	if bandExpr != "" {
		internal := model.ChannelInternalPricing{
			Mode:        model.ChannelPricingModeTieredExpr,
			BillingExpr: bandExpr,
			Source:      bailianCatalogSource,
			UpdatedAt:   normalized.FetchedAt,
		}
		encoded, err := common.Marshal(internal)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
	return ""
}

// bailianCleanPeakOffPeak reports whether the tiers contain exactly two
// distinct time bands (peak and offpeak), each with a positive input price,
// and no stray band. The unbanded duplicate Bailian publishes alongside the
// time-banded table is not a third billable dimension; it is ignored here so
// the pair can use the existing hour(Asia/Shanghai) expression.
func bailianCleanPeakOffPeak(tiers []model.ChannelPricingTier) bool {
	bands := make(map[string]bool, len(tiers))
	var peak, offpeak, standard *model.ChannelPricingTier
	for i := range tiers {
		tier := &tiers[i]
		if tier.Unit != "per_1m_token" && tier.Unit != "per_1m_tokens" {
			return false
		}
		band := bailianTimeBand(tier.TimeBand)
		if !exprMoneyPositive(tier.InputPerMillionUSD) {
			return false
		}
		if bands[band] {
			return false
		}
		bands[band] = true
		switch band {
		case "peak":
			peak = tier
		case "offpeak":
			offpeak = tier
		case "standard":
			standard = tier
		default:
			return false
		}
	}
	if !bands["peak"] || !bands["offpeak"] {
		return false
	}
	// Bailian often repeats the peak quote as an unbanded "standard" row.
	// That duplicate is safe to ignore ONLY when it exactly matches peak. A
	// distinct standard price (deepseek-v4-pro) is a real third tier and must
	// stay fail-closed — it cannot be represented by the two-band expression.
	if standard != nil {
		if !exprMoneyEqual(*standard.InputPerMillionUSD, *peak.InputPerMillionUSD) {
			return false
		}
		if !exprMoneyEqualPtrs(standard.OutputPerMillionUSD, offpeak.OutputPerMillionUSD) &&
			!exprMoneyEqualPtrs(standard.OutputPerMillionUSD, peak.OutputPerMillionUSD) {
			return false
		}
	}
	return true
}

func exprMoneyEqualPtrs(a, b *model.Money) bool {
	if a == nil || b == nil {
		return a == b
	}
	return exprMoneyEqual(*a, *b)
}

// bailianTierExpression converts context-length tiers into the expression
// language used by the billing engine. Coefficients are USD per 1M tokens; the
// engine multiplies them by token counts and converts to quota.
// bailianImageTaskExpression maps the image task plugins' declared usage facts
// to the official per-image prices. Qwen-Image3 reports output_image_type and
// input_image_count; Z-Image reports prompt_extend.
func bailianImageTaskExpression(components []model.ChannelPricingComponent) string {
	prices := make(map[string]model.Money, len(components))
	for _, component := range components {
		prices[strings.ToLower(component.Type)] = component.USD
	}
	if output1, ok1 := prices["qima_output_1k"]; ok1 {
		if output2, ok2 := prices["qima_output_2k"]; ok2 {
			output := fmt.Sprintf(`(u("output_image_type") == "qima_output_2k" ? %s : %s)`,
				formatExprNumber(output2), formatExprNumber(output1))
			terms := fmt.Sprintf(`u("image_count") * %s`, output)
			if input1, okInput1 := prices["qima_input_1k"]; okInput1 {
				if input2, okInput2 := prices["qima_input_2k"]; okInput2 {
					input := fmt.Sprintf(`(u("output_image_type") == "qima_output_2k" ? %s : %s)`,
						formatExprNumber(input2), formatExprNumber(input1))
					terms += fmt.Sprintf(` + u("input_image_count") * %s`, input)
				}
			}
			return fmt.Sprintf(`tier("qwen-image", %s)`, terms)
		}
	}
	if standard, okStandard := prices["image_standard"]; okStandard {
		if thinking, okThinking := prices["image_thinking"]; okThinking {
			return fmt.Sprintf(`tier("z-image", u("image_count") * (u("prompt_extend") ? %s : %s))`,
				formatExprNumber(thinking), formatExprNumber(standard))
		}
		// A single per-image flat quote (for example wan2.6-t2i) publishes one
		// `image_standard` component and no other price dimension. The Alibaba
		// image task plugin reports `image_count`, so this is exactly
		// billable. Collect every per-image standard component below; two
		// quotes may be the same price repeated across image-size ranges.
		standards := make([]model.Money, 0, len(components))
		perImageOnly := true
		for _, component := range components {
			if component.Unit != "per_image" {
				perImageOnly = false
				break
			}
			if strings.EqualFold(strings.TrimSpace(component.Type), "image_standard") {
				standards = append(standards, component.USD)
			}
		}
		// Count raw per-image components, not distinct values: Bailian publishes
		// one component per image-size range, and two ranges can share the same
		// price (qwen-image-3.0 lists 1k and 2k at the same rate). Collapsing
		// equal values first would lose the two-tier shape and drop the
		// per-input-image charge entirely.
		if perImageOnly && len(standards) == 1 {
			return fmt.Sprintf(`tier("official-image", u("image_count") * %s)`,
				formatExprNumber(standards[0]))
		}
		if perImageOnly && len(standards) == 2 {
			// Two per-image prices without qima_* type names: the Bailian
			// catalog publishes two image-size ranges (e.g. 1k/2k). The plugin
			// reports `output_image_type`; select the higher price for the 2k
			// output so an unrecognised/2k image never undercharges. Equal
			// quotes simply emit the same literal on both branches. Fail
			// closed for any other shape.
			low, high := standards[0], standards[1]
			if high.Decimal().LessThan(low.Decimal()) {
				low, high = high, low
			}
			return fmt.Sprintf(`tier("official-image-2tier", u("image_count") * (u("output_image_type") == "qima_output_2k" ? %s : %s))`,
				formatExprNumber(high), formatExprNumber(low))
		}
	}
	return ""
}

// bailianImageTaskExpressionWithInput augments the component-only image
// expression with the per-image input quote the Bailian catalog keeps in the
// tier input field (qwen-image-3 publishes 0.02 CNY per input image there).
// The alibaba plugin reports `input_image_count`, so the charge is exact. It
// never invents a price: without a positive per-image input value the
// component-only expression stands on its own.
func bailianImageTaskExpressionWithInput(normalized model.ChannelOfficialPricing) string {
	base := bailianImageTaskExpression(normalized.ComponentPrices)
	if base == "" {
		return ""
	}
	// Only the two-tier image shape (qwen-image-3 family) carries a separate
	// per-input-image price. Locate it in any tier whose unit is per_image.
	if !strings.HasPrefix(base, `tier("official-image-2tier"`) {
		return base
	}
	var input *model.Money
	for _, tier := range append(append([]model.ChannelPricingTier{}, normalized.Tiers...), normalized.ChannelPriceTiers...) {
		if tier.Unit != "per_image" || tier.InputPerMillionUSD == nil {
			continue
		}
		value := *tier.InputPerMillionUSD
		if !value.Decimal().IsPositive() {
			continue
		}
		if input == nil || !exprMoneyEqual(*input, value) {
			if input != nil {
				// Conflicting per-image input prices cannot be selected by the
				// plugin; keep the component-only expression rather than guess.
				return base
			}
			input = &value
		}
	}
	if input == nil {
		return base
	}
	// Replace the output-only expression with the full one. Both output
	// coefficients are recovered from the emitted expression to stay exact.
	re := regexp.MustCompile(`u\("output_image_type"\) == "qima_output_2k" \? ([0-9.]+) : ([0-9.]+)\)`)
	parts := re.FindStringSubmatch(base)
	if len(parts) != 3 {
		return base
	}
	return fmt.Sprintf(`tier("official-image-2tier", u("image_count") * (u("output_image_type") == "qima_output_2k" ? %s : %s) + u("input_image_count") * %s)`,
		parts[1], parts[2], formatExprNumber(*input))
}

// bailianVideoResolutionPriceType recognizes the per-second prices that the
// shipped alibaba task plugin can distinguish with its `seconds` and
// `resolution` usage facts. Audio/silent variants additionally require the
// plugin-declared `audio` fact. Other price shapes (for example
// `video_ratio_pro`, batch variants or models outside the plugin) stay
// fail-closed instead of guessing a resolution tier.
func bailianVideoResolutionPriceType(priceType string) bool {
	_, ok := parseBailianVideoPriceKey(priceType)
	return ok
}

type bailianVideoPriceKey struct {
	resolution string
	noAudio    bool
}

func parseBailianVideoPriceKey(priceType string) (bailianVideoPriceKey, bool) {
	switch strings.ToLower(strings.TrimSpace(priceType)) {
	case "video_ratio_480p", "480p":
		return bailianVideoPriceKey{resolution: "480P"}, true
	case "video_ratio_720p", "720p":
		return bailianVideoPriceKey{resolution: "720P"}, true
	case "video_ratio_1080p", "1080p":
		return bailianVideoPriceKey{resolution: "1080P"}, true
	case "480p_batch", "batch_480p":
		return bailianVideoPriceKey{resolution: "480P"}, true
	case "720p_batch", "batch_720p":
		return bailianVideoPriceKey{resolution: "720P"}, true
	case "1080p_batch", "batch_1080p":
		return bailianVideoPriceKey{resolution: "1080P"}, true
	case "480p_no_audio":
		return bailianVideoPriceKey{resolution: "480P", noAudio: true}, true
	case "720p_no_audio":
		return bailianVideoPriceKey{resolution: "720P", noAudio: true}, true
	case "1080p_no_audio":
		return bailianVideoPriceKey{resolution: "1080P", noAudio: true}, true
	default:
		return bailianVideoPriceKey{}, false
	}
}

// Keep the allowlist tied to plugins/tasks/alibaba/plugin.js: only these
// models publish `resolution` (and, for wan2.6-i2v-flash, `audio`) as usage
// facts. Hardcoding the list avoids pricing an arbitrary upstream model with a
// usage expression its serving plugin cannot evaluate.
func bailianSupportsVideoResolutionPricing(modelName string) bool {
	switch strings.ToLower(strings.TrimSpace(modelName)) {
	case "wan3.0-video", "wan3.0-video-prime",
		"wan2.7-t2v", "wan2.7-i2v",
		"wan2.7-t2v-2026-04-25", "wan2.7-t2v-2026-06-12", "wan2.7-i2v-2026-04-25",
		"wan2.6-t2v", "wan2.6-t2v-us", "wan2.6-i2v", "wan2.6-i2v-flash", "wan2.6-i2v-us",
		"wan2.5-t2v-preview", "wan2.5-i2v-preview",
		"wan2.2-t2v-plus", "wan2.2-i2v-flash", "wan2.2-i2v-plus",
		"wan2.2-kf2v-flash", "wan2.2-s2v",
		"wanx2.1-t2v-plus", "wanx2.1-t2v-turbo", "wanx2.1-i2v-plus", "wanx2.1-i2v-turbo",
		// HappyHorse shares the plugin's resolution/duration usage facts.
		"happyhorse-1.0-t2v", "happyhorse-1.0-i2v", "happyhorse-1.0-r2v", "happyhorse-1.0-video-edit",
		"happyhorse-1.1-t2v", "happyhorse-1.1-i2v", "happyhorse-1.1-r2v":
		return true
	default:
		return false
	}
}

func bailianVideoTaskExpression(components []model.ChannelPricingComponent) string {
	prices := make(map[bailianVideoPriceKey]model.Money, len(components))
	audioAware := false
	for _, component := range components {
		if component.Unit != "per_second" {
			continue
		}
		key, ok := parseBailianVideoPriceKey(component.Type)
		if !ok {
			continue
		}
		prices[key] = component.USD
		if key.noAudio {
			audioAware = true
		}
	}
	if len(prices) == 0 {
		return ""
	}
	resolutions := []string{"1080P", "720P", "480P"}
	selected := make([]string, 0, len(resolutions))
	choices := make([]string, 0, len(resolutions))
	for _, resolution := range resolutions {
		withAudio, hasAudio := prices[bailianVideoPriceKey{resolution: resolution}]
		withoutAudio, hasNoAudio := prices[bailianVideoPriceKey{resolution: resolution, noAudio: true}]
		if !hasAudio && !hasNoAudio {
			continue
		}
		if audioAware {
			if !hasAudio || !hasNoAudio {
				// A partial audio/silent matrix cannot be selected safely.
				return ""
			}
			selected = append(selected, resolution)
			choices = append(choices, fmt.Sprintf(`(u("audio") ? %s : %s)`,
				formatExprNumber(withAudio), formatExprNumber(withoutAudio)))
			continue
		}
		if hasAudio {
			selected = append(selected, resolution)
			choices = append(choices, formatExprNumber(withAudio))
		}
	}
	if len(choices) == 0 {
		return ""
	}
	// Highest published resolution is the conservative default if the usage
	// vector ever omits the fact; normal traffic always supplies resolution.
	// `resolutions` is ordered high-to-low, so the first choice is the
	// conservative fallback and later, cheaper tiers are explicit matches.
	priceExpr := choices[0]
	for i := 1; i < len(choices); i++ {
		priceExpr = fmt.Sprintf(`u("resolution") == "%s" ? %s : %s`, selected[i], choices[i], priceExpr)
	}
	return fmt.Sprintf(`tier("bailian-video", u("seconds") * (%s))`, priceExpr)
}

func bailianTierExpression(tiers []model.ChannelPricingTier) string {
	bands := make(map[string]bool, len(tiers))
	for _, tier := range tiers {
		bands[bailianTimeBand(tier.TimeBand)] = true
	}
	switch len(bands) {
	case 1:
		for band := range bands {
			return bailianBandExpression(tiers, band)
		}
		return ""
	case 2:
		if !bands["peak"] || !bands["offpeak"] {
			return ""
		}
		peak := bailianTiersForBand(tiers, "peak")
		offpeak := bailianTiersForBand(tiers, "offpeak")
		peakExpr := bailianBandExpression(peak, "peak")
		offpeakExpr := bailianBandExpression(offpeak, "offpeak")
		if peakExpr == "" || offpeakExpr == "" {
			return ""
		}
		// Bailian's off-peak window is 22:00-08:00 Asia/Shanghai; the rest is
		// peak. Use the request time, matching the upstream price schedule.
		return fmt.Sprintf(`(hour("Asia/Shanghai") >= 22 || hour("Asia/Shanghai") < 8 ? %s : %s)`,
			offpeakExpr, peakExpr)
	default:
		return ""
	}
}

func bailianTimeBand(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "standard":
		return "standard"
	case "peak":
		return "peak"
	case "offpeak":
		return "offpeak"
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func bailianTiersForBand(tiers []model.ChannelPricingTier, band string) []model.ChannelPricingTier {
	out := make([]model.ChannelPricingTier, 0, len(tiers))
	for _, tier := range tiers {
		if bailianTimeBand(tier.TimeBand) == band {
			out = append(out, tier)
		}
	}
	return out
}

func bailianBandExpression(tiers []model.ChannelPricingTier, band string) string {
	sorted := append([]model.ChannelPricingTier(nil), tiers...)
	sort.Slice(sorted, func(i, j int) bool {
		mi, mj := sorted[i].MaxInputTokens, sorted[j].MaxInputTokens
		if mi == 0 {
			return false
		}
		if mj == 0 {
			return true
		}
		return mi < mj
	})
	// A multi-tier expression needs a real upper bound on every tier except
	// the last. Without one, every condition becomes `true` and every request
	// is charged at the cheapest tier. Refuse to emit such an expression.
	if len(sorted) > 1 && sorted[0].MaxInputTokens <= 0 {
		return ""
	}
	parts := make([]string, 0, len(sorted))
	for _, tier := range sorted {
		if tier.Unit != "per_1m_token" && tier.Unit != "per_1m_tokens" {
			return ""
		}
		if !exprMoneyPositive(tier.InputPerMillionUSD) {
			return ""
		}
		input := *tier.InputPerMillionUSD
		terms := []string{}
		if exprMoneyPositive(tier.ThinkingInputPerMillionUSD) &&
			!exprMoneyEqual(*tier.ThinkingInputPerMillionUSD, input) {
			terms = append(terms, fmt.Sprintf("p * (rt > 0 ? %s : %s)",
				formatExprNumber(*tier.ThinkingInputPerMillionUSD), formatExprNumber(input)))
		} else {
			terms = append(terms, fmt.Sprintf("p * %s", formatExprNumber(input)))
		}
		if exprMoneyPositive(tier.ImageInputPerMillionUSD) {
			image := *tier.ImageInputPerMillionUSD
			if exprMoneyPositive(tier.ThinkingImageInputPerMillionUSD) &&
				!exprMoneyEqual(*tier.ThinkingImageInputPerMillionUSD, image) {
				terms = append(terms, fmt.Sprintf("img * (rt > 0 ? %s : %s)",
					formatExprNumber(*tier.ThinkingImageInputPerMillionUSD), formatExprNumber(image)))
			} else {
				terms = append(terms, fmt.Sprintf("img * %s", formatExprNumber(image)))
			}
		}
		if exprMoneyPositive(tier.OutputPerMillionUSD) {
			output := *tier.OutputPerMillionUSD
			normalOutput := formatExprNumber(output)
			if exprMoneyPositive(tier.MultiInputOutputPerMillionUSD) &&
				!exprMoneyEqual(*tier.MultiInputOutputPerMillionUSD, output) {
				normalOutput = fmt.Sprintf("(img > 0 ? %s : %s)",
					formatExprNumber(*tier.MultiInputOutputPerMillionUSD), normalOutput)
			}
			if exprMoneyPositive(tier.ThinkingOutputPerMillionUSD) &&
				!exprMoneyEqual(*tier.ThinkingOutputPerMillionUSD, output) {
				thinkingOutput := formatExprNumber(*tier.ThinkingOutputPerMillionUSD)
				if exprMoneyPositive(tier.ThinkingMultiInputOutputPerMillionUSD) &&
					!exprMoneyEqual(*tier.ThinkingMultiInputOutputPerMillionUSD, *tier.ThinkingOutputPerMillionUSD) {
					thinkingOutput = fmt.Sprintf("(img > 0 ? %s : %s)",
						formatExprNumber(*tier.ThinkingMultiInputOutputPerMillionUSD), thinkingOutput)
				}
				terms = append(terms, fmt.Sprintf("c * (rt > 0 ? %s : %s)", thinkingOutput, normalOutput))
			} else {
				terms = append(terms, fmt.Sprintf("c * %s", normalOutput))
			}
		}
		if exprMoneyPositive(tier.CachePerMillionUSD) {
			cache := *tier.CachePerMillionUSD
			if exprMoneyPositive(tier.ThinkingCachePerMillionUSD) &&
				!exprMoneyEqual(*tier.ThinkingCachePerMillionUSD, cache) {
				terms = append(terms, fmt.Sprintf("cr * (rt > 0 ? %s : %s)",
					formatExprNumber(*tier.ThinkingCachePerMillionUSD), formatExprNumber(cache)))
			} else {
				terms = append(terms, fmt.Sprintf("cr * %s", formatExprNumber(cache)))
			}
		}
		if exprMoneyPositive(tier.CreateCachePerMillionUSD) {
			createCache := *tier.CreateCachePerMillionUSD
			if exprMoneyPositive(tier.ThinkingCreateCachePerMillionUSD) &&
				!exprMoneyEqual(*tier.ThinkingCreateCachePerMillionUSD, createCache) {
				terms = append(terms, fmt.Sprintf("cc * (rt > 0 ? %s : %s)",
					formatExprNumber(*tier.ThinkingCreateCachePerMillionUSD), formatExprNumber(createCache)))
			} else {
				terms = append(terms, fmt.Sprintf("cc * %s", formatExprNumber(createCache)))
			}
		}
		if exprMoneyPositive(tier.AudioInputPerMillionUSD) {
			terms = append(terms, fmt.Sprintf("ai * %s", formatExprNumber(*tier.AudioInputPerMillionUSD)))
		}
		if exprMoneyPositive(tier.AudioOutputPerMillionUSD) {
			terms = append(terms, fmt.Sprintf("ao * %s", formatExprNumber(*tier.AudioOutputPerMillionUSD)))
		}
		name := tier.RangeName
		if strings.TrimSpace(name) == "" {
			name = "tier"
		}
		if band == "peak" || band == "offpeak" {
			name = band + ":" + name
		}
		parts = append(parts, fmt.Sprintf(`tier("%s", %s)`, strings.ReplaceAll(name, `"`, ""), strings.Join(terms, " + ")))
	}
	expr := parts[len(parts)-1]
	for i := len(parts) - 2; i >= 0; i-- {
		limit := sorted[i].MaxInputTokens
		condition := "true"
		if limit > 0 {
			condition = fmt.Sprintf("len <= %d", limit)
		}
		expr = fmt.Sprintf("%s ? %s : %s", condition, parts[i], expr)
	}
	return expr
}

// formatExprNumber emits an exact decimal literal for the billing expression
// engine. It deliberately avoids float64 so a price parsed from the catalog is
// not rounded by a float round-trip before it enters the expression.
func formatExprNumber(value model.Money) string {
	d := value.Decimal()
	places := int32(0)
	if d.Exponent() < 0 {
		places = -d.Exponent()
	}
	return d.StringFixed(places)
}

func exprMoneyPositive(value *model.Money) bool {
	return value != nil && value.Decimal().IsPositive()
}

func exprMoneyEqual(value model.Money, other model.Money) bool {
	return value.Decimal().Equal(other.Decimal())
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// bailianOfficialPricing groups the Bailian help-center price items into ranges.
// Alibaba-owned models publish their vendor list price there, while third-party
// models resold through Bailian publish a channel quote there. Only the former
// goes into Tiers; the latter stays in ChannelPriceTiers. Multiple ranges and
// time bands remain separate and are flagged for review; they are never
// averaged into one number.
func bailianOfficialPricing(item BailianModel, region BailianRegion, rate float64, fetchedAt int64) model.ChannelOfficialPricing {
	// 百炼目录没有币种字段：这里只能按地域推断，必须把「推断」事实写进
	// 价格记录，并把原始币种与标准化金额币种分开保存。
	sourceCurrency, currencyInferred := bailianCurrencyForRegion(region)
	normalizedCurrency := ""
	if sourceCurrency != "" {
		normalizedCurrency = "USD"
	}
	source := bailianCatalogSource
	for _, priceRange := range item.Prices {
		for _, price := range priceRange.Prices {
			if price.Currency != "" {
				sourceCurrency = strings.ToUpper(strings.TrimSpace(price.Currency))
				currencyInferred = false
			}
			if price.Source != "" && source == bailianCatalogSource {
				source = price.Source
			}
		}
	}
	result := model.ChannelOfficialPricing{
		Currency:           sourceCurrency,
		SourceCurrency:     sourceCurrency,
		NormalizedCurrency: normalizedCurrency,
		CurrencyInferred:   currencyInferred,
		Unit:               "per_1m_token",
		PriceKind:          "CHANNEL_QUOTE",
		Source:             source,
		FetchedAt:          fetchedAt,
	}
	if isAlibabaFamilyBailianModel(item) {
		result.PriceKind = "OFFICIAL_LIST"
	}
	if sourceCurrency == "CNY" {
		result.FXRateToUSD = rate
		result.FXSource = "system:USDExchangeRate"
		result.FXTimestamp = fetchedAt
		if rate <= 0 {
			result.NeedsReview = true
			result.ReviewReasons = append(result.ReviewReasons, "CNY quote has no valid USD exchange rate")
		}
	}
	if sourceCurrency == "" {
		result.NeedsReview = true
		result.ReviewReasons = append(result.ReviewReasons, "source currency cannot be confirmed")
	}
	tiers := make(map[string]*model.ChannelPricingTier)
	order := make([]string, 0, len(item.Prices))
	countRanges := make(map[string]bool)
	countBands := make(map[string]bool)
	unknownTypes := make(map[string]bool)
	unknownUnits := make(map[string]bool)
	componentByTier := make(map[*model.ChannelPricingTier]model.ChannelPricingComponent)
	// Track whether the executable 5-minute cache-creation price has been seen
	// for a tier, so a 1-hour price is skipped regardless of response order.
	cacheCreation5m := make(map[*model.ChannelPricingTier]bool)
	// Bailian publishes two cache-HIT prices with different semantics:
	//   - `input_token_cache`      : implicit/automatic cache hit (the default)
	//   - `input_token_cache_read` : explicit cache_control hit (auditable only)
	// They legitimately differ (e.g. qwen3.8-max-0902: 1.5 vs 1 CNY/M). Treating
	// both as one dimension used to emit "multiple cache read prices" and kill
	// the channel price for ~20 models. Track which tier already received the
	// implicit price so the explicit one never conflicts; when a model publishes
	// only the explicit price, that one remains the executable default.
	implicitCacheHit := make(map[*model.ChannelPricingTier]bool)
	implicitThinkingCacheHit := make(map[*model.ChannelPricingTier]bool)
	audioASR := false
	supportsVideoResolution := bailianSupportsVideoResolutionPricing(item.Model)
	for _, capability := range item.Capabilities {
		lower := strings.ToLower(strings.TrimSpace(capability))
		if strings.Contains(lower, "asr") || strings.Contains(lower, "speech_recognition") {
			audioASR = true
			break
		}
	}

	toUSD := func(value float64, unit string) float64 {
		if result.SourceCurrency == "CNY" && rate > 0 {
			value /= rate
		}
		if unit == "per_1k_tokens" {
			value *= 1000
		}
		return value
	}
	setTokenPrice := func(target **model.Money, usd float64, label string) {
		if *target == nil {
			value := model.MoneyFromFloat(usd)
			*target = &value
			return
		}
		if !(*target).Decimal().Equal(model.MoneyFromFloat(usd).Decimal()) {
			result.ReviewReasons = append(result.ReviewReasons, "multiple "+label+" prices")
		}
	}
	addPerUnitPrice := func(tier *model.ChannelPricingTier, unit string, usd float64, price BailianPrice, priceType string) {
		if tier.PerUnitUSD == nil {
			value := model.MoneyFromFloat(usd)
			tier.PerUnitUSD = &value
			tier.Unit = unit
			result.Unit = unit
			componentByTier[tier] = model.ChannelPricingComponent{
				Name: price.PriceName, Type: priceType, Unit: unit, USD: model.MoneyFromFloat(usd),
			}
			return
		}
		if tier.PerUnitUSD.Float64() != usd {
			result.ReviewReasons = append(result.ReviewReasons, "multiple per-unit prices")
		}
	}
	for _, priceRange := range item.Prices {
		countRanges[priceRange.RangeName] = true
		for _, price := range priceRange.Prices {
			priceType := strings.ToLower(strings.TrimSpace(price.Type))
			band := strings.TrimSpace(price.TimeBand)
			countBands[bailianTimeBand(band)] = true
			key := priceRange.RangeName + "\x00" + band
			tier, ok := tiers[key]
			if !ok {
				unit, unitOK := normalizeBailianPriceUnit(price.PriceUnit)
				// The help page sometimes writes only the currency for token
				// prices (for example "元" on input_token/output_token rows).
				// The dimension is already determined by the price type, so
				// this is a per-million-token price, not an unknown unit.
				if !unitOK && bailianTokenPriceType(priceType) && bailianCurrencyUnit(price.PriceUnit) {
					unit = "per_1m_tokens"
					unitOK = true
				}
				if !unitOK {
					unknownUnits[price.PriceUnit] = true
					unit = strings.TrimSpace(price.PriceUnit)
				}
				minTokens, maxTokens := parseBailianTokenRange(priceRange.RangeName)
				tier = &model.ChannelPricingTier{
					RangeName:      priceRange.RangeName,
					TimeBand:       band,
					MinInputTokens: minTokens,
					MaxInputTokens: maxTokens,
					Unit:           unit,
				}
				tiers[key] = tier
				order = append(order, key)
			}
			value, err := strconv.ParseFloat(strings.TrimSpace(price.Price), 64)
			if err != nil || value < 0 {
				continue
			}
			normalizedUnit, normalizedUnitOK := normalizeBailianPriceUnit(price.PriceUnit)
			if !normalizedUnitOK && bailianTokenPriceType(priceType) && bailianCurrencyUnit(price.PriceUnit) {
				normalizedUnit = "per_1m_tokens"
			}
			usd := toUSD(value, normalizedUnit)
			tier.RawComponents = append(tier.RawComponents, model.ChannelPricingRawComponent{
				Type: priceType, Name: price.PriceName,
				RawAmount: model.MoneyFromFloat(value), RawCurrency: sourceCurrency, RawUnit: price.PriceUnit,
				SourceCurrency: sourceCurrency, NormalizedCurrency: normalizedCurrency,
				NormalizedUSD: model.MoneyFromFloat(usd), FXRate: result.FXRateToUSD, FXSource: result.FXSource,
				FXTimestamp: result.FXTimestamp, CurrencyInferred: currencyInferred,
				PriceSource: bailianCatalogSource, EffectiveAt: fetchedAt,
			})
			// Batch endpoints publish their own discounted price. They are a
			// separate service, not the standard realtime price, so they must not
			// overwrite or block the primary price used by the relay.
			// Async task models publish their only rates as "Batch Chat".
			// The shipped plugin calls that service, so a recognized batch
			// resolution tier is executable and must not be skipped.
			if strings.Contains(priceType, "_batch") && !bailianVideoResolutionPriceType(priceType) {
				continue
			}
			tier.RawPriceTypes = append(tier.RawPriceTypes, priceType)
			switch {
			case strings.Contains(priceType, "cache") && strings.Contains(priceType, "creation"):
				// The catalog can publish both a 5-minute and a 1-hour explicit
				// cache-creation price for the same model (qwen4-max: 12.5 and 20
				// CNY/M). The 5-minute price is the executable default; the 1-hour
				// price stays auditable in RawComponents but must not overwrite the
				// default or mark the row needs_review and kill the channel price.
				// Order-independent: a 1h seen before 5m is also replaced.
				thinkingCreation := strings.Contains(priceType, "thinking")
				shortCreation := strings.Contains(priceType, "_5m") || strings.Contains(priceType, "_5M")
				longCreation := strings.Contains(priceType, "_1h") || strings.Contains(priceType, "_1H")
				target := &tier.CreateCachePerMillionUSD
				if thinkingCreation {
					target = &tier.ThinkingCreateCachePerMillionUSD
				}
				switch {
				case shortCreation:
					// 5m is authoritative: overwrite any 1h fallback written
					// first, without a review reason.
					cacheCreation5m[tier] = true
					value := model.MoneyFromFloat(usd)
					*target = &value
				case longCreation:
					// 1h stays in RawComponents only once a 5m price exists;
					// otherwise it is the fallback executable default.
					if cacheCreation5m[tier] || *target != nil {
						continue
					}
					value := model.MoneyFromFloat(usd)
					*target = &value
				default:
					// Existing behaviour for untagged creation prices is kept.
					setTokenPrice(target, usd, "cache creation")
				}
			case priceType == "combined_input_output":
				// The official page publishes one rate for both directions.
				// The relay reports input and output usage separately, so the
				// single quote must populate both dimensions.
				setTokenPrice(&tier.InputPerMillionUSD, usd, "input token")
				setTokenPrice(&tier.OutputPerMillionUSD, usd, "output token")
				result.Unit = "per_1m_token"
			case priceType == "page_unit_price":
				// A column-level price has no explicit direction. Only units
				// that map to exactly one billable dimension are executable;
				// anything else stays review-only instead of guessing.
				switch normalizedUnit {
				case "per_1k_tokens", "per_1m_tokens":
					setTokenPrice(&tier.InputPerMillionUSD, usd, "input token")
					setTokenPrice(&tier.OutputPerMillionUSD, usd, "output token")
					result.Unit = "per_1m_token"
				case "per_image", "per_second", "per_minute", "per_call":
					addPerUnitPrice(tier, normalizedUnit, usd, price, priceType)
				default:
					unknownTypes[priceType] = true
				}
			// A token-shaped price name can still be denominated by a media
			// dimension (ASR by second, image generation per image). Store the
			// amount in PerUnitUSD instead of pretending it is a per-million
			// token price; otherwise the pricing plaza loses the official
			// per-second/per-image basis and falls back to an unrelated preset.
			case bailianTokenPriceType(priceType) && bailianPerUnitBillingUnit(normalizedUnit):
				addPerUnitPrice(tier, normalizedUnit, usd, price, priceType)
			case priceType == "input_token" || priceType == "input_tokens" || priceType == "text_input" ||
				priceType == "text_input_token" || priceType == "thinking_text_input_token" ||
				priceType == "mt_character_input_token" ||
				priceType == "embedding_token" || priceType == "translate_audio_input_token" ||
				priceType == "omni_no_audio_input_token" || priceType == "audio_text_input_token" ||
				priceType == "tts_input_token" || priceType == "asr_input_token" ||
				priceType == "omni_input_token":
				setTokenPrice(&tier.InputPerMillionUSD, usd, "input token")
				result.Unit = "per_1m_token"
			case priceType == "output_token" || priceType == "output_tokens" || priceType == "text_output" ||
				priceType == "translate_multi_text_output_token" ||
				priceType == "omni_no_audio_output_token" || priceType == "audio_text_output_token" ||
				priceType == "omni_output_token" || priceType == "purein_text_output_token" ||
				priceType == "thinking_purein_text_output_token" ||
				priceType == "tts_output_token" || priceType == "asr_output_token" ||
				priceType == "omni_text_output_token":
				setTokenPrice(&tier.OutputPerMillionUSD, usd, "output token")
				result.Unit = "per_1m_token"
			// Vision input is a separate token dimension and the relay reports
			// image_tokens, so it can be priced exactly with the `img` variable.
			case priceType == "vision_input_token" || priceType == "translate_vision_input_token" ||
				priceType == "mt_image_input_token" || priceType == "embedding_image_token":
				setTokenPrice(&tier.ImageInputPerMillionUSD, usd, "image input token")
			case priceType == "thinking_vision_input_token":
				setTokenPrice(&tier.ThinkingImageInputPerMillionUSD, usd, "thinking image input token")
			case priceType == "multiin_text_output_token":
				setTokenPrice(&tier.MultiInputOutputPerMillionUSD, usd, "multi-input output token")
			case priceType == "thinking_multiin_text_output_token":
				setTokenPrice(&tier.ThinkingMultiInputOutputPerMillionUSD, usd, "thinking multi-input output token")
			case priceType == "mt_audio_input_token":
				setTokenPrice(&tier.AudioInputPerMillionUSD, usd, "audio input token")
			case priceType == "mt_document_input_token" ||
				priceType == "vision_output_token" || priceType == "thinking_vision_output_token":
				// Document input and image output have no matching billing
				// variable; keep the model review-only instead of undercharging.
				unknownTypes[priceType] = true
			case priceType == "audio_input_token" || priceType == "omni_audio_input_token" ||
				priceType == "thinking_audio_input_token":
				setTokenPrice(&tier.AudioInputPerMillionUSD, usd, "audio input token")
				result.Unit = "per_1m_token"
			case priceType == "audio_output_token" || priceType == "omni_audio_output_token" ||
				priceType == "multi_output_token" || priceType == "translate_multi_output_token":
				setTokenPrice(&tier.AudioOutputPerMillionUSD, usd, "audio output token")
				result.Unit = "per_1m_token"
			case priceType == "thinking_input_token_cache" ||
				priceType == "thinking_input_token_cache_read":
				// Implicit thinking hit wins; an explicit hit only fills the
				// default when no implicit price exists and never conflicts.
				if priceType == "thinking_input_token_cache" {
					// Implicit is authoritative: overwrite any explicit value
					// written first, without a review reason.
					implicitThinkingCacheHit[tier] = true
					value := model.MoneyFromFloat(usd)
					tier.ThinkingCachePerMillionUSD = &value
				} else if !implicitThinkingCacheHit[tier] && tier.ThinkingCachePerMillionUSD == nil {
					setTokenPrice(&tier.ThinkingCachePerMillionUSD, usd, "thinking cache read")
				}
			case priceType == "input_token_cache" || priceType == "omni_input_token_cache" ||
				(strings.Contains(priceType, "cache") && strings.Contains(priceType, "read")):
				// Implicit/automatic cache hit is the executable default. The
				// explicit `*_cache_read` price is a distinct, auditable price:
				// never let it overwrite or conflict with the implicit one, but
				// use it as the default when the model publishes only that type.
				isExplicitRead := strings.Contains(priceType, "cache") && strings.Contains(priceType, "read")
				if !isExplicitRead {
					// Implicit is authoritative: overwrite any explicit value
					// written first, without a review reason.
					implicitCacheHit[tier] = true
					value := model.MoneyFromFloat(usd)
					tier.CachePerMillionUSD = &value
				} else if !implicitCacheHit[tier] && tier.CachePerMillionUSD == nil {
					setTokenPrice(&tier.CachePerMillionUSD, usd, "cache read")
				}
			// Reasoning-mode prices are a variant of the primary input/output price.
			// They stay visible as components only when they differ, so the standard
			// price remains the billable tier.
			case priceType == "thinking_input_token":
				setTokenPrice(&tier.ThinkingInputPerMillionUSD, usd, "thinking input token")
			case priceType == "thinking_output_token":
				setTokenPrice(&tier.ThinkingOutputPerMillionUSD, usd, "thinking output token")
			// TTS models publish one price per synthesis call or per ten thousand
			// characters. The relay bills TTS usage as tokens where one character
			// is one token (the usage_characters convention), so a per-10k-character
			// price becomes a per-1M-token price. Two different per-call prices on
			// one model stay review-only instead of silently picking one.
			case priceType == "cosy_tts_number" || priceType == "tts_vc_model" || priceType == "tts_text_number":
				switch normalizedUnit {
				case "per_call":
					addPerUnitPrice(tier, "per_call", usd, price, priceType)
				case "per_10k_chars":
					perMillion := usd * 100
					setTokenPrice(&tier.InputPerMillionUSD, perMillion, "input token")
					tier.Unit = "per_1m_tokens"
					result.Unit = "per_1m_token"
				default:
					unknownTypes[priceType] = true
				}
			case strings.HasPrefix(priceType, "qima_"):
				// Qwen-Image3's task plugin reports output_image_type and
				// input_image_count, so the tiered per-image prices are exact.
				result.ComponentPrices = append(result.ComponentPrices, model.ChannelPricingComponent{
					Name: price.PriceName, Type: priceType, Unit: "per_image", USD: model.MoneyFromFloat(usd),
				})
				result.Unit = "per_image"
			case priceType == "image_standard" || priceType == "image_thinking":
				// Z-Image's plugin reports prompt_extend, which selects between
				// the standard and thinking per-image price.
				result.ComponentPrices = append(result.ComponentPrices, model.ChannelPricingComponent{
					Name: price.PriceName, Type: priceType, Unit: "per_image", USD: model.MoneyFromFloat(usd),
				})
				result.Unit = "per_image"
			case supportsVideoResolution && normalizedUnit == "per_second" && bailianVideoResolutionPriceType(priceType):
				// The alibaba task plugin supplies `seconds` plus `resolution`
				// (and `audio` for wan2.6-i2v-flash), so every published tier
				// can be selected exactly instead of being treated as a
				// conflicting flat per-second price.
				result.ComponentPrices = append(result.ComponentPrices, model.ChannelPricingComponent{
					Name: price.PriceName, Type: priceType, Unit: "per_second", USD: model.MoneyFromFloat(usd),
				})
				result.Unit = "per_second"
				tier.Unit = "per_second"
			case normalizedUnit == "per_image" || normalizedUnit == "per_second" ||
				normalizedUnit == "per_minute" || normalizedUnit == "per_call":
				addPerUnitPrice(tier, normalizedUnit, usd, price, priceType)
			default:
				unknownTypes[priceType] = true
			}
			// Synchronous ASR is billed by audio duration, but the relay's
			// audio-transcription path has no duration-based settlement. Only the
			// async task path supports per-second prices, so auto-configuring an
			// ASR model would produce a billable row that every request rejects.
			if audioASR && (normalizedUnit == "per_second" || normalizedUnit == "per_minute") {
				result.ReviewReasons = append(result.ReviewReasons, "duration-based audio requires task billing")
			}
		}
	}
	alibabaFamily := isAlibabaFamilyBailianModel(item)
	for _, key := range order {
		tier := tiers[key]
		// One model has one billable primary price. When the catalog also lists a
		// per-call service next to token prices (voice cloning next to speech
		// synthesis), the token tier stays primary and the call price is kept as a
		// visible component instead of blocking the whole model.
		if component, ok := componentByTier[tier]; ok && tierHasTokenPrice(tier) {
			result.ComponentPrices = append(result.ComponentPrices, component)
			tier.PerUnitUSD = nil
			tier.Unit = "per_1m_tokens"
			result.Unit = "per_1m_token"
		}
		if alibabaFamily {
			result.Tiers = append(result.Tiers, *tier)
		} else {
			result.ChannelPriceTiers = append(result.ChannelPriceTiers, *tier)
		}
	}
	allTiers := append(append([]model.ChannelPricingTier{}, result.Tiers...), result.ChannelPriceTiers...)
	if len(result.ChannelPriceTiers) > 0 {
		first := result.ChannelPriceTiers[0]
		result.ChannelPrice = &first
	}
	// Task-plugin models publish a media dimension (video resolution, image
	// variant) as distinct ComponentPrices that an executable expression can
	// select exactly. Such tiers intentionally share one non-token unit across
	// several ranges; they are neither a conflicting unit mix nor an
	// unparseable context ladder. If an expression can be built from them, do
	// not park the row in review for reasons meant for genuinely ambiguous
	// flat prices — that would leave every video/image task model unbillable.
	taskExprExecutable := bailianVideoTaskExpression(result.ComponentPrices) != "" ||
		bailianImageTaskExpression(result.ComponentPrices) != ""
	// Context-length ranges are executable when every tier is a token tier;
	// the sale price then becomes one tiered expression. Mixed units or media
	// dimensions cannot be flattened and are named below.
	tokenTiersOnly := true
	for _, tier := range allTiers {
		if tier.Unit != "per_1m_token" && tier.Unit != "per_1m_tokens" {
			tokenTiersOnly = false
			break
		}
	}
	if len(countRanges) > 1 && !tokenTiersOnly && !taskExprExecutable {
		result.ReviewReasons = append(result.ReviewReasons, "multiple price ranges")
	}
	if len(countBands) > 1 {
		supportedBands := true
		for band := range countBands {
			if band != "standard" && band != "peak" && band != "offpeak" {
				result.ReviewReasons = append(result.ReviewReasons, "unsupported time band: "+band)
				supportedBands = false
			}
		}
		if supportedBands && !(len(countBands) == 2 && countBands["peak"] && countBands["offpeak"]) {
			result.ReviewReasons = append(result.ReviewReasons, "unsupported time band combination")
		}
	}
	// Multi-tier rows are only executable when every tier is a token tier.
	// Media dimensions mixed into several ranges cannot be flattened into one
	// expression, so name the reason instead of leaving a silent empty sale price.
	// Exception: a task-plugin expression built from ComponentPrices can select
	// the media dimension exactly, so those tiers are executable, not ambiguous.
	if len(allTiers) > 1 && !taskExprExecutable {
		for _, tier := range allTiers {
			if tier.Unit != "per_1m_token" && tier.Unit != "per_1m_tokens" {
				result.ReviewReasons = append(result.ReviewReasons, "mixed price units across tiers need manual pricing")
				break
			}
		}
		// A context ladder whose range names cannot be parsed produces an
		// always-true tier condition and silently undercharges. Park it for
		// review instead. Only the final, open-ended tier may lack a bound.
		// Time bands reuse one range name, so they are not a context ladder.
		ranges := make(map[string]bool, len(allTiers))
		for _, tier := range allTiers {
			ranges[strings.TrimSpace(tier.RangeName)] = true
		}
		if len(ranges) > 1 {
			bounded := 0
			for _, tier := range allTiers {
				if tier.MaxInputTokens > 0 {
					bounded++
				}
			}
			if bounded < len(allTiers)-1 {
				result.ReviewReasons = append(result.ReviewReasons, "context tier ranges could not be parsed")
			}
		}
	}
	multipleInputPrices := false
	for priceType := range unknownTypes {
		result.ReviewReasons = append(result.ReviewReasons, "unsupported price type: "+priceType)
		lower := strings.ToLower(priceType)
		if strings.Contains(lower, "input") &&
			!strings.Contains(lower, "batch") &&
			!strings.Contains(lower, "chat") &&
			!strings.Contains(lower, "thinking") {
			multipleInputPrices = true
		}
	}
	if multipleInputPrices {
		result.ReviewReasons = append(result.ReviewReasons, "multiple input token prices")
	}
	for unit := range unknownUnits {
		result.ReviewReasons = append(result.ReviewReasons, "unsupported price unit: "+unit)
	}
	if len(item.Prices) == 0 {
		result.ReviewReasons = append(result.ReviewReasons, "catalog lists no price")
	}
	// Some upstream rows parse cleanly but cannot become a billable price at
	// all (input-only token rows, zero-price call rows, batch-only rows).
	// Name that condition instead of reporting a silent empty sale price.
	if len(result.ReviewReasons) == 0 && bailianInternalPricing(result) == "" {
		result.ReviewReasons = append(result.ReviewReasons, "no executable price can be derived")
	}
	result.ReviewReasons = uniqueSortedStrings(result.ReviewReasons)
	result.NeedsReview = len(result.ReviewReasons) > 0
	// Bailian is both the official seller and the channel for Alibaba-owned
	// models. Persist the same published tier as the channel quote too, so a
	// direct reader of normalized_pricing sees that identity without relying
	// on display-only enrichment.
	if alibabaFamily && len(result.Tiers) > 0 {
		result.ChannelPriceTiers = append([]model.ChannelPricingTier(nil), result.Tiers...)
		first := result.ChannelPriceTiers[0]
		result.ChannelPrice = &first
	}
	return result
}

func tierHasTokenPrice(tier *model.ChannelPricingTier) bool {
	return tier.InputPerMillionUSD != nil || tier.OutputPerMillionUSD != nil ||
		tier.AudioInputPerMillionUSD != nil || tier.AudioOutputPerMillionUSD != nil ||
		tier.CachePerMillionUSD != nil || tier.CreateCachePerMillionUSD != nil ||
		tier.ImageInputPerMillionUSD != nil || tier.ThinkingInputPerMillionUSD != nil ||
		tier.ThinkingOutputPerMillionUSD != nil || tier.ThinkingCachePerMillionUSD != nil ||
		tier.ThinkingCreateCachePerMillionUSD != nil
}

func bailianTierNeedsExpression(tier model.ChannelPricingTier) bool {
	return tier.ImageInputPerMillionUSD != nil ||
		tier.ThinkingInputPerMillionUSD != nil ||
		tier.ThinkingOutputPerMillionUSD != nil ||
		tier.ThinkingCachePerMillionUSD != nil ||
		tier.ThinkingCreateCachePerMillionUSD != nil ||
		tier.MultiInputOutputPerMillionUSD != nil ||
		tier.ThinkingMultiInputOutputPerMillionUSD != nil ||
		tier.ThinkingImageInputPerMillionUSD != nil
}

var (
	bailianTokenRangePattern = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*([km]?)\s*[-~至]\s*(\d+(?:\.\d+)?)\s*([km]?)`)
	// The official help page writes ranges with a Unicode ≤ (`0<Token≤32K`),
	// while older snapshots used ASCII `<=`. Accept both, otherwise every
	// tier gets MaxInputTokens 0 and the tiered expression always matches the
	// cheapest branch.
	bailianBoundedRangePattern = regexp.MustCompile(`(?i)^\s*(\d+(?:\.\d+)?)\s*([km]?)\s*<\s*(?:输入|tokens?)?\s*(?:<=|≤)\s*(\d+(?:\.\d+)?)\s*([km]?)\s*$`)
	// "输入≤128k" / "输入<=128k"
	bailianUpperRangePattern = regexp.MustCompile(`(?i)^\s*(?:输入|tokens?)?\s*(?:<=|≤)\s*(\d+(?:\.\d+)?)\s*([km]?)\s*$`)
)

func parseBailianTokenRange(name string) (int64, int64) {
	parse := func(raw, suffix string) int64 {
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return 0
		}
		switch strings.ToLower(suffix) {
		case "k":
			value *= 1024
		case "m":
			value *= 1024 * 1024
		}
		return int64(value)
	}
	if match := bailianBoundedRangePattern.FindStringSubmatch(name); len(match) == 5 {
		return parse(match[1], match[2]), parse(match[3], match[4])
	}
	if match := bailianUpperRangePattern.FindStringSubmatch(name); len(match) == 3 {
		return 0, parse(match[1], match[2])
	}
	if match := bailianTokenRangePattern.FindStringSubmatch(name); len(match) == 5 {
		return parse(match[1], match[2]), parse(match[3], match[4])
	}
	return 0, 0
}

func bailianVendorName(item BailianModel) string {
	provider := strings.TrimSpace(item.Provider)
	if provider == "" {
		provider = strings.TrimSpace(item.InferenceProvider)
	}
	switch strings.ToLower(provider) {
	case "qwen":
		return "Qwen"
	case "deepseek":
		return "DeepSeek"
	case "zhipu", "glm":
		return "Zhipu"
	case "moonshot", "kimi":
		return "Moonshot"
	case "minimax":
		return "MiniMax"
	default:
		return provider
	}
}

func bailianReleaseDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02", time.RFC3339} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed.Format("2006-01-02")
		}
	}
	return ""
}

func bailianModalities(raw any) string {
	items, ok := raw.([]any)
	if !ok {
		if typed, okStrings := raw.([]string); okStrings {
			items = make([]any, len(typed))
			for i, item := range typed {
				items[i] = item
			}
		} else {
			return ""
		}
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		text, _ := item.(string)
		switch strings.ToLower(strings.TrimSpace(text)) {
		case "text":
			out = append(out, "text")
		case "image":
			out = append(out, "image")
		case "audio":
			out = append(out, "audio")
		case "video":
			out = append(out, "video")
		case "file", "pdf":
			out = append(out, "file")
		}
	}
	return strings.Join(uniqueSortedStrings(out), ",")
}

func intFromAny(value any) int {
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	case string:
		parsed, _ := strconv.Atoi(strings.TrimSpace(typed))
		return parsed
	default:
		return 0
	}
}

func uniqueSortedStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		key := strings.ToLower(item)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}

// BailianSyncStatusKey stores the last per-step result of the automatic
// post-create synchronization. Each step is independent so a failed catalog
// pull never hides a successful model discovery (or the reverse).
const BailianSyncStatusKey = "BailianSyncStatus"

type BailianSyncStep struct {
	Status   string    `json:"status"`
	Message  string    `json:"message,omitempty"`
	Finished time.Time `json:"finished_at,omitempty"`
}

type BailianSyncStatus struct {
	ChannelID       int                        `json:"channel_id"`
	StartedAt       time.Time                  `json:"started_at"`
	FinishedAt      time.Time                  `json:"finished_at,omitempty"`
	ActualModels    int                        `json:"actual_models"`
	CatalogModels   int                        `json:"catalog_models"`
	MatchedModels   int                        `json:"matched_models"`
	ReferencePrices int                        `json:"reference_prices"`
	PricingRecords  int                        `json:"pricing_records"`
	MetadataCreated int                        `json:"metadata_created"`
	MetadataUpdated int                        `json:"metadata_updated"`
	UnmatchedModels []string                   `json:"unmatched_models,omitempty"`
	Steps           map[string]BailianSyncStep `json:"steps"`
}

func SaveBailianSyncStatus(status *BailianSyncStatus) error {
	if status == nil {
		return nil
	}
	raw, err := common.Marshal(status)
	if err != nil {
		return err
	}
	return model.UpdateOption(BailianSyncStatusKey, string(raw))
}

func LoadBailianSyncStatus() *BailianSyncStatus {
	raw := strings.TrimSpace(common.GetOption(BailianSyncStatusKey))
	if raw == "" {
		return nil
	}
	var status BailianSyncStatus
	if err := common.Unmarshal([]byte(raw), &status); err != nil {
		return nil
	}
	return &status
}

// UpdateBailianSyncStatus merges a manual catalog refresh/apply into the last
// sync status. The front-end invalidates `bailian-sync-status` after both
// actions, so the reported counts must follow those actions instead of staying
// frozen at the post-create result. A missing or corrupt status starts fresh;
// fields not supplied by the caller are left untouched.
func UpdateBailianSyncStatus(channelID int, update func(*BailianSyncStatus)) error {
	status := LoadBailianSyncStatus()
	if status == nil || status.ChannelID != channelID || status.Steps == nil {
		status = &BailianSyncStatus{
			ChannelID: channelID,
			StartedAt: time.Now().UTC(),
			Steps:     map[string]BailianSyncStep{},
		}
	}
	if update != nil {
		update(status)
	}
	status.ChannelID = channelID
	status.FinishedAt = time.Now().UTC()
	return SaveBailianSyncStatus(status)
}

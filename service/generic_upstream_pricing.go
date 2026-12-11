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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

type GenericPricingEntry struct {
	ModelName string `json:"model_name"`
	// Description is the upstream catalogue's human-readable model note. It is
	// consumed only for explicitly declared serving aliases; price fields keep
	// their own single sources and never read prose.
	Description      string  `json:"description,omitempty"`
	VendorID         int     `json:"vendor_id,omitempty"`
	QuotaType        int     `json:"quota_type"`
	ModelRatio       float64 `json:"model_ratio"`
	ModelPrice       float64 `json:"model_price"`
	CompletionRatio  float64 `json:"completion_ratio"`
	CacheRatio       float64 `json:"cache_ratio"`
	CreateCacheRatio float64 `json:"create_cache_ratio"`
	BillingMode      string  `json:"billing_mode"`
	BillingExpr      string  `json:"billing_expr"`
	// EnableGroups/SupportedEndpointTypes/PricingVersion are the model's
	// upstream identity: which billing groups may use it, which protocols it
	// serves, and the price document version. They are kept verbatim in the
	// official row for audit even though Uter does not bill by them directly.
	EnableGroups           []string `json:"enable_groups,omitempty"`
	SupportedEndpointTypes []string `json:"supported_endpoint_types,omitempty"`
	PricingVersion         string   `json:"pricing_version,omitempty"`
	OfficialPrice          *float64 `json:"official_price"`
	OfficialRatio          *float64 `json:"official_ratio"`
	// QuotaPerUnit is the instance's quota-to-dollar basis. A ratio can only
	// become USD when this is known; assuming 500000 silently misprices other
	// New API deployments.
	QuotaPerUnit *float64 `json:"quota_per_unit,omitempty"`
	Currency     string   `json:"currency,omitempty"`
	// RawUpstream 是该行的规范化原文（方案 §7.5）。审计镜像，不参与价格推导：
	// 价格身份仍由各自唯一链路生成，禁止从这里二次推导金额。
	RawUpstream common.RawMessage `json:"raw_upstream,omitempty"`
}

// GenericModelNames returns the catalogue model ids in document order.
func GenericModelNames(entries []GenericPricingEntry) []string {
	out := make([]string, 0, len(entries))
	seen := make(map[string]bool, len(entries))
	for _, entry := range entries {
		name := strings.TrimSpace(entry.ModelName)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

type GenericPricingPayload struct {
	Data       []GenericPricingEntry `json:"data"`
	GroupRatio map[string]float64    `json:"group_ratio,omitempty"`
	// GroupGroupRatio is UterRoute's nested discount table: the outer key is
	// the selected billing group and the inner map holds one ratio per model
	// group. Uter-API documents do not publish it; adding it here lets the
	// legacy shared-engine channels that still reach the UterRoute catalogue
	// without losing a whole discount dimension. Type 65 uses the dedicated writer.
	GroupGroupRatio map[string]map[string]float64 `json:"group_group_ratio,omitempty"`
	UsableGroup     map[string]string             `json:"usable_group,omitempty"`
	QuotaPerUnit    *float64                      `json:"quota_per_unit,omitempty"`
	// GroupDisplay maps the technical billing group to the operator-facing name
	// (for example Codex Pro -> "Codex · 标准（稳定）").
	GroupDisplay map[string]struct {
		Name string `json:"name"`
	} `json:"group_display,omitempty"`
	// 以下顶层字段让 xxapi 完全镜像覆盖上游 9 个顶层字段；typed view 与
	// 规范化原文同源读取，任一字段语义变化都能被文档指纹检出。
	PricingVersion    string                     `json:"pricing_version,omitempty"`
	AutoGroups        []string                   `json:"auto_groups,omitempty"`
	Vendors           []json.RawMessage          `json:"vendors,omitempty"`
	SupportedEndpoint map[string]json.RawMessage `json:"supported_endpoint,omitempty"`
	Success           *bool                      `json:"success,omitempty"`
	// 文档级镜像由 parseGenericPricingPayload 附加，不参与 typed view 的
	// JSON 序列化（json:"-"），只用于文档快照与变更检测（方案 §7.4/§7.6）。
	DocumentRawCanonical common.RawMessage            `json:"-"`
	DocumentFingerprint  string                       `json:"-"`
	RowRawCanonical      map[string]common.RawMessage `json:"-"`
	// DocumentKeyFingerprint 是该文档由哪一把密钥抓取的不可逆摘要，
	// 用于文档快照按密钥隔离；明文密钥永不进入 payload 或快照。
	DocumentKeyFingerprint string `json:"-"`
}

// genericQuotaPerUnit resolves the ratio basis: the entry wins, then the
// document. Zero means unknown and forbids ratio-to-USD conversion.
func genericQuotaPerUnit(entry GenericPricingEntry, payload *GenericPricingPayload) float64 {
	if entry.QuotaPerUnit != nil && *entry.QuotaPerUnit > 0 {
		return *entry.QuotaPerUnit
	}
	if payload != nil && payload.QuotaPerUnit != nil && *payload.QuotaPerUnit > 0 {
		return *payload.QuotaPerUnit
	}
	return 0
}

// GenericUpstreamBillingGroupKey stores the selected upstream billing group per
// channel ({"<channel id>": "<group>"}). The group determines which upstream
// quote the key can call and therefore the channel price before Uter markup.
const GenericUpstreamBillingGroupKey = model.GenericUpstreamBillingGroupsKey

// GetGenericUpstreamBillingGroup returns the selected upstream group, or "".
// The persisted option is authoritative when present. Legacy type-64 channels
// created before that option was written carry no entry; their key still
// belongs to a saved Uter-API credential slot, whose group is the same
// upstream billing group. Falling back to that slot keeps "run now", scheduled
// sync and authorized model discovery working for those channels without ever
// inventing a group from the downstream Channel.Group.
func GetGenericUpstreamBillingGroup(channelID int) string {
	if channelID <= 0 {
		return ""
	}
	raw := strings.TrimSpace(common.GetOption(GenericUpstreamBillingGroupKey))
	if raw != "" {
		groups := map[string]string{}
		if err := common.UnmarshalJsonStr(raw, &groups); err == nil {
			if group := strings.TrimSpace(groups[fmt.Sprintf("%d", channelID)]); group != "" {
				return group
			}
		}
	}
	// UterRoute (65) has no subscription credential slot. Its upstream billing
	// group is selected in the channel UI and stored under its own option key.
	// Falling back to it keeps the legacy shared-engine group gate working for
	// pre-brand channels; type 65 dispatches through its dedicated writer.
	if group := genericUpstreamBillingGroupFromUterRoute(channelID); group != "" {
		return group
	}
	return genericUpstreamBillingGroupFromCredentialSlot(channelID)
}

// genericUpstreamBillingGroupFromUterRoute resolves the group for a UterRoute
// channel from its dedicated discount-group option. Non-UterRoute channels are
// ignored so this fallback can never borrow another channel's group.
func genericUpstreamBillingGroupFromUterRoute(channelID int) string {
	channel, err := model.GetChannelByIDForPricing(channelID, true)
	if err != nil || channel == nil || channel.Type != constant.ChannelTypeUterRoute {
		return ""
	}
	// A persisted discount group is authoritative. When none was ever saved,
	// fall back to the channel's own group: legacy UterRoute channels selected
	// the upstream settlement group there before the dedicated option existed.
	raw := strings.TrimSpace(common.GetOption(UterRouteDiscountGroupOptionKey))
	if raw != "" {
		groups := map[string]string{}
		if err := common.UnmarshalJsonStr(raw, &groups); err == nil {
			if group := strings.TrimSpace(groups[fmt.Sprintf("%d", channelID)]); group != "" {
				return group
			}
		}
	}
	return strings.TrimSpace(channel.Group)
}

// genericUpstreamBillingGroupFromCredentialSlot resolves the upstream billing
// group from the authoritative System Settings credential slots for a legacy
// channel whose derived option entry is missing. It only covers Uter-API
// channels, matches enabled keys exactly, and fails closed on ambiguity so a
// key overlap can never authorize the wrong group's prices.
func genericUpstreamBillingGroupFromCredentialSlot(channelID int) string {
	channel, err := model.GetChannelByIDForPricing(channelID, true)
	if err != nil || channel == nil || !isUterAPIPricingChannel(channel) {
		return ""
	}
	keys := enabledUterAPIKeys(channel)
	if len(keys) == 0 {
		return ""
	}
	credentials := UterAPIFamilyChannelProviderCredentials(channel.Type)
	if len(credentials.Slots) == 0 {
		return ""
	}
	resolved := ""
	for _, slot := range credentials.Slots {
		group := strings.TrimSpace(slot.Group)
		if group == "" {
			continue
		}
		for _, slotKey := range slot.Keys {
			for _, key := range keys {
				if key != slotKey {
					continue
				}
				if resolved != "" && resolved != group {
					return ""
				}
				resolved = group
			}
		}
	}
	return resolved
}

// The group map is one shared JSON option. Concurrent channel syncs must not
// interleave their read-modify-write cycles or one channel's group is lost.
var genericUpstreamBillingGroupMu sync.Mutex

// GenericUpstreamBillingGroupOptionValue builds the group option value for one
// channel WITHOUT writing it, so a sync can commit the group together with the
// price rows and identity in one transaction. An empty group clears the entry.
func GenericUpstreamBillingGroupOptionValue(channelID int, group string) (string, error) {
	if channelID <= 0 {
		return "", errors.New("channel id is required")
	}
	genericUpstreamBillingGroupMu.Lock()
	defer genericUpstreamBillingGroupMu.Unlock()
	groups := map[string]string{}
	raw := strings.TrimSpace(common.GetOption(GenericUpstreamBillingGroupKey))
	if raw != "" {
		_ = common.UnmarshalJsonStr(raw, &groups)
	}
	group = strings.TrimSpace(group)
	if group == "" {
		delete(groups, fmt.Sprintf("%d", channelID))
	} else {
		groups[fmt.Sprintf("%d", channelID)] = group
	}
	encoded, err := common.Marshal(groups)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// SetGenericUpstreamBillingGroup stores or clears the upstream group.
func SetGenericUpstreamBillingGroup(channelID int, group string) error {
	if channelID <= 0 {
		return errors.New("channel id is required")
	}
	genericUpstreamBillingGroupMu.Lock()
	defer genericUpstreamBillingGroupMu.Unlock()
	groups := map[string]string{}
	raw := strings.TrimSpace(common.GetOption(GenericUpstreamBillingGroupKey))
	if raw != "" {
		_ = common.UnmarshalJsonStr(raw, &groups)
	}
	group = strings.TrimSpace(group)
	if group == "" {
		delete(groups, fmt.Sprintf("%d", channelID))
	} else {
		groups[fmt.Sprintf("%d", channelID)] = group
	}
	encoded, err := common.Marshal(groups)
	if err != nil {
		return err
	}
	return model.UpdateOption(GenericUpstreamBillingGroupKey, string(encoded))
}

// upstreamModelFamily 从 upstream 分组名或渠道展示名推断该渠道服务的模型族。
// Claude 档位渠道（Claude-Basic/Pro/Max/Ultra）只能看到 claude-* 模型，
// GPT/Codex 档位渠道只能看到 gpt-* 模型。返回空表示无法判断，不做过滤。
func upstreamModelFamily(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch {
	case strings.HasPrefix(lower, "claude"):
		return "claude"
	case strings.HasPrefix(lower, "codex"), strings.HasPrefix(lower, "gpt"):
		return "gpt"
	default:
		return ""
	}
}

// FilterModelNamesByUpstreamGroup keeps only the model family an upstream
// group can serve: Claude groups see Claude models, Codex/GPT groups see GPT
// models. Groups outside those families, and answers that match nothing, keep
// every name so an upstream rename cannot silently empty a channel.
func FilterModelNamesByUpstreamGroup(group string, models []string) []string {
	family := upstreamModelFamily(group)
	if family == "" {
		return models
	}
	return filterModelNamesByFamily(family, models)
}

// FilterModelNamesByChannelName applies the same family guard using the
// channel's display name. Tiered channels such as Claude-Pro / GPT-Max are
// bound to the `default` group, so the group-based guard alone cannot stop an
// account-wide /v1/models answer (or the built-in catalog fallback) from
// polluting one family's channel with the other family's models.
func FilterModelNamesByChannelName(channelName string, models []string) []string {
	family := upstreamModelFamily(channelName)
	if family == "" {
		return models
	}
	return filterModelNamesByFamily(family, models)
}

func filterModelNamesByFamily(family string, models []string) []string {
	kept := make([]string, 0, len(models))
	for _, name := range models {
		if strings.Contains(strings.ToLower(name), family) {
			kept = append(kept, name)
		}
	}
	// 上游改名/族内无匹配时保留原列表，避免误把渠道清空。
	if len(kept) == 0 {
		return models
	}
	return kept
}

// FetchGenericUpstreamPricing reads a New API compatible /api/pricing document.
// It tries each channel key so one exhausted key does not block the sync.
func FetchGenericUpstreamPricing(ctx context.Context, baseURL string, keys []string) (*GenericPricingPayload, error) {
	endpoint, err := genericPricingEndpoint(baseURL)
	if err != nil {
		return nil, err
	}
	client := newUpstreamHTTPClient(20 * time.Second)
	var lastErr error
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		requestCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
		if err != nil {
			cancel()
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Accept", "application/json")
		res, err := client.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		status := res.StatusCode
		body, readErr := io.ReadAll(io.LimitReader(res.Body, 8<<20))
		res.Body.Close()
		cancel()
		if status < http.StatusOK || status >= http.StatusMultipleChoices {
			lastErr = fmt.Errorf("upstream returned status %d", status)
			continue
		}
		if readErr != nil {
			lastErr = readErr
			continue
		}
		// xxapi 抓取入口统一走规范化读取器（方案 §7.3），禁止裸解码旁路。
		parsed, err := parseGenericPricingPayload(body)
		if err != nil {
			lastErr = errors.New("upstream pricing payload is not valid JSON")
			continue
		}
		if err := attachGenericDocumentMirror(parsed.Payload, parsed); err != nil {
			lastErr = err
			continue
		}
		parsed.Payload.DocumentKeyFingerprint = uterAPIKeyFingerprint(key)
		return parsed.Payload, nil
	}
	if lastErr == nil {
		lastErr = errors.New("channel has no usable API key")
	}
	return nil, lastErr
}

func genericPricingEndpoint(baseURL string) (string, error) {
	base := strings.TrimSpace(baseURL)
	if base == "" {
		return "", errors.New("channel base URL is required")
	}
	base = strings.TrimRight(base, "/")
	base = strings.TrimSuffix(base, "/v1")
	if !strings.Contains(base, "://") {
		base = "https://" + base
	}
	parsed, err := url.Parse(base + "/api/pricing")
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", errors.New("invalid channel base URL")
	}
	if _, err := validateUpstreamEndpoint(parsed.String()); err != nil {
		return "", err
	}
	return parsed.String(), nil
}

// GenericChannelPricingRecords converts upstream entries into official-price
// rows for the channel-creation path. A first-time channel derives a default
// sale price from an executable upstream expression; every later sync must use
// GenericOfficialPricingRecords so it never rewrites a sale price.
func GenericChannelPricingRecords(
	channelID int,
	channelModels []string,
	entries []GenericPricingEntry,
	now time.Time,
	providerID ...string,
) []model.ChannelOfficialPricingRecord {
	return genericChannelPricingRecords(channelID, channelModels, entries, now, 0, true, resolveGenericProviderID(providerID))
}

// genericPricingRecordSource keeps audit labels tied to the provider that
// actually published the quote. Dedicated providers may share this pure
// expression parser, but their rows must never be labelled as the generic
// "newapi" catalogue source.
func genericPricingRecordSource(providerID string) string {
	providerID = strings.TrimSpace(providerID)
	if providerID == "" || providerID == "newapi" {
		return "newapi:/api/pricing"
	}
	return providerID + ":/api/pricing"
}

// officialReferencePricingSource marks official tiers copied from the same
// P0/P1/P2 reference chain used by the pricing page. It is deliberately not a
// first-hand vendor URL: the row keeps the upstream expression and channel
// quote for audit while the official side stays attributable to the gated
// reference collector.
const officialReferencePricingSource = "uter-official-reference"

// authoritativeOfficialReferences returns the cached official-price layers in
// their documented priority: vendor pages first, then Models.dev / LiteLLM.
// Dimensions are never mixed across sources; mergeOfficialReferences keeps one
// complete source per model.
//
// AUTO PRICING ONLY: this is consumed by initial-price generation and the batch
// pricing kernel, so it must be FRESH-only. STALE last-known-good is allowed on
// the DISPLAY path (Cached*OfficialReference) but must never become an input to
// a sale price. Uses cache.snapshot(), which returns a source only while it is
// inside the freshness TTL.
func authoritativeOfficialReferences() map[string]map[string]float64 {
	return ResolveOfficialCatalog("", OfficialAuthoritative).Prices
}

// officialReferenceSnapshot 是官方参考链的价格与逐模型出处断言。出处回答
// 「这份金额的数值来自哪一份文档、该文档是不是模型厂商自有页面」，写入路径
// 据此决定价格身份（OFFICIAL_LIST 还是 OFFICIAL_RATIO）。
type officialReferenceSnapshot struct {
	prices map[string]map[string]float64
	refs   map[string]model.OfficialReferenceProvenance
}

// provenance 返回该模型的出处断言；缺失返回 nil（fail-closed，不猜测来源）。
// 必须与 authoritativeOfficialReference 走同一套 OfficialCatalogReferenceCandidates：
// 出处断言与价格是同一行的两个面，用两套键匹配会让日期/版本别名命中价格却
// 丢掉出处，静默把厂商一手价降级成未验证的倍率派生价。
func (s officialReferenceSnapshot) provenance(modelName string) *model.OfficialReferenceProvenance {
	for _, key := range OfficialCatalogReferenceCandidates(modelName) {
		if ref, ok := s.refs[key]; ok {
			copied := ref
			return &copied
		}
	}
	return nil
}

// authoritativeOfficialReferenceSnapshot 与 authoritativeOfficialReferences 共用
// 同一条 FRESH-only 链，额外带回逐模型出处断言。断言只在写入期随记录传递
// （ChannelOfficialPricingRecord.OfficialReference 是 json:"-"），落库 JSON 与
// 客户端都不能自我申报官方来源（缺陷 B 修复）。
func authoritativeOfficialReferenceSnapshot() officialReferenceSnapshot {
	catalog := ResolveOfficialCatalog("", OfficialAuthoritative)
	return officialReferenceSnapshot{
		prices: catalog.Prices,
		refs:   catalog.Provenance,
	}
}

// authoritativeFreshOfficialReferences merges only FRESH entries from the
// given sources. STALE/EXPIRED entries are skipped entirely so an auto-pricing
// run can never price a model from a stale supplier snapshot.
func authoritativeFreshOfficialReferences(sources []officialPricingSource, cache *officialReferenceCache) map[string]map[string]float64 {
	return FreshOfficialCatalogPricesForSources(sources, cache)
}

func authoritativeOfficialReference(modelName string, refs map[string]map[string]float64) (map[string]float64, bool) {
	// 与展示层 OfficialCatalog.Lookup 共用同一套候选规则（日期后缀、版本
	// 点/连字符、路径前缀）。写入期若只查规范化名与原始名两个键，上游的
	// deepseek-v4-1-flash-260910 就匹配不到厂商页的 deepseek-v4.1-flash，
	// 已存在的官网官方价被误判为「仅有上游表达式」，且批量定价基准同样
	// 取不到该行。名称匹配只有这一个实现。
	for _, key := range OfficialCatalogReferenceCandidates(modelName) {
		if entry, ok := refs[key]; ok && len(entry) > 0 {
			return entry, true
		}
	}
	return nil, false
}

// officialReferenceTier converts one gated reference entry into the same
// normalized tier shape used by the display layer. model_ratio is documented
// as USD-per-1M divided by two; completion/cache ratios are relative to input.
//
// 返回值 derived=true 表示金额来自倍率换算而不是厂商发布的绝对标价。
// 方案 §3.5/H1 要求这种换算价只能作为渠道报价或销售价基准，绝不能作为
// 官方价证据的 VERIFIED 候选，因此调用方必须据此写入倍率身份标记。
func officialReferenceTier(entry map[string]float64) (tier model.ChannelPricingTier, derived bool, ok bool) {
	if len(entry) == 0 {
		return model.ChannelPricingTier{}, false, false
	}
	if perSecond, ok := entry["official_price_per_second"]; ok && perSecond > 0 {
		value := model.MoneyFromFloat(perSecond)
		return model.ChannelPricingTier{RangeName: "Default", Unit: "per_second", PerUnitUSD: &value}, false, true
	}
	if modelPrice, ok := entry["model_price"]; ok && modelPrice > 0 {
		value := model.MoneyFromFloat(modelPrice)
		return model.ChannelPricingTier{RangeName: "Default", Unit: "per_call", PerUnitUSD: &value}, false, true
	}
	if perImage, ok := entry["official_price_per_image"]; ok && perImage > 0 {
		value := model.MoneyFromFloat(perImage)
		return model.ChannelPricingTier{RangeName: "Default", Unit: "per_image", PerUnitUSD: &value}, false, true
	}
	ratio, ok := entry["model_ratio"]
	if !ok || ratio <= 0 || math.IsInf(ratio, 0) || math.IsNaN(ratio) {
		return model.ChannelPricingTier{}, false, false
	}
	input := model.MoneyFromFloat(ratio * 2)
	tier = model.ChannelPricingTier{RangeName: "Default", Unit: "per_1m_token", InputPerMillionUSD: &input}
	if completion, ok := entry["completion_ratio"]; ok && completion > 0 {
		output := model.MoneyFromFloat(input.Float64() * completion)
		tier.OutputPerMillionUSD = &output
	}
	if cache, ok := entry["cache_ratio"]; ok && cache > 0 {
		cacheUSD := model.MoneyFromFloat(input.Float64() * cache)
		tier.CachePerMillionUSD = &cacheUSD
	}
	if createCache, ok := entry["create_cache_ratio"]; ok && createCache > 0 {
		createCacheUSD := model.MoneyFromFloat(input.Float64() * createCache)
		tier.CreateCachePerMillionUSD = &createCacheUSD
	}
	return tier, true, true
}

// officialReferenceAbsoluteTier 用采集期保留下来的厂商绝对标价还原官方档位。
//
// 缺陷 A 的正解：参考链过去只把 $3/$15 压成 model_ratio=1.5 落进倍率体系，
// 绝对金额随之丢失，行身份再也回不到 OFFICIAL_LIST。现在解析器同时保留
// official_price_*_per_1m 绝对键，本函数把它们还原成 tier，并写入
// RawComponents 留痕原始币种与金额（美元即厂商发布值，无 FX 换算，故不写
// fx_timestamp/effective_at——抓取时刻戳进指纹会造成同步抖动，见 1403 事故）。
//
// 只有出处断言为 VENDOR_PAGE 时调用：models.dev / LiteLLM 等第三方汇编即便
// 携带同样的绝对金额也不是一手厂商标价，必须继续走倍率派生身份（H1）。
func officialReferenceAbsoluteTier(entry map[string]float64) (model.ChannelPricingTier, bool) {
	tier := model.ChannelPricingTier{RangeName: "Default", Unit: "per_1m_token"}
	set := func(field string, priceType string, target **model.Money) {
		amount := entry[field]
		if !isFinitePositive(amount) {
			return
		}
		money := model.MoneyFromFloat(amount)
		*target = &money
		tier.RawComponents = append(tier.RawComponents, model.ChannelPricingRawComponent{
			Type: priceType, Name: "vendor list price",
			RawAmount: money, RawCurrency: "USD", RawUnit: "per_1m_token",
			SourceCurrency: "USD", NormalizedCurrency: "USD", NormalizedUSD: money,
			PriceSource: officialReferencePricingSource,
		})
	}
	set(officialInputPer1MField, "input_token", &tier.InputPerMillionUSD)
	set(officialOutputPer1MField, "output_token", &tier.OutputPerMillionUSD)
	set(officialCacheReadPer1MField, "input_token_cache_read", &tier.CachePerMillionUSD)
	set(officialCacheWritePer1MField, "cache_creation", &tier.CreateCachePerMillionUSD)
	set(officialCacheWrite1hPer1MField, "cache_creation_1h", &tier.CreateCache1hPerMillionUSD)
	if tier.InputPerMillionUSD == nil {
		return model.ChannelPricingTier{}, false
	}
	return tier, true
}

// applyAuthoritativeOfficialReference fills a missing official side from the
// gated reference chain. A row that already carries an official tier is never
// overwritten; a missing reference stays missing and fails closed.
//
// prov 是写入期出处断言（json:"-"，客户端与历史 JSON 都无法自我申报）：
// 断言成立且参考链带绝对标价时，该行是厂商一手列表价，身份写 OFFICIAL_LIST
// 并把来源页面落到 Source/SourceURL；断言缺失或来自第三方汇编时维持原有的
// 倍率派生身份，绝不晋升。
func applyAuthoritativeOfficialReference(view *model.ChannelOfficialPricing, modelName string, refs map[string]map[string]float64, prov *model.OfficialReferenceProvenance) bool {
	if view == nil || len(view.Tiers) > 0 || len(refs) == 0 {
		return false
	}
	entry, ok := authoritativeOfficialReference(modelName, refs)
	if !ok {
		return false
	}
	if prov.IsVendorPage() {
		if absolute, absOK := officialReferenceAbsoluteTier(entry); absOK {
			view.Tiers = []model.ChannelPricingTier{absolute}
			view.Unit = absolute.Unit
			view.PriceKind = "OFFICIAL_LIST"
			view.RatioBasis = nil
			// Source 保持采集器标签：批次内核、展示层与审计都以它为
			// 「参考链产出」的判据（见 officialBillingExpressionSourceEligible），
			// 换成厂商 URL 会让这些白名单静默失效。厂商页面落在
			// SourceURL，证据链的 SourceType/SourceURL 由出处断言给出，
			// authoritativeOfficialList 的 http(s) 判定读 Source.Reference。
			view.Source = officialReferencePricingSource
			view.SourceURL = prov.SourceURL
			view.Reference = prov
			return true
		}
	}
	tier, derived, ok := officialReferenceTier(entry)
	if !ok {
		return false
	}
	view.Tiers = []model.ChannelPricingTier{tier}
	view.Unit = tier.Unit
	view.Source = officialReferencePricingSource
	view.Reference = prov
	if derived {
		// §3.5/H1：倍率换算价不是厂商绝对标价。必须写入倍率身份与换算
		// 基准，使证据链把它判为渠道报价（UNVERIFIED），而不是因为
		// PriceKind 为空被当成 OFFICIAL_LIST 晋升为已验证官方价。
		view.PriceKind = "OFFICIAL_RATIO"
		rawRatio := entry["model_ratio"]
		view.RatioBasis = &model.ChannelRatioBasis{
			RawRatio:           rawRatio,
			RawCompletionRatio: entry["completion_ratio"],
			BasisUSDPerMillion: model.MoneyFromFloat(2),
			Formula:            "usd_per_1m = model_ratio * 2",
			FormulaVersion:     "model_ratio_x2_v1",
			ResultInputUSD:     *tier.InputPerMillionUSD,
		}
		if tier.OutputPerMillionUSD != nil {
			view.RatioBasis.ResultOutputUSD = *tier.OutputPerMillionUSD
		}
	} else {
		// 直接发布的按次/按张/按秒金额属于绝对价，保留空 PriceKind 让既有
		// 严格 cross-check 规则继续生效。
		view.PriceKind = ""
		view.RatioBasis = nil
	}
	return true
}

// officialReferenceExpression mirrors a gated official token tier as an
// executable billing expression. It is used only for the initial sale price
// of a newly created channel; scheduled pricing still comes from the saved
// operator rule.
func officialReferenceExpression(view model.ChannelOfficialPricing, updatedAt int64, providerID string) string {
	if len(view.Tiers) != 1 {
		return ""
	}
	tier := view.Tiers[0]
	if tier.InputPerMillionUSD == nil || !tier.InputPerMillionUSD.Decimal().IsPositive() {
		return ""
	}
	parts := make([]string, 0, 4)
	add := func(name string, amount *model.Money) {
		if amount == nil || !amount.Decimal().IsPositive() {
			return
		}
		parts = append(parts, name+" * "+strconv.FormatFloat(amount.Float64(), 'f', -1, 64))
	}
	add("p", tier.InputPerMillionUSD)
	add("cr", tier.CachePerMillionUSD)
	add("cc", tier.CreateCachePerMillionUSD)
	add("c", tier.OutputPerMillionUSD)
	if len(parts) == 0 {
		return ""
	}
	internal := model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: `tier("base", ` + strings.Join(parts, " + ") + `)`,
		Source:      officialReferencePricingSource + "#expression",
		UpdatedAt:   updatedAt,
	}
	_ = providerID
	encoded, err := common.Marshal(internal)
	if err != nil {
		return ""
	}
	return string(encoded)
}

// scaledOfficialReferenceTier applies a channel discount to the gated official
// tier. Upstream expression text is never used here: a gateway can publish an
// alias's price under the wrong model name, while the reference tier is bound
// to the requested model identity.
func scaledOfficialReferenceTier(tier model.ChannelPricingTier, ratio float64) model.ChannelPricingTier {
	scaleMoney := func(in *model.Money) *model.Money {
		if in == nil {
			return nil
		}
		scaled := model.MoneyFromFloat(in.Float64() * ratio)
		return &scaled
	}
	return model.ChannelPricingTier{
		RangeName:                             tier.RangeName,
		TimeBand:                              tier.TimeBand,
		MinInputTokens:                        tier.MinInputTokens,
		MaxInputTokens:                        tier.MaxInputTokens,
		Unit:                                  tier.Unit,
		InputPerMillionUSD:                    scaleMoney(tier.InputPerMillionUSD),
		OutputPerMillionUSD:                   scaleMoney(tier.OutputPerMillionUSD),
		CachePerMillionUSD:                    scaleMoney(tier.CachePerMillionUSD),
		CreateCachePerMillionUSD:              scaleMoney(tier.CreateCachePerMillionUSD),
		CreateCache1hPerMillionUSD:            scaleMoney(tier.CreateCache1hPerMillionUSD),
		CreateCache12hPerMillionUSD:           scaleMoney(tier.CreateCache12hPerMillionUSD),
		ImageInputPerMillionUSD:               scaleMoney(tier.ImageInputPerMillionUSD),
		ImageOutputPerMillionUSD:              scaleMoney(tier.ImageOutputPerMillionUSD),
		ImageCachePerMillionUSD:               scaleMoney(tier.ImageCachePerMillionUSD),
		ThinkingInputPerMillionUSD:            scaleMoney(tier.ThinkingInputPerMillionUSD),
		ThinkingOutputPerMillionUSD:           scaleMoney(tier.ThinkingOutputPerMillionUSD),
		ThinkingCachePerMillionUSD:            scaleMoney(tier.ThinkingCachePerMillionUSD),
		ThinkingCreateCachePerMillionUSD:      scaleMoney(tier.ThinkingCreateCachePerMillionUSD),
		ThinkingImageInputPerMillionUSD:       scaleMoney(tier.ThinkingImageInputPerMillionUSD),
		MultiInputOutputPerMillionUSD:         scaleMoney(tier.MultiInputOutputPerMillionUSD),
		ThinkingMultiInputOutputPerMillionUSD: scaleMoney(tier.ThinkingMultiInputOutputPerMillionUSD),
		AudioInputPerMillionUSD:               scaleMoney(tier.AudioInputPerMillionUSD),
		AudioOutputPerMillionUSD:              scaleMoney(tier.AudioOutputPerMillionUSD),
		PerUnitUSD:                            scaleMoney(tier.PerUnitUSD),
		RawPriceTypes:                         append([]string(nil), tier.RawPriceTypes...),
		RawComponents:                         append([]model.ChannelPricingRawComponent(nil), tier.RawComponents...),
	}
}

// GenericChannelPricingRecordsWithMapping is the redirect-aware form used by
// Uter-API. After a batch redirect the channel's model list holds request names
// (aliases) while the upstream catalogue still publishes raw model names.
// Matching the two directly drops every redirected model, leaving no channel
// price row and reporting the channel as un-billable. Resolve each requested
// name through model_mapping to look up the catalogue entry, then key the
// stored row by the request name the channel actually serves — that is the
// identity relay bills against. This mirrors Uter Route's
// UterRouteChannelPricingRecordsWithMapping.
func GenericChannelPricingRecordsWithMapping(
	channelID int,
	channelModels []string,
	entries []GenericPricingEntry,
	now time.Time,
	quotaPerUnit float64,
	deriveSalePrice bool,
	providerID string,
	modelMapping string,
) []model.ChannelOfficialPricingRecord {
	var mapping map[string]string
	if strings.TrimSpace(modelMapping) != "" {
		if err := common.UnmarshalJsonStr(modelMapping, &mapping); err != nil {
			// A malformed mapping must not suppress the rest of the catalogue;
			// fall back to direct name matching, as the relay does.
			mapping = nil
		}
	}

	// raw upstream name -> request names this channel exposes for it.
	requestNamesByUpstream := make(map[string][]string, len(channelModels))
	seenRequest := make(map[string]bool, len(channelModels))
	for _, name := range channelModels {
		name = strings.TrimSpace(name)
		if name == "" || seenRequest[name] {
			continue
		}
		seenRequest[name] = true
		upstream, cyclic := followUterRouteModelMapping(mapping, name)
		if cyclic || upstream == "" {
			upstream = name
		}
		requestNamesByUpstream[upstream] = append(requestNamesByUpstream[upstream], name)
	}

	records := make([]model.ChannelOfficialPricingRecord, 0, len(entries))
	officialRefs := authoritativeOfficialReferenceSnapshot()
	for _, entry := range entries {
		upstreamName := strings.TrimSpace(entry.ModelName)
		if upstreamName == "" {
			continue
		}
		servedNames := requestNamesByUpstream[upstreamName]
		if len(channelModels) > 0 && len(servedNames) == 0 {
			continue
		}
		if len(servedNames) == 0 {
			servedNames = []string{upstreamName}
		}
		for _, servedName := range servedNames {
			quota := quotaPerUnit
			if entry.QuotaPerUnit != nil && *entry.QuotaPerUnit > 0 {
				quota = *entry.QuotaPerUnit
			}
			official, needsReview, reasons := genericOfficialPricing(entry, now.Unix(), quota)
			rewriteGatewayOfficialPriceForProvider(&official, providerID)
			// ②渠道原价（billing_expr 首档系数原值）必须在这里写入。创建前的
			// 价格预览走 genericChannelPricingRecords，那里一直有这一行；保存与
			// 定时同步走本函数，历史实现漏了它，于是同一个模型在预览里有②③、
			// 落库后 card_original_price / channel_original_price 全空，
			// 「渠道原价」基准取不到、批量定价全部 RULE_BASE_PRICE_MISSING
			// 被跳过。两条路径必须由同一个写入点产生②，否则就是两套价格来源。
			setBrandedCardOriginalPrice(&official, entry.BillingExpr, providerID)
			// 行级规范化原文同时写入 official_pricing（entry.RawUpstream）与
			// normalized_pricing（official.RawUpstream），两份 JSON 都携带，
			// 避免只在一个副本里保真（方案 §7.5）。
			official.RawUpstream = entry.RawUpstream
			var attested *model.OfficialReferenceProvenance
			// 出处断言只在参考链真正落进这一行时才随记录传递：上游自带的
			// 官方侧不能借同名的厂商页出处「还魂」成已验证官方价（缺陷 B）。
			prov := officialRefs.provenance(servedName)
			officialReferenceApplied := applyAuthoritativeOfficialReference(&official, servedName, officialRefs.prices, prov)
			if officialReferenceApplied && prov.IsVendorPage() {
				attested = prov
			}
			if !officialReferenceApplied {
				official.Source = genericPricingRecordSource(providerID)
			}
			raw, err := common.Marshal(entry)
			if err != nil {
				continue
			}
			normalized, err := common.Marshal(official)
			if err != nil {
				continue
			}
			_ = needsReview
			_ = reasons
			internal := ""
			if deriveSalePrice {
				if officialReferenceApplied {
					internal = officialReferenceExpression(official, now.Unix(), providerID)
				}
				if internal == "" {
					internal = genericExpressionInternalPricing(entry, now.Unix(), providerID)
				}
			}
			record := model.ChannelOfficialPricingRecord{
				ChannelId: channelID, Provider: providerID,
				ModelName: servedName, Currency: official.Currency,
				OfficialPricing: string(raw), NormalizedPricing: string(normalized),
				InternalPricing: internal, OfficialReference: attested,
				Source: genericPricingRecordSource(providerID), FetchedAt: now.Unix(),
			}
			if attested.IsVendorPage() {
				record.SourceURL = attested.SourceURL
			}
			records = append(records, record)
		}
	}
	return records
}

// GenericOfficialPricingRecords builds sync rows: official data and the channel
// quote only. Automatic updates must never re-derive or overwrite a sale price.
func GenericOfficialPricingRecords(
	channelID int,
	channelModels []string,
	entries []GenericPricingEntry,
	now time.Time,
	quotaPerUnit float64,
	providerID ...string,
) []model.ChannelOfficialPricingRecord {
	return genericChannelPricingRecords(channelID, channelModels, entries, now, quotaPerUnit, false, resolveGenericProviderID(providerID))
}

// GenericChannelPricingRecordsWithQuota also applies a document-level
// quota_per_unit when an entry does not carry its own basis. It keeps the
// creation-time default sale price and must not be used by scheduled syncs.
func GenericChannelPricingRecordsWithQuota(
	channelID int,
	channelModels []string,
	entries []GenericPricingEntry,
	now time.Time,
	quotaPerUnit float64,
	providerID ...string,
) []model.ChannelOfficialPricingRecord {
	return genericChannelPricingRecords(channelID, channelModels, entries, now, quotaPerUnit, true, resolveGenericProviderID(providerID))
}

// resolveGenericProviderID keeps the historical default for true generic New
// API channels while letting a dedicated adapter declare its real provider ID.
func resolveGenericProviderID(ids []string) string {
	if len(ids) > 0 {
		if provider := strings.TrimSpace(ids[0]); provider != "" {
			return provider
		}
	}
	return "newapi-compatible"
}

func genericChannelPricingRecords(
	channelID int,
	channelModels []string,
	entries []GenericPricingEntry,
	now time.Time,
	quotaPerUnit float64,
	deriveSalePrice bool,
	providerID string,
) []model.ChannelOfficialPricingRecord {
	wanted := make(map[string]bool, len(channelModels))
	for _, name := range channelModels {
		name = strings.TrimSpace(name)
		if name != "" {
			wanted[name] = true
		}
	}
	records := make([]model.ChannelOfficialPricingRecord, 0, len(entries))
	for _, entry := range entries {
		name := strings.TrimSpace(entry.ModelName)
		if name == "" || (len(wanted) > 0 && !wanted[name]) {
			continue
		}
		quota := quotaPerUnit
		if entry.QuotaPerUnit != nil && *entry.QuotaPerUnit > 0 {
			quota = *entry.QuotaPerUnit
		}
		official, needsReview, reasons := genericOfficialPricing(entry, now.Unix(), quota)
		rewriteGatewayOfficialPriceForProvider(&official, providerID)
		setBrandedCardOriginalPrice(&official, entry.BillingExpr, providerID)
		// 行级规范化原文双份落库（方案 §7.5）。
		official.RawUpstream = entry.RawUpstream
		official.Source = genericPricingRecordSource(providerID)
		raw, err := common.Marshal(entry)
		if err != nil {
			continue
		}
		normalized, err := common.Marshal(official)
		if err != nil {
			continue
		}
		_ = needsReview
		_ = reasons
		records = append(records, model.ChannelOfficialPricingRecord{
			ChannelId: channelID, Provider: providerID,
			ModelName: name, Currency: official.Currency,
			OfficialPricing: string(raw), NormalizedPricing: string(normalized),
			InternalPricing: genericExpressionInternalPricing(entry, now.Unix(), providerID),
			Source:          genericPricingRecordSource(providerID), FetchedAt: now.Unix(),
		})
	}
	return records
}

// upstreamExpressionTier converts one executable upstream billing expression
// into the single price tier Uter can display. factor is the upstream group
// multiplier (1 for the official list price). An expression whose price shape
// is unknown returns ok=false so callers keep the price empty instead of
// inventing a flat approximation.
func upstreamExpressionTier(expr string, factor float64, rangeName string) (model.ChannelPricingTier, bool) {
	if factor <= 0 || strings.TrimSpace(expr) == "" {
		return model.ChannelPricingTier{}, false
	}
	if units, ok := uterRouteOfficialUnitPrices(expr); ok {
		tier := model.ChannelPricingTier{RangeName: rangeName, Unit: "per_1m_token"}
		input := units.Input * factor
		tier.InputPerMillionUSD = model.MoneyFromFloatPtr(&input)
		if units.OutputPresent {
			output := units.Output * factor
			tier.OutputPerMillionUSD = model.MoneyFromFloatPtr(&output)
		}
		if units.CachePresent {
			cache := units.Cache * factor
			tier.CachePerMillionUSD = model.MoneyFromFloatPtr(&cache)
		}
		if units.CreateCachePresent {
			createCache := units.CreateCache * factor
			tier.CreateCachePerMillionUSD = model.MoneyFromFloatPtr(&createCache)
		}
		// cc1h/cc12h/img/img_o/img_cr/ai/ao are first-hand upstream catalogue
		// dimensions exactly like p/c/cr/cc. They must travel on ②卡片原价 and
		// ④渠道销售价 too, otherwise the plaza card renders a full Uter price
		// next to an official price missing the 1h cache-write column.
		uterRouteApplyUnitPriceDimensionsToTierScaled(&tier, units, factor)
		return tier, true
	}
	if units, ok := uterRouteDurationUnitPrices(expr); ok {
		perSecond := units.Input * factor
		return model.ChannelPricingTier{
			RangeName: rangeName, Unit: "per_second", PerUnitUSD: model.MoneyFromFloatPtr(&perSecond),
		}, true
	}
	if perImage, ok := uterRoutePerImagePrice(expr); ok {
		amount := perImage * factor
		return model.ChannelPricingTier{
			RangeName: rangeName, Unit: "per_image", PerUnitUSD: model.MoneyFromFloatPtr(&amount),
		}, true
	}
	return model.ChannelPricingTier{}, false
}

// isBrandedUterSixPriceProvider marks channels that publish the full six-price
// contract. Legacy Uter-API channels (64) are explicitly excluded so existing
// rows stay byte-for-byte unchanged. Uter Route (65) publishes ②渠道原价 from
// its own billing_expr catalogue and ③优特原价 as an exact copy of ②, so it
// belongs here even though its ④渠道售价 comes from the discount-group engine.
func isBrandedUterSixPriceProvider(providerID string) bool {
	switch strings.TrimSpace(providerID) {
	case "uterclaude", "utergpt", "uterroute":
		return true
	default:
		return false
	}
}

// canWriteUterOfficialPrice marks providers that publish a first-hand
// billing_expr whose coefficients are the model's own official unit prices.
// It deliberately excludes the cost/FX chain: a provider may write ②渠道原价
// without being eligible for ⑤优特进价 = ④渠道售价 × 充值成本率.
// 优特-Router publishes the expression and its discount group, so it belongs
// here even though its channel price is derived by a separate engine.
func canWriteUterOfficialPrice(providerID string) bool {
	switch strings.TrimSpace(providerID) {
	case "uterclaude", "utergpt", "uterroute":
		return true
	default:
		return false
	}
}

// setBrandedCardOriginalPrice stores ②渠道原价 from the first billing_expr
// tier at factor 1. group_ratio / upstream discount is applied only to ④渠道销售价
// later, so this value stays the raw first-tier coefficient on every provider
// that publishes a first-hand expression.
func setBrandedCardOriginalPrice(official *model.ChannelOfficialPricing, expr, providerID string) {
	if official == nil || !canWriteUterOfficialPrice(providerID) {
		return
	}
	if tier, ok := upstreamExpressionTier(expr, 1, "card_original"); ok {
		official.CardOriginalPrice = &tier
	}
	// B1: preserve every tier's first-hand coefficient from the same upstream
	// expression. card_original_price above stays the single (last-tier) scalar
	// for legacy clients; CardOriginalTiers carries the full truth so the plaza
	// can render the original-price row tier-by-tier aligned with the sale row.
	// Every amount here is read verbatim from the expression — nothing derived.
	if tiers := cardOriginalTiersFromExpression(expr); len(tiers) > 0 {
		official.CardOriginalTiers = tiers
	}
}

// cardOriginalTiersFromExpression expands a multi-tier billing expression into
// the plaza's original-price tiers. It delegates to the single structured tier
// parser in pkg/billingexpr (design §7.3's one extraction entry) so multi-tier
// and first-tier display never drift. Every amount comes verbatim from the
// expression text — no cross-tier derivation. A tier with no positive primary
// amount is skipped. Fewer than two usable tiers returns nil so legacy clients
// keep the single-scalar path unchanged.
func cardOriginalTiersFromExpression(expr string) []model.PricingOfficialTier {
	return model.CardOriginalTiersFromExpression(expr)
}

// setChannelPriceFromExpression records the upstream quote after the billing
// group multiplier. The official tier stays untouched for audit.
func setChannelPriceFromExpression(official *model.ChannelOfficialPricing, expr string, factor float64) {
	if official == nil {
		return
	}
	if tier, ok := upstreamExpressionTier(expr, factor, "channel"); ok {
		official.ChannelPrice = &tier
	}
}

// genericExpressionInternalPricing mirrors an executable upstream expression
// as the channel's default sale price. Unsupported rules never become a flat
// approximation.
func genericExpressionInternalPricing(entry GenericPricingEntry, updatedAt int64, providerID ...string) string {
	expr := NormalizeUpstreamExpression(entry.BillingExpr)
	if !expr.Executable {
		return ""
	}
	internal := model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: expr.Raw,
		Source:      genericPricingRecordSource(resolveGenericProviderID(providerID)) + "#expression",
		UpdatedAt:   updatedAt,
	}
	encoded, err := common.Marshal(internal)
	if err != nil {
		return ""
	}
	return string(encoded)
}

// rewriteGatewayOfficialPriceForProvider applies the Uter-API price-identity
// rewrite to every provider that enters the shared Uter catalog engine.
// UterRoute (65) keeps its own provider label for billing identity, but it must
// not keep a second, divergent rule for clearing gateway-declared official
// tiers: providerID only controls identity, not price provenance semantics.
func rewriteGatewayOfficialPriceForProvider(view *model.ChannelOfficialPricing, providerID string) {
	if view == nil || len(view.Tiers) == 0 {
		return
	}
	providerID = strings.TrimSpace(providerID)
	switch providerID {
	case "uterapi", "uterclaude", "utergpt", "uterroute":
	default:
		return
	}
	if providerID == "uterroute" {
		switch view.PriceKind {
		case "OFFICIAL_ABSOLUTE", "OFFICIAL_RATIO", "CHANNEL_RATIO", "CHANNEL_QUOTE":
			if view.ChannelPrice == nil {
				// A gateway row without an already-resolved channel quote still
				// needs the Uter-API rewrite so its amount is not lost.
				rewriteGatewayOfficialPrice(view)
				return
			}
		}
		// UterRoute's parser has already scaled the selected group discount into
		// ChannelPrice/InternalPricing. Clear only the official side and keep
		// the provenance PriceKind intact.
		view.Tiers = nil
		return
	}
	rewriteGatewayOfficialPrice(view)
}

// rewriteGatewayOfficialPrice keeps gateway-published absolute prices on the
// channel side. Uter-owned catalogs explicitly declare that they do not publish
// vendor list prices, so promoting their official_price field into Tiers would
// invent an official reference and contaminate every downstream comparison view.
func rewriteGatewayOfficialPrice(view *model.ChannelOfficialPricing) {
	if view == nil || len(view.Tiers) == 0 {
		return
	}
	// Every amount parsed from a gateway's /api/pricing payload is an upstream
	// account quote, including fields named official_price/official_ratio and
	// model_ratio-derived tiers. Keep it on the channel side so the independent
	// vendor reference chain can populate Tiers without being blocked by a
	// non-vendor tier that merely happened to arrive first.
	switch view.PriceKind {
	case "OFFICIAL_ABSOLUTE", "OFFICIAL_RATIO", "CHANNEL_RATIO", "CHANNEL_QUOTE":
		tier := view.Tiers[0]
		view.PriceKind = "CHANNEL_QUOTE"
		view.ChannelPrice = &tier
		view.Tiers = nil
	}
}

func genericOfficialPricing(entry GenericPricingEntry, fetchedAt int64, quotaPerUnit float64) (model.ChannelOfficialPricing, bool, []string) {
	view := model.ChannelOfficialPricing{
		Currency: "USD", Source: "newapi:/api/pricing", FetchedAt: fetchedAt,
		FieldSemantics: genericPricingFieldSemantics(entry),
	}
	// 上游文档的显式别名声明只写入展示过滤事实；名称相同（大小写或provider
	// 前缀差异除外）不构成别名，避免把自身标成被替换。
	if target := model.ParseDeclaredServingModel(entry.Description); target != "" &&
		!strings.EqualFold(strings.TrimSpace(target), strings.TrimSpace(entry.ModelName)) {
		view.DeclaredServingModel = target
	}
	// 字段语义先于业务分支判定：未知字段不得被通用解析器悄悄当作价格。
	if !genericPricingFieldAllows("model_price", model.PriceKindClassUpstreamQuote) {
		view.NeedsReview = true
		view.PriceKind = "UNKNOWN"
		view.ReviewReasons = []string{"PROVIDER_FIELD_SEMANTIC_REJECTED:model_price"}
		return view, true, view.ReviewReasons
	}
	if entry.BillingMode != "" || strings.TrimSpace(entry.BillingExpr) != "" {
		expr := NormalizeUpstreamExpression(entry.BillingExpr)
		view.Unit = "expression"
		view.PriceKind = "BILLING_EXPRESSION"
		view.BillingMode = entry.BillingMode
		view.BillingExpr = expr.Raw
		view.ExpressionHash = expr.Hash
		view.ExpressionStatus = expr.Status
		view.ExpressionError = expr.Error
		if expr.Executable {
			// A New API compatible gateway publishes a CHANNEL quote, not the
			// model vendor's official list price. The expression is therefore
			// written only to ChannelPrice; Tiers (the official reference side)
			// stays empty so the display layer falls back to the cross-validated
			// official reference chain instead of promoting a discounted
			// upstream quote to an official price. Billing is unaffected: the
			// executable price for relay charge lives in InternalPricing, which
			// genericExpressionInternalPricing derives from the same expression.
			// A later group-ratio application still updates ChannelPrice only.
			if tier, ok := upstreamExpressionTier(expr.Raw, 1, "channel"); ok {
				view.ChannelPrice = &tier
			}
		}
		if !expr.Executable {
			view.NeedsReview = true
			view.ReviewReasons = []string{"UNSUPPORTED_UPSTREAM_EXPRESSION"}
			return view, true, view.ReviewReasons
		}
		return view, false, nil
	}
	if entry.QuotaType == 1 || entry.ModelPrice > 0 {
		view.Unit = "per_call"
		if entry.ModelPrice > 0 {
			// A generic gateway's ModelPrice is an upstream account quote.
			// Its separate OfficialPrice field is not proof of vendor identity:
			// only the independent official-reference collectors may populate
			// Tiers. Never let a gateway self-declare an official list price.
			price := entry.ModelPrice
			tier := model.ChannelPricingTier{
				RangeName: "channel", Unit: "per_call",
				PerUnitUSD: model.MoneyFromFloatPtr(&price),
			}
			view.PriceKind = "CHANNEL_QUOTE"
			view.ChannelPrice = &tier
			return view, false, nil
		}
		if entry.OfficialPrice != nil && *entry.OfficialPrice > 0 {
			view.PriceKind = "UNKNOWN"
			view.NeedsReview = true
			view.ReviewReasons = []string{"OFFICIAL_PRICE_REQUIRES_INDEPENDENT_PROVIDER_IDENTITY"}
			return view, true, view.ReviewReasons
		}
		view.PriceKind = "UNKNOWN"
		view.NeedsReview = true
		view.ReviewReasons = []string{"NO_USABLE_CHANNEL_PRICE"}
		return view, true, view.ReviewReasons
	}
	// A token model with only an absolute "official price" has no confirmed
	// unit (per token, per 1K or per 1M). Converting the number by assumption
	// would invent an official price, so it is reported for manual review.
	if entry.OfficialPrice != nil {
		if entry.ModelRatio > 0 || (entry.OfficialRatio != nil && *entry.OfficialRatio > 0) {
			view.Unit = "unknown"
			view.PriceKind = "UNKNOWN"
			view.NeedsReview = true
			view.ReviewReasons = []string{"OFFICIAL_PRICE_AND_RATIO_CONFLICT"}
			return view, true, view.ReviewReasons
		}
		view.Unit = "unknown"
		view.PriceKind = "UNKNOWN"
		view.NeedsReview = true
		view.ReviewReasons = []string{"OFFICIAL_PRICE_UNIT_UNKNOWN"}
		return view, true, view.ReviewReasons
	}
	if !genericPricingFieldAllows("model_ratio", model.PriceKindClassUpstreamQuote) ||
		(entry.OfficialRatio != nil && !genericPricingFieldAllows("official_ratio", model.PriceKindClassUpstreamQuote)) {
		view.NeedsReview = true
		view.Unit = "unknown"
		view.PriceKind = "UNKNOWN"
		view.ReviewReasons = append(view.ReviewReasons, "PROVIDER_FIELD_SEMANTIC_REJECTED:ratio")
		return view, true, view.ReviewReasons
	}
	ratio := entry.ModelRatio
	// OfficialRatio is still supplied by the gateway account document. Its
	// field name cannot turn an upstream quote into a vendor-published price.
	// It may select the upstream ratio basis, but the resulting amount remains
	// CHANNEL_RATIO and is stored only in ChannelPrice.
	if entry.OfficialRatio != nil && *entry.OfficialRatio > 0 {
		ratio = *entry.OfficialRatio
	}
	kind := "CHANNEL_RATIO"
	if ratio <= 0 {
		view.Unit = "unknown"
		view.PriceKind = "UNKNOWN"
		view.NeedsReview = true
		view.ReviewReasons = []string{"NO_USABLE_RATIO"}
		return view, true, view.ReviewReasons
	}
	if quotaPerUnit <= 0 {
		// Without the instance's quota basis a ratio is not a USD price. Keep
		// the ratio for audit and block automatic pricing.
		view.Unit = "ratio"
		view.PriceKind = "RATIO_ONLY"
		view.NeedsReview = true
		view.ReviewReasons = []string{"RATIO_BASIS_UNKNOWN"}
		view.RatioBasis = &model.ChannelRatioBasis{
			RawRatio:           ratio,
			RawCompletionRatio: entry.CompletionRatio,
			Formula:            "ratio only; quota_per_unit is required",
			FormulaVersion:     "newapi-quota-v1",
		}
		return view, true, view.ReviewReasons
	}
	// USD per 1M tokens = ratio * 1,000,000 / quota_per_unit.
	basisUSDPerMillion := 1_000_000 / quotaPerUnit
	input := ratio * basisUSDPerMillion
	tier := model.ChannelPricingTier{
		RangeName: "base", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
	}
	basis := &model.ChannelRatioBasis{
		RawRatio:           ratio,
		RawCompletionRatio: entry.CompletionRatio,
		BasisUSDPerMillion: model.MoneyFromFloat(basisUSDPerMillion),
		Formula:            "usd_per_1m = ratio * 1000000 / quota_per_unit",
		FormulaVersion:     "newapi-quota-v1",
		ResultInputUSD:     model.MoneyFromFloat(input),
	}
	view.PriceKind = kind
	view.RatioBasis = basis
	if entry.CompletionRatio > 0 {
		output := input * entry.CompletionRatio
		tier.OutputPerMillionUSD = model.MoneyFromFloatPtr(&output)
		basis.ResultOutputUSD = model.MoneyFromFloat(output)
	}
	if entry.CacheRatio > 0 {
		cache := input * entry.CacheRatio
		tier.CachePerMillionUSD = model.MoneyFromFloatPtr(&cache)
	}
	if entry.CreateCacheRatio > 0 {
		cacheWrite := input * entry.CreateCacheRatio
		tier.CreateCachePerMillionUSD = model.MoneyFromFloatPtr(&cacheWrite)
	}
	view.Unit = "per_1m_token"
	view.ChannelPrice = &tier
	view.Tiers = nil
	if tier.OutputPerMillionUSD == nil {
		view.NeedsReview = true
		view.ReviewReasons = []string{"OUTPUT_PRICE_MISSING"}
	}
	return view, view.NeedsReview, view.ReviewReasons
}

// isUterAPIPricingChannel reports whether a channel uses the Uter-API contract,
// either by its dedicated type or (for legacy channels) by its host.
//
// ISOLATION CONTRACT: the host fallback is ONLY for legacy channels that predate
// the dedicated types. A dedicated non-Uter-API type (UterRoute 65, Uter-Claude 66,
// Uter-GPT 67) must never be reclassified by a lookalike base URL — otherwise a
// Uter-Router channel pointed at the Uter-API host would silently inherit the
// subscription credential-slot fallback and auto-verification path.
func isUterAPIPricingChannel(channel *model.Channel) bool {
	if channel == nil {
		return false
	}
	switch channel.Type {
	case constant.ChannelTypeUterAPI, constant.ChannelTypeUterClaude, constant.ChannelTypeUterGPT:
		return true
	case constant.ChannelTypeUterRoute:
		return false
	}
	return IsUterAPIHost(channel.GetBaseURL())
}

// usesUterCatalogPricingEngine reports whether a channel must be priced by the
// shared Uter catalog sync engine. Uter Route (65) is NOT: it owns an isolated
// snapshot/version path (UterRouteUpstreamSyncTask /
// UterRouteChannelPricingRecordsWithMapping / CommitUterRoutePricingVersionWithIdentity)
// and must never be dispatched here. The remaining dedicated types keep their
// provider identity ("uterapi" / "uterclaude" / "utergpt") and recharge cost
// rate independent.
//
// ISOLATION CONTRACT: every channel owns one explicit case below. Do not
// collapse these cases into a shared "family || route" predicate — editing one
// channel's case must never change another channel's dispatch. The only
// cross-channel input is the legacy host fallback, which exists solely for
// channels created before the dedicated types were introduced. Dedicated type
// 65 returns false before that fallback so a lookalike Base URL cannot pull it
// back into the shared engine.
func usesUterCatalogPricingEngine(channel *model.Channel) bool {
	if channel == nil {
		return false
	}
	switch channel.Type {
	case constant.ChannelTypeUterRoute: // Uter-Router (优特-精选) — dedicated sync path
		return false
	case constant.ChannelTypeUterAPI: // Uter-API
		return true
	case constant.ChannelTypeUterClaude: // Uter-Claude
		return true
	case constant.ChannelTypeUterGPT: // Uter-GPT
		return true
	}
	return IsUterAPIHost(channel.GetBaseURL()) || IsUterRouteHost(channel.GetBaseURL())
}

// catalogProviderIDForChannel returns the provider identity a channel's price
// rows are persisted under. UterRoute stays "uterroute" so it keeps its own
// recharge cost rate and its billing-time identity matches the write side.
func catalogProviderIDForChannel(channel *model.Channel) string {
	if channel == nil {
		return "uterapi"
	}
	// The dedicated type wins over the host, exactly as it does in the invoice
	// and capability layers. A branded 65 channel must never inherit the
	// subscription provider's cost rate because of a stale Base URL.
	if channel.Type == constant.ChannelTypeUterRoute {
		return "uterroute"
	}
	if channel.Type == constant.ChannelTypeUterClaude {
		return "uterclaude"
	}
	if channel.Type == constant.ChannelTypeUterGPT {
		return "utergpt"
	}
	if channel.Type == constant.ChannelTypeUterAPI {
		return "uterapi"
	}
	// All four dedicated types returned above. The host fallback below can only
	// reach legacy channels with no dedicated type, so a branded 66/67 or a type
	// 65 channel can never inherit another channel's provider identity from a
	// lookalike Base URL.
	if IsUterRouteHost(channel.GetBaseURL()) {
		return "uterroute"
	}
	return "uterapi"
}

// resolveUterCatalogProviderID maps an optional explicit provider id to the
// identity rows are persisted under. The empty default is "uterapi" so every
// existing Uter-API call site keeps writing the same provider as before.
func resolveUterCatalogProviderID(providerID ...string) string {
	for _, value := range providerID {
		if id := strings.TrimSpace(value); id != "" {
			return id
		}
	}
	return "uterapi"
}

// UterRouteQuotaPerUnit is the UterRoute billing basis: 500000 quota = $1.
// DreamRouter's public /api/pricing publishes ratios but no quota_per_unit,
// so the shared engine needs this default to convert ratios into USD instead
// of parking every model as RATIO_ONLY / needs_review.
const UterRouteQuotaPerUnit = float64(500000)

// uterCatalogQuotaPerUnitForProvider injects the provider-specific quota basis
// only when the upstream document does not publish one. A positive value from
// the payload is always authoritative.
func uterCatalogQuotaPerUnitForProvider(provider string, quota float64) float64 {
	if quota > 0 {
		return quota
	}
	if strings.TrimSpace(provider) == "uterroute" {
		return UterRouteQuotaPerUnit
	}
	return 0
}

// SyncGenericChannelPricing is the scheduled refresh path. It writes only
// official/channel quotes; the sale price is computed afterwards by the
// operator's saved pricing rule, never by the fetch kernel.
func SyncGenericChannelPricing(ctx context.Context, channel *model.Channel) (int, error) {
	written, _, err := syncGenericChannelPricingWithModels(ctx, channel, false)
	return written, err
}

// SyncGenericChannelPricingWithModels is the creation/edit path. It also
// returns catalogue ids so a channel with no model list yet can import them,
// and it may derive the initial sale price from the fetched document.
func SyncGenericChannelPricingWithModels(ctx context.Context, channel *model.Channel) (int, []string, error) {
	return syncGenericChannelPricingWithModels(ctx, channel, true)
}

func syncGenericChannelPricingWithModels(ctx context.Context, channel *model.Channel, deriveSalePrice bool) (int, []string, error) {
	if channel == nil {
		return 0, nil, errors.New("channel is required")
	}
	// Uter Route (65) owns an isolated snapshot/version sync path. It is
	// Uter-owned, so the generic-vs-custom guard below lets it through; refuse
	// it here explicitly so no caller can write a second, contradictory
	// newapi-compatible row through the shared engine. The dedicated writer is
	// RunUterRouteUpstreamSyncForChannel / UterRouteUpstreamSyncTask.
	if channel.Type == constant.ChannelTypeUterRoute {
		return 0, nil, errors.New("Uter Route channel requires its dedicated snapshot/version price sync")
	}
	// Bailian is a dedicated pricing catalogue even though it historically
	// reuses the Ali channel type. Never let the generic New API /api/pricing
	// path write a second, contradictory row for it.
	if IsCustomPricingChannel(channel.Type, channel.GetBaseURL()) &&
		!IsUterOwnedPricingChannel(channel.Type, channel.GetBaseURL()) {
		return 0, nil, errors.New("custom pricing channel requires its dedicated price sync")
	}
	// Uter-API is an Uter-owned contract: its prices come only from the
	// authenticated per-key document with the key's billing group applied.
	// Dispatch to the dedicated sync before taking this function's lock
	// (SyncUterAPIChannelPricing takes the same lock itself). This prevents the
	// generic "newapi:/api/pricing" path from ever writing a second,
	// contradictory price row for an Uter-API channel.
	if usesUterCatalogPricingEngine(channel) {
		group := GetGenericUpstreamBillingGroup(channel.Id)
		if group == "" {
			return 0, nil, errors.New("Uter-API channel has no upstream billing group; refuse catalogue-price sync")
		}
		ctx, _ = WithUterAPIUpstreamCache(ctx)
		// Dispatch by exact channel type to each channel's compile-time-bound
		// writer. No runtime provider-id resolution: editing one channel's
		// identity cannot redirect another channel's write path.
		var written int
		var discovered []string
		var err error
		switch channel.Type {
		case constant.ChannelTypeUterClaude:
			written, discovered, _, _, err = RefreshUterClaudeChannelPricing(ctx, channel, group)
		case constant.ChannelTypeUterGPT:
			written, discovered, _, _, err = RefreshUterGPTChannelPricing(ctx, channel, group)
		default: // Uter-API (64) and legacy Uter-owned hosts
			written, discovered, _, _, err = RefreshUterAPIChannelPricing(ctx, channel, group)
		}
		if err != nil {
			AppendUterAPIObservabilityEvent(
				UterAPIEventSyncFailed, "error", channel.Id, group,
				err.Error(), time.Now().UTC(),
			)
			return written, discovered, err
		}
		// The refresh kernel no longer verifies by itself: this manual/generic
		// boundary owns the single verification after the price rows are saved.
		verifyResult, verifyErr := AutoVerifyChannelPricingWithContext(ctx, channel.Id)
		if verifyFailure := ChannelPricingVerificationFailure(verifyResult, verifyErr); verifyFailure != nil {
			AppendUterAPIObservabilityEvent(
				UterAPIEventCatalogVerifyFailed, "error", channel.Id, group,
				verifyFailure.Error(), time.Now().UTC(),
			)
			return written, discovered, verifyFailure
		}
		return written, discovered, nil
	}
	release, acquired, err := acquireChannelPricingSyncLock(channel.Id)
	if err != nil {
		return 0, nil, err
	}
	if !acquired {
		return 0, nil, ErrPricingSyncInProgress
	}
	defer release()
	// Capture the durable active version before any network fetch so a slow
	// sync cannot publish over a newer version committed while it waited.
	baseVersion, err := CaptureUterRoutePricingBase(channel.Id)
	if err != nil {
		return 0, nil, err
	}
	// UterRoute's dedicated snapshot/version writer is retired. All Uter-owned
	// channels are dispatched to the shared catalog engine above; anything that
	// reaches this point is a genuine generic New API document.
	entries, err := FetchGenericUpstreamPricing(ctx, channel.GetBaseURL(), channel.GetKeys())
	if err != nil {
		return 0, nil, err
	}
	if len(entries.Data) == 0 {
		return 0, nil, errors.New("upstream returned no pricing entries")
	}
	models := GenericModelNames(entries.Data)
	// The pricing document is account-wide, so it may list models the channel's
	// key cannot actually serve (uterapi group keys see a subset). Import the
	// catalogue only when the channel has no model list yet; an existing list
	// stays authoritative instead of being expanded by every price sync.
	if len(channel.GetModels()) == 0 {
		if _, addErr := AppendChannelModelNames(channel, models); addErr != nil {
			common.SysError(common.LogText("generic auto model add failed: channel_id=%d, error=%v", channel.Id, addErr))
		}
	}
	var records []model.ChannelOfficialPricingRecord
	if deriveSalePrice {
		records = GenericChannelPricingRecordsWithQuota(
			channel.Id, channel.GetModels(), entries.Data, time.Now().UTC(),
			genericQuotaPerUnit(GenericPricingEntry{}, entries),
		)
	} else {
		// Automatic syncs must not compute a sale price from the upstream
		// document. Only the operator's panel rule may do that after the
		// official/channel quotes have been persisted.
		records = GenericOfficialPricingRecords(
			channel.Id, channel.GetModels(), entries.Data, time.Now().UTC(),
			genericQuotaPerUnit(GenericPricingEntry{}, entries),
		)
	}
	if len(records) == 0 {
		return 0, models, errors.New("no pricing entries matched the channel models")
	}
	// A channel bound to an upstream group is billed at the document price times
	// that group's published ratio, exactly as the create path does. Without
	// this, a periodic sync would silently revert group channels to catalogue
	// prices.
	if group := GetGenericUpstreamBillingGroup(channel.Id); group != "" {
		if ratio := entries.GroupRatio[group]; ratio > 0 && ratio != 1 {
			for i := range records {
				applyGroupRatioToRecord(&records[i], group, ratio)
			}
		}
	}
	// Second verification before persisting: re-fetch the upstream document in
	// a fresh context and rebuild the same records, then compare the official
	// and channel prices row by row. A mismatched row is dropped so it can
	// never be turned into a sale price by the scheduled rule.
	verified := VerifyAndFilterPricingRecords(context.Background(), channel.Id, records,
		func(vctx context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			fresh, err := FetchGenericUpstreamPricing(vctx, channel.GetBaseURL(), channel.GetKeys())
			if err != nil {
				return nil, err
			}
			var freshRecords []model.ChannelOfficialPricingRecord
			if deriveSalePrice {
				freshRecords = GenericChannelPricingRecordsWithQuota(
					channel.Id, channel.GetModels(), fresh.Data, time.Now().UTC(),
					genericQuotaPerUnit(GenericPricingEntry{}, fresh),
				)
			} else {
				freshRecords = GenericOfficialPricingRecords(
					channel.Id, channel.GetModels(), fresh.Data, time.Now().UTC(),
					genericQuotaPerUnit(GenericPricingEntry{}, fresh),
				)
			}
			if group := GetGenericUpstreamBillingGroup(channel.Id); group != "" {
				if ratio := fresh.GroupRatio[group]; ratio > 0 && ratio != 1 {
					for i := range freshRecords {
						applyGroupRatioToRecord(&freshRecords[i], group, ratio)
					}
				}
			}
			return freshRecords, nil
		})
	if len(verified) == 0 && len(records) > 0 {
		return 0, models, errors.New("all generic price records failed second verification; nothing written")
	}
	// The procurement contract is derived from the same verified snapshot and
	// must enter the atomic version commit with the price rows, not after it.
	attachGenericGroupPurchaseCost(channel.Id, GetGenericUpstreamBillingGroup(channel.Id), entries, verified, channel.GetModelMapping(), 1)
	written, err := CommitAutomaticPricingVersion(
		channel.Id,
		"generic-upstream",
		"",
		baseVersion,
		verified,
		models,
		priceUpdateRunIDFromContext(ctx),
	)
	if err != nil {
		return written, models, err
	}
	// Model existence and price availability are separate: a callable model
	// without a public price stays in the catalogue and must not be disabled
	// just because it produced no price record.
	if len(models) > 0 {
		if _, _, _, lifecycleErr := model.ApplyChannelLifecycleSnapshot(
			channel.Id, models, time.Now().Unix(), model.ChannelModelMissingDisableThreshold,
		); lifecycleErr != nil {
			common.SysError(common.LogText("generic channel lifecycle update failed: channel_id=%d, error=%v", channel.Id, lifecycleErr))
		}
	}
	return written, models, nil
}

// GenericUpstreamSyncTask refreshes generic New API channels on their official
// price cadence. Uter Route and Bailian keep their provider-specific tasks.
func GenericUpstreamSyncTask() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		// Phase 6.3: do not discard the overall task error (see
		// reportUpstreamTaskFailure). Per-channel outcomes stay in
		// ChannelSyncState; this surfaces task-level failures.
		reportUpstreamTaskFailure("generic", runGenericUpstreamSync(context.Background(), false, 0))
	}
}

// 上游报价变更检测的主价来源。官方标价（Tiers）与渠道报价（ChannelPrice）
// 是两种身份，绝不能作为同一字段比较；official_list 仅用于历史快照标识，
// 新写入不再从 Tiers 构造主价。
const (
	genericPrimaryChannelQuote = "channel_quote"
	genericPrimaryOfficialList = "official_list"
)

// genericPrimaryPrice 只从上游渠道报价字段取主价，并回报来源身份。
// Tiers 是厂商官方标价，属于折扣分母，不是上游渠道报价；过去把它作为
// fallback 会让批量定价后的售价与官方标价进入同一 primary_price_usd 字段，
// 产生 20×/25× 假涨幅和错误 needs_review。
func genericPrimaryPrice(view model.ChannelOfficialPricing) (float64, bool, string) {
	if len(view.ChannelPriceTiers) > 0 {
		tier := view.ChannelPriceTiers[0]
		if tier.InputPerMillionUSD != nil {
			return tier.InputPerMillionUSD.Float64(), true, genericPrimaryChannelQuote
		}
		if tier.PerUnitUSD != nil {
			return tier.PerUnitUSD.Float64(), true, genericPrimaryChannelQuote
		}
	}
	if view.ChannelPrice != nil {
		if view.ChannelPrice.InputPerMillionUSD != nil {
			return view.ChannelPrice.InputPerMillionUSD.Float64(), true, genericPrimaryChannelQuote
		}
		if view.ChannelPrice.PerUnitUSD != nil {
			return view.ChannelPrice.PerUnitUSD.Float64(), true, genericPrimaryChannelQuote
		}
	}
	return 0, false, ""
}

func genericPrimaryPriceUSD(view model.ChannelOfficialPricing) (float64, bool) {
	price, ok, _ := genericPrimaryPrice(view)
	return price, ok
}

type genericPricePoint struct {
	price         float64
	hasPrice      bool
	primarySource string
	fingerprint   string
	version       string
}

func genericChannelPriceSnapshot(channelID int) map[string]genericPricePoint {
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return nil
	}
	out := make(map[string]genericPricePoint, len(rows))
	for _, row := range rows {
		var view model.ChannelOfficialPricing
		if common.UnmarshalJsonStr(row.NormalizedPricing, &view) != nil {
			continue
		}
		price, hasPrice, source := genericPrimaryPrice(view)
		out[row.ModelName] = genericPricePoint{
			price: price, hasPrice: hasPrice, primarySource: source,
			fingerprint: channelOfficialPriceFingerprintFull(view),
			version:     row.PricingVersion,
		}
	}
	return out
}

func genericPriceChanges(channelID int, before, after map[string]genericPricePoint, now time.Time) []UpstreamPriceChange {
	changes := make([]UpstreamPriceChange, 0)
	for name, newPoint := range after {
		oldPoint, ok := before[name]
		if !ok {
			// A newly published upstream quote is a price change too: in
			// follow-all mode it needs an initial Uter sale price from the saved
			// rule. The caller intersects this with the channel's actual served
			// model set, so unrelated catalogue models remain excluded.
			if !newPoint.hasPrice && newPoint.fingerprint == "" {
				continue
			}
			change := UpstreamPriceChange{
				ProviderID: "newapi-compatible", ModelID: name,
				Kind: "model_added", Field: "pricing_contract",
				NewText:        stableDigest(newPoint.fingerprint),
				PricingVersion: newPoint.version, DetectedAt: now,
			}
			if newPoint.hasPrice && newPoint.primarySource != "" {
				newValue := newPoint.price
				change.Field = "primary_price_usd"
				change.New = &newValue
			}
			changes = append(changes, change)
			continue
		}
		fingerprintChanged := oldPoint.fingerprint != "" && newPoint.fingerprint != "" &&
			oldPoint.fingerprint != newPoint.fingerprint
		primaryChanged := oldPoint.hasPrice != newPoint.hasPrice ||
			(oldPoint.hasPrice && newPoint.hasPrice && math.Abs(newPoint.price-oldPoint.price) >= 1e-12)
		if !fingerprintChanged && !primaryChanged {
			continue
		}
		change := UpstreamPriceChange{
			ProviderID: "newapi-compatible", ModelID: name,
			Kind: "price_changed", Field: "pricing_contract",
			OldText:        stableDigest(oldPoint.fingerprint),
			NewText:        stableDigest(newPoint.fingerprint),
			PricingVersion: newPoint.version, DetectedAt: now,
		}
		// 数值变化只允许在同源主价之间上报。官方标价与渠道报价、
		// 旧版无来源快照与新版渠道报价都只能记为契约变化，避免把
		// 不同身份的金额塞进同一个 primary_price_usd 触发假审批。
		samePrimarySource := oldPoint.primarySource != "" &&
			oldPoint.primarySource == newPoint.primarySource
		if samePrimarySource && oldPoint.hasPrice && newPoint.hasPrice &&
			math.Abs(newPoint.price-oldPoint.price) >= 1e-12 {
			oldValue, newValue := oldPoint.price, newPoint.price
			change.Field = "primary_price_usd"
			change.Old, change.New = &oldValue, &newValue
		}
		changes = append(changes, change)
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].ModelID < changes[j].ModelID })
	return changes
}

// changedGenericModelNamesForChannel intersects detected price changes with the
// model list the operator explicitly selected on the channel. An upstream
// document may contain many more models; none of them may appear in an
// automatic price update just because they were fetched.
func changedGenericModelNamesForChannel(changes []UpstreamPriceChange, served []string) []string {
	allowed := make(map[string]bool, len(served))
	for _, name := range served {
		if name = strings.TrimSpace(name); name != "" {
			allowed[name] = true
		}
	}
	seen := make(map[string]bool, len(changes))
	names := make([]string, 0, len(changes))
	for _, change := range changes {
		name := strings.TrimSpace(change.ModelID)
		if name == "" || !allowed[name] || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// shouldSkipGenericPricingSync is the single provider guard for the generic
// New API /api/pricing task. Dedicated Uter catalog channels and Uter-Bailian
// own their price writers; letting this task touch either family creates a
// second contradictory price path. Legacy Ali (17) stays on upstream new-api
// semantics even when its Base URL points at DashScope, because host fallback
// for Bailian classification is disabled.
func shouldSkipGenericPricingSync(channel *model.Channel) bool {
	if channel == nil {
		return true
	}
	return IsUterOwnedPricingChannel(channel.Type, channel.GetBaseURL()) ||
		IsBailianChannelContext(channel.Type, channel.GetBaseURL())
}

func runGenericUpstreamSync(ctx context.Context, force bool, channelID int) error {
	releaseLock, acquired, err := acquireUpstreamSyncLock(ctx, "generic-upstream")
	if err != nil {
		return err
	}
	if !acquired {
		return errors.New("generic upstream sync is already running")
	}
	defer releaseLock()
	channels, err := model.AllChannelsForPricingBackground(-1)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	matched := false
	failures := make([]error, 0)
	for _, channel := range channels {
		if channel == nil {
			continue
		}
		if channelID > 0 && channel.Id == channelID {
			matched = true
		}
		if channelID > 0 && channel.Id != channelID {
			continue
		}
		// Uter.ai / Uter-API / Uter Route / Uter-Bailian are priced by their
		// own catalog sync tasks. Running the generic New API document sync
		// over them would write "newapi:/api/pricing" rows and leave two
		// contradictory price paths on the same channel. Type 17 was reverted
		// to upstream new-api semantics and now deliberately goes through the
		// generic sync path, so it is not excluded here.
		if shouldSkipGenericPricingSync(channel) {
			continue
		}
		schedule, explicit := ResolveChannelPricingSchedule(channel.Id)
		manual := force && channelID > 0
		if !automaticChannelSyncAllowed(schedule, explicit, force, channelID) {
			continue
		}
		if !manual {
			_, officialInterval, _ := schedule.EffectiveIntervals()
			state := genericSyncStateFor(channel.Id)
			if !force && genericBackoffActive(channel.Id, now) {
				continue
			}
			if !force && now.Unix()-state < int64(officialInterval)*60 {
				continue
			}
		}
		startedAt := now.Unix()
		before := genericChannelPriceSnapshot(channel.Id)
		// §15.3：为本次同步建立可追溯运行状态机；快照在抓取前冻结，
		// 发布前由 CommitAutomaticPricingVersion 的统一门禁校验配置漂移。
		run, runErr := BeginPriceUpdateRun(channel, "generic-upstream", map[bool]string{true: "manual", false: "interval"}[manual])
		if runErr != nil {
			// 无法建立可信 run 时禁止继续同步：没有快照就无法证明发布使用的是同一份配置。
			failures = append(failures, runErr)
			common.SysError(common.LogText("generic upstream sync run start failed for channel %d: %s", channel.Id, runErr.Error()))
			continue
		}
		// BeginPriceUpdateRun 已完成调度前置阶段；真正的证据、规则门禁由
		// Commit 与 AutoVerify 负责。
		written, syncErr := SyncGenericChannelPricing(withPriceUpdateRunID(ctx, run.RunID), channel)
		if syncErr != nil {
			common.SysError(common.LogText("generic upstream sync failed for channel %d: %s", channel.Id, syncErr.Error()))
			recordGenericSyncFailure(channel.Id, now)
			RecordChannelSyncOutcome(channel.Id, "newapi-compatible", startedAt, 0, 0, 0, 0, "", syncErr, model.ChannelSyncTypePrices)
			_ = MarkPriceUpdateRunFailure(run.RunID, "FETCH_SOURCE", syncErr)
			failures = append(failures, syncErr)
			continue
		}
		// 同步函数内部已完成校验与发布，登记 PUBLISHED；终态在流程末尾统一落定。
		_ = MarkPriceUpdatePublished(run.RunID)
		changes := genericPriceChanges(channel.Id, before, genericChannelPriceSnapshot(channel.Id), now)
		if err := AppendGenericUpstreamHistory(changes); err != nil {
			common.SysError(common.LogText("append generic upstream history failed: channel_id=%d, error=%v", channel.Id, err))
		}
		var reviews []ChannelPricingReviewEntry
		if schedule.ReviewMode == "manual" || schedule.ThresholdPercent > 0 {
			reviews = BuildChannelPricingReviews(changes, channel.Id, channel.GetModels(), schedule.ThresholdPercent)
		}
		if len(reviews) > 0 {
			// 报价已原子发布，但超阈值售价变更进入人工审批；run 落
			// PARTIALLY_COMPLETED 并保留 APPROVAL_GATE 死信字段。
			_ = MarkPriceUpdateRunFailure(run.RunID, "APPROVAL_GATE", errors.New("pricing approval required"))
			reviewErr := AppendChannelPricingReviews(reviews)
			if reviewErr != nil {
				common.SysError(common.LogText("append generic pricing reviews failed: channel_id=%d, error=%v", channel.Id, reviewErr))
			}
			// A change above the threshold must not be applied in the same run.
			// Only advance the sync watermark when the review entries were
			// actually persisted. Otherwise the change is neither queued for
			// approval nor retried on the next cycle — it is silently lost.
			verifyResult, verifyErr := AutoVerifyChannelPricingWithContext(ctx, channel.Id)
			verifyFailure := ChannelPricingVerificationFailure(verifyResult, verifyErr)
			RecordChannelSyncOutcome(channel.Id, "newapi-compatible", startedAt, 0, written, 0, len(reviews), "",
				errors.Join(reviewErr, verifyFailure), model.ChannelSyncTypePrices)
			if shouldAdvanceSyncStateAfterReview(errors.Join(reviewErr, verifyFailure)) {
				setGenericSyncState(channel.Id, now.Unix())
			} else {
				recordGenericSyncFailure(channel.Id, now)
			}
			if verifyFailure != nil {
				failures = append(failures, verifyFailure)
			}
			continue
		}
		changedModels := changedGenericModelNamesForChannel(changes, channel.GetModels())
		applied, repriceErr := repriceChangedChannel(channel.Id, changedModels, schedule)
		if repriceErr != nil {
			_ = MarkPriceUpdateRunFailure(run.RunID, "CALCULATE_PRICE", repriceErr)
			common.SysError(common.LogText("generic channel %d scheduled reprice failed: %s", channel.Id, repriceErr.Error()))
			recordGenericSyncFailure(channel.Id, now)
			verifyResult, verifyErr := AutoVerifyChannelPricingWithContext(ctx, channel.Id)
			if verifyFailure := ChannelPricingVerificationFailure(verifyResult, verifyErr); verifyFailure != nil {
				failures = append(failures, verifyFailure)
			}
			RecordChannelSyncOutcome(channel.Id, "newapi-compatible", startedAt, 0, written, applied, 0, "", repriceErr, model.ChannelSyncTypePrices)
			failures = append(failures, repriceErr)
			continue
		}
		verifyResult, verifyErr := AutoVerifyChannelPricingWithContext(ctx, channel.Id)
		verifyFailure := ChannelPricingVerificationFailure(verifyResult, verifyErr)
		if verifyFailure != nil {
			_ = MarkPriceUpdateRunFailure(run.RunID, "VERIFY_PUBLISHED_RESULT", verifyFailure)
			recordGenericSyncFailure(channel.Id, now)
			RecordChannelSyncOutcome(channel.Id, "newapi-compatible", startedAt, 0, written, applied, 0, "", verifyFailure, model.ChannelSyncTypePrices)
			failures = append(failures, verifyFailure)
			continue
		}
		clearGenericSyncFailure(channel.Id)
		RecordChannelSyncOutcome(channel.Id, "newapi-compatible", startedAt, 0, written, applied, 0, "", nil, model.ChannelSyncTypePrices)
		setGenericSyncState(channel.Id, now.Unix())
		_ = CompletePriceUpdateRun(run.RunID)
	}
	if channelID > 0 && !matched {
		return fmt.Errorf("channel %d is not a generic New API channel", channelID)
	}
	return errors.Join(failures...)
}

// RunGenericUpstreamSyncForChannel forces one immediate cycle for a single
// generic New API channel. Uter-owned and Bailian channels are rejected by the
// provider guard above and must use their dedicated sync paths.
func RunGenericUpstreamSyncForChannel(ctx context.Context, channelID int) error {
	if channelID <= 0 {
		return errors.New("channel id is required")
	}
	return runGenericUpstreamSync(ctx, true, channelID)
}

const genericUpstreamSyncStateKey = model.GenericUpstreamSyncStateOptionKey

func genericSyncStateFor(channelID int) int64 {
	return syncStateFor(genericUpstreamSyncStateKey, channelID)
}

func setGenericSyncState(channelID int, at int64) {
	setSyncState(genericUpstreamSyncStateKey, channelID, at)
}

// shouldAdvanceSyncStateAfterReview decides whether the per-channel sync
// watermark may advance after handling above-threshold changes. The watermark
// must advance only when the pending-review entries were persisted; a persist
// failure means the price change is queued nowhere, so the cycle must be
// retried instead of being skipped forever.
func shouldAdvanceSyncStateAfterReview(reviewErr error) bool {
	return reviewErr == nil
}

// syncStateFor and setSyncState keep per-provider sync timestamps in separate
// option keys while sharing one storage format. A provider must never clear or
// advance another provider's cadence by reusing these helpers with its own key.
func syncStateFor(optionKey string, channelID int) int64 {
	raw := strings.TrimSpace(common.GetOption(optionKey))
	if raw == "" {
		return 0
	}
	var state map[string]int64
	if err := common.UnmarshalJsonStr(raw, &state); err != nil {
		return 0
	}
	return state[fmt.Sprintf("%d", channelID)]
}

func setSyncState(optionKey string, channelID int, at int64) {
	state := map[string]int64{}
	if raw := strings.TrimSpace(common.GetOption(optionKey)); raw != "" {
		_ = common.UnmarshalJsonStr(raw, &state)
	}
	state[fmt.Sprintf("%d", channelID)] = at
	raw, err := common.Marshal(state)
	if err == nil {
		_ = model.UpdateOption(optionKey, string(raw))
	}
}

// attachGenericGroupPurchaseCost freezes the provider's group multiplier into a
// per-model expression purchase contract BEFORE the versioned commit. The
// contract travels with the record so the price row, release ledger, ACTIVE
// version and procurement cost are written in one atomic transaction; a
// post-commit writer could leave a published price with no matching cost.
//
// The function is opt-in: without a selected group the channel keeps no
// procurement cost and profit stays pending. Records are keyed by the name the
// channel serves (the identity relay bills against), while the catalogue is
// keyed by the upstream name. modelMapping resolves that gap, and fxFactor is 1
// for ordinary New API channels and the credit-to-real-USD factor for Uter-API.
func attachGenericGroupPurchaseCost(
	channelID int,
	group string,
	payload *GenericPricingPayload,
	records []model.ChannelOfficialPricingRecord,
	modelMapping string,
	fxFactor float64,
) {
	// The group is passed by the caller that already resolved it from the
	// authoritative option/slot. Reading the in-memory option here would fail
	// for Uter-API: its group option is committed together with the price rows
	// and only published to memory after the transaction.
	group = strings.TrimSpace(group)
	if group == "" || payload == nil {
		return
	}
	ratio := payload.GroupRatio[group]
	if math.IsNaN(ratio) || math.IsInf(ratio, 0) || ratio <= 0 {
		return
	}
	var mapping map[string]string
	if strings.TrimSpace(modelMapping) != "" {
		if err := common.UnmarshalJsonStr(modelMapping, &mapping); err != nil {
			mapping = nil
		}
	}
	byName := make(map[string]GenericPricingEntry, len(payload.Data))
	for _, entry := range payload.Data {
		byName[strings.TrimSpace(entry.ModelName)] = entry
	}
	updatedAt := time.Now().Unix()
	for i := range records {
		record := &records[i]
		source := fmt.Sprintf("%s#group=%s", genericPricingRecordSource(record.Provider), group)
		upstreamName := record.ModelName
		if len(mapping) > 0 {
			if resolved, cyclic := followUterRouteModelMapping(mapping, record.ModelName); !cyclic && resolved != "" {
				upstreamName = resolved
			}
		}
		entry, ok := byName[upstreamName]
		if !ok || strings.TrimSpace(entry.BillingExpr) == "" {
			continue
		}
		if !NormalizeUpstreamExpression(entry.BillingExpr).Executable {
			continue
		}
		baseExpr := strings.TrimSpace(entry.BillingExpr)
		if fxFactor != 1 {
			converted, ok := scaleBillingExprByFactor(baseExpr, fxFactor)
			if !ok {
				common.SysError(common.LogText("group purchase cost FX conversion failed: channel_id=%d, model=%s", channelID, record.ModelName))
				continue
			}
			baseExpr = converted
		}
		pricing := model.ChannelInternalPricing{
			Mode:        model.ChannelPricingModeTieredExpr,
			BillingExpr: fmt.Sprintf("(%s) * %s", baseExpr, strconv.FormatFloat(ratio, 'f', -1, 64)),
			Source:      source,
			UpdatedAt:   updatedAt,
		}
		// ⑤优特进价的计费契约是表达式，但运营在「优特进价」列需要看到钱。
		// 用 ②渠道原价 / ④渠道售价 共用的同一个「表达式→档位」入口，把最终
		// 有效单价（baseExpr 已含充值成本率÷汇率，再乘上游分组倍率）展开成
		// 首档；前端因此不必自己解析表达式，也不会出现「后端有值、界面未配置」。
		//
		// 只影响展示：成本计算恒以 BillingExpr 为准——buildPurchaseCostRows 与
		// runtimeProfitGuardUsageForRequest 在表达式非空时根本不读 Tiers，所以
		// 这里补金额不会改变任何一笔计费或利润口径。解析不出首档时保持 nil，
		// 绝不用 ③渠道原价或 ④渠道售价回填成看起来有价格。
		if tier, ok := upstreamExpressionTier(baseExpr, ratio, "purchase"); ok {
			pricing.Tiers = []model.ChannelInternalPricingTier{channelPricingTierAsInternalTier(&tier)}
		}
		cost := model.ChannelPurchaseCost{
			Pricing:   pricing,
			Verified:  false,
			Source:    source,
			UpdatedAt: updatedAt,
		}
		if err := model.GuardPriceWriteBySource("purchase_pricing", source, model.ChannelPricingOwnerOperator); err != nil {
			common.SysError(common.LogText("generic group purchase cost rejected: channel_id=%d model=%s, error=%v", channelID, record.ModelName, err))
			continue
		}
		if err := model.ValidateChannelPurchaseCost(&cost); err != nil {
			common.SysError(common.LogText("generic group purchase cost invalid: channel_id=%d model=%s, error=%v", channelID, record.ModelName, err))
			continue
		}
		encoded, err := common.Marshal(cost)
		if err != nil {
			common.SysError(common.LogText("generic group purchase cost encode failed: channel_id=%d model=%s, error=%v", channelID, record.ModelName, err))
			continue
		}
		record.PurchasePricing = string(encoded)
	}
}

const genericUpstreamBackoffKey = model.GenericUpstreamSyncBackoffOptionKey

type genericSyncBackoff struct {
	Failures    int   `json:"failures"`
	NextAttempt int64 `json:"next_attempt_at"`
}

func genericBackoffState() map[string]genericSyncBackoff {
	return syncBackoffState(genericUpstreamBackoffKey)
}

func genericBackoffActive(channelID int, now time.Time) bool {
	return backoffActive(genericUpstreamBackoffKey, channelID, now)
}

func recordGenericSyncFailure(channelID int, now time.Time) {
	recordSyncFailure(genericUpstreamBackoffKey, channelID, now)
}

func clearGenericSyncFailure(channelID int) {
	clearSyncFailure(genericUpstreamBackoffKey, channelID)
}

// syncBackoffState and its helpers share one exponential-backoff format across
// providers. Callers must pass that provider's dedicated option key so a
// failure in one upstream cannot throttle a different upstream.
func syncBackoffState(optionKey string) map[string]genericSyncBackoff {
	state := map[string]genericSyncBackoff{}
	if raw := strings.TrimSpace(common.GetOption(optionKey)); raw != "" {
		_ = common.UnmarshalJsonStr(raw, &state)
	}
	return state
}

func backoffActive(optionKey string, channelID int, now time.Time) bool {
	return syncBackoffState(optionKey)[fmt.Sprintf("%d", channelID)].NextAttempt > now.Unix()
}

func recordSyncFailure(optionKey string, channelID int, now time.Time) {
	state := syncBackoffState(optionKey)
	entry := state[fmt.Sprintf("%d", channelID)]
	entry.Failures++
	backoff := time.Minute << min(entry.Failures-1, 6)
	if backoff > time.Hour {
		backoff = time.Hour
	}
	entry.NextAttempt = now.Add(backoff).Unix()
	state[fmt.Sprintf("%d", channelID)] = entry
	if raw, err := common.Marshal(state); err == nil {
		_ = model.UpdateOption(optionKey, string(raw))
	}
}

func clearSyncFailure(optionKey string, channelID int) {
	state := syncBackoffState(optionKey)
	key := fmt.Sprintf("%d", channelID)
	if _, ok := state[key]; !ok {
		return
	}
	delete(state, key)
	if raw, err := common.Marshal(state); err == nil {
		_ = model.UpdateOption(optionKey, string(raw))
	}
}

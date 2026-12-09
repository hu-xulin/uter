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

// 官方价唯一成品层。
//
// 采集真源仍然只存在于 vendor_official_pricing.go；本文件不抓取网页，只把
// 已采集的官方价按唯一规则整理成成品。展示、自动更新、写入身份判定与监测
// 探针都必须消费这里的 OfficialCatalog，不再各自拼装第二套官方价。
package service

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/uter-ai/uter/model"
)

// OfficialCatalogMode 是官方价成品的两个业务档位。差异只在取餐规则，不允许
// 每个消费者再实现一套拼装逻辑。
type OfficialCatalogMode string

const (
	// OfficialDisplay 允许 STALE last-known-good，含 preset / channel / sibling
	// 的维度补全；超 24 小时硬过期条目不可用。
	OfficialDisplay OfficialCatalogMode = "display"
	// OfficialAuthoritative 只接受 FRESH 条目，整行 first-wins，必须带出处；
	// STALE / EXPIRED / 冷缓存一律 fail-closed。
	OfficialAuthoritative OfficialCatalogMode = "authoritative"
)

// OfficialBasisTolerance 是判断两个来源的倍率基准是否相同的唯一窗口。
// 低于该容差才允许展示档补全相对维度，防止把不同币种的 cache/completion
// 倍率 graft 到另一个基准上。
const OfficialBasisTolerance = 0.01

// OfficialCatalog 是一次定型后的官方价成品。Prices 与 Provenance 同批产生；
// 调用方只读，不得就地修改 map。
type OfficialCatalog struct {
	Prices            map[string]map[string]float64
	RawPrices         map[string]map[string]float64
	Provenance        map[string]model.OfficialReferenceProvenance
	FreshnessBySource map[string]string
	Version           uint64
}

// OfficialCatalogInputs 是 catalog 的全部输入。service 包不能 import
// controller，因此 preset 由 controller 在初始化时注册 provider 注入；其他
// 输入可以从采集真源或调用方已取得的快照传入。
type OfficialCatalogInputs struct {
	VendorOfficial       map[string]map[string]float64
	AggregatedOfficial   map[string]map[string]float64
	VendorProvenance     map[string]model.OfficialReferenceProvenance
	AggregatedProvenance map[string]model.OfficialReferenceProvenance
	PresetReference      map[string]map[string]float64
	PresetFallback       map[string]map[string]float64
	ChannelOfficial      map[string]map[string]float64
}

var (
	officialCatalogPresetMu       sync.RWMutex
	officialCatalogPresetProvider func(pricingSource string) (reference, fallback map[string]map[string]float64)
)

// RegisterOfficialCatalogPresetProvider 让 controller 注册内置 preset 的非阻塞
// 读取函数。未注册时 Display 档只使用官方采集层，不猜测 preset 数据。
func RegisterOfficialCatalogPresetProvider(provider func(pricingSource string) (reference, fallback map[string]map[string]float64)) {
	officialCatalogPresetMu.Lock()
	officialCatalogPresetProvider = provider
	officialCatalogPresetMu.Unlock()
}

func currentOfficialCatalogPresetProvider(pricingSource string) (reference, fallback map[string]map[string]float64) {
	officialCatalogPresetMu.RLock()
	provider := officialCatalogPresetProvider
	officialCatalogPresetMu.RUnlock()
	if provider == nil {
		return nil, nil
	}
	return provider(pricingSource)
}

// NormalizeOfficialCatalogPricingSource 是定价来源的单一归一化实现。controller
// 的 normalizePricingSource 只做兼容包装，避免两处 switch 漂移。
func NormalizeOfficialCatalogPricingSource(raw string) string {
	switch raw {
	case "official", "models.dev", "channel":
		return raw
	default:
		return "models.dev"
	}
}

// ResolveOfficialCatalog 是默认生产入口。Display 档走非阻塞采集缓存；
// Authoritative 档只走 FRESH 快照，不触发网络刷新。
func ResolveOfficialCatalog(pricingSource string, mode OfficialCatalogMode) OfficialCatalog {
	pricingSource = NormalizeOfficialCatalogPricingSource(pricingSource)
	inputs := OfficialCatalogInputs{}
	if mode == OfficialAuthoritative {
		inputs = snapshotAuthoritativeOfficialCatalogInputs()
		return ResolveOfficialCatalogWithInputs(pricingSource, mode, inputs)
	}

	inputs.VendorOfficial = CachedVendorOfficialReference()
	inputs.AggregatedOfficial = CachedAggregatedOfficialReference()
	inputs.ChannelOfficial = LoadUterRouteOfficialReference()
	inputs.PresetReference, inputs.PresetFallback = currentOfficialCatalogPresetProvider(pricingSource)
	inputs.VendorProvenance, inputs.AggregatedProvenance = snapshotCatalogProvenance()
	return ResolveOfficialCatalogWithInputs(pricingSource, mode, inputs)
}

// ResolveOfficialCatalogWithInputs 是所有消费者的唯一拼装实现。调用方只提供
// 输入快照，不能再自行合并来源、判定新鲜度或匹配模型名。
func ResolveOfficialCatalogWithInputs(pricingSource string, mode OfficialCatalogMode, inputs OfficialCatalogInputs) OfficialCatalog {
	pricingSource = NormalizeOfficialCatalogPricingSource(pricingSource)
	catalog := OfficialCatalog{
		Prices:            map[string]map[string]float64{},
		RawPrices:         map[string]map[string]float64{},
		Provenance:        map[string]model.OfficialReferenceProvenance{},
		FreshnessBySource: map[string]string{},
	}
	catalog.RawPrices = rawOfficialCatalogPrices(inputs.VendorOfficial, inputs.AggregatedOfficial)
	switch mode {
	case OfficialDisplay:
		// 官方采集层内部整行 first-wins；preset / channel / sibling 只做
		// 展示维度的受控补全，由 MergeOfficialCatalogSources 唯一实现。
		base := MergeOfficialCatalogSources(inputs.VendorOfficial, inputs.AggregatedOfficial, inputs.PresetReference)
		catalog.Prices = MergeOfficialCatalogSources(base, inputs.ChannelOfficial, inputs.PresetFallback)
		mergeCatalogProvenance(catalog.Provenance, inputs.VendorProvenance)
		mergeCatalogProvenance(catalog.Provenance, inputs.AggregatedProvenance)
		catalog.FreshnessBySource = snapshotCatalogFreshness()
	case OfficialAuthoritative:
		// 自动定价与写入身份判定禁止跨来源拼维度：vendor 命中后 aggregated
		// 只能补模型名，不能补缺失维度；STALE/EXPIRED 由输入快照过滤。
		mergeAuthoritativeOfficialLayer(catalog.Prices, catalog.Provenance, inputs.VendorOfficial, inputs.VendorProvenance)
		mergeAuthoritativeOfficialLayer(catalog.Prices, catalog.Provenance, inputs.AggregatedOfficial, inputs.AggregatedProvenance)
		for source, freshness := range snapshotCatalogFreshness() {
			if freshness == string(officialPriceFresh) {
				catalog.FreshnessBySource[source] = freshness
			}
		}
	default:
		// 未知档位 fail-closed：空 catalog，不猜测来源。
	}
	catalog.Version = officialCatalogFingerprint(pricingSource, mode, inputs)
	return catalog
}

// Lookup 用统一模型名候选规则从 catalog 取价。监测探针、自动更新与写入
// 身份判定都通过这里匹配，不再各自实现前缀/日期后缀规则。
func (c OfficialCatalog) Lookup(modelName string) (map[string]float64, bool) {
	for _, candidate := range OfficialCatalogReferenceCandidates(modelName) {
		if entry, ok := c.Prices[candidate]; ok && len(entry) > 0 {
			return entry, true
		}
	}
	return nil, false
}

// LookupRaw 返回未经展示维度过滤的采集层原始行。监测预算需要区分「没有官方价」
// 与「有行但维度非法」，因此必须读同一 catalog 的 RawPrices；它不允许消费者
// 自己再拼 vendor + aggregated。
func (c OfficialCatalog) LookupRaw(modelName string) (map[string]float64, bool) {
	for _, candidate := range OfficialCatalogReferenceCandidates(modelName) {
		if entry, ok := c.RawPrices[candidate]; ok && len(entry) > 0 {
			return entry, true
		}
	}
	return nil, false
}

// LookupProvenance 返回与 Lookup 命中的模型同源的出处断言。
func (c OfficialCatalog) LookupProvenance(modelName string) *model.OfficialReferenceProvenance {
	for _, candidate := range OfficialCatalogReferenceCandidates(modelName) {
		if ref, ok := c.Provenance[candidate]; ok {
			copied := ref
			return &copied
		}
	}
	return nil
}

var officialCatalogDateSuffixRE = regexp.MustCompile(`-(?:20\d{2}-\d{2}-\d{2}|\d{4,})$`)

// officialVersionDashRE matches a dotted version inside a model name, e.g. the
// `v4.1` in `deepseek-v4.1-flash`. Vendor pages and upstream gateways spell the
// same model two ways (`deepseek-v4.1-flash` on api-docs.deepseek.com vs
// `deepseek-v4-1-flash-260910` upstream). Both spellings must reach the one
// authoritative vendor row, otherwise a real official price is reported as
// "expression only, no verified official source". The conversion is limited to
// a `v<digits>.<digits>` token so unrelated hyphens are never rewritten.
var officialVersionDashRE = regexp.MustCompile(`(v\d+)\.(\d+)`)
var officialVersionDotRE = regexp.MustCompile(`(v\d+)-(\d+)`)

// OfficialCatalogReferenceCandidates 返回官方价模型名候选，顺序即优先级。
func OfficialCatalogReferenceCandidates(raw string) []string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	if lower == "" {
		return nil
	}
	seen := map[string]struct{}{}
	candidates := make([]string, 0, 6)
	add := func(value string) {
		value = strings.TrimSpace(strings.ToLower(value))
		if value == "" {
			return
		}
		if _, exists := seen[value]; exists {
			return
		}
		seen[value] = struct{}{}
		candidates = append(candidates, value)
	}
	add(lower)
	add(normalizeOfficialModelName(lower))
	if idx := strings.LastIndex(lower, "/"); idx >= 0 {
		add(lower[idx+1:])
	}
	for _, prefix := range []string{"cmaas-", "aliyun-", "openrouter/"} {
		if strings.HasPrefix(lower, prefix) {
			add(strings.TrimPrefix(lower, prefix))
		}
	}
	for _, candidate := range append([]string(nil), candidates...) {
		add(officialCatalogDateSuffixRE.ReplaceAllString(candidate, ""))
	}
	// Version spellings: vendor pages use `v4.1` while upstream gateways use
	// `v4-1`. Emit both variants for every candidate so a single authoritative
	// row is reachable regardless of which spelling the source published. This
	// only widens name lookup; it never creates or derives a price.
	for _, candidate := range append([]string(nil), candidates...) {
		add(officialVersionDashRE.ReplaceAllString(candidate, "${1}-${2}"))
		add(officialVersionDotRE.ReplaceAllString(candidate, "${1}.${2}"))
	}
	return candidates
}

// officialTokenDimensionKeys 是官方价相对维度全集。把图像/音频或不同缓存
// 时长倍率按错误基准 graft 进来，与抄错输出价一样危险。
var officialTokenDimensionKeys = map[string]bool{
	"completion_ratio":       true,
	"cache_ratio":            true,
	"create_cache_ratio":     true,
	"create_cache_1h_ratio":  true,
	"create_cache_12h_ratio": true,
	"image_ratio":            true,
	"image_output_ratio":     true,
	"image_cache_ratio":      true,
	"audio_ratio":            true,
	"audio_completion_ratio": true,
}

func officialDimensionFillAllowed(entry, sourceRatios map[string]float64) bool {
	sourceBase := sourceRatios["model_ratio"]
	if sourceBase <= 0 || math.IsNaN(sourceBase) || math.IsInf(sourceBase, 0) {
		return false
	}
	if resolved, defined := entry["model_ratio"]; defined {
		if resolved <= 0 || math.IsNaN(resolved) || math.IsInf(resolved, 0) {
			return false
		}
		return math.Abs(resolved-sourceBase)/resolved <= OfficialBasisTolerance
	}
	return true
}

// MergeOfficialCatalogSources 是展示档的唯一维度补全实现。高优先级值永不
// 被覆盖；相对维度只在两侧 model_ratio 基准一致时才补。它不负责采集层
// vendor/aggregated 的整行 first-wins，那一步由 mergeOfficialReferences 完成。
func MergeOfficialCatalogSources(catalogue, channel, fallback map[string]map[string]float64) map[string]map[string]float64 {
	merged := make(map[string]map[string]float64, len(catalogue)+len(channel)+len(fallback))
	for _, source := range []map[string]map[string]float64{catalogue, channel, fallback} {
		for modelName, ratios := range source {
			entry, exists := merged[modelName]
			if !exists {
				entry = make(map[string]float64, len(ratios))
				merged[modelName] = entry
			}
			for key, value := range ratios {
				if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 ||
					(key == "model_ratio" && value <= 0) {
					continue
				}
				if _, defined := entry[key]; defined {
					continue
				}
				if officialTokenDimensionKeys[key] && !officialDimensionFillAllowed(entry, ratios) {
					continue
				}
				entry[key] = value
			}
		}
	}
	return merged
}

func rawOfficialCatalogPrices(vendor, aggregated map[string]map[string]float64) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	mergeOfficialReferences(out, vendor)
	mergeOfficialReferences(out, aggregated)
	return out
}

func mergeCatalogProvenance(dst, src map[string]model.OfficialReferenceProvenance) {
	for modelName, ref := range src {
		if _, exists := dst[modelName]; exists {
			continue
		}
		dst[modelName] = ref
	}
}

// mergeAuthoritativeOfficialLayer 保证权威档的出处断言与价格整体同源：只有
// 真正被当前来源拿下的模型才写入该来源的出处，低优先级来源不能给同名模型
// 换来源身份。
func mergeAuthoritativeOfficialLayer(
	prices map[string]map[string]float64,
	provenance map[string]model.OfficialReferenceProvenance,
	srcPrices map[string]map[string]float64,
	srcProvenance map[string]model.OfficialReferenceProvenance,
) {
	for modelName, entry := range srcPrices {
		if existing, ok := prices[modelName]; ok && len(existing) > 0 {
			continue
		}
		prices[modelName] = entry
		if ref, ok := srcProvenance[modelName]; ok {
			provenance[modelName] = ref
		}
	}
}

// SnapshotOfficialCatalogInputsAllowStale 给监测预算提供 snapshot-only 展示档
// 输入：冷缓存不拉网，STALE 可用，EXPIRED fail-closed。
func SnapshotOfficialCatalogInputsAllowStale() OfficialCatalogInputs {
	return OfficialCatalogInputs{
		VendorOfficial:     snapshotOfficialReferencesAllowStale(vendorOfficialSources, vendorOfficialCache),
		AggregatedOfficial: snapshotOfficialReferencesAllowStale(aggregatedPricingSources, aggregatedOfficialCache),
	}
}

// FreshOfficialCatalogPricesForSources 是指定来源的 FRESH-only 价格读取。
// 测试用它锁定单来源新鲜度；合并仍由 catalog 唯一实现。
func FreshOfficialCatalogPricesForSources(sources []officialPricingSource, cache *officialReferenceCache) map[string]map[string]float64 {
	inputs := OfficialCatalogInputs{
		VendorOfficial:       map[string]map[string]float64{},
		AggregatedOfficial:   map[string]map[string]float64{},
		VendorProvenance:     map[string]model.OfficialReferenceProvenance{},
		AggregatedProvenance: map[string]model.OfficialReferenceProvenance{},
	}
	for _, source := range sources {
		prices, refs := cache.snapshotProvenance(officialSourceKey(source))
		if len(prices) == 0 {
			continue
		}
		mergeAuthoritativeOfficialLayer(inputs.VendorOfficial, inputs.VendorProvenance, prices, refs)
	}
	return ResolveOfficialCatalogWithInputs("", OfficialAuthoritative, inputs).Prices
}

func snapshotAuthoritativeOfficialCatalogInputs() OfficialCatalogInputs {
	inputs := OfficialCatalogInputs{
		VendorOfficial:       map[string]map[string]float64{},
		AggregatedOfficial:   map[string]map[string]float64{},
		VendorProvenance:     map[string]model.OfficialReferenceProvenance{},
		AggregatedProvenance: map[string]model.OfficialReferenceProvenance{},
	}
	for _, layer := range []struct {
		sources    []officialPricingSource
		cache      *officialReferenceCache
		prices     map[string]map[string]float64
		provenance map[string]model.OfficialReferenceProvenance
	}{
		{vendorOfficialSources, vendorOfficialCache, inputs.VendorOfficial, inputs.VendorProvenance},
		{aggregatedPricingSources, aggregatedOfficialCache, inputs.AggregatedOfficial, inputs.AggregatedProvenance},
	} {
		for _, source := range layer.sources {
			prices, refs := layer.cache.snapshotProvenance(officialSourceKey(source))
			if len(prices) == 0 {
				continue
			}
			mergeAuthoritativeOfficialLayer(layer.prices, layer.provenance, prices, refs)
		}
	}
	return inputs
}

func snapshotCatalogProvenance() (
	map[string]model.OfficialReferenceProvenance,
	map[string]model.OfficialReferenceProvenance,
) {
	vendor := map[string]model.OfficialReferenceProvenance{}
	aggregate := map[string]model.OfficialReferenceProvenance{}
	for _, layer := range []struct {
		sources    []officialPricingSource
		cache      *officialReferenceCache
		provenance map[string]model.OfficialReferenceProvenance
	}{
		{vendorOfficialSources, vendorOfficialCache, vendor},
		{aggregatedPricingSources, aggregatedOfficialCache, aggregate},
	} {
		for _, source := range layer.sources {
			_, refs, freshness := layer.cache.snapshotEntry(officialSourceKey(source))
			if freshness == officialPriceExpired {
				continue
			}
			mergeCatalogProvenance(layer.provenance, refs)
		}
	}
	return vendor, aggregate
}

func snapshotCatalogFreshness() map[string]string {
	out := map[string]string{}
	for _, layer := range []struct {
		sources []officialPricingSource
		cache   *officialReferenceCache
	}{
		{vendorOfficialSources, vendorOfficialCache},
		{aggregatedPricingSources, aggregatedOfficialCache},
	} {
		for _, source := range layer.sources {
			_, _, freshness := layer.cache.snapshotEntry(officialSourceKey(source))
			out[source.id] = string(freshness)
		}
	}
	return out
}

// OfficialCatalogVersionFromPrices 让已持有 catalog 成品价格的调用方得到同一
// 版本算法。它是现有 fingerprint 的薄包装，不产生第二套规则。
func OfficialCatalogVersionFromPrices(prices map[string]map[string]float64) uint64 {
	return officialCatalogFingerprint("display-resolved", OfficialDisplay, OfficialCatalogInputs{VendorOfficial: prices})
}

// officialCatalogFingerprint 用输入内容生成 catalog 版本。它只观察官方价
// 相关输入；渠道售价写入不会改变它，因此不会再把官方价展示缓存冲掉。
func officialCatalogFingerprint(pricingSource string, mode OfficialCatalogMode, inputs OfficialCatalogInputs) uint64 {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "pricing_source=%s;mode=%s;", pricingSource, mode)
	writeOfficialCatalogPrices(h, "vendor", inputs.VendorOfficial)
	writeOfficialCatalogPrices(h, "aggregated", inputs.AggregatedOfficial)
	writeOfficialCatalogPrices(h, "preset_reference", inputs.PresetReference)
	writeOfficialCatalogPrices(h, "preset_fallback", inputs.PresetFallback)
	writeOfficialCatalogPrices(h, "channel", inputs.ChannelOfficial)
	writeOfficialCatalogProvenance(h, "vendor_provenance", inputs.VendorProvenance)
	writeOfficialCatalogProvenance(h, "aggregated_provenance", inputs.AggregatedProvenance)
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

func writeOfficialCatalogPrices(h hash.Hash, label string, prices map[string]map[string]float64) {
	models := make([]string, 0, len(prices))
	for modelName := range prices {
		models = append(models, modelName)
	}
	sort.Strings(models)
	_, _ = fmt.Fprintf(h, "%s:", label)
	for _, modelName := range models {
		fields := make([]string, 0, len(prices[modelName]))
		for key := range prices[modelName] {
			fields = append(fields, key)
		}
		sort.Strings(fields)
		_, _ = fmt.Fprintf(h, "%s{", modelName)
		for _, key := range fields {
			_, _ = fmt.Fprintf(h, "%s=%g;", key, prices[modelName][key])
		}
		_, _ = fmt.Fprintf(h, "};")
	}
	_, _ = fmt.Fprintf(h, "|")
}

func writeOfficialCatalogProvenance(h hash.Hash, label string, refs map[string]model.OfficialReferenceProvenance) {
	models := make([]string, 0, len(refs))
	for modelName := range refs {
		models = append(models, modelName)
	}
	sort.Strings(models)
	_, _ = fmt.Fprintf(h, "%s:", label)
	for _, modelName := range models {
		_, _ = fmt.Fprintf(h, "%s=%+v;", modelName, refs[modelName])
	}
	_, _ = fmt.Fprintf(h, "|")
}

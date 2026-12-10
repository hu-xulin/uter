package controller

import (
	"errors"
	"maps"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/i18n"

	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/setting/operation_setting"
	"github.com/uter-ai/uter/setting/ratio_setting"

	"github.com/gin-gonic/gin"
)

func filterPricingByUsableGroups(pricing []model.Pricing, usableGroup map[string]string) []model.Pricing {
	if len(pricing) == 0 {
		return pricing
	}
	if len(usableGroup) == 0 {
		return []model.Pricing{}
	}

	filtered := make([]model.Pricing, 0, len(pricing))
	for _, item := range pricing {
		if common.StringsContains(item.EnableGroup, "all") {
			filtered = append(filtered, item)
			continue
		}
		for _, group := range item.EnableGroup {
			if _, ok := usableGroup[group]; ok {
				filtered = append(filtered, item)
				break
			}
		}
	}
	return filtered
}

type modelSquareUsage struct {
	ModelName  string `json:"model_name"`
	Icon       string `json:"icon,omitempty"`
	VendorName string `json:"vendor_name,omitempty"`
	VendorIcon string `json:"vendor_icon,omitempty"`
	Requests   int64  `json:"requests"`
	Tokens     int64  `json:"tokens"`
}

// GetModelSquareUsage lists every model of the model square, whichever group
// can see it, with its usage for the order preview.
func GetModelSquareUsage(c *gin.Context) {
	days := c.DefaultQuery("days", "7")
	if err := operation_setting.ValidateModelSquareOption("model_square_setting.sort_days", days); err != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, err)
		return
	}
	dayCount, _ := strconv.Atoi(days)
	totals, err := service.GetModelUsageTotals(dayCount)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	usage := make(map[string]model.ModelUsageTotal, len(totals))
	for _, total := range totals {
		usage[total.ModelName] = total
	}
	pricing := model.GetPricing()
	vendors := make(map[int]model.PricingVendor)
	for _, vendor := range model.GetVendors() {
		vendors[vendor.ID] = vendor
	}
	rows := make([]modelSquareUsage, 0, len(pricing))
	for _, item := range pricing {
		vendor := vendors[item.VendorID]
		total := usage[item.ModelName]
		rows = append(rows, modelSquareUsage{
			ModelName:  item.ModelName,
			Icon:       item.Icon,
			VendorName: vendor.Name,
			VendorIcon: vendor.Icon,
			Requests:   total.Requests,
			Tokens:     total.Tokens,
		})
	}
	common.ApiSuccess(c, rows)
}

func GetPricing(c *gin.Context) {
	pricing := model.GetPricing()
	userId, exists := c.Get("id")
	usableGroup := map[string]string{}
	groupRatio := map[string]float64{}
	maps.Copy(groupRatio, ratio_setting.GetGroupRatioCopy())
	var group string
	if exists {
		user, err := model.GetUserCache(userId.(int))
		if err == nil {
			group = user.Group
			for g := range groupRatio {
				ratio, ok := ratio_setting.GetGroupGroupRatio(group, g)
				if ok {
					groupRatio[g] = ratio
				}
			}
		}
	}

	usableGroup = service.GetUserUsableGroups(group)
	pricing = filterPricingByUsableGroups(pricing, usableGroup)
	// 标准：被替换/无官方价/无渠道价标注的模型，在标注它的渠道上不展示到
	// 定价页；只要还有一个未标注渠道在卖该模型，就正常展示。按渠道精确过滤，
	// 避免一个渠道的标注误伤其他渠道的同名模型。
	pricing = filterPricingByAnnotations(pricing, loadPricingAnnotations(collectPricingChannelIDs(pricing)))
	// 按访客语言解析多语描述。放在过滤之后，只对真正要返回的条目做解析。
	pricing = localizePricingDescriptions(pricing, i18n.StatedLang(c))
	// 首屏只带访客当前语言的单值。全语种副本由 /api/pricing/descriptions
	// 非阻塞下发，切换语言时再 hydrate；这样卡片逻辑不变，但首包体积大幅下降。
	pricing = stripPricingDescriptions(pricing)
	// check groupRatio contains usableGroup
	for group := range ratio_setting.GetGroupRatioCopy() {
		if _, ok := usableGroup[group]; !ok {
			delete(groupRatio, group)
		}
	}

	// Plaza pricing source: which reference price the model plaza shows.
	// "official" / "models.dev" -> the preset's reference price (官方价格);
	// "channel" -> the platform's own price (平台价格 / 价格).
	pricingSource := normalizePricingSource(common.GetOption("PricingSource"))
	officialPrices, officialErr := cachedResolveOfficialPricesWithError(pricingSource)
	if officialErr != nil {
		// 版本持续变化的结果不能作为可信官方价返回，更不能伪装成「无官方价」。
		c.JSON(503, gin.H{
			"success":                false,
			"error":                  "PRICING_VERSION_CONFLICT",
			"pricing_version_status": "STALE",
		})
		return
	}
	officialPrices = overlayChannelOfficialPrices(pricing, officialPrices)
	// The synced pricing tables (admin Models page) are the authoritative
	// official basis for media dimensions the external catalogues never carry
	// (audio / image). Fill only undefined dimensions so a resolved official
	// price is never overwritten. See overlaySyncedOfficialRatios.
	officialPrices = overlaySyncedOfficialRatios(pricing, officialPrices)
	// The plaza looks up reference prices only by a rendered model name. The
	// presets cover thousands of names this installation cannot serve, so
	// shipping them all is pure request cost. Admin editors may opt into the
	// full map to prefill a model that is not in the plaza yet.
	if !fullOfficialPricingRequested(c) {
		officialPrices = trimOfficialPricesToModels(officialPrices, pricing)
	}
	// 官方价绝对美元值只在这里由唯一契约 resolveOfficialUSD 展开一次；定价页
	// 前端只读 official_usd_* 字段，禁止再自行用 model_ratio × 2 推导第二套。
	officialPrices = expandOfficialPricesUSD(officialPrices)

	versionMetadata, activeReleaseID := service.CurrentPricingVersionMetadata()
	c.JSON(200, gin.H{
		"success":                  true,
		"data":                     pricing,
		"vendors":                  model.GetVendors(),
		"channels":                 model.GetPricingChannels(),
		"group_ratio":              groupRatio,
		"usable_group":             usableGroup,
		"supported_endpoint":       model.GetSupportedEndpointMap(),
		"auto_groups":              service.GetUserAutoGroup(group),
		"pricing_source":           pricingSource,
		"official_prices":          officialPrices,
		"pricing_version":          activeReleaseID,
		"pricing_version_metadata": versionMetadata,
	})
}

// GetPricingDescriptions serves the multilingual description copies the plaza
// hydrates after its first paint. It stays a separate, non-blocking query so
// switching the UI language never needs another full pricing payload.
func GetPricingDescriptions(c *gin.Context) {
	pricing := model.GetPricing()
	group := ""
	if raw, exists := c.Get("id"); exists {
		if user, err := model.GetUserCache(raw.(int)); err == nil {
			group = user.Group
		}
	}
	pricing = filterPricingByUsableGroups(pricing, service.GetUserUsableGroups(group))

	entries := make(map[string]map[string]string, len(pricing))
	for _, item := range pricing {
		if len(item.Descriptions) == 0 {
			continue
		}
		entries[item.ModelName] = item.Descriptions
	}
	c.JSON(200, gin.H{"success": true, "data": entries})
}

// stripPricingDescriptions returns a view of the pricing rows without the
// multilingual copies. Rows are copied by value; the shared pricing cache is
// never mutated, so a visitor's language choice cannot leak into another's.
func stripPricingDescriptions(pricing []model.Pricing) []model.Pricing {
	hasCopies := false
	for i := range pricing {
		if len(pricing[i].Descriptions) > 0 {
			hasCopies = true
			break
		}
	}
	if !hasCopies {
		return pricing
	}
	stripped := make([]model.Pricing, len(pricing))
	copy(stripped, pricing)
	for i := range stripped {
		stripped[i].Descriptions = nil
	}
	return stripped
}

// fullOfficialPricingRequested is the admin opt-in for the untrimmed
// reference-price map. Model editors may prefill a name not yet in the plaza.
func fullOfficialPricingRequested(c *gin.Context) bool {
	value := strings.ToLower(strings.TrimSpace(c.Query("full_official")))
	return value == "1" || value == "true" || value == "yes"
}

// trimOfficialPricesToModels keeps only reference prices for models the plaza
// can actually render. Every frontend lookup is keyed by a rendered model
// name, so the remaining preset entries were pure transfer cost.
func trimOfficialPricesToModels(
	official map[string]map[string]float64,
	pricing []model.Pricing,
) map[string]map[string]float64 {
	trimmed := make(map[string]map[string]float64, len(pricing))
	for _, item := range pricing {
		if entry, ok := official[item.ModelName]; ok {
			trimmed[item.ModelName] = entry
		}
	}
	return trimmed
}

// officialPricesCache collapses the per-request merge of several thousand
// preset/vendor reference rows. The underlying sources already have their own
// refresh caches; a short TTL keeps the plaza response cheap without making
// operator changes invisible for long.
var officialPricesCache = struct {
	sync.RWMutex
	entries map[string]officialPricesCacheEntry
}{entries: make(map[string]officialPricesCacheEntry)}

type officialPricesCacheEntry struct {
	prices    map[string]map[string]float64
	fetchedAt time.Time
	// epoch 是写入该缓存时的官方价共享版本。只有官方源、模型映射、发布版本
	// 会递增它；渠道售价写入不会让官方价快照失效。
	epoch uint64
	// catalogVersion 是 catalog 内容指纹，用于校验解析结果没有被半新半旧的
	// 输入拼出来。它不参与缓存命中判断，避免为了对指纹而重复做完整解析。
	catalogVersion uint64
	// snapshot 只记录官方价依赖的三维失效版本。
	snapshot model.CacheInvalidationSnapshot
}

const officialPricesCacheTTL = model.PricingCacheTTL

// resetOfficialPricesCache is used by tests that swap preset fixtures.
func resetOfficialPricesCache() {
	officialPricesCache.Lock()
	officialPricesCache.entries = make(map[string]officialPricesCacheEntry)
	officialPricesCache.Unlock()
}

// ErrOfficialPricesCacheUnstable 表示官方价解析期间版本持续变化，结果无法
// 判定属于哪个版本。必须沿调用链转换成明确状态，禁止用空 map 伪装成
// 「该模型确实没有官方价」。
var ErrOfficialPricesCacheUnstable = errors.New("official prices cache snapshot changed during resolve")

// officialPricesResolver 是可注入的解析器：生产默认指向真实实现，测试可在
// 解析过程中触发版本变化，验证前后快照校验，不必触碰网络请求逻辑。
var officialPricesResolver = resolveOfficialPrices

// pricingCacheSnapshotEqual 判断两次读取的官方价版本身份是否完全一致。
// 双向检查避免「快照缺失维度」被单向比较误判为相同版本。
func pricingCacheSnapshotEqual(
	epochBefore uint64,
	snapshotBefore model.CacheInvalidationSnapshot,
	versionBefore uint64,
	epochAfter uint64,
	snapshotAfter model.CacheInvalidationSnapshot,
	versionAfter uint64,
) bool {
	return epochBefore == epochAfter &&
		versionBefore == versionAfter &&
		!snapshotBefore.IsStaleRelativeTo(snapshotAfter) &&
		!snapshotAfter.IsStaleRelativeTo(snapshotBefore)
}

// cachedResolveOfficialPricesWithError 在解析前后校验官方价版本身份，只有
// 全过程稳定时才写入缓存；重试耗尽返回明确错误，不把不确定结果缓存。
func cachedResolveOfficialPricesWithError(
	source string,
) (map[string]map[string]float64, error) {
	key := normalizePricingSource(source)
	epoch := model.OfficialPricingCacheEpoch()
	snapshot := model.OfficialPricingCacheInvalidationSnapshot()
	officialPricesCache.RLock()
	entry, ok := officialPricesCache.entries[key]
	officialPricesCache.RUnlock()
	if ok && entry.epoch == epoch &&
		!entry.snapshot.IsStaleRelativeTo(snapshot) &&
		!snapshot.IsStaleRelativeTo(entry.snapshot) &&
		time.Since(entry.fetchedAt) < officialPricesCacheTTL {
		return cloneOfficialTopLevel(entry.prices), nil
	}

	const maxResolveAttempts = 3
	for attempt := 0; attempt < maxResolveAttempts; attempt++ {
		epochBefore := model.OfficialPricingCacheEpoch()
		snapshotBefore := model.OfficialPricingCacheInvalidationSnapshot()

		prices := officialPricesResolver(key)
		version := service.OfficialCatalogVersionFromPrices(prices)

		epochAfter := model.OfficialPricingCacheEpoch()
		snapshotAfter := model.OfficialPricingCacheInvalidationSnapshot()
		if !pricingCacheSnapshotEqual(epochBefore, snapshotBefore, version, epochAfter, snapshotAfter, version) {
			continue
		}
		// 写入前再次校验：防止较旧的计算在提交缓存时覆盖较新版本。
		currentEpoch := model.OfficialPricingCacheEpoch()
		currentSnapshot := model.OfficialPricingCacheInvalidationSnapshot()
		if !pricingCacheSnapshotEqual(epochAfter, snapshotAfter, version, currentEpoch, currentSnapshot, version) {
			continue
		}

		officialPricesCache.Lock()
		// 读侧仍保留版本校验，所以锁内写入不视为永久正确；此处只保证
		// 最后一次检查尽量接近写入时刻，且不在缓存锁内访问数据库。
		officialPricesCache.entries[key] = officialPricesCacheEntry{
			prices:         prices,
			fetchedAt:      time.Now(),
			epoch:          epochAfter,
			catalogVersion: version,
			snapshot:       snapshotAfter,
		}
		officialPricesCache.Unlock()
		return cloneOfficialTopLevel(prices), nil
	}
	return nil, ErrOfficialPricesCacheUnstable
}

// cachedResolveOfficialPrices 保留旧签名给兼容调用方。生产定价页与比较接口
// 必须使用 WithError 变体，禁止把版本冲突误当作「无官方价格」。
func cachedResolveOfficialPrices(source string) map[string]map[string]float64 {
	prices, _ := cachedResolveOfficialPricesWithError(source)
	return prices
}

// cloneOfficialTopLevel copies only the outer map. Callers add channel
// fallbacks at the top level; the per-model entries stay immutable.
func cloneOfficialTopLevel(src map[string]map[string]float64) map[string]map[string]float64 {
	cloned := make(map[string]map[string]float64, len(src))
	for name, entry := range src {
		cloned[name] = entry
	}
	return cloned
}

// localizePricingDescriptions 按访客语言把模型描述解析成单值。
//
// 前端拿到的是「已解析好的 Description」+「全语种副本」：只关心一种语言的
// 调用方继续读 Description 即可，切换语言时前端可用副本在本地重绘，不必
// 为每种语言重新请求定价接口。
//
// 解析不到目标语种时保持 model 层填好的单值描述（通常就是英文），而不是
// 置空——回退到英文远好过卡片描述突然变空。
func localizePricingDescriptions(pricing []model.Pricing, lang string) []model.Pricing {
	if len(pricing) == 0 || lang == "" {
		return pricing
	}
	hasMultiLang := false
	for i := range pricing {
		if len(pricing[i].Descriptions) > 0 {
			hasMultiLang = true
			break
		}
	}
	if !hasMultiLang {
		return pricing
	}
	localized := make([]model.Pricing, len(pricing))
	copy(localized, pricing)
	for i := range localized {
		// 用 model 层的解析函数：多语副本按访客语言取，取不到时回落到单字段
		// description，保证「只有旧数据、没有多语副本」的模型不会显示空白。
		if text := model.ResolveModelDescription(
			model.LocalizedDescription(localized[i].Descriptions), localized[i].Description, lang,
		); text != "" {
			localized[i].Description = text
		}
	}
	return localized
}

// normalizePricingSource constrains the persisted `PricingSource` option to a
// known value. models.dev is the primary reference source: an empty, missing or
// corrupt setting degrades to it so the plaza always renders a usable price.
//
// "official" (the basellm preset) and "channel" remain valid *explicit*
// selections. An operator who deliberately picked them keeps that choice; the
// migration only changes what a fresh or unset installation defaults to.
func normalizePricingSource(raw string) string {
	return service.NormalizeOfficialCatalogPricingSource(raw)
}

// 官方参考价的外部来源统一从这里读取。测试通过替换 provider 注入确定性数据，
// 避免进程内后台刷新把真实官方价带进单测，造成 -count=2 或全包顺序下偶发失败。
// 生产路径保持原来的真实来源，不改变优先级契约。
var (
	vendorOfficialReferenceProvider     = service.CachedVendorOfficialReference
	aggregatedOfficialReferenceProvider = service.CachedAggregatedOfficialReference
	uterRouteOfficialReferenceProvider  = service.LoadUterRouteOfficialReference
)

// officialCatalogPresetProvider 把 controller 的内置 preset 缓存注入 service catalog。
// service 不能反向依赖 controller，preset 读取只能经由这个 provider 进入唯一成品层。
func officialCatalogPresetProvider(pricingSource string) (reference, fallback map[string]map[string]float64) {
	pricingSource = normalizePricingSource(pricingSource)
	referencePresetID := modelsDevPresetID
	fallbackPresetID := officialRatioPresetID
	if pricingSource == "official" {
		referencePresetID, fallbackPresetID = officialRatioPresetID, modelsDevPresetID
	}
	return getPresetModelRatiosNonBlocking(referencePresetID), getPresetModelRatiosNonBlocking(fallbackPresetID)
}

func init() {
	service.RegisterOfficialCatalogPresetProvider(officialCatalogPresetProvider)
}

// resolveOfficialPrices builds the per-model reference price map the plaza uses
// for the strike-through official price and the discount badge.
//
// The source-independent priority is:
//  1. vendor pricing pages (the model's own official site);
//  2. aggregated official databases (Models.dev before LiteLLM);
//  3. the selected preset (`official` or `models.dev`);
//  4. the upstream channel reference captured by the last channel sync;
//  5. the sibling preset, whose coverage is complementary.
//
// An explicit `PricingSource=channel` is retained for compatibility with the
// plaza display setting, but it must never promote an upstream quote above a
// first-hand vendor or aggregated official price. Channel data only fills names
// the higher-priority sources do not carry.
//
// getPresetModelRatiosNonBlocking hands out a private copy of the cached preset,
// so the gap fill below mutates only that copy. Mutating the shared cache would
// permanently graft the fallback preset's entries into the cached primary
// preset, corrupt the admin preset editor (which serves the same cache) and make
// the two presets converge, silently rendering the pricing-source choice inert.
func resolveOfficialPrices(pricingSource string) map[string]map[string]float64 {
	return resolveOfficialPricesWithReferences(
		pricingSource,
		vendorOfficialReferenceProvider(),
		aggregatedOfficialReferenceProvider(),
	)
}

// resolveOfficialPricesWithReferences is the pure part of resolveOfficialPrices,
// kept separate so the priority contract can be tested without live fetches.
func resolveOfficialPricesWithReferences(
	pricingSource string,
	vendorOfficial, aggregatedOfficial map[string]map[string]float64,
) map[string]map[string]float64 {
	pricingSource = normalizePricingSource(pricingSource)
	presetReference, presetFallback := officialCatalogPresetProvider(pricingSource)
	inputs := service.OfficialCatalogInputs{
		VendorOfficial:     vendorOfficial,
		AggregatedOfficial: aggregatedOfficial,
		PresetReference:    presetReference,
		PresetFallback:     presetFallback,
		ChannelOfficial:    uterRouteOfficialReferenceProvider(),
	}
	return service.ResolveOfficialCatalogWithInputs(pricingSource, service.OfficialDisplay, inputs).Prices
}

// mergeOfficialPriceSourcesForSource applies the source-independent official
// reference order. The source argument is retained for call-site compatibility;
// `channel` is a display option and must not outrank vendor, aggregated or
// preset official prices. Kept pure for testing.
func mergeOfficialPriceSourcesForSource(
	_source string,
	catalogue, channel, fallback map[string]map[string]float64,
) map[string]map[string]float64 {
	return mergeOfficialPriceSources(catalogue, channel, fallback)
}

// mergeOfficialPriceSources 保留测试兼容包装；唯一实现已下沉到 service catalog。
// 它不产生第二套规则，只是让既有纯函数测试继续验证同一份实现。
func mergeOfficialPriceSources(catalogue, channel, fallback map[string]map[string]float64) map[string]map[string]float64 {
	return service.MergeOfficialCatalogSources(catalogue, channel, fallback)
}

// overlayChannelOfficialPrices publishes the SINGLE global official price.
//
// Product rule (2026-12-02): 官方价全局唯一，渠道价跟着渠道走. A channel row's
// quote is a CHANNEL price, never an official price — even when the upstream
// called it `ChannelOfficial*`. The old code used those fields as a last-resort
// fallback to BUILD an official price for models the catalogue did not cover.
// That made the same model's official price depend on which channel happened to
// be selected (glm-5, deepseek-v4-flash, MiniMax-M2.5) and gave CHANNEL_QUOTE /
// RATIO_ONLY rows an official basis they do not legitimately have.
//
// The only remaining job here is dimension completion: when the catalogue has
// already resolved the input basis and the channel row describes the SAME basis
// within tolerance, publish the dimensions the catalogue omitted (e.g. an
// authoritative cache price). A row with no global official price contributes
// nothing — the plaza shows "-" and computes no badge, fail-closed.
func overlayChannelOfficialPrices(
	pricing []model.Pricing,
	official map[string]map[string]float64,
) map[string]map[string]float64 {
	if official == nil {
		official = map[string]map[string]float64{}
	}
	for _, item := range pricing {
		if item.ChannelPriceName == "" {
			continue
		}
		// 方案 §5.3：百炼帮助中心对阿里自有模型是官方价，对第三方模型只是
		// 百炼渠道报价。即使上游 display 契约误带 verified，也不能让第三方
		// 模型进入全局官方价。
		if model.IsBailianHelpCenterOfficialSource(item.ChannelOfficialSource) &&
			!model.IsAlibabaOwnedBailianModel(item.ModelName, item.ModelProvider) {
			continue
		}
		existing, ok := official[item.ModelName]
		if !ok || len(existing) == 0 {
			// 只有第一手官方快照才能补上目录缺失的全局官方价。普通渠道报价
			// 仍不得冒充官方价，与标注门禁共用 ChannelOfficialVerified 标记。
			if !item.ChannelOfficialVerified {
				continue
			}
			entry := officialEntryFromChannelDisplay(item)
			if len(entry) > 0 {
				official[item.ModelName] = entry
			}
			continue
		}
		official[item.ModelName] = fillMissingOfficialDimensionsFromChannel(existing, item)
	}
	return official
}

// officialEntryFromChannelDisplay 把统一显示契约里的官方字段翻译成
// official_prices 的键名。它只读 channelPriceDisplayView 已写入的字段，
// 不再解析第二种价格口径；没有第一手官方标记的行不会走到这里。
func officialEntryFromChannelDisplay(item model.Pricing) map[string]float64 {
	return officialEntryFromChannelPrice(model.PricingChannelPrice{
		OfficialModelRatio:           item.ChannelOfficialModelRatio,
		OfficialCompletionRatio:      item.ChannelOfficialCompletionRatio,
		OfficialCacheRatio:           item.ChannelOfficialCacheRatio,
		OfficialCreateCacheRatio:     item.ChannelOfficialCreateCacheRatio,
		OfficialModelPrice:           item.ChannelOfficialModelPrice,
		OfficialPerSecondUSD:         item.ChannelOfficialPerSecondUSD,
		OfficialUnit:                 item.ChannelOfficialUnit,
		OfficialImageRatio:           item.ChannelOfficialImageRatio,
		OfficialImageOutputRatio:     item.ChannelOfficialImageOutputRatio,
		OfficialImageCacheRatio:      item.ChannelOfficialImageCacheRatio,
		OfficialCreateCache1hRatio:   item.ChannelOfficialCreateCache1hRatio,
		OfficialCreateCache12hRatio:  item.ChannelOfficialCreateCache12hRatio,
		OfficialAudioRatio:           item.ChannelOfficialAudioRatio,
		OfficialAudioCompletionRatio: item.ChannelOfficialAudioCompletionRatio,
	}, nil)
}

// officialEntryFromChannelPrice 把统一显示契约 PricingChannelPrice 的官方
// 字段翻译成 official_prices 键名。定价广场主接口与比较 API 共用这一份转换，
// 防止影子比对因两套官方价映射产生假差异。
func officialEntryFromChannelPrice(price model.PricingChannelPrice, global map[string]float64) map[string]float64 {
	entry := make(map[string]float64, len(global)+8)
	for key, value := range global {
		entry[key] = value
	}
	add := func(key string, value float64) {
		if value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0) {
			entry[key] = value
		}
	}
	addPtr := func(key string, value *float64) {
		if value != nil {
			add(key, *value)
		}
	}
	if price.OfficialModelRatio > 0 {
		add("model_ratio", price.OfficialModelRatio)
		add("completion_ratio", price.OfficialCompletionRatio)
		add("cache_ratio", price.OfficialCacheRatio)
		add("create_cache_ratio", price.OfficialCreateCacheRatio)
		addPtr("image_ratio", price.OfficialImageRatio)
		addPtr("image_output_ratio", price.OfficialImageOutputRatio)
		addPtr("image_cache_ratio", price.OfficialImageCacheRatio)
		addPtr("create_cache_1h_ratio", price.OfficialCreateCache1hRatio)
		addPtr("create_cache_12h_ratio", price.OfficialCreateCache12hRatio)
		addPtr("audio_ratio", price.OfficialAudioRatio)
		addPtr("audio_completion_ratio", price.OfficialAudioCompletionRatio)
	}
	add("official_price_per_second", price.OfficialPerSecondUSD)
	if price.OfficialModelPrice > 0 {
		add("model_price", price.OfficialModelPrice)
		if strings.EqualFold(strings.TrimSpace(price.OfficialUnit), "per_image") {
			add("official_price_per_image", price.OfficialModelPrice)
		}
	}
	return entry
}

// guardedOfficialEntryFromChannelPrice is the SINGLE official-basis gate used
// by the channel-filtered comparison API. It mirrors the plaza's global-official
// rule (overlayChannelOfficialPrices): a channel row is a CHANNEL price and may
// never replace an already resolved global official price. It may only
//   - fill dimensions the global entry omitted, when both describe the SAME
//     input basis (officialBasisWithinTolerance), or
//   - seed the basis when the global entry is absent AND the row is a verified
//     first-hand official snapshot (OfficialVerified).
//
// This closes the P0 path where a Uter Route row's OfficialModelRatio silently
// overwrote the vendor/Models.dev official price and changed the badge divisor
// just because the user switched channels.
func guardedOfficialEntryFromChannelPrice(modelName string, row model.PricingChannelPrice, global map[string]float64) map[string]float64 {
	if len(global) > 0 {
		// Global official price wins. Only a verified first-hand row may add
		// missing dimensions, and even then it must never overwrite a key.
		if !comparisonOfficialVerified(modelName, row) ||
			!officialBasisWithinTolerance(global, row.OfficialModelRatio) {
			return cloneOfficialEntry(global)
		}
		carrier := model.Pricing{
			ChannelOfficialModelRatio:           row.OfficialModelRatio,
			ChannelOfficialCompletionRatio:      row.OfficialCompletionRatio,
			ChannelOfficialCacheRatio:           row.OfficialCacheRatio,
			ChannelOfficialCreateCacheRatio:     row.OfficialCreateCacheRatio,
			ChannelOfficialImageRatio:           row.OfficialImageRatio,
			ChannelOfficialImageOutputRatio:     row.OfficialImageOutputRatio,
			ChannelOfficialImageCacheRatio:      row.OfficialImageCacheRatio,
			ChannelOfficialCreateCache1hRatio:   row.OfficialCreateCache1hRatio,
			ChannelOfficialCreateCache12hRatio:  row.OfficialCreateCache12hRatio,
			ChannelOfficialAudioRatio:           row.OfficialAudioRatio,
			ChannelOfficialAudioCompletionRatio: row.OfficialAudioCompletionRatio,
		}
		return fillMissingOfficialDimensionsFromChannel(global, carrier)
	}
	// No global official price: only a verified first-hand snapshot may seed it.
	// A mere channel quote (OfficialVerified=false) contributes nothing, so the
	// comparison engine hides the badge (NOT_COMPARABLE) instead of inventing
	// an official basis from a channel quote.
	if !comparisonOfficialVerified(modelName, row) {
		return map[string]float64{}
	}
	return officialEntryFromChannelPrice(row, nil)
}

// comparisonOfficialVerified 是渠道行作为当前有效官方价第一手证据的统一门禁。
// 必须同时满足：来源身份正确、OfficialVerified=true、
// VerificationStatus=VERIFIED、FreshnessState=CURRENT_VERIFIED。
//
// 百炼帮助中心只对阿里自有模型是官方价；第三方模型即使上游误带
// verified，也只能是渠道报价。
func comparisonOfficialVerified(
	modelName string,
	row model.PricingChannelPrice,
) bool {
	if !model.OfficialPriceCurrentVerified(
		row.OfficialVerified,
		row.OfficialVerificationStatus,
		row.OfficialFreshnessState,
	) {
		return false
	}

	if model.IsBailianHelpCenterOfficialSource(row.OfficialSource) &&
		!model.IsAlibabaOwnedBailianModel(modelName, row.ModelProvider) {
		return false
	}

	return true
}

// cloneOfficialEntry returns an independent copy so callers never mutate a
// cached preset map (preset entries live in a shared cache).
func cloneOfficialEntry(entry map[string]float64) map[string]float64 {
	cloned := make(map[string]float64, len(entry))
	for key, value := range entry {
		cloned[key] = value
	}
	return cloned
}

// officialBasisTolerance is the shared window for deciding that two official
// quotes describe the same input price. It absorbs snapshot precision
// differences (glm-5.3 preset 0.5997001 vs channel 0.595) while rejecting
// genuinely different official sources.
const officialBasisTolerance = service.OfficialBasisTolerance

// officialBasisWithinTolerance reports whether a resolved official entry and a
// channel row describe the same input price. Every dimension ratio is relative
// to its own source's model_ratio (input), so grafting ratios across different
// inputs would price the dimension against the wrong basis. The tolerance
// window keeps the fill fail-closed against cross-source contamination.
func officialBasisWithinTolerance(entry map[string]float64, channelModelRatio float64) bool {
	base, ok := entry["model_ratio"]
	if !ok || base <= 0 || channelModelRatio <= 0 {
		return false
	}
	return math.Abs(base-channelModelRatio)/base <= officialBasisTolerance
}

// fillMissingOfficialDimensionsFromChannel publishes cache/visual dimensions
// that a higher-priority preset omitted, but only when the input basis agrees.
// It returns the original map unchanged when nothing can be safely added and
// never mutates it in place: preset entries live in a shared cache, so an
// in-place write would leak one model's fallback into concurrent requests.
func fillMissingOfficialDimensionsFromChannel(entry map[string]float64, item model.Pricing) map[string]float64 {
	if !officialBasisWithinTolerance(entry, item.ChannelOfficialModelRatio) {
		return entry
	}
	fills := make(map[string]float64)
	add := func(key string, value float64) {
		if value > 0 {
			if _, exists := entry[key]; !exists {
				fills[key] = value
			}
		}
	}
	addPtr := func(key string, value *float64) {
		if value != nil {
			add(key, *value)
		}
	}
	add("completion_ratio", item.ChannelOfficialCompletionRatio)
	add("cache_ratio", item.ChannelOfficialCacheRatio)
	add("create_cache_ratio", item.ChannelOfficialCreateCacheRatio)
	addPtr("image_ratio", item.ChannelOfficialImageRatio)
	addPtr("image_output_ratio", item.ChannelOfficialImageOutputRatio)
	addPtr("image_cache_ratio", item.ChannelOfficialImageCacheRatio)
	addPtr("create_cache_1h_ratio", item.ChannelOfficialCreateCache1hRatio)
	addPtr("create_cache_12h_ratio", item.ChannelOfficialCreateCache12hRatio)
	addPtr("audio_ratio", item.ChannelOfficialAudioRatio)
	addPtr("audio_completion_ratio", item.ChannelOfficialAudioCompletionRatio)
	if len(fills) == 0 {
		return entry
	}
	merged := make(map[string]float64, len(entry)+len(fills))
	for key, value := range entry {
		merged[key] = value
	}
	for key, value := range fills {
		merged[key] = value
	}
	return merged
}

func addOfficialRatioFill(entry map[string]float64, key string, ratio *float64) {
	if ratio != nil && *ratio > 0 {
		entry[key] = *ratio
	}
}

// overlaySyncedOfficialRatios fills official reference dimensions that the
// external preset catalogues and the upstream channel price never carry from
// the synced pricing tables maintained on the admin Models page (AudioRatio /
// AudioCompletionRatio / ImageRatio).
//
// gemini-4-neon is the motivating case: the catalogue resolves input/output/
// cache but carries no audio price, and DreamRouter's upstream ratio has no
// `ai` term either, so neither source can produce an official audio price.
// The synced table holds audio_ratio=1, which is the authoritative official
// basis the operator configured. Without this fill the plaza shows a full Uter
// audio price and a "-" official price with no discount badge.
//
// Contract:
//   - only genuinely undefined dimensions are added; a value already resolved
//     by a higher-priority source (vendor / aggregate / preset / channel) is
//     never overwritten;
//   - only strictly positive, finite ratios are trusted;
//   - a model with no resolved official entry at all is left alone — a lone
//     audio ratio cannot establish an input basis, so fail closed;
//   - entries are cloned before mutation because preset entries live in a
//     shared cache read by concurrent requests and the admin editor.
func overlaySyncedOfficialRatios(
	pricing []model.Pricing,
	official map[string]map[string]float64,
) map[string]map[string]float64 {
	return overlaySyncedOfficialRatiosWithTables(
		pricing, official,
		ratio_setting.GetAudioRatioCopy(),
		ratio_setting.GetAudioCompletionRatioCopy(),
		ratio_setting.GetImageRatioCopy(),
	)
}

// overlaySyncedOfficialRatiosWithTables is the pure part, kept separate so the
// dimension-fill contract can be tested without touching global pricing tables.
func overlaySyncedOfficialRatiosWithTables(
	pricing []model.Pricing,
	official map[string]map[string]float64,
	audio, audioCompletion, image map[string]float64,
) map[string]map[string]float64 {
	if official == nil {
		official = map[string]map[string]float64{}
	}

	for _, item := range pricing {
		modelName := item.ModelName
		if modelName == "" {
			continue
		}
		fill := make(map[string]float64, 3)
		addSyncedOfficialRatio(fill, "audio_ratio", audio[modelName])
		addSyncedOfficialRatio(fill, "audio_completion_ratio", audioCompletion[modelName])
		addSyncedOfficialRatio(fill, "image_ratio", image[modelName])
		if len(fill) == 0 {
			continue
		}
		entry, exists := official[modelName]
		if !exists || len(entry) == 0 {
			continue
		}
		cloned := make(map[string]float64, len(entry)+len(fill))
		for key, value := range entry {
			cloned[key] = value
		}
		for key, value := range fill {
			if _, defined := cloned[key]; !defined {
				cloned[key] = value
			}
		}
		official[modelName] = cloned
	}
	return official
}

func addSyncedOfficialRatio(entry map[string]float64, key string, value float64) {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return
	}
	if _, exists := entry[key]; !exists {
		entry[key] = value
	}
}

func ResetModelRatio(c *gin.Context) {
	defaultStr := ratio_setting.DefaultModelRatio2JSONString()
	err := model.UpdateOption("ModelRatio", defaultStr)
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	err = ratio_setting.UpdateModelRatioByJSONString(defaultStr)
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"success": true,
		"message": i18n.T(c, i18n.MsgPricingReset_ratio_success),
	})
}

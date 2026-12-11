package model

import "strings"

// 本文件定义 Uter-Router 保真镜像 L2 展示契约。
// 该契约由上游 L0/L1 纯函数派生，是定价卡片、详情页与比较 API 的唯一消费源；
// 它不覆盖 MirrorSpec 原语，也不产生第二套价格。

// UterRouteMirrorViewDimension 是一个逐维价格，单位与来源必须一起消费，
// 禁止把不同单位的维度相加或压成单一标量。
type UterRouteMirrorViewDimension struct {
	Key     string  `json:"key"`
	Present bool    `json:"present"`
	Value   float64 `json:"value"`
	Unit    string  `json:"unit"`
	Source  string  `json:"source,omitempty"`
}

// UterRouteMirrorViewTier 是表达式中的一个完整档位，逐档保留全部维度。
type UterRouteMirrorViewTier struct {
	Label      string                         `json:"label"`
	Body       string                         `json:"body,omitempty"`
	Dimensions []UterRouteMirrorViewDimension `json:"dimensions,omitempty"`
	Comparable bool                           `json:"comparable"`
}

// UterRouteMirrorViewGroupPrice 是某等级下某分组的逐维镜像价。
// 分组价格与选中分组解耦：视图完整保留模型的全部可用分组，
// 计费时再由唯一择组规则选出实际结算组。
type UterRouteMirrorViewGroupPrice struct {
	Level      string                         `json:"level"`
	Group      string                         `json:"group"`
	Ratio      float64                        `json:"ratio"`
	Billable   bool                           `json:"billable"`
	Dimensions []UterRouteMirrorViewDimension `json:"dimensions,omitempty"`
}

// UterRouteMirrorViewSelectedGroup 记录唯一择组规则在该等级下选出的结算组。
type UterRouteMirrorViewSelectedGroup struct {
	Level string  `json:"level"`
	Group string  `json:"group"`
	Ratio float64 `json:"ratio"`
}

// UterRouteMirrorViewRule 保留一种上游计价规则的条件原文，
// 包括时间、长度、请求规则、按秒与按张规则。
type UterRouteMirrorViewRule struct {
	Kind      string `json:"kind"`
	Condition string `json:"condition"`
	Source    string `json:"source,omitempty"`
}

// UterRouteMirrorViewMetadata 保留与价格身份相关的上游元数据。
type UterRouteMirrorViewMetadata struct {
	VendorID           int      `json:"vendor_id,omitempty"`
	OwnerBy            string   `json:"owner_by,omitempty"`
	EnableGroups       []string `json:"enable_groups,omitempty"`
	SupportedEndpoints []string `json:"supported_endpoints,omitempty"`
}

// UterRouteMirrorViewCompleteness 是可验收的完整性证据。
// 任一期望数量未对齐都表示该行没有完全镜像，必须失败关闭。
type UterRouteMirrorViewCompleteness struct {
	ExpectedTierCalls int  `json:"expected_tier_calls"`
	ResolvedTierCalls int  `json:"resolved_tier_calls"`
	ExpectedGroups    int  `json:"expected_groups"`
	ResolvedGroups    int  `json:"resolved_groups"`
	ExpectedLevels    int  `json:"expected_levels"`
	SelectedGroups    int  `json:"selected_groups"`
	VerbatimOK        bool `json:"verbatim_ok"`
}

// OK 判断镜像视图是否满足全档位、全分组、全等级的硬性要求。
func (c UterRouteMirrorViewCompleteness) OK() bool {
	return c.ExpectedTierCalls == c.ResolvedTierCalls &&
		c.ExpectedGroups == c.ResolvedGroups &&
		c.ExpectedLevels == c.SelectedGroups &&
		c.VerbatimOK
}

// UterRouteMirrorPriceView 是 L2 唯一展示与比较契约。
// Currency 恒为 USD；FXApplied 恒为 false，⑤优特进价的汇率换算不属于本视图。
type UterRouteMirrorPriceView struct {
	ModelName        string                             `json:"model_name"`
	Fingerprint      string                             `json:"fingerprint,omitempty"`
	PricingVersion   string                             `json:"pricing_version,omitempty"`
	SourcePath       string                             `json:"source_path,omitempty"`
	Mode             string                             `json:"mode"`
	PriceTypes       []string                           `json:"price_types,omitempty"`
	Currency         string                             `json:"currency"`
	FXApplied        bool                               `json:"fx_applied"`
	RawExpression    string                             `json:"raw_expression,omitempty"`
	ExpressionHash   string                             `json:"expression_hash,omitempty"`
	ExpressionStatus string                             `json:"expression_status,omitempty"`
	Rules            []UterRouteMirrorViewRule          `json:"rules,omitempty"`
	Catalogue        []UterRouteMirrorViewDimension     `json:"catalogue,omitempty"`
	Tiers            []UterRouteMirrorViewTier          `json:"tiers,omitempty"`
	GroupPrices      []UterRouteMirrorViewGroupPrice    `json:"group_prices,omitempty"`
	SelectedGroups   []UterRouteMirrorViewSelectedGroup `json:"selected_groups,omitempty"`
	Metadata         UterRouteMirrorViewMetadata        `json:"metadata,omitempty"`
	Completeness     UterRouteMirrorViewCompleteness    `json:"completeness"`
}

// CardTier 把镜像目录价转换成定价卡片的②/③显示档。
// 多单位维度各自落到独立字段，PerUnitUSD 仅在非 token 单位下使用。
func (v *UterRouteMirrorPriceView) CardTier() *ChannelPricingTier {
	if v == nil || len(v.Catalogue) == 0 {
		return nil
	}
	tier := &ChannelPricingTier{Unit: "per_1m_token", RangeName: "card_original"}
	for _, dim := range v.Catalogue {
		if !dim.Present {
			continue
		}
		switch dim.Key {
		case "input":
			tier.InputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "output":
			tier.OutputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "cache_read":
			tier.CachePerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "cache_write":
			tier.CreateCachePerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "cache_write_1h":
			tier.CreateCache1hPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "cache_write_12h":
			tier.CreateCache12hPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "image_input":
			tier.ImageInputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "image_output":
			tier.ImageOutputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "image_cache":
			tier.ImageCachePerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "audio_input":
			tier.AudioInputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "audio_output":
			tier.AudioOutputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		// cache_storage（缓存存储价）是独立计费维度，不能写进缓存读取价：
		// 维度按字母序时 cache_storage 排在 cache_read 之后，写入会覆盖已解析
		// 的 cache_read，把 gemini-3.1-flash-lite 的②从 0.025 污染成 0.5。
		// ChannelPricingTier 无独立存储价字段，这里 fail-closed 不落字段。
		case "cache_storage":
			// 独立维度，忽略；禁止覆盖 CachePerMillionUSD。
		case "per_second", "per_image", "per_call":
			tier.Unit = dim.Key
			tier.PerUnitUSD = MoneyFromFloatPtr(&dim.Value)
		}
	}
	return tier
}

// CardOriginalTiers 生成比较 API 使用的②完整档位。
// 只有单单位档位才产生标量 USD；多单位档位继续逐维展示，
// 比较引擎在读到 nil 档位时失败关闭，不会用假标量比价。
func (v *UterRouteMirrorPriceView) CardOriginalTiers() []PricingOfficialTier {
	if v == nil || len(v.Tiers) == 0 {
		return nil
	}
	out := make([]PricingOfficialTier, 0, len(v.Tiers))
	for _, tier := range v.Tiers {
		if len(tier.Dimensions) != 1 {
			continue
		}
		dim := tier.Dimensions[0]
		if !dim.Present || dim.Value <= 0 {
			continue
		}
		out = append(out, PricingOfficialTier{
			Label: tier.Label, USD: dim.Value,
			Dimension: mirrorTierDimension(dim.Unit), Currency: "USD", Source: "mirror_price_view",
		})
	}
	return out
}

// GroupTier 返回指定等级、指定分组的逐维镜像价。
// level 为空时回退 default；分组为空时返回该等级唯一择组结果。
func (v *UterRouteMirrorPriceView) GroupTier(level, group string) *ChannelPricingTier {
	if v == nil {
		return nil
	}
	if level == "" {
		level = "default"
	}
	if group == "" {
		for _, selected := range v.SelectedGroups {
			if selected.Level == level {
				group = selected.Group
				break
			}
		}
	}
	for _, priced := range v.GroupPrices {
		if priced.Level == level && priced.Group == group {
			return mirrorDimsToTier(priced.Dimensions)
		}
	}
	return nil
}

// GroupTiers 返回指定等级下全部分组的逐维镜像价，供详情页展示多分组。
func (v *UterRouteMirrorPriceView) GroupTiers(level string) []ChannelPricingTier {
	if v == nil {
		return nil
	}
	if level == "" {
		level = "default"
	}
	out := make([]ChannelPricingTier, 0, len(v.GroupPrices))
	for _, priced := range v.GroupPrices {
		if priced.Level == level {
			out = append(out, *mirrorDimsToTier(priced.Dimensions))
		}
	}
	return out
}

// GroupTiersFor returns the exact user-level/upstream-group price. A grouped
// billable row must not borrow another group's tiers just because both belong
// to the same user level.
func (v *UterRouteMirrorPriceView) GroupTiersFor(level, group string) []ChannelPricingTier {
	if v == nil {
		return nil
	}
	if level == "" {
		level = "default"
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return nil
	}
	out := make([]ChannelPricingTier, 0, 1)
	for _, priced := range v.GroupPrices {
		if priced.Level != level || !strings.EqualFold(strings.TrimSpace(priced.Group), group) {
			continue
		}
		// 分组价必须按全部表达式档位逐档缩放，不能只保留默认档标量：
		// 480p/768p、standard/long_context 等档位标签是计费身份的一部分。
		if len(v.Tiers) > 0 {
			for _, tier := range v.Tiers {
				scaled := make([]UterRouteMirrorViewDimension, 0, len(tier.Dimensions))
				for _, dim := range tier.Dimensions {
					dim.Value *= priced.Ratio
					scaled = append(scaled, dim)
				}
				pricedTier := mirrorDimsToTier(scaled)
				pricedTier.RangeName = tier.Label
				out = append(out, *pricedTier)
			}
			continue
		}
		out = append(out, *mirrorDimsToTier(priced.Dimensions))
	}
	return out
}

// ScaledTiers 把表达式全部档位按该等级的唯一择组倍率缩放，
// 生成④渠道售价的逐档真值；档位标签保持上游原样（480p/720p/long_context 等）。
func (v *UterRouteMirrorPriceView) ScaledTiers(level string) []ChannelPricingTier {
	if v == nil || len(v.Tiers) == 0 {
		return nil
	}
	if level == "" {
		level = "default"
	}
	ratio := 1.0
	for _, selected := range v.SelectedGroups {
		if selected.Level == level && selected.Ratio > 0 {
			ratio = selected.Ratio
			break
		}
	}
	out := make([]ChannelPricingTier, 0, len(v.Tiers))
	for _, tier := range v.Tiers {
		scaled := make([]UterRouteMirrorViewDimension, 0, len(tier.Dimensions))
		for _, dim := range tier.Dimensions {
			dim.Value *= ratio
			scaled = append(scaled, dim)
		}
		priced := mirrorDimsToTier(scaled)
		priced.RangeName = tier.Label
		out = append(out, *priced)
	}
	return out
}

func mirrorDimsToTier(dims []UterRouteMirrorViewDimension) *ChannelPricingTier {
	tier := &ChannelPricingTier{Unit: "per_1m_token", RangeName: "mirror_group"}
	for _, dim := range dims {
		if !dim.Present {
			continue
		}
		switch dim.Key {
		case "input":
			tier.InputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "output":
			tier.OutputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "cache_read":
			tier.CachePerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "cache_write":
			tier.CreateCachePerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "cache_write_1h":
			tier.CreateCache1hPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "cache_write_12h":
			tier.CreateCache12hPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "image_input":
			tier.ImageInputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "image_output":
			tier.ImageOutputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "image_cache":
			tier.ImageCachePerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "audio_input":
			tier.AudioInputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		case "audio_output":
			tier.AudioOutputPerMillionUSD = MoneyFromFloatPtr(&dim.Value)
		// 同 CardTier：cache_storage 是独立计费维度，禁止覆盖缓存读取价。
		// gemini-3.1-flash-lite 的④渠道售价曾因此从 0.01875 变成 0.375，
		// 折扣比例被算成 20 倍。无独立字段时忽略，不放进 CachePerMillionUSD。
		case "cache_storage":
			// 独立维度，忽略；禁止覆盖 CachePerMillionUSD。
		case "per_second", "per_image", "per_call":
			tier.Unit = dim.Key
			tier.PerUnitUSD = MoneyFromFloatPtr(&dim.Value)
		}
	}
	return tier
}

func mirrorTierDimension(unit string) string {
	switch unit {
	case "usd_per_second":
		return "per_second"
	case "usd_per_image":
		return "per_image"
	case "usd_per_call":
		return "per_call"
	default:
		return "per_1m_token"
	}
}

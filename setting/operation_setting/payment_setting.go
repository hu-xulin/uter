package operation_setting

import (
	"math"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/setting/config"
)

type PaymentSetting struct {
	AmountOptions  []int           `json:"amount_options"`
	AmountDiscount map[int]float64 `json:"amount_discount"` // 充值金额对应的折扣，例如 100 元 0.9 表示 100 元充值享受 9 折优惠

	// OrderTitlePrefix 是境内网关（支付宝 / 微信支付）订单标题里的品牌前缀，
	// 标题最终形如「<前缀> 充值 68.80 元」——金额恒为人民币实付金额，不由运营填写。
	// 留空时回退 common.EmailBrandName，保证升级后行为与历史一致。
	OrderTitlePrefix string `json:"order_title_prefix"`

	ComplianceConfirmed    bool   `json:"compliance_confirmed"`
	ComplianceTermsVersion string `json:"compliance_terms_version"`
	ComplianceConfirmedAt  int64  `json:"compliance_confirmed_at"`
	ComplianceConfirmedBy  int    `json:"compliance_confirmed_by"`
	ComplianceConfirmedIP  string `json:"compliance_confirmed_ip"`

	// 易支付签名方式：MD5 使用 EpayKey；RSA 使用商户私钥签名请求、平台公钥验证回调。
	EpaySignType           string `json:"epay_sign_type"`
	EpayMerchantPrivateKey string `json:"epay_merchant_private_key"`
	EpayPlatformPublicKey  string `json:"epay_platform_public_key"`
}

const CurrentComplianceTermsVersion = "v1"

const (
	EpaySignTypeMD5 = "MD5"
	EpaySignTypeRSA = "RSA"

	EpaySignTypeOptionKey           = "payment_setting.epay_sign_type"
	EpayMerchantPrivateKeyOptionKey = "payment_setting.epay_merchant_private_key"
	EpayPlatformPublicKeyOptionKey  = "payment_setting.epay_platform_public_key"
)

// 订单标题（支付宝 subject / 微信支付 description）的长度与字符约束。
//
// 两个网关的上限不同，配置按交集收敛，保证同一份前缀在两条通道都不会被拒：
//   - 支付宝 alipay.trade.page.pay 的 subject：256 字符，且不可使用特殊字符（如 / = &）。
//   - 微信支付 APIv3 的 description：127 字符。
//
// 总标题 = 前缀 + 「 充值 <金额> 元」，后缀最长为 18 字符（金额最多 12 位），
// 因此前缀上限取 100 字符，留出余量。
const (
	// PaymentOrderTitlePrefixOptionKey 是「支付设置 → 订单标题前缀」的配置键。
	PaymentOrderTitlePrefixOptionKey = "payment_setting.order_title_prefix"
	// PaymentOrderTitleMaxLength 是网关允许的订单标题总长度（取两网关交集）。
	PaymentOrderTitleMaxLength = 127
	// PaymentOrderTitlePrefixMaxLength 是前缀允许的最大字符数。
	PaymentOrderTitlePrefixMaxLength = 100
)

// paymentOrderTitleForbiddenRunes 是会被网关拒绝、或会破坏表单编码的字符。
// 支付宝文档明确 subject「不可使用特殊字符，如 /,=,& 等」。
const paymentOrderTitleForbiddenRunes = `/=&?#%+<>"'|`

// 默认配置
var paymentSetting = PaymentSetting{
	AmountOptions:  []int{10, 20, 50, 100, 200, 500},
	AmountDiscount: map[int]float64{},
	// 没有保存过签名方式的站点按 MD5 运行，升级后行为不变。
	EpaySignType: EpaySignTypeMD5,
}

// PaymentOrderTitlePrefix 返回运营配置的订单标题前缀；未配置时回退品牌名。
func PaymentOrderTitlePrefix() string {
	if prefix := strings.TrimSpace(paymentSetting.OrderTitlePrefix); prefix != "" {
		return prefix
	}
	return common.EmailBrandName
}

// ValidatePaymentOrderTitlePrefix 校验订单标题前缀：长度上限 + 网关禁用字符。
//
// 空值合法（表示使用默认品牌名）；前后空格会被忽略，不做静默改写。
func ValidatePaymentOrderTitlePrefix(value string) error {
	prefix := strings.TrimSpace(value)
	if prefix == "" {
		return nil
	}
	if utf8.RuneCountInString(prefix) > PaymentOrderTitlePrefixMaxLength {
		return common.NewMessage("Order title prefix must be at most {{max}} characters", map[string]any{"max": PaymentOrderTitlePrefixMaxLength})
	}
	for _, r := range prefix {
		if r < 0x20 || r == 0x7f {
			return common.NewMessage("Order title prefix must not contain control characters")
		}
		if strings.ContainsRune(paymentOrderTitleForbiddenRunes, r) {
			return common.NewMessage("Order title prefix must not contain any of these characters: {{chars}}", map[string]any{"chars": paymentOrderTitleForbiddenRunes})
		}
	}
	return nil
}

func init() {
	// 注册到全局配置管理器
	config.GlobalConfig.Register("payment_setting", &paymentSetting)
}

func GetPaymentSetting() *PaymentSetting {
	return &paymentSetting
}

// ValidateEpaySignOption checks a change to the Epay signing settings against
// the saved ones. While RSA is active both keys must parse; under MD5 only a
// newly entered key is checked.
func ValidateEpaySignOption(key, value string) error {
	if key != EpaySignTypeOptionKey && key != EpayMerchantPrivateKeyOptionKey && key != EpayPlatformPublicKeyOptionKey {
		return nil
	}
	common.OptionMapRWMutex.RLock()
	signType := paymentSetting.EpaySignType
	privateKey := paymentSetting.EpayMerchantPrivateKey
	publicKey := paymentSetting.EpayPlatformPublicKey
	common.OptionMapRWMutex.RUnlock()
	switch key {
	case EpaySignTypeOptionKey:
		if value != EpaySignTypeMD5 && value != EpaySignTypeRSA {
			return common.NewMessage("Epay signature type must be MD5 or RSA")
		}
		signType = value
	case EpayMerchantPrivateKeyOptionKey:
		privateKey = value
	case EpayPlatformPublicKeyOptionKey:
		publicKey = value
	}
	rsaActive := signType == EpaySignTypeRSA
	if rsaActive || (key == EpayMerchantPrivateKeyOptionKey && strings.TrimSpace(value) != "") {
		if _, err := epay.ParseRSAPrivateKey(privateKey); err != nil {
			return common.NewMessage("The Epay merchant private key is missing or invalid")
		}
	}
	if rsaActive || (key == EpayPlatformPublicKeyOptionKey && strings.TrimSpace(value) != "") {
		if _, err := epay.ParseRSAPublicKey(publicKey); err != nil {
			return common.NewMessage("The Epay platform public key is missing or invalid")
		}
	}
	return nil
}

// PaymentSiteAddress 支付站点地址（站点根，形如 https://uter.cc，不带路径）。
//
// 用途：拼接各支付渠道的「同步回跳地址」——支付宝手机网站支付的 return_url / quit_url、
// 微信 H5 支付的 wap_url / redirect_url、Stripe 的 success_url / cancel_url、
// 以及额度告警通知里给用户的充值链接。
//
// 为什么需要单独配置：境内支付（支付宝手机网站支付、微信 H5 支付）要求发起支付的域名
// 已完成 ICP 备案且备案主体与商户主体一致，而主站域名（如 .ai 后缀）不在工信部批复名单
// 内、永远备不了案。此时主站继续用 Server Address，另用一个已备案域名承载支付即可，
// 不必把整个 Server Address 改掉（那会连带影响 API 基址、OAuth 回调、Passkey 等）。
//
// 留空时回退到系统 Server Address，保持既有行为。
//
// ⚠️ 异步回调地址（notify_url）不走这里，由 CustomCallbackAddress 控制。
var PaymentSiteAddress = ""

func IsPaymentComplianceConfirmed() bool {
	return paymentSetting.ComplianceConfirmed &&
		paymentSetting.ComplianceTermsVersion == CurrentComplianceTermsVersion
}

// ---------------------------------------------------------------------------
// 支付网关计价与支付方式配置
//
// 计价体系由三个值串成一条链，全部由 service.StartExchangeRateSync 定时维护：
//
//	A = USDExchangeRate  「货币展示」里的美元汇率，取外部行情（USD→CNY），每 10 分钟刷新。
//	B = Price            「支付网关」里的定价（本地货币 / 美元），恒等于 A + PriceAdjustmentRate，
//	                     每 10 分钟随 A 重算。所有按人民币结算的支付方式（支付宝 / 微信 /
//	                     Epay）下单金额都按 B 计算。
//	C                    钱包页展示与结算用的汇率，直接取 B（/api/status 的 price 字段），
//	                     因此钱包「$10 → 应付 ¥X」与后端实扣金额天然一致。
//
// 历史包袱：A 与 B 曾经是两个互不相干的手工配置项，管理员只改其中一个就会造成
// 「钱包显示按 A、实扣按 B」的错位。现在 B 不再是独立配置，而是 A 的派生值。
const (
	// DefaultUSDExchangeRate 是行情拿不到时的兜底汇率。
	DefaultUSDExchangeRate = 7.3
	// DefaultPriceAdjustmentRate 是运营未配置时的默认偏移（+0.2）。
	DefaultPriceAdjustmentRate = 0.2
	// PriceAdjustmentRateOptionKey 是运营在后台配置的唯一可写计价键。A 与 B 都是
	// 派生值，运营不能直接写；只能指定「在自动行情基础上加/减多少」。
	PriceAdjustmentRateOptionKey = "PriceAdjustmentRate"
	// MaxPriceAdjustmentRateMagnitude 限制有符号偏移的绝对幅度，防止误填把
	// 实付金额拉到离谱的区间。
	MaxPriceAdjustmentRateMagnitude = 5.0
)

// PriceAdjustmentRate 是 B 相对 A 的**有符号**调整量：B = A + PriceAdjustmentRate。
// 运营通过 PriceAdjustmentRateOptionKey 配置；未配置时为 +0.2（覆盖通道手续费）。
var PriceAdjustmentRate = DefaultPriceAdjustmentRate

// ValidatePriceAdjustmentRate 校验有符号偏移：必须为有限数且绝对幅度受限。
// 最终价格为正由 DerivedPriceFromExchangeRate 兜底。
func ValidatePriceAdjustmentRate(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return common.NewMessage("Exchange rate adjustment must be a finite number")
	}
	if math.Abs(value) > MaxPriceAdjustmentRateMagnitude {
		return common.NewMessage("Exchange rate adjustment must be between {{min}} and {{max}}", map[string]any{
			"min": -MaxPriceAdjustmentRateMagnitude,
			"max": MaxPriceAdjustmentRateMagnitude,
		})
	}
	return nil
}

// ApplyPriceAdjustmentRateOption 应用运营保存的偏移量，并立即按当前行情 A 重算 B。
// 启动加载与运行时保存都经由 model.updateOptionMap 调用本函数。
func ApplyPriceAdjustmentRateOption(value string) error {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return common.NewMessage("Exchange rate adjustment must be a number")
	}
	if err := ValidatePriceAdjustmentRate(parsed); err != nil {
		return err
	}
	PriceAdjustmentRate = parsed
	Price = DerivedPriceFromExchangeRate(USDExchangeRate)
	return nil
}

var PayAddress = ""
var CustomCallbackAddress = ""
var EpayId = ""
var EpayKey = ""

// MinTopUp 是「支付网关」里的最低充值金额，单位跟随 QuotaDisplayType（USD/CNY 为
// 金额，TOKENS 为 token 数），允许两位小数（如 0.01）。
//
// 历史包袱：这里曾是 int，配置 0.01 时 strconv.Atoi 解析失败且 error 被丢弃，
// 值静默变成 0——最低额校验 req.Amount < getMinTopup() 恒假，下限被整个关掉。
// 现在改为 float64 且由 common.ParseTopUpAmountSetting 严格解析，非法值在保存前
// 就被拒绝，不再回退成 0。
var MinTopUp float64 = 1

// USDExchangeRate 即 A：面向用户展示的美元汇率（外部行情）。
var USDExchangeRate = DefaultUSDExchangeRate

// DefaultUterAPICreditPurchaseCostRate 是 Uter-API（xxapi.ai）充值成本率的默认值。
//
// xxapi.ai 以「¥1 到账 $1 额度美元」售卖，但运营实测充值 ¥51.52 才到账 $50
// 额度美元（港币/Stripe 通道成本），即每 1 额度美元实际成本 ¥1.0304。渠道价要
// 展示「真实渠道价」（以真实美元计）以及把 xxapi.ai 导出的额度美元账单行
// 归一化为真实美元时，都必须使用该系数：
//
//	真实渠道价 = 官方价(额度美元面值) × 分组倍率 × 充值成本率 ÷ USD 汇率
//
// 该值由后台「系统设置 → 渠道管理 → 优特-API → 充值成本率」配置，负数、零与
// 非有限值一律拒绝（validateOptionValue 守卫），避免把渠道价算成 0 或负数。
const DefaultUterAPICreditPurchaseCostRate = 1.0304

// UterAPICreditPurchaseCostRate 是 Uter-API 额度美元的真实充值成本率。
// 用于渠道价展示口径（NormalizedPricing.ChannelPrice）换算，以及供应商账单
// 导入时把额度美元归一化为真实美元（service/upstream_invoice.go）；它不改变
// 实际计费单价，也不允许被用来凭空生成或覆盖采购价。
var (
	uterAPICreditPurchaseCostRateMu    sync.RWMutex
	uterAPICreditPurchaseCostRateState = DefaultUterAPICreditPurchaseCostRate
)

// GetUterAPICreditPurchaseCostRate returns the current display conversion rate.
func GetUterAPICreditPurchaseCostRate() float64 {
	uterAPICreditPurchaseCostRateMu.RLock()
	defer uterAPICreditPurchaseCostRateMu.RUnlock()
	return uterAPICreditPurchaseCostRateState
}

// SetUterAPICreditPurchaseCostRate publishes the validated rate atomically.
func SetUterAPICreditPurchaseCostRate(rate float64) {
	uterAPICreditPurchaseCostRateMu.Lock()
	uterAPICreditPurchaseCostRateState = rate
	uterAPICreditPurchaseCostRateMu.Unlock()
}

// DefaultUterRouteCreditPurchaseCostRate 是 Uter Route（优特精选）额度美元的
// 充值成本率默认值：实测充值 ¥68.86 到账 $10 额度美元，即每 1 额度美元成本
// ¥6.886。Uter Route 与 Uter-API 是两个独立价格身份，必须各自持有成本率，
// 不能共用同一个全局值。该值由后台「系统设置 → 渠道管理 → 优特精选 → 充值
// 成本率」配置，空值/非法值一律回退该默认值。
const DefaultUterRouteCreditPurchaseCostRate = 6.886

var (
	uterRouteCreditPurchaseCostRateMu    sync.RWMutex
	uterRouteCreditPurchaseCostRateState = DefaultUterRouteCreditPurchaseCostRate
)

// GetUterRouteCreditPurchaseCostRate returns the Uter Route (优特精选) recharge
// cost rate, i.e. CNY actually paid per credit dollar of the Uter Route catalog.
func GetUterRouteCreditPurchaseCostRate() float64 {
	uterRouteCreditPurchaseCostRateMu.RLock()
	defer uterRouteCreditPurchaseCostRateMu.RUnlock()
	return uterRouteCreditPurchaseCostRateState
}

// SetUterRouteCreditPurchaseCostRate publishes the validated Uter Route rate
// atomically.
func SetUterRouteCreditPurchaseCostRate(rate float64) {
	uterRouteCreditPurchaseCostRateMu.Lock()
	uterRouteCreditPurchaseCostRateState = rate
	uterRouteCreditPurchaseCostRateMu.Unlock()
}

// DefaultUterClaudeCreditPurchaseCostRate 是 Uter-Claude 额度美元的充值成本率
// 默认值。用户已拍板与 Uter-API 使用同一真实成本基准 1.0304，但它必须拥有
// 独立的 option key 与运行时槽位，运营后续可单独调整，不能与 Uter-API 共用。
const DefaultUterClaudeCreditPurchaseCostRate = 1.0304

var (
	uterClaudeCreditPurchaseCostRateMu    sync.RWMutex
	uterClaudeCreditPurchaseCostRateState = DefaultUterClaudeCreditPurchaseCostRate
)

// GetUterClaudeCreditPurchaseCostRate returns the Uter-Claude recharge cost rate.
func GetUterClaudeCreditPurchaseCostRate() float64 {
	uterClaudeCreditPurchaseCostRateMu.RLock()
	defer uterClaudeCreditPurchaseCostRateMu.RUnlock()
	return uterClaudeCreditPurchaseCostRateState
}

// SetUterClaudeCreditPurchaseCostRate publishes the validated rate atomically.
func SetUterClaudeCreditPurchaseCostRate(rate float64) {
	uterClaudeCreditPurchaseCostRateMu.Lock()
	uterClaudeCreditPurchaseCostRateState = rate
	uterClaudeCreditPurchaseCostRateMu.Unlock()
}

// DefaultUterGPTCreditPurchaseCostRate 是 Uter-GPT 额度美元的充值成本率默认值。
// 与 Uter-Claude 一样默认 1.0304，但槽位独立，避免一个品牌的运营调整污染另一个。
const DefaultUterGPTCreditPurchaseCostRate = 1.0304

var (
	uterGPTCreditPurchaseCostRateMu    sync.RWMutex
	uterGPTCreditPurchaseCostRateState = DefaultUterGPTCreditPurchaseCostRate
)

// GetUterGPTCreditPurchaseCostRate returns the Uter-GPT recharge cost rate.
func GetUterGPTCreditPurchaseCostRate() float64 {
	uterGPTCreditPurchaseCostRateMu.RLock()
	defer uterGPTCreditPurchaseCostRateMu.RUnlock()
	return uterGPTCreditPurchaseCostRateState
}

// SetUterGPTCreditPurchaseCostRate publishes the validated rate atomically.
func SetUterGPTCreditPurchaseCostRate(rate float64) {
	uterGPTCreditPurchaseCostRateMu.Lock()
	uterGPTCreditPurchaseCostRateState = rate
	uterGPTCreditPurchaseCostRateMu.Unlock()
}

// DefaultUterBailianCreditPurchaseCostRate 是 Uter-Bailian（68）充值成本率的
// 默认值。68 的上游以人民币计价，充值 ¥1 到账 ¥1 额度，因此把额度折算为真实
// 美元时系数为 1.0。它必须拥有独立 option key 与运行时槽位，禁止复用 Uter-API
// 或 legacy 百炼的充值成本率，否则改任一方都会污染另一方的渠道价展示。
const DefaultUterBailianCreditPurchaseCostRate = 1.0

var (
	uterBailianCreditPurchaseCostRateMu    sync.RWMutex
	uterBailianCreditPurchaseCostRateState = DefaultUterBailianCreditPurchaseCostRate
)

// GetUterBailianCreditPurchaseCostRate returns the Uter-Bailian recharge cost
// rate. It stays independent from every other branded channel.
func GetUterBailianCreditPurchaseCostRate() float64 {
	uterBailianCreditPurchaseCostRateMu.RLock()
	defer uterBailianCreditPurchaseCostRateMu.RUnlock()
	return uterBailianCreditPurchaseCostRateState
}

// SetUterBailianCreditPurchaseCostRate publishes the validated rate atomically.
func SetUterBailianCreditPurchaseCostRate(rate float64) {
	uterBailianCreditPurchaseCostRateMu.Lock()
	uterBailianCreditPurchaseCostRateState = rate
	uterBailianCreditPurchaseCostRateMu.Unlock()
}

// GetCreditPurchaseCostRateForProvider resolves the recharge cost rate for a
// channel-pricing provider. Uter Route ("uterroute"), Uter-Claude
// ("uterclaude"), Uter-GPT ("utergpt") and Uter-Bailian ("uterbailian") each
// use their own slot; every other provider (Uter-API "uterapi", generic
// "newapi", etc.) uses the Uter-API rate. This is the single source of truth so
// the FX conversion and the procurement contract can never disagree on the
// cost basis.
func GetCreditPurchaseCostRateForProvider(provider string) float64 {
	switch strings.TrimSpace(provider) {
	case "uterroute":
		return GetUterRouteCreditPurchaseCostRate()
	case "uterclaude":
		return GetUterClaudeCreditPurchaseCostRate()
	case "utergpt":
		return GetUterGPTCreditPurchaseCostRate()
	case "uterbailian":
		return GetUterBailianCreditPurchaseCostRate()
	default:
		return GetUterAPICreditPurchaseCostRate()
	}
}

// DefaultCreditPurchaseCostRateForProvider is the fail-closed default for a
// provider's recharge cost rate, used when an option is missing or invalid.
func DefaultCreditPurchaseCostRateForProvider(provider string) float64 {
	switch strings.TrimSpace(provider) {
	case "uterroute":
		return DefaultUterRouteCreditPurchaseCostRate
	case "uterclaude":
		return DefaultUterClaudeCreditPurchaseCostRate
	case "utergpt":
		return DefaultUterGPTCreditPurchaseCostRate
	case "uterbailian":
		return DefaultUterBailianCreditPurchaseCostRate
	default:
		return DefaultUterAPICreditPurchaseCostRate
	}
}

// Price 即 B：实际计价单价（本地货币 / 美元），恒为 A + PriceAdjustmentRate。
var Price = DerivedPriceFromExchangeRate(DefaultUSDExchangeRate)

// USDExchangeRateUpdatedAt 是 A 最近一次成功同步的时间（Unix 秒，0 表示从未同步）。
var USDExchangeRateUpdatedAt int64

// DerivedPriceFromExchangeRate 由 A 推导 B：B = A + PriceAdjustmentRate（当前为 A + 0.2），
// 保留 2 位小数。
//
// 结果必须为正：调整量为负时，行情异常（例如 A 只有 0.1）会把 B 推成 0 或负数，
// 那样的「0 元订单」能通过所有校验。这种情况回退到 A 本身，宁可不打折也不能免费。
func DerivedPriceFromExchangeRate(exchangeRate float64) float64 {
	if exchangeRate <= 0 {
		exchangeRate = DefaultUSDExchangeRate
	}
	price := math.Round((exchangeRate+PriceAdjustmentRate)*100) / 100
	if price <= 0 {
		return math.Round(exchangeRate*100) / 100
	}
	return price
}

// EffectivePayPrice 返回充值时实际使用的计价单价，即 B。
//
// 正常情况下 Price 由同步任务写入；若库里从未写过（或写入了非法值），
// 这里按 B = A + PriceAdjustmentRate 现场推导，避免出现 0 元订单。
func EffectivePayPrice() float64 {
	if Price > 0 {
		return Price
	}
	return DerivedPriceFromExchangeRate(USDExchangeRate)
}

// PayMethods 是「钱包 → 充值」页下发的支付方式列表，后台「支付设置」的
// 可视化编辑器可改；库里无此键时（新部署 / 未配置过）用下面的默认值。
//
// 默认值只保留官方直连的网站支付：
//   - alipay_web  ：支付宝「电脑网站支付」（PC 收银台）+「手机网站支付」（移动端跳转）
//   - wechat_web  ：微信支付 Native（PC 扫码）+ H5（移动端跳转）
//
// controller/topup.go 会在对应密钥就绪时按 type 去重追加，钱包前端据此
// 打开各自的收银台弹窗，而不是提交 Epay 表单。
//
// ⚠️ 不要把历史上的 "alipay" / "wxpay" / "custom1" 加回默认值：它们属于
//
//	易支付（Epay）通道，需要 PayAddress / EpayId / EpayKey 三件套齐备，
//	未配置时用户点了必然下单失败。纯 Epay 部署请在后台显式配置。
var PayMethods = []map[string]string{
	{
		"name": "支付宝",
		"icon": "SiAlipay",
		"type": "alipay_web",
	},
	{
		"name": "微信支付",
		"icon": "SiWechat",
		"type": "wechat_web",
	},
}

func UpdatePayMethodsByJsonString(jsonString string) error {
	PayMethods = make([]map[string]string, 0)
	return common.Unmarshal([]byte(jsonString), &PayMethods)
}

func PayMethods2JsonString() string {
	jsonBytes, err := common.Marshal(PayMethods)
	if err != nil {
		return "[]"
	}
	return string(jsonBytes)
}

func ContainsPayMethod(method string) bool {
	for _, payMethod := range PayMethods {
		if payMethod["type"] == method {
			return true
		}
	}
	return false
}

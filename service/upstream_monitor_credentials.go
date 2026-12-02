package service

import (
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/setting/system_setting"
)

const (
	// UterBillingProbeTokenOption 是已删除的「全局探针令牌」历史 option 键。
	// 运行时不再读取它，也不再有任何 UI 入口；仅 controller 的加密/掩码/揭示
	// 逻辑仍需引用它，以便历史落库令牌继续按密文信封保护（fail-closed）。
	UterBillingProbeTokenOption = "monitor_setting.billing_probe_token"
	// UterBillingProbeEnabledOption gates the full-chain leg explicitly.
	UterBillingProbeEnabledOption = "monitor_setting.billing_probe_enabled"
	// UterBillingProbeBaseURLOption optionally overrides the platform address
	// used by the through-Uter billing leg. It accepts a comma-separated list
	// (e.g. "https://uter.ai,http://localhost:3000") tried in order so one
	// monitor task works both in production and on a host where the public
	// name cannot resolve. Empty keeps the historical ServerAddress behaviour.
	UterBillingProbeBaseURLOption = "monitor_setting.billing_probe_base_url"
)

// billingProbeBaseURL resolves the platform address for the through-Uter leg.
// Empty or malformed override keeps the production default; do not silently
// substitute localhost, which would move a pinned admin probe request to a
// different host without operator intent.
func billingProbeBaseURL() string {
	baseURL := strings.TrimSpace(common.GetOption(UterBillingProbeBaseURLOption))
	if len(throughUterBases(baseURL)) == 0 {
		baseURL = system_setting.ServerAddress
	}
	return baseURL
}

func billingProbeEnabled() bool {
	raw := strings.TrimSpace(common.GetOption(UterBillingProbeEnabledOption))
	return raw == "true" || raw == "1"
}

// BillingProbeChannelTokenOption returns the option key holding the probe
// token dedicated to one channel. Empty for an invalid channel id; callers
// must fail closed instead of guessing a key.
func BillingProbeChannelTokenOption(channelID int) string {
	return common.BillingProbeChannelTokenOptionKey(channelID)
}

// UpstreamBillingProbeCredentialsForChannel returns the probe credentials for
// one monitor target. The token is STRICTLY the operator-configured,
// encrypted token of that exact channel — there is deliberately no global
// fallback and no cross-channel reuse. This is what makes "run this channel's
// monitor" actually spend on that channel's key: the through-Uter leg pins to
// task.ChannelId (see upstream_monitor_run.go) and authenticates with this
// channel's token.
//
// 密钥只能来自用户配置：本函数只读取并解密已配置的 option，绝不生成密钥。
// 渠道未配置令牌、渠道 ID 非法、或密文损坏（密钥轮换）时一律 fail-closed
// 返回空令牌，绝不回退到其它令牌发起扣费请求。baseURL 与令牌无关，单独返回。
func UpstreamBillingProbeCredentialsForChannel(channelID int) (baseURL, token string) {
	if !billingProbeEnabled() {
		return "", ""
	}
	baseURL = billingProbeBaseURL()
	key := common.BillingProbeChannelTokenOptionKey(channelID)
	if key == "" {
		return baseURL, ""
	}
	raw := strings.TrimSpace(common.GetOption(key))
	if raw == "" {
		return baseURL, ""
	}
	decrypted, err := common.DecryptSecret(raw)
	if err != nil {
		return baseURL, ""
	}
	return baseURL, strings.TrimSpace(decrypted)
}

// BillingProbeConfiguredForChannel reports whether the given channel has a
// usable probe token configured by the operator.
func BillingProbeConfiguredForChannel(channelID int) bool {
	base, token := UpstreamBillingProbeCredentialsForChannel(channelID)
	return base != "" && token != ""
}

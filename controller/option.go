package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/setting"
	"github.com/uter-ai/uter/setting/billing_setting"
	"github.com/uter-ai/uter/setting/console_setting"
	"github.com/uter-ai/uter/setting/model_setting"
	"github.com/uter-ai/uter/setting/operation_setting"
	"github.com/uter-ai/uter/setting/ratio_setting"
	"github.com/uter-ai/uter/setting/system_setting"

	"github.com/gin-gonic/gin"
)

var completionRatioMetaOptionKeys = []string{
	"ModelPrice",
	"ModelRatio",
	"CompletionRatio",
	"CacheRatio",
	"CreateCacheRatio",
	"ImageRatio",
	"AudioRatio",
	"AudioCompletionRatio",
}

// prepareOptionValueForStorage encrypts long-lived provider secrets before
// they reach the general option store. Keeping it separate from the HTTP
// handler makes the at-rest contract testable without a database.
func prepareOptionValueForStorage(key, value string) (string, error) {
	// Long-lived credentials are encrypted at rest with the same envelope.
	// A saved envelope stays untouched so re-saving an unchanged form cannot
	// double-encrypt (and corrupt) the stored secret.
	encryptKeys := map[string]struct{}{
		service.ChannelProviderUterBailianAccessKeySecretOption: {},
		// 全局探针令牌已删除，运行时不再读取它；此登记仅为历史落库数据继续
		// 按密文信封保护，避免一次性脚本把旧值以明文回写，不构成可用功能。
		service.UterBillingProbeTokenOption: {},
	}
	_, encrypt := encryptKeys[key]
	// 按渠道探针令牌（monitor_setting.billing_probe_token.<channelId>）是
	// 用户手动配置的长期凭据，必须加密落库；运行时只使用该渠道专属令牌。
	if !encrypt && common.IsBillingProbeChannelTokenKey(key) {
		encrypt = true
	}
	if !encrypt || value == "" || common.IsSecretEnvelope(value) {
		return value, nil
	}
	return common.EncryptSecret(value)
}

// maskSecretOptionForDisplay 生成密钥 option 的前端展示掩码。
//
// 按渠道 billing_probe_token.<id> 与 uterbailian access_key_secret 在写入时经
// prepareOptionValueForStorage 加密落库（信封以 "v2:" 开头）。若仍按普通
// 规则直接对密文掩码，管理员看到的前 4 位会是信封前缀 "v2:c"、后 4 位会是
// base64 尾部，与本人输入的明文毫无关系、无法核对——这正是「保存后展示值
// 与输入不一致」的根因。因此这两个键必须先解密再掩码。全局令牌仅保留对
// 历史落库数据的同款保护，已无 UI 入口、运行时也不读取。
//
// fail-closed：信封损坏或密钥轮换导致解密失败时返回空串，绝不把密文当成
// 明文掩码下发；历史明文（非信封）仍按普通规则掩码，不泄露原文。
func maskSecretOptionForDisplay(key, value string) string {
	if value == "" {
		return ""
	}
	if key == service.UterBillingProbeTokenOption ||
		key == service.ChannelProviderUterBailianAccessKeySecretOption ||
		common.IsBillingProbeChannelTokenKey(key) {
		// 复用与派生视图、揭示接口同源的 fail-closed 解密器：信封损坏或
		// 密钥轮换时返回空串，绝不把密文当明文掩码下发。按渠道令牌同样先
		// 解密再掩码，否则管理员看到的是信封前缀和 base64 尾部。
		return common.MaskSecretValue(service.DecryptStoredChannelProviderSecret(value))
	}
	return common.MaskSecretValue(value)
}

func isPaymentComplianceOptionKey(key string) bool {
	return strings.HasPrefix(key, "payment_setting.compliance_")
}

func isPositiveOptionValue(value string) bool {
	intValue, err := strconv.Atoi(strings.TrimSpace(value))
	if err == nil {
		return intValue > 0
	}
	floatValue, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return err == nil && floatValue > 0
}

func collectModelNamesFromOptionValue(raw string, modelNames map[string]struct{}) {
	if strings.TrimSpace(raw) == "" {
		return
	}

	var parsed map[string]any
	if err := common.UnmarshalJsonStr(raw, &parsed); err != nil {
		return
	}

	for modelName := range parsed {
		modelNames[modelName] = struct{}{}
	}
}

func buildCompletionRatioMetaValue(optionValues map[string]string) string {
	modelNames := make(map[string]struct{})
	for _, key := range completionRatioMetaOptionKeys {
		collectModelNamesFromOptionValue(optionValues[key], modelNames)
	}

	meta := make(map[string]ratio_setting.CompletionRatioInfo, len(modelNames))
	for modelName := range modelNames {
		meta[modelName] = ratio_setting.GetCompletionRatioInfo(modelName)
	}

	jsonBytes, err := common.Marshal(meta)
	if err != nil {
		return "{}"
	}
	return string(jsonBytes)
}

// buildSMTPAccountsViewValue 生成 SMTPAccountsView：多账号 SMTP 的管理端
// 展示视图。SMTPAccounts 本体含认证密码，已从 GET /api/option/ 整条剔除；
// 这里按配置顺序输出 account / from / daily_limit / token（掩码）/
// today_sent（当日已发量），供前端列表渲染与「留空沿用原密码」判断。
func buildSMTPAccountsViewValue() string {
	type smtpAccountView struct {
		Account    string `json:"account"`
		From       string `json:"from"`
		DailyLimit int    `json:"daily_limit"`
		Token      string `json:"token"`
		TodaySent  int    `json:"today_sent"`
	}
	accounts := common.ParseSMTPAccounts(common.OptionMap["SMTPAccounts"])
	if len(accounts) == 0 {
		return "[]"
	}
	counts := model.GetSMTPAccountUsageView(time.Now())
	views := make([]smtpAccountView, 0, len(accounts))
	for _, account := range accounts {
		token := ""
		if account.Token != "" {
			token = common.MaskSecretValue(account.Token)
		}
		views = append(views, smtpAccountView{
			Account:    account.Account,
			From:       account.From,
			DailyLimit: account.DailyLimit,
			Token:      token,
			TodaySent:  counts[account.Account],
		})
	}
	encoded, err := common.Marshal(views)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

// buildChannelProviderMaskViewValue derives per-line masks for System Settings
// → Channels. Option-level masking hides the newlines of a multiline API key;
// this view keeps one mask per saved line so operators can verify every key.
func buildChannelProviderMaskViewValue() string {
	type slotCredentialMask struct {
		ID     string `json:"id"`
		APIKey string `json:"api_key"`
	}
	type credentialMasks struct {
		Password        string               `json:"password"`
		APIKey          string               `json:"api_key"`
		AccessKeySecret string               `json:"access_key_secret,omitempty"`
		Slots           []slotCredentialMask `json:"slots,omitempty"`
	}
	type providerMasks struct {
		Featured     credentialMasks `json:"featured"`
		Subscription credentialMasks `json:"subscription"`
		// 五个托管品牌渠道各有独立凭证分区。渠道创建向导只消费这份掩码视图
		// 来回显「已存密钥」，缺分区会让 Claude/GPT 的密钥框失去掩码与提示，
		// 因此这里必须与前端 ChannelProviderGroup 五分区契约保持一致。
		UterClaude  credentialMasks `json:"uterclaude"`
		UterGPT     credentialMasks `json:"utergpt"`
		UterBailian credentialMasks `json:"uterbailian"`
	}

	view := providerMasks{}
	for _, group := range []struct {
		prefix string
		target *credentialMasks
	}{
		{service.ChannelProviderFeaturedPrefix, &view.Featured},
		{service.ChannelProviderSubscriptionPrefix, &view.Subscription},
		{service.ChannelProviderUterClaudePrefix, &view.UterClaude},
		{service.ChannelProviderUterGPTPrefix, &view.UterGPT},
		{service.ChannelProviderUterBailianPrefix, &view.UterBailian},
	} {
		groupValue := credentialMasks{
			Password: common.MaskMultilineSecret(common.Interface2String(common.OptionMap[group.prefix+".password"])),
			APIKey:   common.MaskMultilineSecret(common.Interface2String(common.OptionMap[group.prefix+".api_key"])),
		}
		if group.prefix == service.ChannelProviderUterBailianPrefix {
			stored := service.DecryptStoredChannelProviderSecret(
				common.Interface2String(common.OptionMap[service.ChannelProviderUterBailianAccessKeySecretOption]),
			)
			groupValue.AccessKeySecret = common.MaskSecretValue(stored)
		}
		slotMetadata := service.ParseChannelProviderCredentialSlotMetadata(
			common.Interface2String(
				common.OptionMap[service.ChannelProviderCredentialSlotsOptionKey(group.prefix)],
			),
		)
		for _, slot := range slotMetadata {
			optionKey, valid := service.ChannelProviderSlotAPIKeyOption(group.prefix, slot.ID)
			if !valid {
				continue
			}
			groupValue.Slots = append(groupValue.Slots, slotCredentialMask{
				ID:     slot.ID,
				APIKey: common.MaskMultilineSecret(common.Interface2String(common.OptionMap[optionKey])),
			})
		}
		*group.target = groupValue
	}
	encoded, err := common.Marshal(view)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

// RevealSystemSecret returns one masked option value after the step-up
// middleware has validated a proof bound to this exact option key. The browser
// only ever receives masks from GetOptions; plaintext is released here, once
// per proof, and the access is recorded in the management audit log.
func RevealSystemSecret(c *gin.Context) {
	optionKey := strings.TrimSpace(c.Param("key"))
	if !common.IsSystemSecretReadKey(optionKey) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "The action details are invalid."})
		return
	}
	value := ""
	if field, ok := common.ParseCustomerServiceConfigSecretKey(optionKey); ok {
		if config := readCachedLLMConfig(); config != nil {
			if raw, found := config[field]; found {
				value = strings.TrimSpace(common.Interface2String(raw))
			}
		}
	} else if index, ok := common.ParseSMTPAccountTokenKey(optionKey); ok {
		accounts := common.ParseSMTPAccounts(common.Interface2String(common.OptionMap["SMTPAccounts"]))
		if index >= len(accounts) {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "The action details are invalid."})
			return
		}
		value = strings.TrimSpace(accounts[index].Token)
	} else {
		value = strings.TrimSpace(common.Interface2String(common.OptionMap[optionKey]))
	}
	if optionKey == service.ChannelProviderUterBailianAccessKeySecretOption {
		value = service.DecryptStoredChannelProviderSecret(value)
	} else if optionKey == service.UterBillingProbeTokenOption ||
		common.IsBillingProbeChannelTokenKey(optionKey) {
		// Probe token is stored encrypted; fail-closed if the envelope is bad.
		// Global token kept only for historical stored data; UI and runtime
		// no longer use it.
		if decrypted, err := common.DecryptSecret(value); err == nil {
			value = decrypted
		} else {
			value = ""
		}
	}
	recordManageAudit(c, "option.secret.reveal", map[string]any{
		"key": optionKey,
	})
	common.ApiSuccess(c, gin.H{"key": optionKey, "value": value})
}

func GetOptions(c *gin.Context) {
	var options []*model.Option
	optionValues := make(map[string]string)
	common.OptionMapRWMutex.Lock()
	for k, v := range common.OptionMap {
		if k == "theme.frontend" || k == "billing_setting.billing_mode" || k == "billing_setting.billing_expr" || k == "ResendKeyConfigured" {
			continue
		}
		value := common.Interface2String(v)
		if common.IsExcludedOptionKey(k) {
			continue
		}
		if common.IsSecretOptionKey(k) {
			// 密钥按掩码下发：管理员能看出「已配置」并核对前后各 4 位，
			// 但浏览器永远拿不到明文。此前这里按后缀把敏感键整条剔除，
			// 前端因此只能显示空输入框——既看不出是否已配置，也让
			// 「展示态显示掩码串」的约定失效；而漏判后缀的键（如
			// WechatPayPublicKey）又会明文下发。
			// 写入侧由 UpdateOption 识别掩码串并保留库中原密钥。
			options = append(options, &model.Option{
				Key:   k,
				Value: maskSecretOptionForDisplay(k, value),
			})
			continue
		}
		options = append(options, &model.Option{
			Key:   k,
			Value: value,
		})
		if slices.Contains(completionRatioMetaOptionKeys, k) {
			optionValues[k] = value
		}
	}
	options = append(options, &model.Option{
		Key: "ResendKeyConfigured", Value: strconv.FormatBool(strings.TrimSpace(common.OptionMap["ResendApiKey"]) != ""),
	})
	options = append(options, &model.Option{
		Key: "SMTPAccountsView", Value: buildSMTPAccountsViewValue(),
	})
	options = append(options, &model.Option{
		Key: "ChannelProviderCredentialMasks", Value: buildChannelProviderMaskViewValue(),
	})
	common.OptionMapRWMutex.Unlock()
	// Display the same effective expressions used by pricing and settlement,
	// including built-in defaults absent from persisted administrator options.
	for key, values := range map[string]map[string]string{
		"billing_setting.billing_mode": billing_setting.GetBillingModeCopy(),
		"billing_setting.billing_expr": billing_setting.GetBillingExprCopy(),
	} {
		encoded, err := common.Marshal(values)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
			return
		}
		options = append(options, &model.Option{Key: key, Value: string(encoded)})
	}
	options = append(options, &model.Option{
		Key:   "CompletionRatioMeta",
		Value: buildCompletionRatioMetaValue(optionValues),
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    options,
	})
}

type OptionUpdateRequest struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

func UpdatePasskeyDomains(c *gin.Context) {
	var request struct {
		RPID                *string `json:"rp_id"`
		LegacyRPIDs         *string `json:"legacy_rp_ids"`
		Origins             *string `json:"origins"`
		Preview             bool    `json:"preview"`
		RemovalConfirmation string  `json:"removal_confirmation"`
	}
	if err := common.DecodeJson(c.Request.Body, &request); err != nil || request.RPID == nil || request.LegacyRPIDs == nil || request.Origins == nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	change, err := model.UpdatePasskeyDomainOptions(map[string]string{
		"passkey.rp_id": *request.RPID, "passkey.legacy_rp_ids": *request.LegacyRPIDs, "passkey.origins": *request.Origins,
	}, request.Preview, request.RemovalConfirmation)
	if err != nil {
		writePasskeyDomainSettingsError(c, err)
		if !request.Preview {
			recordPasskeyDomainAudit(c, change, request.RemovalConfirmation != "", err)
		}
		return
	}
	if !request.Preview {
		recordPasskeyDomainAudit(c, change, request.RemovalConfirmation != "", nil)
	}
	common.ApiSuccess(c, change)
}

func writePasskeyDomainSettingsError(c *gin.Context, err error) {
	var removal *model.PasskeyDomainRemovalError
	if errors.As(err, &removal) {
		common.ApiErrorStatus(c, http.StatusConflict, common.NewMessage("Review the affected Passkeys and confirm the domain removal. If the settings or impact have changed, confirmation is required again."), gin.H{
			"code": "PASSKEY_RP_ID_REMOVAL_CONFIRMATION_REQUIRED",
			"data": removal.Change,
		})
		return
	}
	if errors.Is(err, system_setting.ErrPasskeyRPIDInvalid) {
		writeSecurityOperationError(c, err)
		return
	}
	common.ApiError(c, err)
}

func UpdateOption(c *gin.Context) {
	var option OptionUpdateRequest
	err := common.DecodeJson(c.Request.Body, &option)
	if err != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage("Invalid parameters"))
		return
	}
	switch option.Value.(type) {
	case bool:
		option.Value = common.Interface2String(option.Value.(bool))
	case float64:
		option.Value = common.Interface2String(option.Value.(float64))
	case int:
		option.Value = common.Interface2String(option.Value.(int))
	default:
		option.Value = fmt.Sprintf("%v", option.Value)
	}
	switch option.Key {
	case "QuotaForInviter", "QuotaForInvitee":
		if isPositiveOptionValue(option.Value.(string)) && !operation_setting.IsPaymentComplianceConfirmed() {
			common.ApiErrorT(c, "Payment, redemption, subscription, and invitation reward features are disabled. The administrator must confirm compliance terms before enabling them.")
			return
		}
	default:
		if isPaymentComplianceOptionKey(option.Key) {
			common.ApiErrorT(c, "Compliance confirmation fields cannot be changed through the general settings API")
			return
		}
	}
	if option.Key == "TaskPublicAddress" && option.Value.(string) != "" {
		if err := service.ValidateTaskArtifactBaseURL(option.Value.(string)); err != nil {
			common.ApiError(c, err)
			return
		}
	}
	switch option.Key {
	case "USDExchangeRate", "Price":
		// A 由行情自动同步，B 是 A + 运营偏移的派生值。两者都不接受运营直接写值，
		// 否则下一次 10 分钟同步就会把手填值冲掉，造成「保存了又变回去」。
		common.ApiErrorT(c, "The exchange rate is updated automatically. Configure the exchange rate adjustment instead.")
		return
	case operation_setting.PriceAdjustmentRateOptionKey:
		parsed, parseErr := strconv.ParseFloat(strings.TrimSpace(option.Value.(string)), 64)
		if parseErr != nil || operation_setting.ValidatePriceAdjustmentRate(parsed) != nil {
			common.ApiErrorT(c, "The exchange rate adjustment must be a finite number between {{min}} and {{max}}", map[string]any{
				"min": -operation_setting.MaxPriceAdjustmentRateMagnitude,
				"max": operation_setting.MaxPriceAdjustmentRateMagnitude,
			})
			return
		}
	case operation_setting.PaymentOrderTitlePrefixOptionKey:
		err = operation_setting.ValidatePaymentOrderTitlePrefix(option.Value.(string))
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "GitHubOAuthEnabled":
		if option.Value == "true" && common.GitHubClientId == "" {
			common.ApiErrorT(c, "Cannot enable {{provider}}. Enter the {{provider}} Client ID and Client Secret first.", map[string]any{"provider": "GitHub OAuth"})
			return
		}
	case "discord.enabled":
		if option.Value == "true" && system_setting.GetDiscordSettings().ClientId == "" {
			common.ApiErrorT(c, "Cannot enable {{provider}}. Enter the {{provider}} Client ID and Client Secret first.", map[string]any{"provider": "Discord OAuth"})
			return
		}
	case "oidc.enabled":
		if option.Value == "true" && system_setting.GetOIDCSettings().ClientId == "" {
			common.ApiErrorT(c, "Cannot enable {{provider}}. Enter the {{provider}} Client ID and Client Secret first.", map[string]any{"provider": "OIDC"})
			return
		}
	case "LinuxDOOAuthEnabled":
		if option.Value == "true" && common.LinuxDOClientId == "" {
			common.ApiErrorT(c, "Cannot enable {{provider}}. Enter the {{provider}} Client ID and Client Secret first.", map[string]any{"provider": "LinuxDO OAuth"})
			return
		}
	case "EmailDomainRestrictionEnabled":
		if option.Value == "true" && len(common.EmailDomainWhitelist) == 0 {
			common.ApiErrorT(c, "Cannot enable the email domain restriction. Enter the allowed email domains first.")
			return
		}
	case "WeChatWebAuthEnabled":
		if option.Value == "true" && (common.WeChatWebAppId == "" || common.WeChatWebAppSecret == "") {
			common.ApiErrorT(c, "Cannot enable WeChat login. Enter the WeChat App ID and App Secret first.")
			return
		}
	case "TurnstileCheckEnabled":
		if option.Value == "true" && common.TurnstileSiteKey == "" {
			common.ApiErrorT(c, "Cannot enable Turnstile verification. Enter the Turnstile settings first.")
			return
		}
	case "TelegramOAuthEnabled":
		if option.Value == "true" && !system_setting.GetTelegramSettings().IsConfigured() {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"code":    "TELEGRAM_OAUTH_NOT_CONFIGURED",
				"message": "Telegram OAuth is not configured or enabled. Please contact your administrator.",
			})
			return
		}
	case "theme.frontend":
		if option.Value != "default" {
			common.ApiErrorT(c, "The Classic frontend has been removed. The theme can only be set to default")
			return
		}
	case "GroupRatio":
		err = ratio_setting.CheckGroupRatio(option.Value.(string))
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "gemini.safety_settings":
		err = model_setting.ValidateGeminiSafetySettings(option.Value.(string))
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "claude.default_max_tokens":
		err = model_setting.ValidateClaudeDefaultMaxTokens(option.Value.(string))
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case operation_setting.ToolPriceOptionKey:
		err = operation_setting.ValidateToolPricesJSON(option.Value.(string))
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "ImageRatio":
		err = ratio_setting.UpdateImageRatioByJSONString(option.Value.(string))
		if err != nil {
			common.ApiErrorT(c, "Failed to set the image ratio: {{error}}", map[string]any{"error": err.Error()})
			return
		}
	case "AudioRatio":
		err = ratio_setting.UpdateAudioRatioByJSONString(option.Value.(string))
		if err != nil {
			common.ApiErrorT(c, "Failed to set the audio ratio: {{error}}", map[string]any{"error": err.Error()})
			return
		}
	case "AudioCompletionRatio":
		err = ratio_setting.UpdateAudioCompletionRatioByJSONString(option.Value.(string))
		if err != nil {
			common.ApiErrorT(c, "Failed to set the audio completion ratio: {{error}}", map[string]any{"error": err.Error()})
			return
		}
	case "CreateCacheRatio":
		err = ratio_setting.UpdateCreateCacheRatioByJSONString(option.Value.(string))
		if err != nil {
			common.ApiErrorT(c, "Failed to set the cache creation ratio: {{error}}", map[string]any{"error": err.Error()})
			return
		}
	case "ModelRequestRateLimitGroup":
		err = setting.CheckModelRequestRateLimitGroup(option.Value.(string))
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "AutomaticDisableStatusCodes":
		_, err = operation_setting.ParseHTTPStatusCodeRanges(option.Value.(string))
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "AutomaticRetryStatusCodes":
		_, err = operation_setting.ParseHTTPStatusCodeRanges(option.Value.(string))
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "billing_setting.billing_expr":
		expressions := make(map[string]string)
		if err = common.UnmarshalJsonStr(option.Value.(string), &expressions); err != nil {
			common.ApiErrorT(c, "Billing expressions must be a JSON object mapping models to expressions: {{error}}", map[string]any{"error": err.Error()})
			return
		}
		models := make([]string, 0, len(expressions))
		for modelName := range expressions {
			models = append(models, modelName)
		}
		sort.Strings(models)
		storedVariants := billing_setting.GetPluginBillingExprCopy()
		for _, modelName := range models {
			variants := make(map[string]any)
			for key, expression := range storedVariants {
				if plugin, name, ok := billing_setting.SplitPluginBillingExprKey(key); ok && name == modelName {
					variants[plugin] = expression
				}
			}
			err = model.ValidateModelPricing(modelName, model.PricingValues{
				"billing_setting.billing_expr":          expressions[modelName],
				billing_setting.PluginBillingExprOption: variants,
			})
			if err != nil {
				common.ApiErrorT(c, "Invalid billing expression for model {{model}}: {{error}}", map[string]any{"model": modelName, "error": err.Error()})
				return
			}
		}
	case billing_setting.PluginBillingExprOption:
		var expressions map[string]string
		if err = common.UnmarshalJsonStr(option.Value.(string), &expressions); err != nil || expressions == nil {
			common.ApiErrorT(c, "plugin billing expressions must be a JSON object")
			return
		}
		for key, expression := range expressions {
			plugin, name, valid := billing_setting.SplitPluginBillingExprKey(key)
			if !valid {
				common.ApiErrorT(c, "Invalid plugin billing expression key: {{key}}", map[string]any{"key": key})
				return
			}
			if err = model.ValidateModelPricing(name, model.PricingValues{
				billing_setting.PluginBillingExprOption: map[string]any{plugin: expression},
			}); err != nil {
				common.ApiError(c, err)
				return
			}
		}
	case "console_setting.api_info":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "ApiInfo")
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "console_setting.announcements":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "Announcements")
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "console_setting.faq":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "FAQ")
		if err != nil {
			common.ApiError(c, err)
			return
		}
	case "console_setting.uptime_kuma_groups":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "UptimeKumaGroups")
		if err != nil {
			common.ApiError(c, err)
			return
		}
	}
	if model.IsPasskeyDomainOption(option.Key) {
		change, updateErr := model.UpdatePasskeyDomainOptions(map[string]string{option.Key: option.Value.(string)}, false, "")
		if updateErr != nil {
			writePasskeyDomainSettingsError(c, updateErr)
			recordPasskeyDomainAudit(c, change, false, updateErr)
			return
		}
		recordPasskeyDomainAudit(c, change, false, nil)
		common.ApiSuccess(c, change)
		return
	}
	// 敏感键回传掩码串（展示态原样提交）时视为「未修改」：保留库中原密钥，
	// 而不是用 abcd****wxyz 覆盖真实凭据。这是「密钥输入框保存后仍可核对」
	// 的写入侧保障——没有它，任何一次不带改动的保存都会把密钥写成掩码。
	if common.IsSecretOptionKey(option.Key) &&
		common.IsMaskedSecret(option.Value.(string)) {
		common.ApiSuccess(c, nil)
		return
	}
	// Model Studio access keys are long-lived credentials: encrypt the secret
	// at rest with the same envelope used by other stored secrets. A saved
	// envelope stays untouched so re-saving an unchanged form cannot corrupt it.
	storedValue, encryptErr := prepareOptionValueForStorage(option.Key, option.Value.(string))
	if encryptErr != nil {
		common.ApiError(c, encryptErr)
		return
	}
	option.Value = storedValue
	err = model.UpdateOption(option.Key, option.Value.(string))
	if err != nil {
		if errors.Is(err, system_setting.ErrPasskeyRPIDInvalid) {
			writeSecurityOperationError(c, err)
		} else {
			common.ApiError(c, err)
		}
		return
	}
	// 偏移变化后立刻把派生价 B 落库，避免库里的 Price 与运营配置脱节；
	// 下一次行情同步仍只会改 A 并重算 B，不会碰运营保存的偏移。
	if option.Key == operation_setting.PriceAdjustmentRateOptionKey {
		if err := model.UpdateOption("Price", strconv.FormatFloat(operation_setting.Price, 'f', -1, 64)); err != nil {
			common.ApiError(c, err)
			return
		}
	}
	// 出于安全考虑只记录被修改的配置项名称，不记录配置值（可能含密钥等敏感信息）。
	recordManageAudit(c, "option.update", map[string]any{
		"key": option.Key,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

// SyncExchangeRate 立即拉取一次外部行情，刷新 A（USDExchangeRate）与 B（Price = A + 运营偏移）。
//
// 定时任务每 10 分钟跑一次，这个接口只是让管理员不必等待下一个周期。
// 返回写入后的两个值与同步时间，前端据此就地刷新设置页展示。
func SyncExchangeRate(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	exchangeRate, price, err := service.SyncExchangeRateOnce(ctx)
	if err != nil {
		common.ApiError(c, errors.New(common.LogText("failed to sync exchange rate: %s", err.Error())))
		return
	}

	recordManageAudit(c, "option.exchange_rate.sync", map[string]any{
		"usd_exchange_rate": exchangeRate,
		"price":             price,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"usd_exchange_rate":        exchangeRate,
			"price":                    price,
			"price_adjustment_rate":    operation_setting.PriceAdjustmentRate,
			"exchange_rate_updated_at": operation_setting.USDExchangeRateUpdatedAt,
		},
	})
}

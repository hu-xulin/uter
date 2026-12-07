package i18n

import "testing"

func TestNewScheduleKeysResolve(t *testing.T) {
	if err := Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	keys := []string{
		MsgChannelPricingScheduleChannelIdRequired,
		MsgChannelPricingScheduleModelListModeInvalid,
		MsgChannelPricingScheduleReviewModeInvalid,
		MsgChannelPricingScheduleThresholdInvalid,
		MsgChannelPricingScheduleIntervalInvalid,
		MsgChannelPricingScheduleSyncIntervalInvalid,
		MsgChannelPricingScheduleBasisInvalid,
		MsgChannelPricingScheduleDiscountPlusBasisWrong,
		MsgChannelPricingScheduleRuleValueInvalid,
		MsgChannelPricingScheduleRuleModeUnsupported,
	}
	for _, lang := range SupportedLanguages() {
		for _, k := range keys {
			if got := Translate(lang, k); got == k || got == "" {
				t.Errorf("[%s] %s did not resolve", lang, k)
			}
		}
	}
}

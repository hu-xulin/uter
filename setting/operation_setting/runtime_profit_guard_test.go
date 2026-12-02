package operation_setting

import (
	"strconv"
	"testing"
)

func TestValidateRuntimeProfitGuardOptionMatrix(t *testing.T) {
	tests := []struct {
		key   string
		value string
		valid bool
	}{
		{RuntimeProfitGuardEnabledOptionKey, "true", true},
		{RuntimeProfitGuardEnabledOptionKey, "false", true},
		{RuntimeProfitGuardEnabledOptionKey, "yes", false},
		{RuntimeProfitGuardModeOptionKey, RuntimeProfitGuardModeDryRun, true},
		{RuntimeProfitGuardModeOptionKey, RuntimeProfitGuardModeEnforce, true},
		{RuntimeProfitGuardModeOptionKey, "reject", false},
		{RuntimeProfitGuardMinMarginRateOptionKey, "0", true},
		{RuntimeProfitGuardMinMarginRateOptionKey, "0.05", true},
		{RuntimeProfitGuardMinMarginRateOptionKey, "0.9999", true},
		{RuntimeProfitGuardMinMarginRateOptionKey, "1", false},
		{RuntimeProfitGuardMinMarginRateOptionKey, "-0.1", false},
		{RuntimeProfitGuardMinMarginRateOptionKey, "NaN", false},
		{RuntimeProfitGuardMinMarginRateOptionKey, "Inf", false},
		{RuntimeProfitGuardUnverifiedActionOptionKey, RuntimeProfitGuardUnverifiedBlock, true},
		{RuntimeProfitGuardUnverifiedActionOptionKey, RuntimeProfitGuardUnverifiedObserve, true},
		{RuntimeProfitGuardUnverifiedActionOptionKey, "allow", false},
		{RuntimeProfitGuardMappedModelActionOptionKey, RuntimeProfitGuardMappedBlock, true},
		{RuntimeProfitGuardMappedModelActionOptionKey, RuntimeProfitGuardMappedObserve, true},
		{RuntimeProfitGuardMappedModelActionOptionKey, "ignore", false},
		{RuntimeProfitGuardMaxOutputTokensOptionKey, "0", true},
		{RuntimeProfitGuardMaxOutputTokensOptionKey, "4096", true},
		{RuntimeProfitGuardMaxOutputTokensOptionKey, "-1", false},
		{RuntimeProfitGuardMaxOutputTokensOptionKey, "1.5", false},
		{"UnrelatedOption", "", true},
	}
	for _, test := range tests {
		t.Run(test.key+"="+test.value, func(t *testing.T) {
			err := ValidateRuntimeProfitGuardOption(test.key, test.value)
			if test.valid && err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("expected invalid value to be rejected")
			}
		})
	}
}

func TestApplyRuntimeProfitGuardOptionPublishesAllKeys(t *testing.T) {
	previous := GetRuntimeProfitGuard()
	t.Cleanup(func() { SetRuntimeProfitGuard(previous) })

	updates := map[string]string{
		RuntimeProfitGuardEnabledOptionKey:           "false",
		RuntimeProfitGuardModeOptionKey:              RuntimeProfitGuardModeEnforce,
		RuntimeProfitGuardMinMarginRateOptionKey:     "0.12",
		RuntimeProfitGuardUnverifiedActionOptionKey:  RuntimeProfitGuardUnverifiedObserve,
		RuntimeProfitGuardMappedModelActionOptionKey: RuntimeProfitGuardMappedObserve,
		RuntimeProfitGuardMaxOutputTokensOptionKey:   "2048",
	}
	for key, value := range updates {
		if err := ApplyRuntimeProfitGuardOption(key, value); err != nil {
			t.Fatalf("apply %s: %v", key, err)
		}
	}
	settings := GetRuntimeProfitGuard()
	if settings.Enabled {
		t.Fatal("enabled flag was not published")
	}
	if settings.Mode != RuntimeProfitGuardModeEnforce {
		t.Fatalf("mode = %s", settings.Mode)
	}
	if settings.MinMarginRate != 0.12 {
		t.Fatalf("min margin = %v", settings.MinMarginRate)
	}
	if settings.UnverifiedAction != RuntimeProfitGuardUnverifiedObserve {
		t.Fatalf("unverified action = %s", settings.UnverifiedAction)
	}
	if settings.MappedModelAction != RuntimeProfitGuardMappedObserve {
		t.Fatalf("mapped action = %s", settings.MappedModelAction)
	}
	if settings.MaxOutputTokens != 2048 {
		t.Fatalf("max output tokens = %d", settings.MaxOutputTokens)
	}
	if err := ApplyRuntimeProfitGuardOption(RuntimeProfitGuardModeOptionKey, "bad"); err == nil {
		t.Fatal("invalid runtime update must not be published")
	}
	if GetRuntimeProfitGuard().Mode != RuntimeProfitGuardModeEnforce {
		t.Fatal("failed update must not mutate runtime settings")
	}
}

func TestRuntimeProfitGuardDefaultsAreRegistered(t *testing.T) {
	defaults := RuntimeProfitGuardOptionDefaults()
	expected := map[string]string{
		RuntimeProfitGuardEnabledOptionKey:           strconv.FormatBool(true),
		RuntimeProfitGuardModeOptionKey:              RuntimeProfitGuardModeDryRun,
		RuntimeProfitGuardMinMarginRateOptionKey:     "0.05",
		RuntimeProfitGuardUnverifiedActionOptionKey:  RuntimeProfitGuardUnverifiedBlock,
		RuntimeProfitGuardMappedModelActionOptionKey: RuntimeProfitGuardMappedBlock,
		RuntimeProfitGuardMaxOutputTokensOptionKey:   "4096",
	}
	for key, value := range expected {
		if defaults[key] != value {
			t.Fatalf("default %s = %q, want %q", key, defaults[key], value)
		}
	}
}

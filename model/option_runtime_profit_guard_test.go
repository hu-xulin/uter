package model

import (
	"testing"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func TestRuntimeProfitGuardOptionsRegistered(t *testing.T) {
	InitOptionMap()
	for key, want := range operation_setting.RuntimeProfitGuardOptionDefaults() {
		got, ok := common.OptionMap[key]
		if !ok {
			t.Fatalf("option %s is not registered; database values will not load at startup", key)
		}
		if got != want {
			t.Fatalf("option %s default = %q, want %q", key, got, want)
		}
	}
}

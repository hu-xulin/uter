package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

// TestUpstreamMonitorAutoEnabledFailClosed locks the opt-in contract: the
// scheduled monitor sweep must never call an API key unless an operator set an
// explicit affirmative value. Missing / empty / malformed values stay off.
func TestUpstreamMonitorAutoEnabledFailClosed(t *testing.T) {
	previousMap := common.OptionMap
	previous, existed := previousMap[UpstreamMonitorAutoEnabledOption]
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	t.Cleanup(func() {
		if existed {
			common.OptionMap[UpstreamMonitorAutoEnabledOption] = previous
		} else {
			delete(common.OptionMap, UpstreamMonitorAutoEnabledOption)
		}
		common.OptionMap = previousMap
	})

	cases := []struct {
		name string
		set  *string
		want bool
	}{
		{"option missing", nil, false},
		{"empty string", strPtr(""), false},
		{"whitespace", strPtr("   "), false},
		{"literal false", strPtr("false"), false},
		{"zero", strPtr("0"), false},
		{"garbage", strPtr("yes-please"), false},
		{"explicit true", strPtr("true"), true},
		{"affirmative one", strPtr("1"), true},
		{"case insensitive", strPtr(" TRUE "), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.set == nil {
				delete(common.OptionMap, UpstreamMonitorAutoEnabledOption)
			} else {
				common.OptionMap[UpstreamMonitorAutoEnabledOption] = *tc.set
			}
			assert.Equal(t, tc.want, UpstreamMonitorAutoEnabled())
		})
	}
}

func strPtr(s string) *string { return &s }

// TestRunScheduledUpstreamMonitorDisabledDoesNothing verifies the second gate:
// a claimed-but-stale system task cannot trigger probes after auto mode is
// turned off. With the gate closed the entry point returns an empty summary
// without touching any task (safe even with no DB configured in the test).
func TestRunScheduledUpstreamMonitorDisabledDoesNothing(t *testing.T) {
	previousMap := common.OptionMap
	previous, existed := previousMap[UpstreamMonitorAutoEnabledOption]
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	t.Cleanup(func() {
		if existed {
			common.OptionMap[UpstreamMonitorAutoEnabledOption] = previous
		} else {
			delete(common.OptionMap, UpstreamMonitorAutoEnabledOption)
		}
		common.OptionMap = previousMap
	})
	common.OptionMap[UpstreamMonitorAutoEnabledOption] = "false"

	summary, err := RunScheduledUpstreamMonitor(context.Background())
	require.NoError(t, err)
	assert.Equal(t, UpstreamRunSummary{}, summary,
		"disabled auto mode must not run any task or produce any report")
}

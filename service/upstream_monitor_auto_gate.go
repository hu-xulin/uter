package service

import (
	"strings"

	"github.com/uter-ai/uter/common"
)

// UpstreamMonitorAutoEnabledOption gates every AUTOMATIC upstream-monitor
// probe. It is deliberately opt-in and defaults to off: an absent, empty,
// malformed or non-affirmative value must never let the scheduler spend an
// API key. Manual runs (POST /api/upstream-monitor/:id/run) do not consult
// this gate — the operator triggers those one task at a time.
const UpstreamMonitorAutoEnabledOption = "monitor_setting.upstream_monitor_auto_enabled"

// UpstreamMonitorAutoEnabled reports whether the scheduled monitor sweep may
// call upstream API keys. Fail-closed: only an explicit affirmative value
// enables it; everything else (missing option included) keeps it disabled.
func UpstreamMonitorAutoEnabled() bool {
	raw := strings.ToLower(strings.TrimSpace(common.GetOption(UpstreamMonitorAutoEnabledOption)))
	return raw == "true" || raw == "1"
}

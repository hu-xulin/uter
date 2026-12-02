package operation_setting

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// RuntimeProfitGuardMode controls whether a detected loss-making request is
// only observed or actually rejected before upstream forwarding.
const (
	RuntimeProfitGuardModeDryRun  = "dry_run"
	RuntimeProfitGuardModeEnforce = "enforce"
)

// RuntimeProfitGuardUnverifiedAction controls requests whose purchase price
// cannot be verified from a stored contract. "block" is fail-closed.
const (
	RuntimeProfitGuardUnverifiedObserve = "observe"
	RuntimeProfitGuardUnverifiedBlock   = "block"
)

// RuntimeProfitGuardMappedAction controls requests whose upstream model was
// replaced by a channel/model mapping. "block" is fail-closed because the
// frozen purchase contract may describe a different model.
const (
	RuntimeProfitGuardMappedObserve = "observe"
	RuntimeProfitGuardMappedBlock   = "block"
)

// RuntimeProfitGuardOptionKeys are the persisted option keys. They are
// registered in model.InitOptionMap so database values are loaded at startup.
const (
	RuntimeProfitGuardEnabledOptionKey           = "RuntimeProfitGuardEnabled"
	RuntimeProfitGuardModeOptionKey              = "RuntimeProfitGuardMode"
	RuntimeProfitGuardMinMarginRateOptionKey     = "RuntimeProfitGuardMinMarginRate"
	RuntimeProfitGuardUnverifiedActionOptionKey  = "RuntimeProfitGuardUnverifiedCostAction"
	RuntimeProfitGuardMappedModelActionOptionKey = "RuntimeProfitGuardMappedModelAction"
	RuntimeProfitGuardMaxOutputTokensOptionKey   = "RuntimeProfitGuardMaxOutputTokens"
)

// RuntimeProfitGuardSettings is the runtime loss gate configuration. It never
// changes sale prices; it only decides whether a request may be forwarded.
type RuntimeProfitGuardSettings struct {
	Enabled           bool
	Mode              string
	MinMarginRate     float64
	UnverifiedAction  string
	MappedModelAction string
	MaxOutputTokens   int
}

// defaultRuntimeProfitGuard keeps the gate observable but non-blocking after
// upgrade. Operators must explicitly switch Mode to enforce to reject traffic.
func defaultRuntimeProfitGuard() RuntimeProfitGuardSettings {
	return RuntimeProfitGuardSettings{
		Enabled:           true,
		Mode:              RuntimeProfitGuardModeDryRun,
		MinMarginRate:     0.05,
		UnverifiedAction:  RuntimeProfitGuardUnverifiedBlock,
		MappedModelAction: RuntimeProfitGuardMappedBlock,
		MaxOutputTokens:   4096,
	}
}

var (
	runtimeProfitGuardMu    sync.RWMutex
	runtimeProfitGuardState = defaultRuntimeProfitGuard()
)

// GetRuntimeProfitGuard returns an immutable snapshot. Request handling must
// use this accessor so an option update cannot publish a half-updated gate.
func GetRuntimeProfitGuard() RuntimeProfitGuardSettings {
	runtimeProfitGuardMu.RLock()
	defer runtimeProfitGuardMu.RUnlock()
	return runtimeProfitGuardState
}

// SetRuntimeProfitGuard publishes a complete snapshot atomically.
func SetRuntimeProfitGuard(settings RuntimeProfitGuardSettings) {
	runtimeProfitGuardMu.Lock()
	runtimeProfitGuardState = settings
	runtimeProfitGuardMu.Unlock()
}

// ResetRuntimeProfitGuard restores defaults. It is used by option loading and
// by tests that mutate the runtime settings.
func ResetRuntimeProfitGuard() {
	SetRuntimeProfitGuard(defaultRuntimeProfitGuard())
}

// IsRuntimeProfitGuardOption reports whether key belongs to the runtime loss
// gate. Unknown keys are left to the existing option validation chain.
func IsRuntimeProfitGuardOption(key string) bool {
	switch key {
	case RuntimeProfitGuardEnabledOptionKey,
		RuntimeProfitGuardModeOptionKey,
		RuntimeProfitGuardMinMarginRateOptionKey,
		RuntimeProfitGuardUnverifiedActionOptionKey,
		RuntimeProfitGuardMappedModelActionOptionKey,
		RuntimeProfitGuardMaxOutputTokensOptionKey:
		return true
	default:
		return false
	}
}

// ValidateRuntimeProfitGuardOption rejects invalid values before persistence.
// A missing value is invalid for every key: the default is registered in the
// option map and is always sent by the management UI.
func ValidateRuntimeProfitGuardOption(key, value string) error {
	if !IsRuntimeProfitGuardOption(key) {
		return nil
	}
	trimmed := strings.TrimSpace(value)
	switch key {
	case RuntimeProfitGuardEnabledOptionKey:
		_, err := strconv.ParseBool(trimmed)
		if err != nil {
			return fmt.Errorf("%s must be true or false", key)
		}
	case RuntimeProfitGuardModeOptionKey:
		if trimmed != RuntimeProfitGuardModeDryRun && trimmed != RuntimeProfitGuardModeEnforce {
			return fmt.Errorf("%s must be %s or %s", key, RuntimeProfitGuardModeDryRun, RuntimeProfitGuardModeEnforce)
		}
	case RuntimeProfitGuardMinMarginRateOptionKey:
		rate, err := strconv.ParseFloat(trimmed, 64)
		if err != nil || math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 || rate >= 1 {
			return fmt.Errorf("%s must be a finite number in [0, 1)", key)
		}
	case RuntimeProfitGuardUnverifiedActionOptionKey:
		if trimmed != RuntimeProfitGuardUnverifiedObserve && trimmed != RuntimeProfitGuardUnverifiedBlock {
			return fmt.Errorf("%s must be %s or %s", key, RuntimeProfitGuardUnverifiedObserve, RuntimeProfitGuardUnverifiedBlock)
		}
	case RuntimeProfitGuardMappedModelActionOptionKey:
		if trimmed != RuntimeProfitGuardMappedObserve && trimmed != RuntimeProfitGuardMappedBlock {
			return fmt.Errorf("%s must be %s or %s", key, RuntimeProfitGuardMappedObserve, RuntimeProfitGuardMappedBlock)
		}
	case RuntimeProfitGuardMaxOutputTokensOptionKey:
		limit, err := strconv.Atoi(trimmed)
		if err != nil || limit < 0 {
			return fmt.Errorf("%s must be a non-negative integer", key)
		}
	}
	return nil
}

// ApplyRuntimeProfitGuardOption publishes a validated option to the runtime
// settings. Invalid values fall back to the registered default instead of
// disabling the gate by accident.
func ApplyRuntimeProfitGuardOption(key, value string) error {
	if !IsRuntimeProfitGuardOption(key) {
		return nil
	}
	if err := ValidateRuntimeProfitGuardOption(key, value); err != nil {
		return err
	}
	trimmed := strings.TrimSpace(value)
	next := GetRuntimeProfitGuard()
	switch key {
	case RuntimeProfitGuardEnabledOptionKey:
		next.Enabled, _ = strconv.ParseBool(trimmed)
	case RuntimeProfitGuardModeOptionKey:
		next.Mode = trimmed
	case RuntimeProfitGuardMinMarginRateOptionKey:
		next.MinMarginRate, _ = strconv.ParseFloat(trimmed, 64)
	case RuntimeProfitGuardUnverifiedActionOptionKey:
		next.UnverifiedAction = trimmed
	case RuntimeProfitGuardMappedModelActionOptionKey:
		next.MappedModelAction = trimmed
	case RuntimeProfitGuardMaxOutputTokensOptionKey:
		next.MaxOutputTokens, _ = strconv.Atoi(trimmed)
	}
	SetRuntimeProfitGuard(next)
	return nil
}

// RuntimeProfitGuardOptionDefaults returns the values registered into the
// option map. Keeping this next to the settings prevents drift after upgrade.
func RuntimeProfitGuardOptionDefaults() map[string]string {
	settings := GetRuntimeProfitGuard()
	return map[string]string{
		RuntimeProfitGuardEnabledOptionKey:           strconv.FormatBool(settings.Enabled),
		RuntimeProfitGuardModeOptionKey:              settings.Mode,
		RuntimeProfitGuardMinMarginRateOptionKey:     strconv.FormatFloat(settings.MinMarginRate, 'f', -1, 64),
		RuntimeProfitGuardUnverifiedActionOptionKey:  settings.UnverifiedAction,
		RuntimeProfitGuardMappedModelActionOptionKey: settings.MappedModelAction,
		RuntimeProfitGuardMaxOutputTokensOptionKey:   strconv.Itoa(settings.MaxOutputTokens),
	}
}

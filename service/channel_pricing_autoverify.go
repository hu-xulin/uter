package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

const (
	ChannelPricingAutoVerifyPrefix     = "ChannelPricingAutoVerify:"
	ChannelPricingCatalogVerifyPrefix  = "ChannelPricingCatalogVerify:"
	channelPricingCatalogVerifyTimeout = 20 * time.Second
	// channelPricingCatalogVerifyMaxAttempts bounds transient upstream retries
	// during catalog parity. All attempts share the verification deadline, so
	// backoff can never extend the total time budget.
	channelPricingCatalogVerifyMaxAttempts = 3
	channelPricingCatalogVerifyRetryBase   = 200 * time.Millisecond
)

// fetchCatalogWithBackoff retries a transient catalog fetch with exponential
// backoff. Every attempt shares ctx, so the outer verification deadline is
// never exceeded; a cancelled deadline aborts immediately.
func fetchCatalogWithBackoff(ctx context.Context, fetch func(context.Context) ([]string, error)) ([]string, error) {
	var lastErr error
	for attempt := 0; attempt < channelPricingCatalogVerifyMaxAttempts; attempt++ {
		if attempt > 0 {
			backoff := channelPricingCatalogVerifyRetryBase * time.Duration(1<<(attempt-1))
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
		}
		models, err := fetch(ctx)
		if err == nil {
			return models, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

// AutoVerifyChannelPricing runs the deterministic price-contract check after a
// sync and persists the report, so verification needs no operator click. A
// failed rule is surfaced as a system error; the review gate already prevents
// an automatic price from billing.
func AutoVerifyChannelPricing(channelID int) {
	AutoVerifyChannelPricingWithContext(context.Background(), channelID)
}

// AutoVerifyChannelPricingWithContext is the context-aware form used by
// Uter.api operations. An operation-scoped Uter.api cache in ctx is reused by
// catalog parity so the sync and its verification inspect one snapshot.
func AutoVerifyChannelPricingWithContext(ctx context.Context, channelID int) {
	if channelID <= 0 {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	report, err := ReconcileChannelUpstreamBilling(channelID)
	if err != nil {
		common.SysError(common.LogText("auto verify channel %d pricing failed: %s", channelID, err.Error()))
		return
	}
	encoded, err := common.Marshal(report)
	if err != nil {
		return
	}
	if err := model.UpdateOption(ChannelPricingAutoVerifyPrefix+fmt.Sprintf("%d", channelID), string(encoded)); err != nil {
		common.SysError(common.LogText("persist auto verify channel %d failed: %s", channelID, err.Error()))
	}
	if report.Status != UpstreamReconcileRulesPassed {
		common.SysError(common.LogText(
			"auto verify channel %d pricing status=%s failed_rules=%d",
			channelID, report.Status, report.Summary[UpstreamReconcileRuleFailed],
		))
	}
	autoVerifyChannelCatalogWithContext(ctx, channelID)
}

// autoVerifyChannelCatalog compares the provider's complete catalog with Uter's
// rows after each successful sync and persists the result for audit. A provider
// without a catalog adapter records no completeness claim.
func autoVerifyChannelCatalog(channelID int) {
	autoVerifyChannelCatalogWithContext(context.Background(), channelID)
}

func autoVerifyChannelCatalogWithContext(ctx context.Context, channelID int) {
	if ctx == nil {
		ctx = context.Background()
	}
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		return
	}
	baseURL := ""
	if channel.BaseURL != nil {
		baseURL = strings.TrimSpace(*channel.BaseURL)
	}
	// The Uter.api catalog gate must key off the channel, not the provider
	// descriptor: UpstreamProviderForChannel resolves dedicated type-64 (and
	// legacy UterRoute) channels to the "uter" capability descriptor, so a
	// provider.ID == "uterapi" check is unreachable for exactly the channels
	// that need the authorized-subset comparison. Use the same type-or-host
	// predicate as the sync gates so those channels are never silently skipped.
	isUterAPI := isUterAPIPricingChannel(channel)
	catalogProvider := UpstreamCatalogProviderForChannel(channel.Type, baseURL)
	apiKey := ""
	if key, _, keyErr := channel.GetNextEnabledKey(); keyErr == nil {
		apiKey = strings.TrimSpace(key)
	}
	ctx, cancel := context.WithTimeout(ctx, channelPricingCatalogVerifyTimeout)
	defer cancel()
	// No billing group configured is a configuration gap, not a transient
	// failure; keep the original behavior of skipping the completeness claim.
	uterGroup := ""
	if isUterAPI {
		uterGroup = GetGenericUpstreamBillingGroup(channelID)
		if uterGroup == "" {
			return
		}
	}
	var models []string
	var catalogErr error
	fetchCatalog := func(fetchCtx context.Context) ([]string, error) {
		if isUterAPI {
			// Uter.api group keys see a subset of the account-wide pricing document.
			// Completeness must be measured against that authorized subset, otherwise
			// every other group's model is falsely reported as MODEL_MISSING.
			return DiscoverAuthorizedUterAPIModels(fetchCtx, baseURL, uterGroup, enabledUterAPIKeys(channel))
		}
		return FetchUpstreamModelNames(fetchCtx, catalogProvider, UpstreamFetchConfig{
			BaseURL: baseURL, APIKey: apiKey, ChannelID: channelID,
		})
	}
	models, catalogErr = fetchCatalogWithBackoff(ctx, fetchCatalog)
	if catalogErr != nil {
		if isUterAPI {
			// A catalog that could never be fetched must not be silently skipped:
			// emit one bounded event so the missing completeness claim is visible.
			AppendUterAPIObservabilityEvent(
				UterAPIEventCatalogVerifyFailed, "warn", channelID, channel.Name,
				fmt.Sprintf("catalog parity fetch failed after %d attempts: %s",
					channelPricingCatalogVerifyMaxAttempts, catalogErr.Error()),
				time.Now().UTC(),
			)
		} else {
			common.SysError(common.LogText(
				"auto verify channel %d catalog fetch failed after %d attempts: %s",
				channelID, channelPricingCatalogVerifyMaxAttempts, catalogErr.Error(),
			))
		}
		return
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return
	}
	// Redirected channels store price rows under request aliases while the
	// upstream catalogue uses raw names. Compare both on the upstream identity
	// so aliases are not misread as missing models.
	if isUterAPI || catalogProvider == "uterapi" || catalogProvider == "uterroute" {
		rows = normalizeParityRowsForModelMapping(rows, channel.GetModelMapping())
	}
	parity := BuildUpstreamParityReportWithCatalog(channelID, channel.Name, rows, models, time.Now().UTC())
	encoded, err := common.Marshal(parity)
	if err != nil {
		return
	}
	key := ChannelPricingCatalogVerifyPrefix + fmt.Sprintf("%d", channelID)
	if err := model.UpdateOption(key, string(encoded)); err != nil {
		common.SysError(common.LogText("persist catalog verify channel %d failed: %s", channelID, err.Error()))
		return
	}
	if missing := parity.Summary[UpstreamParityModelMissing]; missing > 0 {
		common.SysError(common.LogText(
			"auto verify channel %d catalog has %d upstream model(s) without Uter pricing rows",
			channelID, missing,
		))
	}
}

// normalizeParityRowsForModelMapping rewrites stored request aliases to their
// upstream identities for catalog completeness checks. The original rows are
// copied so the persisted pricing table is never mutated by an audit.
func normalizeParityRowsForModelMapping(rows []model.ChannelModelPricing, modelMapping string) []model.ChannelModelPricing {
	var mapping map[string]string
	if strings.TrimSpace(modelMapping) != "" {
		_ = common.UnmarshalJsonStr(modelMapping, &mapping)
	}
	if len(mapping) == 0 {
		return rows
	}
	out := make([]model.ChannelModelPricing, len(rows))
	copy(out, rows)
	for i := range out {
		if resolved, cyclic := followUterRouteModelMapping(mapping, out[i].ModelName); !cyclic && resolved != "" {
			out[i].ModelName = resolved
		}
	}
	return out
}

// AppendChannelModelNames adds newly discovered upstream models to a channel
// without dropping or reordering existing entries. Deletions stay lifecycle
// driven, so an upstream outage cannot remove a served model automatically.
func AppendChannelModelNames(channel *model.Channel, names []string) (int, error) {
	if channel == nil || len(names) == 0 {
		return 0, nil
	}
	added := mergeChannelModelNames(channel.GetModels(), names)
	if len(added) == 0 {
		return 0, nil
	}
	models := append(channel.GetModels(), added...)
	channel.Models = strings.Join(models, ",")
	if err := channel.Update(); err != nil {
		return 0, err
	}
	if err := channel.UpdateAbilities(nil); err != nil {
		common.SysError(common.LogText("update abilities after auto model add failed: channel_id=%d error=%v", channel.Id, err))
	}
	model.BumpSyncTopic(model.SyncTopicChannels)
	return len(added), nil
}

package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

const (
	ChannelPricingAutoVerifyPrefix     = model.ChannelPricingAutoVerifyOptionPrefix
	ChannelPricingCatalogVerifyPrefix  = model.ChannelPricingCatalogVerifyPrefix
	channelPricingCatalogVerifyTimeout = 20 * time.Second
	// channelPricingCatalogVerifyMaxAttempts bounds transient upstream retries
	// during catalog parity. All attempts share the verification deadline, so
	// backoff can never extend the total time budget.
	channelPricingCatalogVerifyMaxAttempts = 3
	channelPricingCatalogVerifyRetryBase   = 200 * time.Millisecond
)

// autoVerifyRunner is the single post-commit verification executor. Every
// production commit path runs auto verification THROUGH this variable, and the
// Uter Route version gate reads the same variable as its auto_verify evidence.
// Binding the gate to the real executor (instead of a hardcoded true) makes
// the gate falsifiable: detaching verification here both stops it running and
// fails the activation gate, so a version can never be published on a promise
// of verification that the binary cannot actually perform. It is a variable
// only so tests can prove that failure mode; production never reassigns it.
var autoVerifyRunner = AutoVerifyChannelPricingWithContext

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

// FetchChannelParityCatalog resolves the comparison universe for a channel's
// catalog parity. Uter-API keys only see the models enabled for their billing
// group; comparing them against the account-wide pricing document reports every
// other group's model as MODEL_MISSING. All other channels use their registered
// catalog adapter. Both the manual parity endpoint and the post-sync verifier
// must call this function so they can never disagree about completeness.
func FetchChannelParityCatalog(ctx context.Context, channel *model.Channel) ([]string, error) {
	if channel == nil {
		return nil, errors.New("channel is nil")
	}
	if isUterAPIPricingChannel(channel) {
		group := GetGenericUpstreamBillingGroup(channel.Id)
		if group == "" {
			return nil, errors.New("Uter-API upstream billing group is not configured")
		}
		return DiscoverAuthorizedUterAPIModels(ctx, channel.GetBaseURL(), group, enabledUterAPIKeys(channel))
	}
	baseURL := strings.TrimSpace(channel.GetBaseURL())
	apiKey := ""
	if key, _, keyErr := channel.GetNextEnabledKey(); keyErr == nil {
		apiKey = strings.TrimSpace(key)
	}
	return FetchUpstreamModelNames(ctx, UpstreamCatalogProviderForChannel(channel.Type, baseURL), UpstreamFetchConfig{
		BaseURL: baseURL, APIKey: apiKey, ChannelID: channel.Id,
	})
}

// NormalizeParityRowsForChannel rewrites stored request aliases to upstream
// identities for channels whose catalog uses raw names. Manual parity and the
// post-sync verifier must apply the same rewrite, otherwise aliases are counted
// as missing in one report but not the other.
func NormalizeParityRowsForChannel(channel *model.Channel, rows []model.ChannelModelPricing) []model.ChannelModelPricing {
	if channel == nil {
		return rows
	}
	provider := UpstreamCatalogProviderForChannel(channel.Type, strings.TrimSpace(channel.GetBaseURL()))
	if isUterAPIPricingChannel(channel) || provider == "uterapi" || provider == "uterclaude" || provider == "utergpt" || provider == "uterroute" {
		return normalizeParityRowsForModelMapping(rows, channel.GetModelMapping())
	}
	return rows
}

// ChannelPricingVerificationResult is the structured outcome of a post-sync
// price verification. It replaces the previous log-only void contract so a
// sync caller can distinguish a passed verification from a partial one, a
// hard failure, or an intentionally skipped channel, and propagate that into
// task status (Phase 6 of the pricing-governance integration).
type ChannelPricingVerificationResult struct {
	ChannelID       int      `json:"channel_id"`
	SyncRunID       string   `json:"sync_run_id,omitempty"`
	ContractStatus  string   `json:"contract_status"`
	CatalogStatus   string   `json:"catalog_status"`
	OverallStatus   string   `json:"overall_status"`
	VerifiedModels  int      `json:"verified_models"`
	FailedModels    int      `json:"failed_models"`
	MissingModels   int      `json:"missing_models"`
	ReviewModels    int      `json:"review_models"`
	ReportPersisted bool     `json:"report_persisted"`
	Errors          []string `json:"errors,omitempty"`
}

// ChannelPricingCatalogResult is the structured outcome of the catalog-parity
// half of verification, returned by the internal verifier so the outer result
// can carry an honest catalog status instead of a void side effect.
type ChannelPricingCatalogResult struct {
	Status        string
	MissingModels int
	Errors        []string
}

const (
	ChannelPricingVerifyStatusSuccess = "SUCCESS"
	ChannelPricingVerifyStatusPartial = "PARTIALLY_VERIFIED"
	ChannelPricingVerifyStatusFailed  = "FAILED"
	ChannelPricingVerifyStatusSkipped = "SKIPPED"

	// ChannelPricingVerifyContractError marks a contract check that could not
	// be performed or persisted, distinct from a rule that actually failed.
	ChannelPricingVerifyContractError  = "CONTRACT_ERROR"
	ChannelPricingVerifyCatalogPassed  = "CATALOG_PASSED"
	ChannelPricingVerifyCatalogFailed  = "CATALOG_FAILED"
	ChannelPricingVerifyCatalogSkipped = "CATALOG_SKIPPED"
)

// DeriveOverallStatus folds the contract and catalog outcomes into one honest
// terminal status. A hard contract error fails the whole verification; any
// rule/catalog degradation is only partial; a report that could not be
// persisted can never be fully verified; only all-pass plus a persisted
// report is SUCCESS. Fail-closed by default.
func (r ChannelPricingVerificationResult) DeriveOverallStatus() string {
	switch {
	case r.ContractStatus == ChannelPricingVerifyContractError:
		return ChannelPricingVerifyStatusFailed
	case r.ContractStatus == UpstreamReconcilePartial:
		return ChannelPricingVerifyStatusPartial
	case r.CatalogStatus == ChannelPricingVerifyCatalogFailed:
		return ChannelPricingVerifyStatusPartial
	case !r.ReportPersisted:
		return ChannelPricingVerifyStatusPartial
	case r.ReviewModels > 0:
		// A current billable model without an executable verified rule is an
		// unverified model. All other checks passing does not license SUCCESS.
		return ChannelPricingVerifyStatusPartial
	case r.ContractStatus == UpstreamReconcileRulesPassed &&
		r.CatalogStatus == ChannelPricingVerifyCatalogPassed:
		return ChannelPricingVerifyStatusSuccess
	default:
		return ChannelPricingVerifyStatusPartial
	}
}

// ChannelPricingVerificationFailure folds a verification outcome into one
// error that sync tasks and controllers propagate. It returns a non-nil error
// only for hard failures: a verifier/persistence error or a CONTRACT_ERROR
// terminal status. Those can never be misreported as SUCCESS.
//
// Degraded outcomes (PARTIALLY_VERIFIED / SKIPPED) are a different class: a
// provider without an authorized catalogue API is a normal deployment, and the
// degradation is already captured by the persisted report and OverallStatus.
// Aborting an otherwise valid sync for those would make every such channel
// permanently unsyncable. Call sites still record the degradation through
// ChannelPricingVerificationSummary so it remains visible in task state.
func ChannelPricingVerificationFailure(result ChannelPricingVerificationResult, err error) error {
	runID := strings.TrimSpace(result.SyncRunID)
	if runID == "" {
		runID = "unknown"
	}
	if err != nil {
		return fmt.Errorf("pricing verification failed channel_id=%d run_id=%s: %w", result.ChannelID, runID, err)
	}
	if result.OverallStatus == ChannelPricingVerifyStatusFailed {
		reason := strings.Join(result.Errors, "; ")
		if reason == "" {
			reason = result.ContractStatus
		}
		return fmt.Errorf("pricing verification %s channel_id=%d run_id=%s: %s",
			result.OverallStatus, result.ChannelID, runID, reason)
	}
	return nil
}

// ChannelPricingVerificationSummary renders a compact, traceable status line
// for task summaries and sync-state records. Degraded verifications do not
// abort the sync but must remain visible so the console never implies a full
// verification that did not happen.
func ChannelPricingVerificationSummary(result ChannelPricingVerificationResult) string {
	// 任务执行态与价格验证态分列：任务成功不代表价格 VERIFIED。
	taskStatus := DeriveTaskExecutionStatusFromVerification(
		result.OverallStatus, result.ContractStatus, false, result.ReportPersisted)
	parts := []string{
		"status=" + result.OverallStatus,
		"task_status=" + string(taskStatus),
		"run_id=" + result.SyncRunID,
	}
	if len(result.Errors) > 0 {
		parts = append(parts, "errors="+strings.Join(result.Errors, "; "))
	}
	return strings.Join(parts, " ")
}

// AutoVerifyChannelPricing runs the deterministic price-contract check after a
// sync and persists the report. It is the thin compatibility wrapper for call
// sites that only need the work performed; new sync main flows should call
// AutoVerifyChannelPricingWithContext and consume the returned result.
func AutoVerifyChannelPricing(channelID int) ChannelPricingVerificationResult {
	if autoVerifyRunner == nil {
		// A detached executor is a real verification failure, never a silent
		// success. This is the same signal the version gate reads.
		return ChannelPricingVerificationResult{
			ChannelID:      channelID,
			ContractStatus: ChannelPricingVerifyContractError,
			Errors:         []string{"auto verification executor is not wired"},
			OverallStatus:  ChannelPricingVerifyStatusFailed,
		}
	}
	result, _ := autoVerifyRunner(context.Background(), channelID)
	return result
}

// AutoVerifyChannelPricingWithContext is the context-aware form used by
// Uter-API operations. An operation-scoped Uter-API cache in ctx is reused by
// catalog parity so the sync and its verification inspect one snapshot. It
// returns a structured result and a real error; verification failures are no
// longer swallowed into log-only side effects.
func AutoVerifyChannelPricingWithContext(ctx context.Context, channelID int) (ChannelPricingVerificationResult, error) {
	result := ChannelPricingVerificationResult{
		ChannelID:      channelID,
		SyncRunID:      uuid.NewString(),
		ContractStatus: ChannelPricingVerifyContractError,
		CatalogStatus:  ChannelPricingVerifyCatalogSkipped,
	}
	if channelID <= 0 {
		result.ContractStatus = ""
		result.Errors = append(result.Errors, "channel_id is required")
		result.OverallStatus = ChannelPricingVerifyStatusSkipped
		return result, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	report, err := ReconcileChannelUpstreamBilling(channelID)
	if err != nil {
		common.SysError(common.LogText("auto verify channel %d pricing failed: %s", channelID, err.Error()))
		result.Errors = append(result.Errors, err.Error())
		result.OverallStatus = result.DeriveOverallStatus()
		return result, err
	}
	result.ContractStatus = report.Status
	result.VerifiedModels = report.Summary[UpstreamReconcileRulesPassed]
	result.FailedModels = report.Summary[UpstreamReconcileRuleFailed]
	result.ReviewModels = report.Summary[UpstreamReconcileNoRule] +
		report.Summary[upstreamReconcileNeedsReview]

	encoded, err := common.Marshal(report)
	if err != nil {
		result.Errors = append(result.Errors, err.Error())
		result.OverallStatus = result.DeriveOverallStatus()
		return result, err
	}
	if err := model.UpdateOption(ChannelPricingAutoVerifyPrefix+fmt.Sprintf("%d", channelID), string(encoded)); err != nil {
		common.SysError(common.LogText("persist auto verify channel %d failed: %s", channelID, err.Error()))
		result.Errors = append(result.Errors, err.Error())
		result.OverallStatus = result.DeriveOverallStatus()
		return result, err
	}
	result.ReportPersisted = true
	if report.Status != UpstreamReconcileRulesPassed {
		common.SysError(common.LogText(
			"auto verify channel %d pricing status=%s failed_rules=%d",
			channelID, report.Status, report.Summary[UpstreamReconcileRuleFailed],
		))
		result.Errors = append(result.Errors, common.LogText(
			"contract status=%s failed_rules=%d", report.Status, report.Summary[UpstreamReconcileRuleFailed],
		))
	}

	catalog := autoVerifyChannelCatalogWithContext(ctx, channelID)
	result.CatalogStatus = catalog.Status
	result.MissingModels = catalog.MissingModels
	result.Errors = append(result.Errors, catalog.Errors...)
	result.OverallStatus = result.DeriveOverallStatus()
	return result, nil
}

// autoVerifyChannelCatalog compares the provider's complete catalog with Uter's
// rows after each successful sync and persists the result for audit. A provider
// without a catalog adapter records no completeness claim.
func autoVerifyChannelCatalog(channelID int) ChannelPricingCatalogResult {
	return autoVerifyChannelCatalogWithContext(context.Background(), channelID)
}

func autoVerifyChannelCatalogWithContext(ctx context.Context, channelID int) ChannelPricingCatalogResult {
	result := ChannelPricingCatalogResult{Status: ChannelPricingVerifyCatalogSkipped}
	if ctx == nil {
		ctx = context.Background()
	}
	channel, err := model.GetChannelByIDForPricing(channelID, true)
	if err != nil || channel == nil {
		return result
	}
	// The Uter-API catalog gate must key off the channel, not the provider
	// descriptor: dedicated Uter-API channels advertise the "uter" capability
	// matrix, so a provider.ID == "uterapi" check is unreachable for exactly
	// the channels that need the authorized-subset comparison.
	isUterAPI := isUterAPIPricingChannel(channel)
	// No billing group configured is a configuration gap, not a transient
	// failure; keep the original behavior of skipping the completeness claim.
	if isUterAPI && GetGenericUpstreamBillingGroup(channelID) == "" {
		return result
	}
	ctx, cancel := context.WithTimeout(ctx, channelPricingCatalogVerifyTimeout)
	defer cancel()
	var models []string
	var catalogErr error
	fetchCatalog := func(fetchCtx context.Context) ([]string, error) {
		return FetchChannelParityCatalog(fetchCtx, channel)
	}
	models, catalogErr = fetchCatalogWithBackoff(ctx, fetchCatalog)
	if catalogErr != nil {
		reason := common.LogText("catalog parity fetch failed after %d attempts: %s",
			channelPricingCatalogVerifyMaxAttempts, catalogErr.Error())
		if isUterAPI {
			// A catalog that could never be fetched must not be silently skipped:
			// emit one bounded event so the missing completeness claim is visible.
			AppendUterAPIObservabilityEvent(
				UterAPIEventCatalogVerifyFailed, "warn", channelID, channel.Name,
				reason, time.Now().UTC(),
			)
		} else {
			common.SysError(common.LogText(
				"auto verify channel %d catalog fetch failed after %d attempts: %s",
				channelID, channelPricingCatalogVerifyMaxAttempts, catalogErr.Error(),
			))
		}
		result.Status = ChannelPricingVerifyCatalogFailed
		result.Errors = append(result.Errors, reason)
		return result
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		result.Status = ChannelPricingVerifyCatalogFailed
		result.Errors = append(result.Errors, err.Error())
		return result
	}
	// Redirected channels store price rows under request aliases while the
	// upstream catalogue uses raw names. Compare both on the upstream identity
	// so aliases are not misread as missing models.
	rows = NormalizeParityRowsForChannel(channel, rows)
	parity := BuildUpstreamParityReportWithCatalog(channelID, channel.Name, rows, models, time.Now().UTC())
	encoded, err := common.Marshal(parity)
	if err != nil {
		result.Status = ChannelPricingVerifyCatalogFailed
		result.Errors = append(result.Errors, err.Error())
		return result
	}
	key := ChannelPricingCatalogVerifyPrefix + fmt.Sprintf("%d", channelID)
	if err := model.UpdateOption(key, string(encoded)); err != nil {
		common.SysError(common.LogText("persist catalog verify channel %d failed: %s", channelID, err.Error()))
		result.Status = ChannelPricingVerifyCatalogFailed
		result.Errors = append(result.Errors, err.Error())
		return result
	}
	result.Status = ChannelPricingVerifyCatalogPassed
	if missing := parity.Summary[UpstreamParityModelMissing]; missing > 0 {
		result.MissingModels = missing
		common.SysError(common.LogText(
			"auto verify channel %d catalog has %d upstream model(s) without Uter pricing rows",
			channelID, missing,
		))
	}
	return result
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
	// Settings channels synthesise their routing entries from channel_settings;
	// writing abilities rows for them would leave unreachable duplicates that
	// the relay inner join can never read.
	if !model.IsChannelSettingID(channel.Id) {
		if err := channel.UpdateAbilities(nil); err != nil {
			common.SysError(common.LogText("update abilities after auto model add failed: channel_id=%d error=%v", channel.Id, err))
		}
	}
	model.BumpSyncTopic(model.SyncTopicChannels)
	return len(added), nil
}

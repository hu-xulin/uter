/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// PricingVersionStage is the recoverable commit state of one channel's price
// version. A candidate is staged outside the write transaction so SQLite never
// holds a long lock while prices are fetched, derived or verified.
type PricingVersionStage string

const (
	PricingVersionStateActive  PricingVersionStage = "ACTIVE"
	PricingVersionStateFailed  PricingVersionStage = "FAILED"
	PricingVersionStateStaged  PricingVersionStage = "STAGED"
	pricingVersionStatePrefix                      = model.UterRoutePricingVersionOptionPrefix
	pricingVersionRequiredKeys                     = "official_price,upstream_discount,channel_price,sale_price,manual_price_protection,auto_verify,price_identity,billing_expr"
)

// PricingVersionCheck is one gate that must pass before a candidate version is
// allowed to activate.
type PricingVersionCheck struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Reason string `json:"reason,omitempty"`
}

// PricingVersionCandidate is a fully prepared, not yet active price version.
type PricingVersionCandidate struct {
	ChannelID int    `json:"channel_id"`
	Version   string `json:"version"`
	// TaskID 关联触发本次发布的同步任务，写入 PricingRelease 作为审计线索。
	TaskID string `json:"task_id,omitempty"`
	// BaseVersion is the active version the candidate was prepared against.
	// When non-empty, activation is a compare-and-swap: it succeeds only if the
	// durable active version is still BaseVersion at commit time. This prevents
	// a stale sync task that returns late from overwriting a newer price version.
	// Empty keeps legacy behavior for callers that do not track a base version.
	BaseVersion string                               `json:"base_version,omitempty"`
	Records     []model.ChannelOfficialPricingRecord `json:"records"`
	Checks      []PricingVersionCheck                `json:"checks"`
	PreparedAt  int64                                `json:"prepared_at"`
	// CatalogBinding is written inside the same activation transaction as the
	// price rows and ACTIVE state. A candidate without one (legacy direct
	// callers) simply skips the binding write.
	CatalogBinding *PricingVersionCatalogBinding `json:"catalog_binding,omitempty"`
	// ExtraOptions are option rows written inside the same activation
	// transaction. Used by the manual sync to commit a discount-group switch
	// together with the price rows and version it was derived from, so a new
	// group can never be active against old prices.
	ExtraOptions map[string]string `json:"extra_options,omitempty"`
	// IdentityCommit is an optional provider-specific authorization CAS that
	// runs INSIDE the activation transaction, before any price row is written.
	// Uter.api uses it to keep its key/endpoint/group identity atomic with the
	// price rows. It returns option values that must be published to the
	// in-memory option map only after the transaction commits. A nil hook means
	// the provider has no independent identity protocol.
	// It is deliberately excluded from JSON: hooks are process-local code.
	IdentityCommit func(tx *gorm.DB) (map[string]string, error) `json:"-"`
	// RolledBackFrom marks a rollback activation and is written to the release
	// ledger's rolled_back_from column. Empty for a normal publish.
	RolledBackFrom string `json:"rolled_back_from,omitempty"`
	// ForceRewrite bypasses the version/fingerprint idempotency short-circuit.
	// Creation and post-edit re-verification derive a fresh sale price that may
	// have been cleared from the stored rows; skipping the write would leave
	// the channel stuck at official-only even though the upstream version is
	// unchanged. Periodic refreshes leave it false and stay idempotent.
	ForceRewrite bool `json:"force_rewrite,omitempty"`
}

// pricingVersionBindingWriteHook is a test-only failure injection point. It
// runs inside the activation transaction, immediately before the catalogue
// binding is written, so a test can prove a binding failure rolls back the
// price rows and the ACTIVE state together. Production always leaves it nil.
var pricingVersionBindingWriteHook func() error

// ErrPricingVersionConflict signals that the durable active version changed
// after this candidate was prepared (a concurrent sync committed a newer one).
var ErrPricingVersionConflict = errors.New("pricing version conflict: active version changed since prepare")

// durableActiveVersion reads the committed active version from the option table
// inside the caller's transaction. Unlike LoadPricingVersionState (which reads
// the in-memory OptionMap), this observes other tasks' committed writes, so it
// is the correct source of truth for a compare-and-swap.
func durableActiveVersion(tx *gorm.DB, channelID int) (string, error) {
	version, _, err := durableActiveVersionAndFingerprint(tx, channelID)
	return version, err
}

// durableActiveVersionAndFingerprint additionally returns the content
// fingerprint of the rows the active version was last committed with. A state
// written before the fingerprint existed returns an empty string, which forces
// one rewrite so a derivation-code fix can self-heal rows whose upstream
// version never changed.
func durableActiveVersionAndFingerprint(tx *gorm.DB, channelID int) (string, string, error) {
	var option model.Option
	err := tx.Where("key = ?", pricingVersionStateKey(channelID)).First(&option).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	var state PricingVersionState
	if err := common.Unmarshal([]byte(strings.TrimSpace(option.Value)), &state); err != nil {
		return "", "", err
	}
	if state.Status != PricingVersionStateActive {
		return "", "", nil
	}
	return state.ActiveVersion, state.ContentFingerprint, nil
}

// PricingVersionState is the durable, recoverable commit record for a channel.
type PricingVersionState struct {
	ChannelID     int                 `json:"channel_id"`
	Status        PricingVersionStage `json:"status"`
	ActiveVersion string              `json:"active_version,omitempty"`
	// ContentFingerprint is the hash of the derived price rows committed with
	// ActiveVersion. The upstream version alone cannot prove the rows are
	// current: derivation code can change while the upstream catalogue version
	// stays identical.
	ContentFingerprint string `json:"content_fingerprint,omitempty"`
	Candidate          string `json:"candidate,omitempty"`
	LastError          string `json:"last_error,omitempty"`
	UpdatedAt          int64  `json:"updated_at"`
}

func pricingVersionStateKey(channelID int) string {
	return fmt.Sprintf("%s%d", pricingVersionStatePrefix, channelID)
}

// LoadPricingVersionState returns the persisted commit state, or nil when the
// channel has never gone through a versioned commit.
func LoadPricingVersionState(channelID int) *PricingVersionState {
	if channelID <= 0 {
		return nil
	}
	raw := strings.TrimSpace(common.GetOption(pricingVersionStateKey(channelID)))
	if raw == "" {
		return nil
	}
	var state PricingVersionState
	if err := common.Unmarshal([]byte(raw), &state); err != nil {
		return nil
	}
	return &state
}

func stateString(state PricingVersionState) string {
	raw, err := common.Marshal(state)
	if err != nil {
		return ""
	}
	return string(raw)
}

func savePricingVersionState(tx *gorm.DB, state PricingVersionState) error {
	raw, err := common.Marshal(state)
	if err != nil {
		return err
	}
	if tx != nil {
		return model.UpdateOptionInTx(tx, pricingVersionStateKey(state.ChannelID), string(raw))
	}
	return model.UpdateOption(pricingVersionStateKey(state.ChannelID), string(raw))
}

// requiredPricingVersionChecks is the ordered list of gates the caller must
// prove before activation. All nine steps from the pricing contract are
// represented: official price, upstream discount, channel price, sale price,
// manual protection, auto verification, price identity, expression compile,
// and version generation (the last is computed here).
func requiredPricingVersionChecks() []string {
	return strings.Split(pricingVersionRequiredKeys, ",")
}

// pricingVersionRowEvidence distinguishes a usable price contract from an
// official absolute tier. Upstream expressions and ratio-only references are
// legitimate quote contracts but must never be promoted into Tiers; requiring
// Tiers on every row would reject those rows and violate the four-class price
// rule. Review-only rows are parked for an operator: they may defer the
// upstream/channel quote, but sale_price still refuses to make them billable.
type pricingVersionRowEvidence struct {
	official     bool
	upstream     bool
	channel      bool
	saleContract bool
}

func pricingVersionRowContract(view model.ChannelOfficialPricing, internalRaw string) pricingVersionRowEvidence {
	hasOfficialTier := len(view.Tiers) > 0
	hasRatioBasis := view.RatioBasis != nil
	hasExecutableExpr := strings.TrimSpace(view.BillingExpr) != "" &&
		view.ExpressionStatus == UpstreamExpressionExecutable
	hasChannelQuote := view.ChannelPrice != nil ||
		len(view.ChannelPriceTiers) > 0 || view.DiscountRatio != nil

	saleContractOK := false
	if strings.TrimSpace(internalRaw) != "" {
		var internal model.ChannelInternalPricing
		if common.UnmarshalJsonStr(internalRaw, &internal) == nil {
			if _, err := model.NormalizeChannelInternalPricing(&internal); err == nil {
				saleContractOK = true
			}
		}
	}

	return pricingVersionRowEvidence{
		official:     hasOfficialTier || hasRatioBasis || hasExecutableExpr || hasChannelQuote,
		upstream:     hasChannelQuote || hasRatioBasis || hasExecutableExpr || saleContractOK || view.NeedsReview,
		channel:      hasChannelQuote || hasExecutableExpr || saleContractOK || view.NeedsReview,
		saleContract: saleContractOK,
	}
}

// candidateVersionID derives a deterministic version from the prepared rows.
func candidateVersionID(records []model.ChannelOfficialPricingRecord) string {
	parts := make([]string, 0, len(records))
	for _, record := range records {
		parts = append(parts, strings.Join([]string{
			record.Provider, record.ModelProvider, record.ModelName,
			record.Currency, record.NormalizedPricing, record.InternalPricing,
			record.PurchasePricing,
		}, "|"))
	}
	sort.Strings(parts)
	digest := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return fmt.Sprintf("%x", digest[:16])
}

// pricingReleaseForCandidate 把已通过门禁的价格版本转换为发布账本记录。
// 所有字段都来自候选本身或当前失效快照，不复制外部合计，保证发布记录可复算。
func pricingReleaseForCandidate(
	candidate *PricingVersionCandidate,
	version, fingerprint string,
	baseVersion int64,
) model.PricingRelease {
	modelNames := make([]string, 0, len(candidate.Records))
	for _, record := range candidate.Records {
		if name := strings.TrimSpace(record.ModelName); name != "" {
			modelNames = append(modelNames, name)
		}
	}
	sort.Strings(modelNames)
	scopeRaw, _ := common.Marshal(modelNames)
	snapshotRaw, _ := common.Marshal(map[string]any{
		"fingerprint": fingerprint,
		"records":     candidate.Records,
	})
	verificationRaw, _ := common.Marshal(candidate.Checks)
	ruleVersionsRaw, _ := common.Marshal(model.CurrentCacheInvalidationSnapshot())
	diffRaw, _ := common.Marshal(map[string]any{
		"from_version": baseVersion,
		"to_version":   version,
		"fingerprint":  fingerprint,
		"models":       modelNames,
	})
	sourceVersions := ""
	if candidate.CatalogBinding != nil {
		if raw, err := common.Marshal(candidate.CatalogBinding); err == nil {
			sourceVersions = string(raw)
		}
	}
	taskID := strings.TrimSpace(candidate.TaskID)
	if taskID == "" {
		taskID = "pricing-version"
	}
	modelSetSum := sha256.Sum256([]byte(strings.Join(modelNames, "\n")))
	return model.PricingRelease{
		ReleaseID:          fmt.Sprintf("release-%d-%s-%d", candidate.ChannelID, version, time.Now().UnixNano()),
		ChannelID:          candidate.ChannelID,
		Version:            baseVersion + 1,
		TaskID:             taskID,
		ModelScope:         string(scopeRaw),
		ModelSetHash:       fmt.Sprintf("%x", modelSetSum[:]),
		PricingDataHash:    fingerprint,
		ModelSnapshot:      string(snapshotRaw),
		SourceVersions:     sourceVersions,
		RuleVersions:       string(ruleVersionsRaw),
		FXVersion:          fmt.Sprintf("%d", model.CurrentCacheInvalidationSnapshot().Versions[model.CacheDimFX]),
		DiffJSON:           string(diffRaw),
		VerificationResult: string(verificationRaw),
		Status:             model.PricingReleaseStatusStaged,
		PublishResult:      "SUCCESS",
		RolledBackFrom:     candidate.RolledBackFrom,
		CreatedAt:          time.Now().Unix(),
	}
}

// validatePricingVersionCandidate checks completeness and every gate.
func validatePricingVersionCandidate(candidate *PricingVersionCandidate) error {
	if candidate == nil || candidate.ChannelID <= 0 {
		return errors.New("pricing version candidate is invalid")
	}
	if len(candidate.Records) == 0 {
		return errors.New("pricing version candidate has no price rows")
	}
	passed := make(map[string]bool, len(candidate.Checks))
	for _, check := range candidate.Checks {
		if check.Passed {
			passed[check.Name] = true
		}
	}
	missing := make([]string, 0)
	for _, name := range requiredPricingVersionChecks() {
		if !passed[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("incomplete pricing version: checks failed or missing: %s", strings.Join(missing, ","))
	}
	return nil
}

// ActivatePricingVersion promotes a fully prepared candidate in one short
// transaction. Preparing the candidate (all network, derivation and
// verification work) happens before this call, so the transaction only writes
// the final price rows and the durable commit state. A failure leaves the
// previously active version untouched.
func ActivatePricingVersion(candidate *PricingVersionCandidate) error {
	if err := validatePricingVersionCandidate(candidate); err != nil {
		markPricingVersionFailed(candidate, err)
		return err
	}
	version := strings.TrimSpace(candidate.Version)
	contentFingerprint := candidateVersionID(candidate.Records)
	if version == "" {
		version = contentFingerprint
	}
	// Idempotency must follow the durable active version, not the in-memory
	// option cache: a stale cache entry can make a fresh database look as if a
	// version was already committed and skip the price-row write entirely.
	committed, fingerprint, err := durableActiveVersionAndFingerprint(model.DB, candidate.ChannelID)
	if err != nil {
		return err
	}
	// candidate.Version is the UPSTREAM catalogue version: a derivation-code fix
	// can change every price row while the upstream version stays identical. The
	// content fingerprint closes that gap — a stored version without a matching
	// fingerprint rewrites the rows once (an empty fingerprint from a
	// pre-upgrade state also forces exactly one self-healing rewrite).
	if committed == version && fingerprint == contentFingerprint && !candidate.ForceRewrite {
		return nil // idempotent retry of the same logical version and rows
	}
	state := PricingVersionState{
		ChannelID:          candidate.ChannelID,
		Status:             PricingVersionStateActive,
		ActiveVersion:      version,
		ContentFingerprint: contentFingerprint,
		UpdatedAt:          time.Now().Unix(),
	}
	stateRaw, err := common.Marshal(state)
	if err != nil {
		return err
	}
	// Serialize the catalogue binding BEFORE the transaction so a marshal error
	// never happens while the SQLite write lock is held.
	bindingKey, bindingRaw := "", ""
	if candidate.CatalogBinding != nil {
		bindingBytes, marshalErr := common.Marshal(candidate.CatalogBinding)
		if marshalErr != nil {
			return marshalErr
		}
		bindingRaw = string(bindingBytes)
		bindingKey = uterRouteCatalogBindingKey(candidate.ChannelID)
	}
	extraOptionKeys := make([]string, 0, len(candidate.ExtraOptions))
	for key := range candidate.ExtraOptions {
		extraOptionKeys = append(extraOptionKeys, key)
	}
	sort.Strings(extraOptionKeys)
	// An identity CAS hook (Uter.api) runs inside the same transaction, before
	// any price row is written. Its option values stay local until commit, so a
	// rejected CAS rolls back both the identity and the prices together.
	var committedIdentityOptions map[string]string
	err = model.DB.Transaction(func(tx *gorm.DB) error {
		// Compare-and-swap against the durable active version — UNCONDITIONALLY,
		// including an empty base. An empty BaseVersion means "this task was
		// prepared against a channel with no active version"; it is a claim
		// that must be verified, never a wildcard that skips the check. Without
		// this, a slow first-sync task returning after a fast one committed
		// silently overwrites the newer version and its price rows.
		base := strings.TrimSpace(candidate.BaseVersion)
		durable, err := durableActiveVersion(tx, candidate.ChannelID)
		if err != nil {
			return err
		}
		durable = strings.TrimSpace(durable)
		if durable != base {
			return fmt.Errorf("%w: base=%q durable=%q", ErrPricingVersionConflict, base, durable)
		}
		if candidate.IdentityCommit != nil {
			options, identityErr := candidate.IdentityCommit(tx)
			if identityErr != nil {
				return identityErr
			}
			committedIdentityOptions = options
		}
		if _, err := model.UpsertChannelOfficialPricingInTx(tx, candidate.Records); err != nil {
			return err
		}
		// P0-2：发布账本与价格行、ACTIVE 版本同事务提交。numeric CAS 以当前
		// ACTIVE 发布号为基准；若其间出现人工改价产生的新发布，整笔回滚，
		// 旧版本继续生效，绝不出现"价格已换、发布号未换"的半套状态。
		activeReleaseVersion, err := model.CurrentActivePricingReleaseVersionInTx(tx, candidate.ChannelID)
		if err != nil {
			return err
		}
		release := pricingReleaseForCandidate(candidate, version, contentFingerprint, activeReleaseVersion)
		if err := tx.Create(&release).Error; err != nil {
			return err
		}
		if err := model.ActivatePricingRelease(tx, release.ReleaseID, candidate.ChannelID, activeReleaseVersion); err != nil {
			return err
		}
		if err := model.UpdateOptionInTx(tx, pricingVersionStateKey(candidate.ChannelID), string(stateRaw)); err != nil {
			return err
		}
		if bindingKey != "" {
			if pricingVersionBindingWriteHook != nil {
				if err := pricingVersionBindingWriteHook(); err != nil {
					return err
				}
			}
			if err := model.UpdateOptionInTx(tx, bindingKey, bindingRaw); err != nil {
				return err
			}
		}
		for _, key := range extraOptionKeys {
			if err := model.UpdateOptionInTx(tx, key, candidate.ExtraOptions[key]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		// A CAS conflict is a normal concurrency outcome, not a failure of the
		// channel's active version. Do NOT mark FAILED here: that would clear the
		// ActiveVersion and make a healthy channel look versionless. The newer
		// committed version stays active; only the stale candidate is rejected.
		if !errors.Is(err, ErrPricingVersionConflict) {
			markPricingVersionFailed(candidate, err)
		}
		return err
	}
	// Publish the committed state to memory only after the transaction succeeds.
	if err := model.ApplyOptionMapValue(pricingVersionStateKey(candidate.ChannelID), string(stateRaw)); err != nil {
		common.SysError(common.LogText("publish pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
	if bindingKey != "" {
		if err := model.ApplyOptionMapValue(bindingKey, bindingRaw); err != nil {
			common.SysError(common.LogText("publish pricing version catalogue binding: channel_id=%d error=%v",
				candidate.ChannelID, err))
		}
	}
	for _, key := range extraOptionKeys {
		if err := model.ApplyOptionMapValue(key, candidate.ExtraOptions[key]); err != nil {
			common.SysError(common.LogText("publish pricing version extra option: channel_id=%d key=%s error=%v",
				candidate.ChannelID, key, err))
		}
	}
	for key, value := range committedIdentityOptions {
		if err := model.ApplyOptionMapValue(key, value); err != nil {
			common.SysError(common.LogText("publish pricing version identity option: channel_id=%d key=%s error=%v",
				candidate.ChannelID, key, err))
		}
	}
	model.InvalidateChannelPricingWriteCaches(candidate.Records, candidate.ChannelID)
	model.InvalidateCacheDimension(model.CacheDimRelease)
	return nil
}

func markPricingVersionFailed(candidate *PricingVersionCandidate, cause error) {
	if candidate == nil || candidate.ChannelID <= 0 {
		return
	}
	// A rejected candidate is diagnostic detail, NOT a reason to clear the
	// channel's committed ACTIVE version. Preserve the durable active version
	// in the FAILED record so a healthy channel never looks versionless after a
	// transient gate/binding/database failure. CAS conflicts do not call here,
	// but other failures must obey the same invariant.
	active, fingerprint, activeErr := durableActiveVersionAndFingerprint(model.DB, candidate.ChannelID)
	if activeErr != nil {
		// The database is unreliable right now; writing a FAILED state would
		// itself risk clobbering the last known active version. Leave it alone.
		common.SysError(common.LogText("skip pricing version failure marker: channel_id=%d error=%v",
			candidate.ChannelID, activeErr))
		return
	}
	state := PricingVersionState{
		ChannelID:          candidate.ChannelID,
		Status:             PricingVersionStateFailed,
		ActiveVersion:      active,
		ContentFingerprint: fingerprint,
		Candidate:          candidate.Version,
		LastError:          cause.Error(),
		UpdatedAt:          time.Now().Unix(),
	}
	if err := savePricingVersionState(nil, state); err != nil {
		common.SysError(common.LogText("persist failed pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
	if err := model.ApplyOptionMapValue(pricingVersionStateKey(candidate.ChannelID), stateString(state)); err != nil {
		common.SysError(common.LogText("publish failed pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
	// Persist a FAILED release row so failed publishes are queryable with their
	// cause (§P1 §3.3). It never carries a new version and never touches the
	// ACTIVE release: the previous valid version stays intact and rollbackable.
	failedRelease := model.PricingRelease{
		ReleaseID:          fmt.Sprintf("failed-%d-%s-%d", candidate.ChannelID, candidate.Version, time.Now().UnixNano()),
		ChannelID:          candidate.ChannelID,
		Version:            -1,
		TaskID:             strings.TrimSpace(candidate.TaskID),
		ModelSnapshot:      "[]",
		VerificationResult: string(mustMarshalJSONString(candidate.Checks)),
		Status:             model.PricingReleaseStatusFailed,
		PublishResult:      "FAILED",
		FailureReason:      cause.Error(),
		CreatedAt:          time.Now().Unix(),
	}
	if err := model.DB.Create(&failedRelease).Error; err != nil {
		common.SysError(common.LogText("persist failed pricing release: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
}

// mustMarshalJSONString marshals a value to a JSON string for audit storage.
// It never fails for the plain check structs used here; on any error it stores
// an empty object rather than aborting failure accounting.
func mustMarshalJSONString(v any) string {
	raw, err := common.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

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
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// CommitAutomaticPricingVersion is the two-stage publish entry for automatic
// price syncs that do not have a Uter Route catalogue snapshot. All network
// fetch, derivation and second verification happen before this call; this
// function only performs the short, atomic STAGED -> ACTIVE commit. The price
// rows, pricing release ledger and durable active version are written in one
// transaction, so a failure leaves the previous active version untouched.
//
// identityModels is the model-name set observed in the upstream catalogue that
// produced the rows. It is mandatory: an auto sync must never publish a row
// that cannot be traced back to what the upstream actually returned.
func firstNonEmptyRunID(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return strings.TrimSpace(values[0])
}

func CommitAutomaticPricingVersion(
	channelID int,
	taskID string,
	version string,
	expectedBase string,
	records []model.ChannelOfficialPricingRecord,
	identityModels []string,
	sourceRunIDs ...string,
) (int, error) {
	if channelID <= 0 {
		return 0, errors.New("channel id is required")
	}
	if len(records) == 0 {
		return 0, errors.New("refusing to activate an empty automatic price version")
	}
	allowed := make(map[string]bool, len(identityModels))
	for _, name := range identityModels {
		if name = strings.TrimSpace(name); name != "" {
			allowed[name] = true
		}
	}
	if len(allowed) == 0 {
		return 0, errors.New("automatic price version requires an upstream model identity set")
	}

	// The global cross-check reads a baseline row on a separate connection;
	// run it before opening the write transaction.
	model.ApplyOfficialCrossCheckForChannelPricing(records)
	checks := buildAutomaticVersionChecks(records, allowed)
	candidateVersion := strings.TrimSpace(version)
	if candidateVersion == "" {
		candidateVersion = candidateVersionID(records)
	}
	candidate := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     candidateVersion,
		TaskID:      taskID,
		SourceRunID: firstNonEmptyRunID(sourceRunIDs),
		BaseVersion: expectedBase,
		Records:     records,
		Checks:      checks,
		PreparedAt:  time.Now().Unix(),
	}
	// Only now has the source payload been fetched, parsed and converted
	// into a candidate with its complete validation set. Advancing the run
	// before this point would make a network failure appear as CHANGE_DETECTED.
	if err := GuardActiveRunBeforeAutomaticPublish(channelID); err != nil {
		return 0, err
	}
	if err := ActivatePricingVersion(candidate); err != nil {
		return 0, err
	}
	return len(records), nil
}

// AutomaticPricingCommitOptions carries the provider-specific pieces that must
// be committed atomically with an automatic price version but are not part of
// the price rows themselves. It lets Uter-API keep its authorization identity
// and billing-group option in the SAME transaction as the versioned price rows
// and PricingRelease ledger, instead of the old direct-write path that bypassed
// the release ledger entirely.
type AutomaticPricingCommitOptions struct {
	// SourceRunID links every row in this release to the exact PriceUpdateRun.
	SourceRunID string
	// IdentityCommit performs the provider authorization CAS inside the
	// activation transaction and returns option values to publish after commit.
	IdentityCommit func(tx *gorm.DB) (map[string]string, error)
	// ExtraOptions are option rows written inside the activation transaction.
	ExtraOptions map[string]string
	// ForceRewrite forces the price rows to be rewritten even when the version
	// and content fingerprint are unchanged (creation/re-verification that
	// re-derives a sale price cleared from the store).
	ForceRewrite bool
}

// CommitAutomaticPricingVersionWithOptions is the versioned commit used by
// automatic syncs that must couple non-price state (authorization identity,
// discount group) to the price version. It is a thin wrapper that forwards the
// coupling hooks to the single ActivatePricingVersion transaction.
func CommitAutomaticPricingVersionWithOptions(
	channelID int,
	taskID string,
	version string,
	expectedBase string,
	records []model.ChannelOfficialPricingRecord,
	identityModels []string,
	options AutomaticPricingCommitOptions,
) (int, error) {
	if channelID <= 0 {
		return 0, errors.New("channel id is required")
	}
	if len(records) == 0 {
		return 0, errors.New("refusing to activate an empty automatic price version")
	}
	allowed := make(map[string]bool, len(identityModels))
	for _, name := range identityModels {
		if name = strings.TrimSpace(name); name != "" {
			allowed[name] = true
		}
	}
	if len(allowed) == 0 {
		return 0, errors.New("automatic price version requires an upstream model identity set")
	}

	model.ApplyOfficialCrossCheckForChannelPricing(records)
	checks := buildAutomaticVersionChecks(records, allowed)
	candidateVersion := strings.TrimSpace(version)
	if candidateVersion == "" {
		candidateVersion = candidateVersionID(records)
	}
	candidate := &PricingVersionCandidate{
		ChannelID:      channelID,
		Version:        candidateVersion,
		TaskID:         taskID,
		SourceRunID:    strings.TrimSpace(options.SourceRunID),
		BaseVersion:    expectedBase,
		Records:        records,
		Checks:         checks,
		PreparedAt:     time.Now().Unix(),
		ExtraOptions:   options.ExtraOptions,
		IdentityCommit: options.IdentityCommit,
		ForceRewrite:   options.ForceRewrite,
	}
	// The candidate and its complete validation set now exist; record the
	// completed fetch/validation stages only at this unique commit boundary.
	if err := GuardActiveRunBeforeAutomaticPublish(channelID); err != nil {
		return 0, err
	}
	if err := ActivatePricingVersion(candidate); err != nil {
		return 0, err
	}
	return len(records), nil
}

func buildAutomaticVersionChecks(
	records []model.ChannelOfficialPricingRecord,
	identityModels map[string]bool,
) []PricingVersionCheck {
	check := func(name string, ok bool, reason string) PricingVersionCheck {
		return PricingVersionCheck{Name: name, Passed: ok, Reason: reason}
	}
	if len(records) == 0 {
		return []PricingVersionCheck{
			check("official_price", false, "no price rows"),
			check("upstream_discount", false, "no price rows"),
			check("channel_price", false, "no price rows"),
			check("sale_price", false, "no price rows"),
			check("manual_price_protection", false, "no price rows"),
			check("auto_verify", false, "no price rows"),
			check("price_identity", false, "no price rows"),
			check("billing_expr", false, "no price rows"),
		}
	}

	officialOK, discountOK, channelOK, identityOK, exprOK := true, true, true, true, true
	for _, record := range records {
		if strings.TrimSpace(record.NormalizedPricing) == "" {
			officialOK = false
			discountOK = false
			channelOK = false
		} else {
			var view model.ChannelOfficialPricing
			if common.UnmarshalJsonStr(record.NormalizedPricing, &view) != nil {
				officialOK = false
				discountOK = false
				channelOK = false
			} else {
				evidence := pricingVersionRowContract(view, record.InternalPricing)
				officialOK = officialOK && evidence.official
				discountOK = discountOK && evidence.upstream
				channelOK = channelOK && evidence.channel
				if strings.TrimSpace(record.InternalPricing) != "" && !evidence.saleContract {
					exprOK = false
				}
			}
		}
		if strings.TrimSpace(record.PurchasePricing) != "" {
			var cost model.ChannelPurchaseCost
			if common.UnmarshalJsonStr(record.PurchasePricing, &cost) != nil ||
				model.ValidateChannelPurchaseCost(&cost) != nil {
				exprOK = false
			} else if _, publishErr := model.ValidatePurchaseCostBeforePublish(record.PurchasePricing, record.ModelName, time.Now().Unix()); publishErr != nil {
				// 第 11 章 §11.5.3：带真实性契约的成本在发布前必须再次通过
				// 资格门禁。估算/过期/缺证据一律阻断，禁止当作零成本或官方价发布。
				exprOK = false
			}
		}
		if !identityModels[record.ModelName] && !identityModels[record.ModelProvider] {
			identityOK = false
		}
	}

	return []PricingVersionCheck{
		check("official_price", officialOK, "every row must carry a parsed official/reference or upstream quote contract"),
		check("upstream_discount", discountOK, "every billable row must resolve an upstream quote/discount basis; a Uter sale-price contract cannot substitute; review rows may defer"),
		check("channel_price", channelOK, "every billable row must carry an upstream channel quote or compiled upstream expression; a sale-price contract cannot substitute; review rows may defer"),
		// Automatic sync commits official/channel quotes only. Sale prices are
		// derived afterwards by the operator's saved rule; the deferred writer
		// is guarded by repriceChangedChannel and must never be skipped by the
		// version commit itself.
		check("sale_price", true, "sale price is deferred to the saved pricing rule after quote activation"),
		check("manual_price_protection", model.ManualPriceProtectionIntact(),
			"owner-aware upsert rule protects operator/batch/approved prices and still refreshes AUTO rows"),
		check("auto_verify", autoVerifyRunner != nil,
			"the wired auto-verification executor runs after every commit"),
		check("price_identity", identityOK, "each price must resolve to the upstream catalogue observed before commit"),
		check("billing_expr", exprOK, "any pre-existing sale expression must compile"),
	}
}

// AutomaticPricingVersionLabel produces a deterministic version label from a
// task id and upstream snapshot timestamp without inventing price data.
func AutomaticPricingVersionLabel(taskID string, fetchedAt time.Time) string {
	return automaticPricingVersionLabel(taskID, fetchedAt)
}

// automaticPricingVersionLabel produces a deterministic version label from a
// task id and upstream snapshot timestamp without inventing price data.
func automaticPricingVersionLabel(taskID string, fetchedAt time.Time) string {
	return fmt.Sprintf("%s-%d", strings.TrimSpace(taskID), fetchedAt.Unix())
}

// PricingReleaseView is the API-facing shape of one release ledger row. It is
// derived from model.PricingRelease without exposing internal columns.
type PricingReleaseView struct {
	ReleaseID       string `json:"release_id"`
	Version         int64  `json:"version"`
	TaskID          string `json:"task_id"`
	Status          string `json:"status"`
	PublishResult   string `json:"publish_result"`
	FailureReason   string `json:"failure_reason,omitempty"`
	ModelSetHash    string `json:"model_set_hash,omitempty"`
	PricingDataHash string `json:"pricing_data_hash,omitempty"`
	RolledBackFrom  string `json:"rolled_back_from,omitempty"`
	DiffJSON        string `json:"diff_json,omitempty"`
	SourceVersions  string `json:"source_versions,omitempty"`
	RuleVersions    string `json:"rule_versions,omitempty"`
	FXVersion       string `json:"fx_version,omitempty"`
	CreatedAt       int64  `json:"created_at"`
	PublishedAt     int64  `json:"published_at"`
}

// pricingReleaseToView converts one ledger row into its API view.
func pricingReleaseToView(r model.PricingRelease) PricingReleaseView {
	return PricingReleaseView{
		ReleaseID:       r.ReleaseID,
		Version:         r.Version,
		TaskID:          r.TaskID,
		Status:          r.Status,
		PublishResult:   r.PublishResult,
		FailureReason:   r.FailureReason,
		ModelSetHash:    r.ModelSetHash,
		PricingDataHash: r.PricingDataHash,
		RolledBackFrom:  r.RolledBackFrom,
		DiffJSON:        r.DiffJSON,
		SourceVersions:  r.SourceVersions,
		RuleVersions:    r.RuleVersions,
		FXVersion:       r.FXVersion,
		CreatedAt:       r.CreatedAt,
		PublishedAt:     r.PublishedAt,
	}
}

// ListAutomaticPricingReleases returns the release history of a channel as API
// views (newest first), including failed publishes with their failure reason.
func ListAutomaticPricingReleases(channelID int, limit int) ([]PricingReleaseView, error) {
	rows, err := model.ListPricingReleases(channelID, limit)
	if err != nil {
		return nil, err
	}
	views := make([]PricingReleaseView, 0, len(rows))
	for _, row := range rows {
		views = append(views, pricingReleaseToView(row))
	}
	return views, nil
}

// PricingReleaseDiff is a human-readable comparison of two releases. It uses
// the stored model-set and pricing-data hashes, so it can prove whether the
// model set or the price rows changed without re-deriving prices.
type PricingReleaseDiff struct {
	FromReleaseID    string `json:"from_release_id"`
	ToReleaseID      string `json:"to_release_id"`
	ModelSetChanged  bool   `json:"model_set_changed"`
	PriceDataChanged bool   `json:"price_data_changed"`
	FromVersion      int64  `json:"from_version"`
	ToVersion        int64  `json:"to_version"`
}

// DiffAutomaticPricingReleases compares two release rows by their recorded
// hashes. Either side may be omitted: an empty from means "before any release".
func DiffAutomaticPricingReleases(from, to *model.PricingRelease) PricingReleaseDiff {
	diff := PricingReleaseDiff{}
	if from != nil {
		diff.FromReleaseID = from.ReleaseID
		diff.FromVersion = from.Version
	}
	if to != nil {
		diff.ToReleaseID = to.ReleaseID
		diff.ToVersion = to.Version
	}
	if from == nil || to == nil {
		diff.ModelSetChanged = true
		diff.PriceDataChanged = true
		return diff
	}
	diff.ModelSetChanged = from.ModelSetHash != to.ModelSetHash
	diff.PriceDataChanged = from.PricingDataHash != to.PricingDataHash
	return diff
}

// RollbackAutomaticPricingVersion restores the price rows captured in a target
// release and activates a new release that points back to it. The rollback and
// the row restore share ONE transaction with a CAS on the durable version, so
// a concurrent newer publish cannot be silently overwritten. The target's
// price rows are replayed through the owner-aware upsert: rows now owned by an
// operator are never clobbered by a rollback.
func RollbackAutomaticPricingVersion(channelID int, targetReleaseID string, currentBase string) error {
	if channelID <= 0 || strings.TrimSpace(targetReleaseID) == "" {
		return errors.New("channel id and target release id are required")
	}
	target, err := model.GetPricingRelease(channelID, targetReleaseID)
	if err != nil {
		return err
	}
	if target == nil {
		return errors.New("target release not found for this channel")
	}
	if target.Status == model.PricingReleaseStatusFailed || target.Version < 0 {
		return errors.New("cannot roll back to a failed release")
	}
	// A rollback target with no row snapshot cannot restore prices; refuse
	// rather than silently changing only the ledger. The snapshot may be stored
	// compressed; decode first so both legacy plaintext and compressed rows are
	// rollbackable. A corrupt compressed value fails closed here.
	var snapshot struct {
		Records []model.ChannelOfficialPricingRecord `json:"records"`
	}
	plainSnapshot, decodeErr := model.DecodePricingSnapshot(target.ModelSnapshot)
	if strings.TrimSpace(target.ModelSnapshot) == "" || decodeErr != nil ||
		common.UnmarshalJsonStr(plainSnapshot, &snapshot) != nil || len(snapshot.Records) == 0 {
		return errors.New("target release has no restorable price snapshot")
	}
	version := fmt.Sprintf("rollback-%s-%d", targetReleaseID, time.Now().Unix())
	checks := buildAutomaticVersionChecks(snapshot.Records, func() map[string]bool {
		allowed := make(map[string]bool, len(snapshot.Records))
		for _, r := range snapshot.Records {
			allowed[r.ModelName] = true
		}
		return allowed
	}())
	restore := &PricingVersionCandidate{
		ChannelID:   channelID,
		Version:     version,
		TaskID:      "pricing-rollback",
		BaseVersion: currentBase,
		Records:     snapshot.Records,
		Checks:      checks,
		PreparedAt:  time.Now().Unix(),
	}
	// The rollback target must be recorded as such on the new release row.
	// ActivatePricingVersion writes the ledger; we mark the rolled_back_from
	// linkage afterwards inside a short transaction via a dedicated hook is
	// not available, so set it through a candidate field instead.
	restore.RolledBackFrom = targetReleaseID
	if err := ActivatePricingVersion(restore); err != nil {
		return err
	}
	return nil
}

// PricingReleaseInvalidation 描述一次发布成功后必须处理的失效范围。
type PricingReleaseInvalidation struct {
	ChannelID  int
	Dimensions []model.CacheInvalidationDimension
}

// InvalidatePublishedPricing 是发布成功后唯一的缓存失效入口。
// 发布影响所有派生价格展示，因此统一走一次全量失效：八维一次性递增，
// 持久化 epoch 只发一次通知；Dimensions 仅用于校验和审计，禁止重复递增。
// 跨实例通知失败必须返回错误，调用方据此标记 INVALIDATION_PENDING。
func InvalidatePublishedPricing(event PricingReleaseInvalidation) error {
	if event.ChannelID <= 0 {
		return errors.New("channel id is required")
	}
	seen := make(map[model.CacheInvalidationDimension]struct{}, len(event.Dimensions))
	for _, dim := range event.Dimensions {
		if _, exists := seen[dim]; exists {
			continue
		}
		seen[dim] = struct{}{}
		if !model.IsKnownCacheInvalidationDimension(dim) {
			return fmt.Errorf("unsupported cache invalidation dimension: %s", dim)
		}
	}
	model.InvalidateChannelPricingWriteCaches(nil, event.ChannelID)
	return model.InvalidatePricingCacheWithError()
}

// PricingVersionMetadata 是定价页面使用的明确版本元数据，
// 由发布账本构建，前端不得自行推算版本。
type PricingVersionMetadata struct {
	ChannelID       int               `json:"channel_id"`
	ReleaseID       string            `json:"release_id"`
	PricingVersion  string            `json:"pricing_version"`
	SourceVersions  map[string]string `json:"source_versions"`
	RuleVersions    map[string]string `json:"rule_versions"`
	FXVersion       string            `json:"fx_version"`
	ModelSetHash    string            `json:"model_set_hash"`
	PricingDataHash string            `json:"pricing_data_hash"`
	CacheStatus     string            `json:"cache_status"`
	PublishedAt     int64             `json:"published_at"`
}

func decodeVersionSlice(entries []string) map[string]string {
	out := make(map[string]string, len(entries))
	for _, entry := range entries {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) == 2 {
			out[parts[0]] = parts[1]
		}
	}
	return out
}

func decodeVersionEntries(raw string) map[string]string {
	out := make(map[string]string)
	var entries []string
	if common.UnmarshalJsonStr(raw, &entries) == nil {
		return decodeVersionSlice(entries)
	}
	var asMap map[string]string
	if common.UnmarshalJsonStr(raw, &asMap) == nil && asMap != nil {
		return asMap
	}
	return out
}

// PricingVersionMetadataFromRelease 从发布账本构建版本元数据。
func PricingVersionMetadataFromRelease(release model.PricingRelease) PricingVersionMetadata {
	var sourceWrapper struct {
		Versions []string `json:"versions"`
	}
	_ = common.UnmarshalJsonStr(release.SourceVersions, &sourceWrapper)
	return PricingVersionMetadata{
		ChannelID:       release.ChannelID,
		ReleaseID:       release.ReleaseID,
		PricingVersion:  strconv.FormatInt(release.Version, 10),
		SourceVersions:  decodeVersionSlice(sourceWrapper.Versions),
		RuleVersions:    decodeVersionEntries(release.RuleVersions),
		FXVersion:       release.FXVersion,
		ModelSetHash:    release.ModelSetHash,
		PricingDataHash: release.PricingDataHash,
		CacheStatus:     release.CacheStatus,
		PublishedAt:     release.PublishedAt,
	}
}

// CurrentPricingVersionMetadata 返回所有渠道的 ACTIVE 版本元数据与最新发布身份。
// 无账本时返回空映射和空版本串，禁止用硬编码常量冒充真实版本。
func CurrentPricingVersionMetadata() (map[string]PricingVersionMetadata, string) {
	out := make(map[string]PricingVersionMetadata)
	releases, err := model.ListActivePricingReleases()
	if err != nil {
		common.SysError(common.LogText("list active pricing releases for metadata: %s", err.Error()))
		return out, ""
	}
	latestID, latestPublished := "", int64(0)
	for _, release := range releases {
		out[strconv.Itoa(release.ChannelID)] = PricingVersionMetadataFromRelease(release)
		if release.PublishedAt >= latestPublished {
			latestPublished = release.PublishedAt
			latestID = release.ReleaseID
		}
	}
	return out, latestID
}

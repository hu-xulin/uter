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
package bailianv2

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/uter-ai/uter/model"
	"gorm.io/gorm"
)

// BailianV2PublishResult reports the outcome of one publish attempt.
type BailianV2PublishResult struct {
	Status      string // PUBLISHED / SKIPPED_UNCHANGED / REJECTED / KEPT_PREVIOUS
	SnapshotID  string
	Reason      string
	PublishedAt int64
	RefreshedAt int64
}

// BailianV2Fingerprint is the four-signal change detector (design §15.2 O2).
type BailianV2Fingerprint struct {
	Version          string
	LastModifiedTime string
	ContentSHA256    string
	ETag             string
	HTTPLastModified string
}

func fingerprintOf(s *BailianV2RawSnapshot) BailianV2Fingerprint {
	return BailianV2Fingerprint{
		Version:          s.Version,
		LastModifiedTime: s.LastModifiedTime,
		ContentSHA256:    s.ContentSHA256,
		ETag:             s.ETag,
		HTTPLastModified: s.HTTPLastModified,
	}
}

// HasChanged reports whether any of the four fingerprints differs from the
// last published snapshot. Any single change triggers a full reparse.
func HasChanged(current BailianV2Fingerprint, last *model.BailianSnapshot) bool {
	if last == nil {
		return true
	}
	return current.Version != last.Version ||
		current.LastModifiedTime != last.LastModified ||
		current.ContentSHA256 != last.ContentSHA256 ||
		current.ETag != last.ETag ||
		current.HTTPLastModified != last.HTTPLastModified
}

// CacheRefresher is invoked after a successful publish so callers can refresh
// the pricing page cache, the pricing query cache and the channel price view.
type CacheRefresher func() error

// StructuredFingerprint hashes only the price-bearing fields of a parsed
// package, in a stable order. The official page embeds per-request dynamic
// content, so the raw HTML hash changes on every fetch even when every price
// is byte-identical; publishing on that signal alone would create one snapshot
// per polling cycle. This fingerprint is what decides whether a new version is
// worth writing. Fields that legitimately differ per fetch (FetchedAt,
// SourceURL, RawCellID, SnapshotID) are deliberately excluded.
func StructuredFingerprint(pkg *BailianV2StructuredPackage) string {
	if pkg == nil {
		return ""
	}
	h := sha256.New()
	writeLine := func(parts ...string) {
		for _, p := range parts {
			h.Write([]byte(p))
			h.Write([]byte{0x1f})
		}
		h.Write([]byte{0x1e})
	}

	specs := append([]model.BailianPriceSpec(nil), pkg.Specs...)
	sort.Slice(specs, func(i, j int) bool { return specs[i].SpecID < specs[j].SpecID })
	for _, s := range specs {
		writeLine("S", s.SpecID, s.ModelID, s.AliasOf, s.Region, s.DeploymentScope, s.Category, s.UnitSet)
	}

	entries := append([]model.BailianPriceEntry(nil), pkg.Entries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].EntryID < entries[j].EntryID })
	for _, e := range entries {
		writeLine("E", e.EntryID, e.SpecID, e.DimensionKey, e.CellState, e.CellReference,
			e.DisplayNote, e.BillingUnit, e.CreditRate, e.Rounding, e.DurationRule,
			e.PathRegion, e.PathScope, e.PathMode, e.PathTier, e.PathModality,
			e.PathOutputMod, e.PathOutputSpec, e.PathTranslation, e.PathChargeType,
			e.PathAssetType, e.PathWindow, e.PathCall, e.PathCache, e.PathPromptExt)
	}

	components := append([]model.BailianPriceComponent(nil), pkg.Components...)
	sort.Slice(components, func(i, j int) bool { return components[i].ComponentID < components[j].ComponentID })
	for _, c := range components {
		writeLine("C", c.ComponentID, c.EntryID, c.ItemKey, c.Amount, c.Currency, c.Unit,
			c.CondKind, c.CondField, c.CondOp, c.CondValue, c.BillingTiming)
	}

	quotas := append([]model.BailianFreeQuota(nil), pkg.Quotas...)
	sort.Slice(quotas, func(i, j int) bool { return quotas[i].QuotaID < quotas[j].QuotaID })
	for _, q := range quotas {
		writeLine("Q", q.QuotaID, q.SpecID, q.Quantity, q.Unit, q.Scope, q.ResetCycle,
			strconv.Itoa(q.ValidityDays), q.GrantSchedule, q.EffectiveFrom, strconv.FormatBool(q.SharedIO))
	}

	rules := append([]model.BailianRuleSet(nil), pkg.Rules...)
	sort.Slice(rules, func(i, j int) bool { return rules[i].RuleID < rules[j].RuleID })
	for _, r := range rules {
		writeLine("R", r.RuleID, r.SpecID, r.RuleName, r.RuleParams)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// BailianV2Publisher writes a parsed package atomically. On any failure the
// previous published snapshot is kept and the new one is recorded as failed.
type BailianV2Publisher struct {
	DB            *gorm.DB
	RefreshCaches []CacheRefresher
}

// Publish implements design §15.4 #3-5: roundtrip gate, single transaction,
// keep-previous on failure, and post-publish cache refresh.
func (p *BailianV2Publisher) Publish(snapshot *BailianV2RawSnapshot, pkg *BailianV2StructuredPackage) (*BailianV2PublishResult, error) {
	if p == nil || p.DB == nil {
		return nil, errors.New("bailian v2 publisher: nil database")
	}
	if snapshot == nil || pkg == nil {
		return nil, errors.New("bailian v2 publisher: nil input")
	}

	// Gate 3: roundtrip diff must be zero.
	if pkg.RoundtripDiff != 0 {
		result := &BailianV2PublishResult{
			Status: "REJECTED", SnapshotID: pkg.SnapshotID,
			Reason: fmt.Sprintf("roundtrip_diff=%d", pkg.RoundtripDiff),
		}
		p.recordFailedSnapshot(snapshot, pkg, result.Reason)
		return result, nil
	}

	// Gate: fingerprint unchanged -> skip write (idempotent).
	last := p.lastPublishedSnapshot()
	fp := fingerprintOf(snapshot)
	if !HasChanged(fp, last) {
		return &BailianV2PublishResult{
			Status: "SKIPPED_UNCHANGED", SnapshotID: pkg.SnapshotID,
			Reason: "all fingerprints identical to last published snapshot",
		}, nil
	}
	// Gate: the raw page changed but no price did. The official HTML carries
	// per-request dynamic content, so without this check every polling cycle
	// would publish another full snapshot.
	structured := StructuredFingerprint(pkg)
	if last != nil && last.StructuredSHA256 != "" && last.StructuredSHA256 == structured {
		return &BailianV2PublishResult{
			Status: "SKIPPED_UNCHANGED", SnapshotID: pkg.SnapshotID,
			Reason: "raw content changed but every price-bearing field is identical to the last published snapshot",
		}, nil
	}

	now := time.Now().Unix()
	// Gate 4: single transaction, whole version package or nothing.
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		snapRow := model.BailianSnapshot{
			SnapshotID:       pkg.SnapshotID,
			SourceURL:        snapshot.SourceURL,
			Version:          snapshot.Version,
			LastModified:     snapshot.LastModifiedTime,
			ContentSHA256:    snapshot.ContentSHA256,
			ETag:             snapshot.ETag,
			HTTPLastModified: snapshot.HTTPLastModified,
			RawContent:       snapshot.RawContent,
			FetchedAt:        snapshot.FetchedAt.Unix(),
			ParseVersion:     "v2.4",
			RoundtripDiff:    pkg.RoundtripDiff,
			StructuredSHA256: structured,
			Published:        true,
			CreatedAt:        now,
		}
		if err := tx.Create(&snapRow).Error; err != nil {
			return fmt.Errorf("insert snapshot: %w", err)
		}
		// Every derived row is scoped to this snapshot. Row IDs are
		// content-derived and therefore identical across versions, so the
		// composite primary key (snapshot_id, id) is what lets a new version
		// insert its own rows while the previous version stays readable
		// (design §10.3: history is preserved, current prices filter by the
		// latest published snapshot).
		for i := range pkg.Specs {
			pkg.Specs[i].SnapshotID = pkg.SnapshotID
			if err := tx.Create(&pkg.Specs[i]).Error; err != nil {
				return fmt.Errorf("insert spec %s: %w", pkg.Specs[i].SpecID, err)
			}
		}
		for i := range pkg.Entries {
			pkg.Entries[i].SnapshotID = pkg.SnapshotID
			if err := tx.Create(&pkg.Entries[i]).Error; err != nil {
				return fmt.Errorf("insert entry %s: %w", pkg.Entries[i].EntryID, err)
			}
		}
		for i := range pkg.Components {
			pkg.Components[i].SnapshotID = pkg.SnapshotID
			if err := tx.Create(&pkg.Components[i]).Error; err != nil {
				return fmt.Errorf("insert component %s: %w", pkg.Components[i].ComponentID, err)
			}
		}
		for i := range pkg.Quotas {
			pkg.Quotas[i].SnapshotID = pkg.SnapshotID
			if err := tx.Create(&pkg.Quotas[i]).Error; err != nil {
				return fmt.Errorf("insert quota %s: %w", pkg.Quotas[i].QuotaID, err)
			}
		}
		for i := range pkg.Rules {
			pkg.Rules[i].SnapshotID = pkg.SnapshotID
			if err := tx.Create(&pkg.Rules[i]).Error; err != nil {
				return fmt.Errorf("insert rule %s: %w", pkg.Rules[i].RuleID, err)
			}
		}
		for i := range pkg.RawCells {
			pkg.RawCells[i].SnapshotID = pkg.SnapshotID
			if err := tx.Create(&pkg.RawCells[i]).Error; err != nil {
				return fmt.Errorf("insert raw cell %s: %w", pkg.RawCells[i].RawCellID, err)
			}
		}
		return nil
	})
	if err != nil {
		result := &BailianV2PublishResult{
			Status: "KEPT_PREVIOUS", SnapshotID: pkg.SnapshotID,
			Reason: fmt.Sprintf("transaction failed, previous snapshot kept: %v", err),
		}
		p.recordFailedSnapshot(snapshot, pkg, result.Reason)
		return result, nil
	}

	// Gate 5: cache refresh after successful atomic publish.
	refreshErr := p.refreshCaches()
	result := &BailianV2PublishResult{
		Status: "PUBLISHED", SnapshotID: pkg.SnapshotID,
		PublishedAt: now,
	}
	if refreshErr != nil {
		result.Reason = fmt.Sprintf("published but cache refresh failed: %v", refreshErr)
	}
	return result, nil
}

func (p *BailianV2Publisher) lastPublishedSnapshot() *model.BailianSnapshot {
	var row model.BailianSnapshot
	err := p.DB.Where("published = ?", true).Order("fetched_at DESC").First(&row).Error
	if err != nil {
		return nil
	}
	return &row
}

func (p *BailianV2Publisher) recordFailedSnapshot(snapshot *BailianV2RawSnapshot, pkg *BailianV2StructuredPackage, reason string) {
	if p == nil || p.DB == nil || snapshot == nil || pkg == nil {
		return
	}
	row := model.BailianSnapshot{
		SnapshotID:       pkg.SnapshotID + "-failed",
		SourceURL:        snapshot.SourceURL,
		Version:          snapshot.Version,
		LastModified:     snapshot.LastModifiedTime,
		ContentSHA256:    snapshot.ContentSHA256,
		ETag:             snapshot.ETag,
		HTTPLastModified: snapshot.HTTPLastModified,
		RawContent:       snapshot.RawContent,
		FetchedAt:        snapshot.FetchedAt.Unix(),
		ParseVersion:     "v2.4",
		RoundtripDiff:    pkg.RoundtripDiff,
		Published:        false,
		PublishError:     truncateBailianV2Reason(reason),
		CreatedAt:        time.Now().Unix(),
	}
	_ = p.DB.Create(&row).Error
}

func truncateBailianV2Reason(s string) string {
	if len(s) > 500 {
		return s[:500]
	}
	return s
}

func (p *BailianV2Publisher) refreshCaches() error {
	var errs []error
	for _, refresh := range p.RefreshCaches {
		if refresh == nil {
			continue
		}
		if err := refresh(); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%d cache refresher(s) failed: %v", len(errs), errs[0])
	}
	return nil
}

// LoadPublishedSpecs returns the specs from the latest published snapshot only.
// Historical rows are retained for audit but never shown as current.
func LoadPublishedSpecs(db *gorm.DB, modelID, region string) ([]model.BailianPriceSpec, error) {
	if db == nil {
		return nil, errors.New("bailian v2: nil database")
	}
	last := struct {
		SnapshotID string
	}{}
	err := db.Model(&model.BailianSnapshot{}).
		Where("published = ?", true).
		Order("fetched_at DESC").
		Limit(1).Pluck("snapshot_id", &last.SnapshotID).Error
	if err != nil || last.SnapshotID == "" {
		return nil, err
	}
	query := db.Where("snapshot_id = ?", last.SnapshotID)
	if modelID != "" {
		// Substring match so the settings viewer's search box can find a model
		// by a fragment of its id; the previous exact match returned nothing
		// unless the operator typed the full id.
		query = query.Where("model_id LIKE ?", "%"+modelID+"%")
	}
	if region != "" {
		query = query.Where("region = ?", region)
	}
	var specs []model.BailianPriceSpec
	// Deterministic order is required: the viewer pages over this slice, and
	// an unordered query would shuffle cards between pages.
	err = query.Order("model_id ASC, spec_id ASC").Find(&specs).Error
	return specs, err
}

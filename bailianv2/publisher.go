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
	"errors"
	"fmt"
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
			Published:        true,
			CreatedAt:        now,
		}
		if err := tx.Create(&snapRow).Error; err != nil {
			return fmt.Errorf("insert snapshot: %w", err)
		}
		// Mark all previous specs of this channel family as superseded by
		// deleting only within the same snapshot lineage is NOT allowed; we
		// keep historical rows and rely on current-snapshot filtering (§10.3).
		for i := range pkg.Specs {
			pkg.Specs[i].SnapshotID = pkg.SnapshotID
			if err := tx.Create(&pkg.Specs[i]).Error; err != nil {
				return fmt.Errorf("insert spec %s: %w", pkg.Specs[i].SpecID, err)
			}
		}
		for i := range pkg.Entries {
			if err := tx.Create(&pkg.Entries[i]).Error; err != nil {
				return fmt.Errorf("insert entry %s: %w", pkg.Entries[i].EntryID, err)
			}
		}
		for i := range pkg.Components {
			if err := tx.Create(&pkg.Components[i]).Error; err != nil {
				return fmt.Errorf("insert component %s: %w", pkg.Components[i].ComponentID, err)
			}
		}
		for i := range pkg.Quotas {
			if err := tx.Create(&pkg.Quotas[i]).Error; err != nil {
				return fmt.Errorf("insert quota %s: %w", pkg.Quotas[i].QuotaID, err)
			}
		}
		for i := range pkg.Rules {
			if err := tx.Create(&pkg.Rules[i]).Error; err != nil {
				return fmt.Errorf("insert rule %s: %w", pkg.Rules[i].RuleID, err)
			}
		}
		for i := range pkg.RawCells {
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
		query = query.Where("model_id = ?", modelID)
	}
	if region != "" {
		query = query.Where("region = ?", region)
	}
	var specs []model.BailianPriceSpec
	err = query.Find(&specs).Error
	return specs, err
}

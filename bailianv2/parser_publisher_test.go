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
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/uter-ai/uter/model"
	"gorm.io/gorm"
)

func testSnapshot(htmlBody string) *BailianV2RawSnapshot {
	return &BailianV2RawSnapshot{
		SourceURL:        BailianV2PricingPageURL,
		Version:          "2026-12-09",
		LastModifiedTime: "1765269600",
		ETag:             `"test"`,
		ContentSHA256:    fmt.Sprintf("%x", sha256.Sum256([]byte(htmlBody))),
		RawContent:       htmlBody,
		FetchedAt:        time.Now().UTC(),
	}
}

const minimalPricingHTML = `<html><body>
<h2>模型调用价格</h2>
<h3>华北2（北京）</h3>
<table>
  <tr><th>模型ID</th><th>输入单价（元/百万Token）</th><th>输出单价（元/百万Token）</th></tr>
  <tr><td>qwen3.7-plus</td><td>2</td><td>6</td></tr>
</table>
</body></html>`

func TestParseBailianV2SnapshotBuildsSpecAndComponents(t *testing.T) {
	snap := testSnapshot(minimalPricingHTML)
	pkg, err := ParseBailianV2Snapshot(snap)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(pkg.Specs) != 1 {
		t.Fatalf("expected 1 spec, got %d", len(pkg.Specs))
	}
	spec := pkg.Specs[0]
	if spec.ModelID != "qwen3.7-plus" || spec.Region != "cn-beijing" {
		t.Fatalf("spec identity wrong: %+v", spec)
	}
	if len(pkg.Components) != 2 {
		t.Fatalf("expected 2 price components, got %d", len(pkg.Components))
	}
	amounts := map[string]string{}
	for _, c := range pkg.Components {
		amounts[c.ItemKey] = c.Amount
	}
	if amounts[model.BailianItemInput] != "2" || amounts[model.BailianItemOutput] != "6" {
		t.Fatalf("price amounts wrong: %+v", amounts)
	}
	if pkg.RoundtripDiff != 0 {
		t.Fatalf("roundtrip diff must be 0, got %d", pkg.RoundtripDiff)
	}
}

func TestParseBailianV2SnapshotRejectsUnknownHeader(t *testing.T) {
	htmlBody := `<html><body><table>
		<tr><th>模型ID</th><th>神秘新列</th></tr>
		<tr><td>qwen3.7-plus</td><td>2</td></tr>
	</table></body></html>`
	if _, err := ParseBailianV2Snapshot(testSnapshot(htmlBody)); err == nil {
		t.Fatal("unknown semantic header must fail-closed")
	}
}

func TestParseBailianV2SnapshotRejectsTierInModelColumn(t *testing.T) {
	htmlBody := `<html><body><table>
		<tr><th>模型ID</th><th>输入单价</th></tr>
		<tr><td>256K&lt;Token≤1M</td><td>6</td></tr>
	</table></body></html>`
	if _, err := ParseBailianV2Snapshot(testSnapshot(htmlBody)); err == nil {
		t.Fatal("tier literal in model column must fail-closed")
	}
}

func TestParseBailianV2CellFiveStates(t *testing.T) {
	cases := []struct {
		raw   string
		state string
		note  string
	}{
		{"2.5", model.BailianCellVerified, ""},
		{"", model.BailianCellNotAvailable, ""},
		{"免费", model.BailianCellFree, "免费"},
		{"限时免费", model.BailianCellFree, "限时免费"},
		{"不计费", model.BailianCellNotCharged, "不计费"},
		{"目前仅供免费体验，免费额度用完后不可调用", model.BailianCellFree, "目前仅供免费体验，免费额度用完后不可调用"},
		{"见上方表格", model.BailianCellReference, "见上方表格"},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			got := parseBailianV2Cell(tc.raw)
			if got.State != tc.state {
				t.Fatalf("state: want %s got %s", tc.state, got.State)
			}
			if tc.note != "" && got.DisplayNote != tc.note {
				t.Fatalf("note: want %s got %s", tc.note, got.DisplayNote)
			}
		})
	}
}

func newBailianV2PublisherDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := model.EnsureBailianV2Tables(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestPublisherPublishesRoundtripZeroPackage(t *testing.T) {
	db := newBailianV2PublisherDB(t)
	snap := testSnapshot(minimalPricingHTML)
	pkg, err := ParseBailianV2Snapshot(snap)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	refreshed := false
	pub := &BailianV2Publisher{DB: db, RefreshCaches: []CacheRefresher{func() error {
		refreshed = true
		return nil
	}}}
	result, err := pub.Publish(snap, pkg)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if result.Status != "PUBLISHED" {
		t.Fatalf("expected PUBLISHED, got %+v", result)
	}
	if !refreshed {
		t.Fatal("cache refresher must run after successful publish")
	}
	var count int64
	db.Model(&model.BailianPriceSpec{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 published spec, got %d", count)
	}
}

func TestPublisherRejectsNonZeroRoundtrip(t *testing.T) {
	db := newBailianV2PublisherDB(t)
	snap := testSnapshot(minimalPricingHTML)
	pkg := &BailianV2StructuredPackage{
		SnapshotID: "bad-snap", RoundtripDiff: 3,
		Specs: []model.BailianPriceSpec{{SpecID: "s1", ModelID: "m", Region: "cn-beijing", DeploymentScope: "中国内地"}},
	}
	pub := &BailianV2Publisher{DB: db}
	result, err := pub.Publish(snap, pkg)
	if err != nil {
		t.Fatalf("publish should not return error for rejected batch: %v", err)
	}
	if result.Status != "REJECTED" {
		t.Fatalf("expected REJECTED, got %+v", result)
	}
	var specCount int64
	db.Model(&model.BailianPriceSpec{}).Count(&specCount)
	if specCount != 0 {
		t.Fatalf("rejected batch must not write specs, got %d", specCount)
	}
}

func TestPublisherSkipsUnchangedFingerprint(t *testing.T) {
	db := newBailianV2PublisherDB(t)
	snap := testSnapshot(minimalPricingHTML)
	pkg, err := ParseBailianV2Snapshot(snap)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	pub := &BailianV2Publisher{DB: db}
	if _, err := pub.Publish(snap, pkg); err != nil {
		t.Fatalf("first publish: %v", err)
	}
	// Republish the identical snapshot; fingerprint must be unchanged.
	pkg2, err := ParseBailianV2Snapshot(snap)
	if err != nil {
		t.Fatalf("reparse: %v", err)
	}
	result, err := pub.Publish(snap, pkg2)
	if err != nil {
		t.Fatalf("second publish: %v", err)
	}
	if result.Status != "SKIPPED_UNCHANGED" {
		t.Fatalf("expected SKIPPED_UNCHANGED, got %+v", result)
	}
	var specCount, snapCount int64
	db.Model(&model.BailianPriceSpec{}).Count(&specCount)
	db.Model(&model.BailianSnapshot{}).Where("published = ?", true).Count(&snapCount)
	if specCount != 1 || snapCount != 1 {
		t.Fatalf("idempotent publish must not duplicate rows: specs=%d snaps=%d", specCount, snapCount)
	}
}

func TestFingerprintChangeTriggersReparse(t *testing.T) {
	snap := testSnapshot(minimalPricingHTML)
	fp := fingerprintOf(snap)
	last := &model.BailianSnapshot{
		Version:          fp.Version,
		LastModified:     fp.LastModifiedTime,
		ContentSHA256:    fp.ContentSHA256,
		ETag:             fp.ETag,
		HTTPLastModified: fp.HTTPLastModified,
	}
	if HasChanged(fp, last) {
		t.Fatal("identical fingerprints must not trigger change")
	}
	last.ETag = `"changed"`
	if !HasChanged(fp, last) {
		t.Fatal("any single fingerprint change must trigger reparse")
	}
}

func TestPublisherKeepsPreviousOnTransactionFailure(t *testing.T) {
	db := newBailianV2PublisherDB(t)
	snap := testSnapshot(minimalPricingHTML)
	pkg, err := ParseBailianV2Snapshot(snap)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	pub := &BailianV2Publisher{DB: db}
	if _, err := pub.Publish(snap, pkg); err != nil {
		t.Fatalf("first publish: %v", err)
	}
	// Second snapshot with changed fingerprint but a duplicate spec ID forces
	// a transaction rollback; previous published snapshot must remain.
	snap2 := testSnapshot(strings.Replace(minimalPricingHTML, "qwen3.7-plus", "qwen3.8-plus", 1))
	snap2.Version = "2026-12-10"
	snap2.ETag = `"v2"`
	pkg2, err := ParseBailianV2Snapshot(snap2)
	if err != nil {
		t.Fatalf("parse 2: %v", err)
	}
	// Force a conflict by inserting the same spec ID before publish.
	if err := db.Create(&model.BailianPriceSpec{SpecID: pkg2.Specs[0].SpecID, ModelID: "ghost", Region: "x", DeploymentScope: "y"}).Error; err != nil {
		t.Fatalf("seed conflict: %v", err)
	}
	result, err := pub.Publish(snap2, pkg2)
	if err != nil {
		t.Fatalf("second publish: %v", err)
	}
	if result.Status != "KEPT_PREVIOUS" {
		t.Fatalf("expected KEPT_PREVIOUS, got %+v", result)
	}
	var published int64
	db.Model(&model.BailianSnapshot{}).Where("published = ?", true).Count(&published)
	if published != 1 {
		t.Fatalf("previous published snapshot must be kept, got %d", published)
	}
}

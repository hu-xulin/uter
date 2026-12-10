package bailianv2

import (
	"testing"
	"time"

	"github.com/uter-ai/uter/model"
)

// updatedPricingHTML is the same table shape as minimalPricingHTML with
// different amounts. Row IDs are derived from model/region/dimension only, so
// both versions produce identical spec/entry IDs while the content hash (and
// therefore the snapshot ID) differs — exactly what happens on a real upstream
// version bump.
const updatedPricingHTML = `<html><body>
<h2>模型调用价格</h2>
<h3>华北2（北京）</h3>
<table>
  <tr><th>模型ID</th><th>输入单价（元/百万Token）</th><th>输出单价（元/百万Token）</th></tr>
  <tr><td>qwen3.7-plus</td><td>3</td><td>9</td></tr>
</table>
</body></html>`

// TestPublisherScopesRowsBySnapshotSoVersionsCoexist pins the fix for the
// defect that froze published prices at the first version: spec/entry IDs are
// content-derived and stable, so a single-column primary key made every later
// publish fail with UNIQUE constraint and roll back. Rows are now scoped by
// (snapshot_id, id), which must let a new version publish while the previous
// version stays readable.
func TestPublisherScopesRowsBySnapshotSoVersionsCoexist(t *testing.T) {
	db := newBailianV2PublisherDB(t)
	pub := &BailianV2Publisher{DB: db}

	snapA := testSnapshot(minimalPricingHTML)
	pkgA, err := ParseBailianV2Snapshot(snapA)
	if err != nil {
		t.Fatalf("parse A: %v", err)
	}
	resA, err := pub.Publish(snapA, pkgA)
	if err != nil {
		t.Fatalf("publish A: %v", err)
	}
	if resA.Status != "PUBLISHED" {
		t.Fatalf("first publish status = %+v", resA)
	}

	var specsA, entriesA int64
	db.Model(&model.BailianPriceSpec{}).Count(&specsA)
	db.Model(&model.BailianPriceEntry{}).Count(&entriesA)
	if specsA == 0 || entriesA == 0 {
		t.Fatalf("fixture published nothing: specs=%d entries=%d", specsA, entriesA)
	}

	snapB := testSnapshot(updatedPricingHTML)
	// fetched_at is stored at second precision; make the ordering unambiguous.
	snapB.FetchedAt = snapA.FetchedAt.Add(time.Hour)
	pkgB, err := ParseBailianV2Snapshot(snapB)
	if err != nil {
		t.Fatalf("parse B: %v", err)
	}
	if pkgB.SnapshotID == pkgA.SnapshotID {
		t.Fatalf("fixture must produce distinct snapshot IDs")
	}
	if pkgA.Specs[0].SpecID != pkgB.Specs[0].SpecID {
		t.Fatalf("fixture must keep spec IDs stable across versions")
	}

	resB, err := pub.Publish(snapB, pkgB)
	if err != nil {
		t.Fatalf("publish B: %v", err)
	}
	if resB.Status != "PUBLISHED" {
		t.Fatalf("version bump must publish, got %+v", resB)
	}

	var specsB, entriesB int64
	db.Model(&model.BailianPriceSpec{}).Count(&specsB)
	db.Model(&model.BailianPriceEntry{}).Count(&entriesB)
	if specsB != specsA*2 || entriesB != entriesA*2 {
		t.Fatalf("history not preserved: specs %d->%d entries %d->%d", specsA, specsB, entriesA, entriesB)
	}

	var specRows []model.BailianPriceSpec
	db.Where("spec_id = ?", pkgA.Specs[0].SpecID).Find(&specRows)
	if len(specRows) != 2 {
		t.Fatalf("one spec_id must exist once per snapshot, got %d rows", len(specRows))
	}

	latest, err := LoadPublishedSpecs(db, "", "")
	if err != nil {
		t.Fatalf("LoadPublishedSpecs: %v", err)
	}
	if len(latest) != len(pkgB.Specs) {
		t.Fatalf("reader returned %d specs, want only the newest snapshot's %d", len(latest), len(pkgB.Specs))
	}
	for _, s := range latest {
		if s.SnapshotID != pkgB.SnapshotID {
			t.Fatalf("reader returned a stale snapshot row: %s", s.SnapshotID)
		}
	}

	// The composite key must still reject a duplicate inside ONE snapshot.
	dup := model.BailianPriceSpec{
		SnapshotID: pkgA.SnapshotID, SpecID: pkgA.Specs[0].SpecID,
		ModelID: "dup", Region: "r", DeploymentScope: "s",
	}
	if err := db.Create(&dup).Error; err == nil {
		t.Fatal("duplicate (snapshot_id, spec_id) must be rejected")
	}
}

package bailianv2

import (
	"testing"
	"time"

	"github.com/uter-ai/uter/model"
)

// samePricesDynamicHTML renders the same table with an extra comment, standing
// in for the per-request dynamic content (nonces, tokens) that the official
// page embeds. Its raw content hash differs; every price is identical.
const samePricesDynamicHTML = `<html><body><!-- request nonce 7f3a91 -->
<h2>模型调用价格</h2>
<h3>华北2（北京）</h3>
<table>
  <tr><th>模型ID</th><th>输入单价（元/百万Token）</th><th>输出单价（元/百万Token）</th></tr>
  <tr><td>qwen3.7-plus</td><td>2</td><td>6</td></tr>
</table>
</body></html>`

// TestStructuredFingerprintIgnoresPerFetchNoise pins the gate that stops the
// scheduler from publishing a full snapshot on every polling cycle: the raw
// page hash changes per fetch, the prices do not.
func TestStructuredFingerprintIgnoresPerFetchNoise(t *testing.T) {
	a, err := ParseBailianV2Snapshot(testSnapshot(minimalPricingHTML))
	if err != nil {
		t.Fatalf("parse a: %v", err)
	}
	b, err := ParseBailianV2Snapshot(testSnapshot(samePricesDynamicHTML))
	if err != nil {
		t.Fatalf("parse b: %v", err)
	}
	if a.SnapshotID == b.SnapshotID {
		t.Fatal("fixture must produce different raw snapshot IDs")
	}
	if got, want := StructuredFingerprint(a), StructuredFingerprint(b); got != want {
		t.Fatalf("identical prices must share a structured fingerprint: %s != %s", got, want)
	}

	// Per-fetch metadata must not leak into the fingerprint.
	a.Specs[0].FetchedAt = 1
	a.Entries[0].RawCellID = "cell-a"
	a.Entries[0].SnapshotID = "snap-a"
	if got, want := StructuredFingerprint(a), StructuredFingerprint(b); got != want {
		t.Fatalf("fetch metadata must not change the fingerprint: %s != %s", got, want)
	}

	// A real price change must change it.
	c, err := ParseBailianV2Snapshot(testSnapshot(updatedPricingHTML))
	if err != nil {
		t.Fatalf("parse c: %v", err)
	}
	if StructuredFingerprint(a) == StructuredFingerprint(c) {
		t.Fatal("a price change must change the structured fingerprint")
	}
}

// TestPublisherSkipsWhenOnlyDynamicContentChanged proves the end-to-end gate:
// a new fetch with identical prices is skipped instead of writing another
// 1910-row snapshot.
func TestPublisherSkipsWhenOnlyDynamicContentChanged(t *testing.T) {
	db := newBailianV2PublisherDB(t)
	pub := &BailianV2Publisher{DB: db}

	snapA := testSnapshot(minimalPricingHTML)
	pkgA, err := ParseBailianV2Snapshot(snapA)
	if err != nil {
		t.Fatalf("parse a: %v", err)
	}
	resA, err := pub.Publish(snapA, pkgA)
	if err != nil || resA.Status != "PUBLISHED" {
		t.Fatalf("first publish: %+v err=%v", resA, err)
	}

	snapB := testSnapshot(samePricesDynamicHTML)
	snapB.FetchedAt = snapA.FetchedAt.Add(time.Minute)
	pkgB, err := ParseBailianV2Snapshot(snapB)
	if err != nil {
		t.Fatalf("parse b: %v", err)
	}
	resB, err := pub.Publish(snapB, pkgB)
	if err != nil {
		t.Fatalf("second publish: %v", err)
	}
	if resB.Status != "SKIPPED_UNCHANGED" {
		t.Fatalf("identical prices must be skipped, got %+v", resB)
	}

	var specs int64
	db.Model(&model.BailianPriceSpec{}).Count(&specs)
	if specs != 1 {
		t.Fatalf("no second snapshot may be written, got %d spec rows", specs)
	}

	// A real price change still publishes.
	snapC := testSnapshot(updatedPricingHTML)
	snapC.FetchedAt = snapA.FetchedAt.Add(2 * time.Minute)
	pkgC, err := ParseBailianV2Snapshot(snapC)
	if err != nil {
		t.Fatalf("parse c: %v", err)
	}
	resC, err := pub.Publish(snapC, pkgC)
	if err != nil {
		t.Fatalf("third publish: %v", err)
	}
	if resC.Status != "PUBLISHED" {
		t.Fatalf("a price change must publish, got %+v", resC)
	}
}

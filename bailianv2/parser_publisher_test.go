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

// The live page publishes different prices for the same model/tier under
// different 服务部署范围 values. The scope is a row-level dimension; dropping
// it makes two distinct prices collide on dimension_key (fail-closed gate).
const deploymentScopePricingHTML = `<html><body>
<h2>模型调用价格</h2>
<h3>华北2（北京）</h3>
<table>
  <tr><th>模型 ID（Model ID）</th><th>服务部署范围</th><th>模式</th><th>单次请求的输入Token数</th><th>输入单价（每百万Token）</th><th>输出单价（每百万Token）</th></tr>
  <tr><td>qwen4-max</td><td>全球</td><td>非思考和思考模式</td><td>0&lt;Token≤1M</td><td>10元</td><td>30元</td></tr>
  <tr><td>qwen4-max</td><td>弗吉尼亚</td><td>非思考和思考模式</td><td>0&lt;Token≤1M</td><td>10.938元</td><td>32.813元</td></tr>
</table>
</body></html>`

func TestParseBailianV2SnapshotKeepsDeploymentScopeDimension(t *testing.T) {
	pkg, err := ParseBailianV2Snapshot(testSnapshot(deploymentScopePricingHTML))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(pkg.Specs) != 2 {
		t.Fatalf("expected 2 specs for distinct deployment scopes, got %d", len(pkg.Specs))
	}
	if len(pkg.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(pkg.Entries))
	}
	if pkg.RoundtripDiff != 0 {
		t.Fatalf("roundtrip diff must be 0, got %d", pkg.RoundtripDiff)
	}

	type scopePrice struct {
		region string
		scope  string
		prices map[string]string
	}
	prices := make(map[string]scopePrice)
	for _, spec := range pkg.Specs {
		prices[spec.SpecID] = scopePrice{region: spec.Region, scope: spec.DeploymentScope, prices: map[string]string{}}
	}
	for _, entry := range pkg.Entries {
		sp := prices[entry.SpecID]
		if sp.scope == "" {
			t.Fatalf("entry %s references unknown spec %s", entry.EntryID, entry.SpecID)
		}
		if entry.PathScope != sp.scope || entry.PathRegion != sp.region {
			t.Fatalf("entry scope/region [%s/%s] differs from spec [%s/%s]", entry.PathRegion, entry.PathScope, sp.region, sp.scope)
		}
		prices[entry.SpecID] = sp
	}
	for _, comp := range pkg.Components {
		sp := prices[entrySpecID(pkg, comp.EntryID)]
		sp.prices[comp.ItemKey] = comp.Amount
		prices[entrySpecID(pkg, comp.EntryID)] = sp
	}

	var global, virginia scopePrice
	for _, sp := range prices {
		switch sp.scope {
		case "全球":
			global = sp
		case "美国":
			virginia = sp
		default:
			t.Fatalf("unexpected deployment scope %q", sp.scope)
		}
	}
	if global.region != "global" || virginia.region != "virginia" {
		t.Fatalf("region/scope pair wrong: global=%+v virginia=%+v", global, virginia)
	}
	if global.prices[model.BailianItemInput] != "10" || global.prices[model.BailianItemOutput] != "30" {
		t.Fatalf("global prices wrong: %+v", global.prices)
	}
	if virginia.prices[model.BailianItemInput] != "10.938" || virginia.prices[model.BailianItemOutput] != "32.813" {
		t.Fatalf("virginia prices wrong: %+v", virginia.prices)
	}
}

// Official tables repeat 输出单价 columns under a second header row that
// refines each column by mode. The refinement must become part of the entry
// path; otherwise two different prices collide on component condition combo.
const twoLevelModeHeaderHTML = `<html><body>
<h2>模型调用价格</h2><h3>华北2（北京）</h3>
<table>
  <tr><th rowspan="2">模型 ID（Model ID）</th><th rowspan="2">单次请求的输入Token数</th><th rowspan="2">输入单价（每百万Token）</th><th>输出单价（每百万Token）</th><th>输出单价（每百万Token）</th></tr>
  <tr><th>非思考模式</th><th>思考模式（思维链+回答）</th></tr>
  <tr><td>qwen3.7-plus</td><td>0&lt;Token≤256K</td><td>2元</td><td>8元</td><td>9元</td></tr>
</table>
</body></html>`

func TestParseBailianV2SnapshotKeepsTwoLevelModeHeader(t *testing.T) {
	pkg, err := ParseBailianV2Snapshot(testSnapshot(twoLevelModeHeaderHTML))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(pkg.Entries) != 3 {
		t.Fatalf("expected 3 entries (input + two output modes), got %d", len(pkg.Entries))
	}
	if pkg.RoundtripDiff != 0 {
		t.Fatalf("roundtrip diff must be 0, got %d", pkg.RoundtripDiff)
	}
	amountsByMode := make(map[string]string)
	for _, entry := range pkg.Entries {
		for _, comp := range pkg.Components {
			if comp.EntryID != entry.EntryID || comp.ItemKey != model.BailianItemOutput {
				continue
			}
			amountsByMode[entry.PathMode] = comp.Amount
		}
	}
	if amountsByMode["non_thinking"] != "8" || amountsByMode["thinking"] != "9" {
		t.Fatalf("mode-specific output prices wrong: %+v", amountsByMode)
	}
}

// Omni tables refine repeated input/output price columns with a second header
// row. Each refinement is a real dimension; merging them creates duplicate
// component condition combos and loses the official price shape.
const twoLevelModalityHeaderHTML = `<html><body>
<h2>模型调用价格</h2><h3>华北2（北京）</h3>
<table>
  <tr><th rowspan="2">模型 ID（Model ID）</th><th>输入单价（每百万Token）</th><th>输入单价（每百万Token）</th><th>输出单价（每百万Token）</th><th>输出单价（每百万Token）</th><th>输出单价（每百万Token）</th></tr>
  <tr><th>文本/图片/视频</th><th>音频</th><th>文本
仅纯文本输入</th><th>文本
多模态输入</th><th>文本+音频（仅音频计费）</th></tr>
  <tr><td>qwen3.5-omni-plus</td><td>7元</td><td>53元</td><td>40元</td><td>12.7元</td><td>213元</td></tr>
</table>
</body></html>`

func TestParseBailianV2SnapshotKeepsTwoLevelModalityHeader(t *testing.T) {
	pkg, err := ParseBailianV2Snapshot(testSnapshot(twoLevelModalityHeaderHTML))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(pkg.Entries) != 5 {
		t.Fatalf("expected 5 modality entries, got %d", len(pkg.Entries))
	}
	if pkg.RoundtripDiff != 0 {
		t.Fatalf("roundtrip diff must be 0, got %d", pkg.RoundtripDiff)
	}
	type amountKey struct {
		item      string
		inputMod  string
		outputMod string
	}
	amounts := make(map[amountKey]string)
	for _, entry := range pkg.Entries {
		for _, comp := range pkg.Components {
			if comp.EntryID != entry.EntryID {
				continue
			}
			amounts[amountKey{comp.ItemKey, entry.PathModality, entry.PathOutputMod}] = comp.Amount
		}
	}
	if amounts[amountKey{model.BailianItemInput, "text/image/video", model.BailianDimensionNotApplicable}] != "7" {
		t.Fatalf("text/image/video input price wrong: %+v", amounts)
	}
	if amounts[amountKey{model.BailianItemInput, "audio", model.BailianDimensionNotApplicable}] != "53" {
		t.Fatalf("audio input price wrong: %+v", amounts)
	}
	if amounts[amountKey{model.BailianItemOutput, "text", "text"}] != "40" {
		t.Fatalf("pure-text output price wrong: %+v", amounts)
	}
	if amounts[amountKey{model.BailianItemOutput, "text/image/video", "text"}] != "12.7" {
		t.Fatalf("multimodal-input output price wrong: %+v", amounts)
	}
	if amounts[amountKey{model.BailianItemOutput, "text+audio", "audio"}] != "213" {
		t.Fatalf("audio output price wrong: %+v", amounts)
	}
}

const twoLevelExplicitModalityHeaderHTML = `<html><body>
<h2>模型调用价格</h2><h3>华北2（北京）</h3>
<table>
  <tr><th rowspan="2">模型 ID（Model ID）</th><th>输入单价（每百万Token）</th><th>输入单价（每百万Token）</th><th>输出单价（每百万Token）</th><th>输出单价（每百万Token）</th></tr>
  <tr><th>输入：音频</th><th>输入：图片</th><th>输出：文本</th><th>输出：音频</th></tr>
  <tr><td>qwen3.8-livetranslate-flash-realtime</td><td>40元</td><td>3.3元</td><td>100元</td><td>160元</td></tr>
</table>
</body></html>`

func TestParseBailianV2SnapshotKeepsTwoLevelExplicitModalityHeader(t *testing.T) {
	pkg, err := ParseBailianV2Snapshot(testSnapshot(twoLevelExplicitModalityHeaderHTML))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(pkg.Entries) != 4 {
		t.Fatalf("expected 4 modality entries, got %d", len(pkg.Entries))
	}
	if pkg.RoundtripDiff != 0 {
		t.Fatalf("roundtrip diff must be 0, got %d", pkg.RoundtripDiff)
	}
	type amountKey struct {
		item      string
		inputMod  string
		outputMod string
	}
	amounts := make(map[amountKey]string)
	for _, entry := range pkg.Entries {
		for _, comp := range pkg.Components {
			if comp.EntryID != entry.EntryID {
				continue
			}
			amounts[amountKey{comp.ItemKey, entry.PathModality, entry.PathOutputMod}] = comp.Amount
		}
	}
	if amounts[amountKey{model.BailianItemInput, "audio", model.BailianDimensionNotApplicable}] != "40" {
		t.Fatalf("audio input price wrong: %+v", amounts)
	}
	if amounts[amountKey{model.BailianItemInput, "image", model.BailianDimensionNotApplicable}] != "3.3" {
		t.Fatalf("image input price wrong: %+v", amounts)
	}
	if amounts[amountKey{model.BailianItemOutput, model.BailianDimensionNotApplicable, "text"}] != "100" {
		t.Fatalf("text output price wrong: %+v", amounts)
	}
	if amounts[amountKey{model.BailianItemOutput, model.BailianDimensionNotApplicable, "audio"}] != "160" {
		t.Fatalf("audio output price wrong: %+v", amounts)
	}
}

func TestParseBailianV2SnapshotDerivesCreditRateFromOfficialText(t *testing.T) {
	cases := []struct {
		name     string
		htmlBody string
		wantRate string
	}{
		{
			name: "prose rate before credit table",
			htmlBody: `<html><body><h2>模型调用价格</h2><h3>华北2（北京）</h3>
				<p>计费公式：1 积分 = 0.025 元人民币，费用（元）= 总积分 × 0.025。</p>
				<table><tr><th>模型 ID</th><th>消耗积分</th></tr><tr><td>tripo-test</td><td>10积分/次</td></tr></table>
			</body></html>`,
			wantRate: "0.025",
		},
		{
			name: "direct credit rate cell",
			htmlBody: `<html><body><h2>模型调用价格</h2><h3>华北2（北京）</h3>
				<table><tr><th>模型 ID</th><th>单价（原厂积分单价）</th></tr><tr><td>vidu-test</td><td>0.03125元/积分</td></tr></table>
			</body></html>`,
			wantRate: "0.03125",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pkg, err := ParseBailianV2Snapshot(testSnapshot(tc.htmlBody))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if len(pkg.Entries) != 1 {
				t.Fatalf("expected 1 entry, got %d", len(pkg.Entries))
			}
			entry := pkg.Entries[0]
			if entry.CreditRate != tc.wantRate {
				t.Fatalf("credit rate: want %s got %s", tc.wantRate, entry.CreditRate)
			}
			if entry.Rounding != "ROUND_UP" {
				t.Fatalf("rounding: want ROUND_UP got %s", entry.Rounding)
			}
		})
	}
}

func entrySpecID(pkg *BailianV2StructuredPackage, entryID string) string {
	for _, entry := range pkg.Entries {
		if entry.EntryID == entryID {
			return entry.SpecID
		}
	}
	return ""
}

func TestParseBailianV2SnapshotRejectsUnknownDeploymentScope(t *testing.T) {
	htmlBody := strings.Replace(deploymentScopePricingHTML, "<td>弗吉尼亚</td>", "<td>某个新地域</td>", 1)
	if _, err := ParseBailianV2Snapshot(testSnapshot(htmlBody)); err == nil {
		t.Fatal("unknown deployment scope must fail-closed")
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
	// Force a conflict by inserting a row with the same (snapshot_id, spec_id)
	// that this publish is about to write. Rows are snapshot-scoped now, so the
	// conflict must be seeded inside the SAME snapshot; an unscoped row would
	// simply coexist and the publish would legitimately succeed.
	if err := db.Create(&model.BailianPriceSpec{
		SnapshotID: pkg2.SnapshotID,
		SpecID:     pkg2.Specs[0].SpecID,
		ModelID:    "ghost", Region: "x", DeploymentScope: "y",
	}).Error; err != nil {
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

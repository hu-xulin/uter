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
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func parseBailianV2HTML(t *testing.T, doc string) *html.Node {
	t.Helper()
	node, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("parse html: %v", err)
	}
	return node
}

func findBailianV2Table(t *testing.T, root *html.Node) *html.Node {
	t.Helper()
	var found *html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if found != nil {
			return
		}
		if n.Type == html.ElementNode && n.Data == "table" {
			found = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	if found == nil {
		t.Fatal("no table found")
	}
	return found
}

// Case 34: 6td model row + 4td inherited row; tier prices must stay in the
// same model and not shift into the model ID column.
func TestNormalizeBailianV2TableRowspanInheritance(t *testing.T) {
	doc := `<table>
		<tr><th rowspan="3">模型ID</th><th>阶梯</th><th>输入价</th></tr>
		<tr><td>0&lt;Token≤256K</td><td>2</td></tr>
		<tr><td>256K&lt;Token≤1M</td><td>6</td></tr>
	</table>`
	grid, err := NormalizeBailianV2Table(findBailianV2Table(t, parseBailianV2HTML(t, doc)), "千问Plus")
	if err != nil {
		t.Fatalf("normalise: %v", err)
	}
	if grid.LogicalCols != 3 {
		t.Fatalf("expected 3 logical columns, got %d", grid.LogicalCols)
	}
	// Row 2 (first data row): model inherited from row 1 (header holds the
	// model ID label via rowspan). The tier literal must be in column 1.
	row2 := grid.Rows[1]
	if strings.TrimSpace(row2[1].Text) != "0<Token≤256K" {
		t.Fatalf("tier literal misplaced: %+v", row2)
	}
	if strings.TrimSpace(row2[2].Text) != "2" || row2[2].LogicalCol != 2 {
		t.Fatalf("input price 2 must be at logical col 2: %+v", row2[2])
	}
	if strings.TrimSpace(row2[0].Text) != "模型ID" {
		t.Fatalf("model ID header should be inherited via rowspan: %+v", row2[0])
	}
	if row2[0].InheritedFrom == "" {
		t.Fatal("inherited cell must record inherited_from")
	}
	row3 := grid.Rows[2]
	if strings.TrimSpace(row3[1].Text) != "256K<Token≤1M" || strings.TrimSpace(row3[2].Text) != "6" {
		t.Fatalf("second tier row misaligned: %+v", row3)
	}
}

// Case 36: colspan expansion maps header by logical column, not physical td.
func TestNormalizeBailianV2TableColspanExpansion(t *testing.T) {
	doc := `<table>
		<tr><th>模型ID</th><th colspan="2">价格</th><th>单位</th></tr>
		<tr><td>m1</td><td>1.5</td><td>4.5</td><td>元</td></tr>
	</table>`
	grid, err := NormalizeBailianV2Table(findBailianV2Table(t, parseBailianV2HTML(t, doc)), " Omni")
	if err != nil {
		t.Fatalf("normalise: %v", err)
	}
	if grid.LogicalCols != 4 {
		t.Fatalf("expected 4 logical columns, got %d", grid.LogicalCols)
	}
	row := grid.Rows[1]
	if len(row) != 4 {
		t.Fatalf("data row must expand to 4 cells, got %d", len(row))
	}
	if row[1].PhysicalTdIndex != 1 || row[2].PhysicalTdIndex != 2 {
		t.Fatalf("physical td index must be preserved: %+v", row)
	}
	if strings.TrimSpace(grid.HeaderRow[1].Text) != "价格" || strings.TrimSpace(grid.HeaderRow[2].Text) != "价格" {
		t.Fatalf("colspan header must expand to both logical columns: %+v", grid.HeaderRow)
	}
}

// Case 35: a tier literal in the model ID column rejects the whole batch.
func TestValidateBailianV2GridRejectsTierLiteralInModelColumn(t *testing.T) {
	doc := `<table>
		<tr><th>模型ID</th><th>阶梯</th><th>输入价</th></tr>
		<tr><td>256K&lt;Token≤1M</td><td>无阶梯计价</td><td>6</td></tr>
	</table>`
	grid, err := NormalizeBailianV2Table(findBailianV2Table(t, parseBailianV2HTML(t, doc)), "bad")
	if err != nil {
		t.Fatalf("normalise: %v", err)
	}
	if err := ValidateBailianV2Grid(grid, 0); err == nil || !strings.Contains(err.Error(), "tier literal") {
		t.Fatalf("expected tier literal rejection, got %v", err)
	}
}

func TestValidateBailianV2GridAcceptsValidRows(t *testing.T) {
	doc := `<table>
		<tr><th>模型ID</th><th>输入价</th></tr>
		<tr><td>qwen3.7-plus</td><td>2</td></tr>
	</table>`
	grid, err := NormalizeBailianV2Table(findBailianV2Table(t, parseBailianV2HTML(t, doc)), "good")
	if err != nil {
		t.Fatalf("normalise: %v", err)
	}
	if err := ValidateBailianV2Grid(grid, 0); err != nil {
		t.Fatalf("valid grid rejected: %v", err)
	}
}

func TestFetchBailianV2RawSnapshotCapturesFourFingerprints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"v2-abc"`)
		w.Header().Set("Last-Modified", "Wed, 09 Dec 2026 06:00:00 GMT")
		w.Header().Set("X-Version", "2026-12-09")
		w.Header().Set("X-Last-Modified-Time", "1765269600")
		_, _ = w.Write([]byte(`<html><body>pricing content</body></html>`))
	}))
	defer srv.Close()

	old := bailianV2PageURLForTest
	bailianV2PageURLForTest = srv.URL
	defer func() { bailianV2PageURLForTest = old }()

	snap, err := FetchBailianV2RawSnapshot(context.Background())
	if err != nil {
		t.Fatalf("fetch snapshot: %v", err)
	}
	if snap.Version != "2026-12-09" || snap.LastModifiedTime != "1765269600" {
		t.Fatalf("version/lastModified not captured: %+v", snap)
	}
	if snap.ETag != `"v2-abc"` || snap.HTTPLastModified == "" {
		t.Fatalf("ETag/Last-Modified not captured: %+v", snap)
	}
	if len(snap.ContentSHA256) != 64 || snap.RawContent == "" {
		t.Fatalf("content SHA256/raw content missing: %+v", snap)
	}
}

func TestFetchBailianV2RawSnapshotRejectsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gone", http.StatusGone)
	}))
	defer srv.Close()
	old := bailianV2PageURLForTest
	bailianV2PageURLForTest = srv.URL
	defer func() { bailianV2PageURLForTest = old }()

	if _, err := FetchBailianV2RawSnapshot(context.Background()); err == nil {
		t.Fatal("HTTP 410 must fail-closed")
	}
}

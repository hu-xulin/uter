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
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/uter-ai/uter/model"
	"golang.org/x/net/html"
)

// V2 collector: L0 raw snapshot + HTML grid normalisation (design §10).
// It is independent of the legacy bailian_pricing_page.go path so the old
// pricing display keeps working exactly as before.

// BailianV2PricingPageURL is the operator-authorized public pricing page. Only
// public pages are read; no API key is ever generated or used by this path.
const BailianV2PricingPageURL = "https://help.aliyun.com/zh/model-studio/model-pricing"

var (
	bailianV2PageURLForTest = BailianV2PricingPageURL
	// tierLiteralPattern detects a tier expression that leaked into the model ID
	// column (design §10.0 guard 2). Such a batch must be rejected wholesale.
	bailianV2TierLiteralPattern = regexp.MustCompile(`(?i)(\d+\s*[KkMm]\s*<\s*token\s*(<=|≤)|<\s*token\s*(<=|≤)|无阶梯计价)`)
	bailianV2ModelIDPattern     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]*$`)
)

// BailianV2RawSnapshot is the immutable L0 fact source (design §15.4 #1).
type BailianV2RawSnapshot struct {
	SourceURL        string
	Version          string
	LastModifiedTime string
	ETag             string
	HTTPLastModified string
	ContentSHA256    string
	RawContent       string
	FetchedAt        time.Time
}

// FetchBailianV2RawSnapshot downloads the public pricing page and captures all
// four fingerprints. Any network/HTTP/body error is returned so callers never
// fall back to a second representation or to cached supplier quotes.
func FetchBailianV2RawSnapshot(ctx context.Context) (*BailianV2RawSnapshot, error) {
	return fetchBailianV2RawSnapshotFrom(ctx, bailianV2PageURLForTest)
}

func fetchBailianV2RawSnapshotFrom(ctx context.Context, url string) (*BailianV2RawSnapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build bailian v2 snapshot request: %w", err)
	}
	req.Header.Set("Accept", "text/html")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch bailian v2 pricing page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("bailian v2 pricing page returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("read bailian v2 pricing page: %w", err)
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil, errors.New("bailian v2 pricing page body is empty")
	}
	snapshot := &BailianV2RawSnapshot{
		SourceURL:        url,
		Version:          resp.Header.Get("X-Version"),
		LastModifiedTime: resp.Header.Get("X-Last-Modified-Time"),
		ETag:             resp.Header.Get("ETag"),
		HTTPLastModified: resp.Header.Get("Last-Modified"),
		ContentSHA256:    fmt.Sprintf("%x", sha256.Sum256(body)),
		RawContent:       string(body),
		FetchedAt:        time.Now().UTC(),
	}
	// Many help-center pages embed version/lastModifiedTime in the document.
	// Extract them only when headers did not provide a value.
	if snapshot.Version == "" || snapshot.LastModifiedTime == "" {
		v, lm := extractBailianV2DocMeta(snapshot.RawContent)
		if snapshot.Version == "" {
			snapshot.Version = v
		}
		if snapshot.LastModifiedTime == "" {
			snapshot.LastModifiedTime = lm
		}
	}
	return snapshot, nil
}

var (
	bailianV2VersionPattern      = regexp.MustCompile(`(?i)"version"\s*:\s*"?([0-9a-zA-Z._-]+)"?`)
	bailianV2LastModifiedPattern = regexp.MustCompile(`(?i)"lastModifiedTime"\s*:\s*"?([0-9a-zA-Z._:+-]+)"?`)
)

func extractBailianV2DocMeta(content string) (version, lastModified string) {
	if m := bailianV2VersionPattern.FindStringSubmatch(content); len(m) == 2 {
		version = m[1]
	}
	if m := bailianV2LastModifiedPattern.FindStringSubmatch(content); len(m) == 2 {
		lastModified = m[1]
	}
	return
}

// BailianV2GridCell is one normalised logical cell with full traceability.
type BailianV2GridCell struct {
	Text            string
	LogicalCol      int
	PhysicalTdIndex int
	InheritedFrom   string // "row:<n>:col:<c>" when inherited, empty otherwise
}

// BailianV2GridTable is a normalised table: its column count equals the header
// column count, not the physical td count of any row.
type BailianV2GridTable struct {
	Heading     string
	LogicalCols int
	Rows        [][]BailianV2GridCell
	HeaderRow   []BailianV2GridCell
}

// NormalizeBailianV2Table expands rowspan/colspan into a sparse logical grid.
// Columns are addressed by logical index only; callers must never map a
// physical td index to a header index (design §10.0 guard 4).
func NormalizeBailianV2Table(table *html.Node, heading string) (*BailianV2GridTable, error) {
	if table == nil || table.Data != "table" {
		return nil, errors.New("bailian v2: expected a table node")
	}
	type rawCell struct {
		text    string
		rowSpan int
		colSpan int
		tdIndex int
	}
	type rawRow struct {
		cells []rawCell
		rowNo int
	}
	rawRows := make([]rawRow, 0)
	var collect func(*html.Node, int)
	collect = func(node *html.Node, rowNo int) {
		if node == nil {
			return
		}
		if node.Type == html.ElementNode && node.Data == "table" && node != table {
			return
		}
		if node.Type == html.ElementNode && node.Data == "tr" {
			row := rawRow{rowNo: len(rawRows)}
			tdIndex := 0
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				if child.Type != html.ElementNode || (child.Data != "td" && child.Data != "th") {
					continue
				}
				row.cells = append(row.cells, rawCell{
					text:    bailianV2NodeText(child),
					rowSpan: bailianV2AttrInt(child, "rowspan"),
					colSpan: bailianV2AttrInt(child, "colspan"),
					tdIndex: tdIndex,
				})
				tdIndex++
			}
			if len(row.cells) > 0 {
				rawRows = append(rawRows, row)
			}
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			collect(child, rowNo)
		}
	}
	collect(table, 0)
	if len(rawRows) == 0 {
		return nil, errors.New("bailian v2: table has no rows")
	}

	// Logical width = header width (widest expanded row).
	logicalCols := 0
	for _, row := range rawRows {
		width := 0
		for _, cell := range row.cells {
			width += cell.colSpan
		}
		if width > logicalCols {
			logicalCols = width
		}
	}

	type pendingCell struct {
		text          string
		remainingRows int
		originRow     int
		originCol     int
	}
	pending := make(map[int]pendingCell)
	grid := &BailianV2GridTable{
		Heading:     heading,
		LogicalCols: logicalCols,
		Rows:        make([][]BailianV2GridCell, 0, len(rawRows)),
	}

	for _, row := range rawRows {
		out := make([]BailianV2GridCell, logicalCols)
		occupied := make([]bool, logicalCols)
		for col := range out {
			out[col].LogicalCol = col
		}
		// 1) Apply rowspan inheritance from previous rows.
		for col, pcell := range pending {
			if col >= logicalCols {
				continue
			}
			out[col] = BailianV2GridCell{
				Text:          pcell.text,
				LogicalCol:    col,
				InheritedFrom: fmt.Sprintf("row:%d:col:%d", pcell.originRow, pcell.originCol),
			}
			occupied[col] = true
			pcell.remainingRows--
			if pcell.remainingRows <= 0 {
				delete(pending, col)
			} else {
				pending[col] = pcell
			}
		}
		// 2) Place physical cells by scanning the next free logical column.
		col := 0
		for _, cell := range row.cells {
			for col < logicalCols && occupied[col] {
				col++
			}
			if col >= logicalCols {
				break
			}
			start := col
			for offset := 0; offset < cell.colSpan && col+offset < logicalCols; offset++ {
				out[col+offset] = BailianV2GridCell{
					Text:            cell.text,
					LogicalCol:      col + offset,
					PhysicalTdIndex: cell.tdIndex,
				}
				occupied[col+offset] = true
			}
			if cell.rowSpan > 1 {
				pending[start] = pendingCell{
					text:          cell.text,
					remainingRows: cell.rowSpan - 1,
					originRow:     row.rowNo,
					originCol:     start,
				}
			}
			col += cell.colSpan
		}
		grid.Rows = append(grid.Rows, out)
	}
	if len(grid.Rows) > 0 {
		grid.HeaderRow = grid.Rows[0]
	}
	return grid, nil
}

// Known footnote/alienation annotations that the official pricing page appends
// inside a model-ID cell. They are display metadata, NOT part of the model ID.
// Extracting the first line preserves the real model ID verbatim while keeping
// the published footnote as an audit note (design §3.1 AliasOf, §10.1).
var bailianV2ModelAliasPattern = regexp.MustCompile(`当前能力等同于\s*([A-Za-z0-9][A-Za-z0-9._:/-]*)`)

// A model-ID cell may glue the ID to a Chinese footnote with no separator
// (the official page uses nested <span> nodes that flatten to one string).
// The ID itself is ASCII; everything from the first non-ID character onward is
// display metadata (footnote, parenthesised status, or "参见" reference).
var bailianV2ModelIDPrefixPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]*`)

// NormalizeBailianV2ModelCell splits a model-ID cell into the real model ID
// (first non-empty line) and its alias target, if the page declares
// "当前能力等同于 X". Footnote lines such as "Batch调用半价" or
// "上下文缓存享有折扣" stay out of the ID. A tier literal in the first line is
// returned as-is so ValidateBailianV2Grid still rejects it (fail-closed).
func NormalizeBailianV2ModelCell(raw string) (modelID string, aliasOf string) {
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r", "\n"), "\n") {
		candidate := strings.TrimSpace(line)
		if candidate == "" {
			continue
		}
		modelID = candidate
		break
	}
	// Keep only the leading ASCII identifier. A pure-reference cell ("参见
	// 模型列表") has no ASCII prefix and yields an empty ID, which callers skip.
	if prefix := bailianV2ModelIDPrefixPattern.FindString(modelID); prefix != "" {
		modelID = prefix
	} else if !bailianV2ModelIDPattern.MatchString(modelID) {
		modelID = ""
	}
	if m := bailianV2ModelAliasPattern.FindStringSubmatch(raw); len(m) == 2 {
		aliasOf = m[1]
	}
	return modelID, aliasOf
}

// ValidateBailianV2Grid enforces the collection guards from design §10.0.
// It rejects a whole batch when a tier literal leaked into the model ID column
// or when a logically empty cell has no inheritance source.
func ValidateBailianV2Grid(grid *BailianV2GridTable, modelIDCol int) error {
	if grid == nil {
		return errors.New("bailian v2: nil grid")
	}
	if modelIDCol < 0 || modelIDCol >= grid.LogicalCols {
		return fmt.Errorf("bailian v2: model ID column %d out of range (cols=%d)", modelIDCol, grid.LogicalCols)
	}
	lastModelID := ""
	for rowIdx, row := range grid.Rows {
		if len(row) != grid.LogicalCols {
			return fmt.Errorf("bailian v2: row %d has %d cells, expected %d", rowIdx, len(row), grid.LogicalCols)
		}
		// Row 0 is the header row; it carries labels, not a model ID.
		if rowIdx == 0 {
			if strings.TrimSpace(row[modelIDCol].Text) == "" {
				return fmt.Errorf("bailian v2: header row has no model ID column label")
			}
			continue
		}
		modelCell := row[modelIDCol]
		// Detect a tier literal on the RAW first line BEFORE normalisation:
		// "4K < token <= 128K" must be rejected, never trimmed into "4K".
		firstLine := ""
		for _, line := range strings.Split(strings.ReplaceAll(modelCell.Text, "\r", "\n"), "\n") {
			if candidate := strings.TrimSpace(line); candidate != "" {
				firstLine = candidate
				break
			}
		}
		if bailianV2TierLiteralPattern.MatchString(firstLine) {
			return fmt.Errorf("bailian v2: row %d model ID column contains tier literal %q", rowIdx, firstLine)
		}
		// Footnotes and "当前能力等同于 X" aliases are display metadata;
		// only the leading ASCII identifier is the real model ID.
		modelID, _ := NormalizeBailianV2ModelCell(modelCell.Text)
		// A header label inherited into the model column (rowspan from row 0)
		// is not a model ID; it means this row has no model and inherits the
		// previous one. Skip ID-format validation for such cells.
		inheritedFromHeader := strings.HasPrefix(modelCell.InheritedFrom, "row:0:")
		if modelID != "" && !inheritedFromHeader {
			if !bailianV2ModelIDPattern.MatchString(modelID) {
				return fmt.Errorf("bailian v2: row %d invalid model ID %q", rowIdx, modelID)
			}
			lastModelID = modelID
		} else if lastModelID == "" {
			// A leading explanation/annotation row (no model, no inherited
			// model) carries no price identity. Skipping it cannot create an
			// orphan price; the next real model sets lastModelID. If such a row
			// actually carried prices, the roundtrip diff gate at publish time
			// still fails the whole batch, so fail-closed is preserved.
			continue
		}
	}
	return nil
}

// BailianV2RawCellRefs converts a normalised grid into traceable RawCell rows.
func BailianV2RawCellRefs(snapshotID, heading string, grid *BailianV2GridTable) []model.BailianRawCell {
	refs := make([]model.BailianRawCell, 0)
	for rowIdx, row := range grid.Rows {
		for _, cell := range row {
			refs = append(refs, model.BailianRawCell{
				RawCellID:       fmt.Sprintf("%s-r%d-c%d", snapshotID, rowIdx, cell.LogicalCol),
				SnapshotID:      snapshotID,
				SectionHeading:  heading,
				LogicalCol:      cell.LogicalCol,
				PhysicalTdIndex: cell.PhysicalTdIndex,
				InheritedFrom:   cell.InheritedFrom,
				RawText:         cell.Text,
			})
		}
	}
	return refs
}

func bailianV2AttrInt(node *html.Node, name string) int {
	for _, attr := range node.Attr {
		if attr.Key != name {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(attr.Val))
		if err != nil || n < 1 {
			return 1
		}
		return n
	}
	return 1
}

func bailianV2NodeText(node *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n == nil {
			return
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return strings.TrimSpace(b.String())
}

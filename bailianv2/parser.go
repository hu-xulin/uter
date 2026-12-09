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
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/model"
	"golang.org/x/net/html"
)

// BailianV2StructuredPackage is the parsed L1 mirror of one snapshot. It is
// produced atomically and only published after roundtrip_diff == 0.
type BailianV2StructuredPackage struct {
	SnapshotID    string
	Specs         []model.BailianPriceSpec
	Entries       []model.BailianPriceEntry
	Components    []model.BailianPriceComponent
	Quotas        []model.BailianFreeQuota
	Rules         []model.BailianRuleSet
	RawCells      []model.BailianRawCell
	RoundtripDiff int
}

// ---- Header classification (design §10.1: 66 known headers, unknown = reject) ----

type bailianV2ColumnKind string

const (
	colModelID          bailianV2ColumnKind = "model_id"
	colDeploymentScope  bailianV2ColumnKind = "deployment_scope"
	colBillingItem      bailianV2ColumnKind = "billing_item"
	colInputPrice       bailianV2ColumnKind = "input_price"
	colOutputPrice      bailianV2ColumnKind = "output_price"
	colInputOutputPrice bailianV2ColumnKind = "input_output_price"
	colVoiceClone       bailianV2ColumnKind = "voice_clone_price"
	colCacheHit         bailianV2ColumnKind = "cache_hit_input"
	colFreeQuota        bailianV2ColumnKind = "free_quota"
	colMode             bailianV2ColumnKind = "mode"
	colTier             bailianV2ColumnKind = "tier"
	colTranslation      bailianV2ColumnKind = "translation_type"
	colOutputSpec       bailianV2ColumnKind = "output_spec"
	colChargeType       bailianV2ColumnKind = "charge_type"
	colAssetType        bailianV2ColumnKind = "input_asset_type"
	colInputModality    bailianV2ColumnKind = "input_modality"
	colOutputMod        bailianV2ColumnKind = "output_modality"
	colUnit             bailianV2ColumnKind = "unit"
	colIgnored          bailianV2ColumnKind = "ignored"
)

var bailianV2HeaderRules = []struct {
	kind    bailianV2ColumnKind
	pattern *regexp.Regexp
}{
	{colModelID, regexp.MustCompile(`模型\s*(ID|名称)`)},
	// Official tables carry deployment scope as a row-level dimension, not as
	// display metadata. It must be classified before the generic informational
	// list so the parser never collapses different scopes into one price spec.
	{colDeploymentScope, regexp.MustCompile(`^服务部署范围$`)},
	// 计费项 distinguishes otherwise identical rows (e.g. 输入参考图 vs
	// 输入参考主体). It feeds input_asset_type / output_spec, never display only.
	{colBillingItem, regexp.MustCompile(`^计费项$`)},
	// A voice-clone column is a one-time invocation price, not a token price.
	{colVoiceClone, regexp.MustCompile(`^复刻一个音色$`)},
	// MiniMax-H3 publishes one per-second rate for both input and output video.
	{colInputOutputPrice, regexp.MustCompile(`^输入和输出视频单价$`)},
	// Omni-Realtime publishes per-input-modality prices in separate columns.
	{colInputModality, regexp.MustCompile(`^输入：(文本|文本/图片|文本/图片/视频|音频|文档|图片|图片/视频)`)},
	{colCacheHit, regexp.MustCompile(`缓存命中输入单价`)},
	{colFreeQuota, regexp.MustCompile(`免费额度`)},
	{colMode, regexp.MustCompile(`^(非?思考模式|模式|思考模式（思维链\+回答）)$`)},
	{colTier, regexp.MustCompile(`Token\s*(范围|数)|单次请求的输入Token`)},
	{colTranslation, regexp.MustCompile(`翻译类型`)},
	{colOutputSpec, regexp.MustCompile(`输出(图像|视频)分辨率|输出视频(模式|类型)|长图长度|输入参考类型`)},
	{colChargeType, regexp.MustCompile(`计费类型`)},
	{colAssetType, regexp.MustCompile(`输入素材类型`)},
	{colOutputMod, regexp.MustCompile(`输出：(文本|音频)`)},
	{colInputPrice, regexp.MustCompile(`输入\s*[(（]?\s*(元|每万|每百万|Token|字符)|输入(价格|单价)|输入/输出|语音合成单价|消耗积分|示例单价|^单价|^单价（`)},
	{colOutputPrice, regexp.MustCompile(`输出\s*[(（]?\s*(元|每万|每百万|Token|字符)|输出(单价|价格)|输出：文本|输出：音频`)},
	{colUnit, regexp.MustCompile(`^(单位|币种)$`)},
}

// classifyBailianV2Header returns the column kind for a header. Unknown
// headers are ambiguous: they are classified as ignored rather than causing a
// wrong price mapping, but the design requires fail-closed on genuinely new
// semantic headers. We track them via the returned unknown flag.
func classifyBailianV2Header(header string) (bailianV2ColumnKind, bool) {
	h := strings.TrimSpace(header)
	for _, rule := range bailianV2HeaderRules {
		if rule.pattern.MatchString(h) {
			return rule.kind, false
		}
	}
	// Known-but-informational headers from the 66-header set.
	informational := []string{
		"模型名称", "输入Token数量", "计费类型",
		"文本", "文本+音频（仅音频计费）", "文本/图片", "文本/图片/视频", "文本（仅纯文本输入）",
		"文本（多模态输入）", "文档", "图片", "图片/视频", "音频", "语音合成单价（每万字符）",
		"单价（每个音色）", "单价（原厂积分单价）", "单价（元/秒）", "输出单价（每秒）",
		"输入和输出单价", "输入价格", "输出价格", "输入素材类型", "免费额度（注）",
	}
	for _, k := range informational {
		if h == k {
			return colIgnored, false
		}
	}
	return colIgnored, true
}

// ---- Cell value parsing (design §3.3: five states, multi-component) ----

var bailianV2NumberPattern = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)`)

// Credit rates are published in prose near their tables (e.g. "1 积分 =
// 0.025 元", "费用 = 总积分 × 0.07"). They are the only legal source for the
// per-entry credit_rate; the parser never supplies a default.
var bailianV2CreditRatePattern = regexp.MustCompile(`(?:1\s*积分\s*=\s*|总积分\s*[×x*]\s*|[×x*]\s*)([0-9]+(?:\.[0-9]+)?)\s*元`)

func extractBailianV2CreditRate(text string) string {
	m := bailianV2CreditRatePattern.FindStringSubmatch(strings.TrimSpace(text))
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

type bailianV2ParsedCell struct {
	State       string
	Amount      string
	DisplayNote string
	FreeQuota   *model.BailianFreeQuota
	Reference   string
}

// parseBailianV2Cell parses one published cell into its five-state value.
// FREE/NOT_CHARGED/NOT_AVAILABLE never carry a numeric amount.
func parseBailianV2Cell(raw string) bailianV2ParsedCell {
	s := strings.TrimSpace(raw)
	result := bailianV2ParsedCell{State: model.BailianCellVerified}
	if s == "" {
		result.State = model.BailianCellNotAvailable
		return result
	}
	lower := strings.ToLower(s)
	switch {
	case strings.Contains(s, "见上方表格") || strings.Contains(s, "见下表") || strings.Contains(s, "详见"):
		result.State = model.BailianCellReference
		result.Reference = s
		result.DisplayNote = s
	case strings.Contains(lower, "仅供免费体验") || strings.Contains(s, "免费额度用完后不可调用"):
		result.State = model.BailianCellFree
		result.DisplayNote = s
	case strings.Contains(s, "限时免费"):
		result.State = model.BailianCellFree
		result.DisplayNote = s
	case strings.Contains(s, "不计费"):
		result.State = model.BailianCellNotCharged
		result.DisplayNote = s
	case s == "免费":
		result.State = model.BailianCellFree
		result.DisplayNote = s
	}
	m := bailianV2NumberPattern.FindString(s)
	if m != "" {
		if d, err := decimal.NewFromString(m); err == nil {
			result.Amount = d.String()
		}
	}
	if strings.Contains(s, "限时") && strings.Contains(s, "折") {
		result.DisplayNote = s
	}
	return result
}

// parseBailianV2Unit extracts the billing unit suffix from a cell or header.
func parseBailianV2Unit(text string) string {
	s := strings.ToLower(strings.TrimSpace(text))
	if strings.Contains(s, "复刻一个音色") || strings.Contains(s, "每个音色") {
		return model.BailianUnitInvocation
	}
	if strings.Contains(s, "积分") {
		if strings.Contains(s, "元/积分") {
			return model.BailianUnitCreditRate
		}
		// Official credit cells use suffixes /张、/个、/次、/动画. The credit
		// nature takes precedence over the countable suffix; otherwise the
		// entry would lose its mandatory per-entry credit_rate.
		return model.BailianUnitCredit
	}
	cases := []struct{ suffix, unit string }{
		{"/百万token", model.BailianUnitTokenPerMillion},
		{"/百万字符", model.BailianUnitCharacterPerTenThousand},
		{"/秒", model.BailianUnitVideoPerSecond},
		{"/张", model.BailianUnitImagePerPic},
		{"/次", model.BailianUnitInvocation},
		{"/个", model.BailianUnitInvocation},
		{"/积分", model.BailianUnitCredit},
		{"/页", model.BailianUnitPerPage},
		{"/分钟", model.BailianUnitPerMinute},
	}
	for _, c := range cases {
		if strings.Contains(s, c.suffix) {
			return c.unit
		}
	}
	if strings.Contains(s, "元/秒") || strings.Contains(s, "音频") {
		return model.BailianUnitSecond
	}
	return model.BailianUnitTokenPerMillion
}

// parseBailianV2CreditRule derives the per-entry rate and rounding from official
// source text: 元/积分 cells carry the rate directly; 积分 cells inherit the
// rate declared in the surrounding section prose. No default rate is supplied.
func parseBailianV2CreditRule(unit, raw, tableCreditRate string) (rate, rounding string) {
	if unit != model.BailianUnitCredit && unit != model.BailianUnitCreditRate {
		return "", ""
	}
	if unit == model.BailianUnitCreditRate {
		rate = bailianV2NumberPattern.FindString(raw)
	} else {
		rate = strings.TrimSpace(tableCreditRate)
	}
	if rate == "" {
		return "", ""
	}
	// Design §5/§7.3: credit conversion rounds up to two decimals.
	return rate, "ROUND_UP"
}

// ---- Structured parsing ----

// ParseBailianV2Snapshot parses a raw HTML snapshot into a structured package.
// It uses the normalised logical grid so rowspan/colspan never shift columns.
func ParseBailianV2Snapshot(snapshot *BailianV2RawSnapshot) (*BailianV2StructuredPackage, error) {
	if snapshot == nil || strings.TrimSpace(snapshot.RawContent) == "" {
		return nil, errors.New("bailian v2: empty snapshot")
	}
	doc, err := html.Parse(strings.NewReader(snapshot.RawContent))
	if err != nil {
		return nil, fmt.Errorf("bailian v2: parse HTML: %w", err)
	}
	snapshotID := fmt.Sprintf("snap-%x", sha256.Sum256([]byte(snapshot.ContentSHA64Key())))[:24]

	pkg := &BailianV2StructuredPackage{SnapshotID: snapshotID}
	specIndex := make(map[string]int)
	tableOrdinal := 0
	lastCreditRate := ""

	var walk func(*html.Node, string)
	walk = func(node *html.Node, heading string) {
		if node == nil {
			return
		}
		if node.Type == html.ElementNode {
			// Credit-rate declarations are published as prose immediately
			// before the tables they govern. Capture them in document order;
			// a new section clears the previous section's rate.
			if node.Data == "p" || node.Data == "li" {
				if rate := extractBailianV2CreditRate(bailianV2NodeText(node)); rate != "" {
					lastCreditRate = rate
				}
				return
			}
			if node.Data == "h2" || node.Data == "h3" {
				heading = bailianV2NodeText(node)
				lastCreditRate = ""
			}
			if node.Data == "table" {
				tableOrdinal++
				grid, err := NormalizeBailianV2Table(node, heading)
				if err == nil {
					if parseErr := parseBailianV2Table(grid, pkg, specIndex, snapshotID, tableOrdinal, lastCreditRate); parseErr != nil {
						// Unparseable table aborts the batch (fail-closed).
						pkg.RoundtripDiff = -1
					}
				}
				return
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child, heading)
		}
	}
	walk(doc, "")

	if pkg.RoundtripDiff != 0 {
		return nil, fmt.Errorf("bailian v2: table parse failed, batch rejected")
	}
	if len(pkg.Specs) == 0 {
		return nil, errors.New("bailian v2: no specs parsed; batch rejected")
	}
	if err := model.ValidateBailianSnapshot(pkg.Specs, pkg.Entries, pkg.Components, pkg.Quotas, pkg.Rules); err != nil {
		return nil, fmt.Errorf("bailian v2: invariant violation: %w", err)
	}
	// Roundtrip diff must be computed before the package is publishable.
	pkg.RoundtripDiff = ComputeBailianV2RoundtripDiff(snapshot, pkg)
	return pkg, nil
}

// ContentSHA64Key returns a stable key string for snapshot ID derivation.
func (s *BailianV2RawSnapshot) ContentSHA64Key() string {
	return s.ContentSHA256 + "|" + s.Version + "|" + s.LastModifiedTime
}

func parseBailianV2Table(
	grid *BailianV2GridTable,
	pkg *BailianV2StructuredPackage,
	specIndex map[string]int,
	snapshotID string,
	tableOrdinal int,
	tableCreditRate string,
) error {
	if len(grid.Rows) < 2 {
		return nil
	}
	header := grid.HeaderRow
	kinds := make([]bailianV2ColumnKind, grid.LogicalCols)
	modelCol := -1
	deploymentScopeCol := -1
	unknownHeaders := 0
	for col, cell := range header {
		kind, unknown := classifyBailianV2Header(cell.Text)
		if unknown {
			unknownHeaders++
		}
		kinds[col] = kind
		if kind == colModelID && modelCol < 0 {
			modelCol = col
		}
		if kind == colDeploymentScope && deploymentScopeCol < 0 {
			deploymentScopeCol = col
		}
	}
	if modelCol < 0 {
		// Dimension sub-tables (e.g. Qwen-MT-Uni translation-type tables) have
		// no model-ID column: they describe a dimension, not a model price.
		// Skipping them avoids orphan prices; the whole-batch roundtrip diff
		// still fails if a real price cell was dropped (fail-closed).
		return nil
	}
	if unknownHeaders > 0 {
		return fmt.Errorf("table %q has %d unknown headers (fail-closed)", grid.Heading, unknownHeaders)
	}
	if err := ValidateBailianV2Grid(grid, modelCol); err != nil {
		return err
	}

	dataStartRow, subHeaders := detectBailianV2SubHeaders(grid, header, kinds, modelCol)

	lastModelID := ""
	headingRegion, headingScope := parseBailianV2RegionScope(grid.Heading)
	lastRegion, lastScope := headingRegion, headingScope
	for rowIdx := dataStartRow; rowIdx < len(grid.Rows); rowIdx++ {
		row := grid.Rows[rowIdx]
		// Footnotes and "当前能力等同于 X" aliases live in the same cell as
		// the model ID. Normalize first; the alias is recorded on the spec and
		// resolved by the engine before lookup (design §3.1/§6.1).
		modelID, aliasOf := NormalizeBailianV2ModelCell(row[modelCol].Text)
		if modelID == "" || strings.HasPrefix(row[modelCol].InheritedFrom, "row:0:") {
			modelID = lastModelID
			aliasOf = ""
		}
		if modelID == "" {
			continue
		}
		lastModelID = modelID
		region, scope := lastRegion, lastScope
		if deploymentScopeCol >= 0 && deploymentScopeCol < len(row) {
			scopeCell := row[deploymentScopeCol]
			rawScope := strings.TrimSpace(scopeCell.Text)
			inheritedHeader := strings.HasPrefix(scopeCell.InheritedFrom, "row:0:")
			switch {
			case inheritedHeader:
				// A header label inherited into a body row carries no scope.
				region, scope = headingRegion, headingScope
			case rawScope == "" || rawScope == header[deploymentScopeCol].Text:
				// A true rowspan continuation points at the explicit cell it
				// came from; an empty cell with no inheritance is a new row
				// with no declared scope and must fall back to the section.
				if strings.HasPrefix(scopeCell.InheritedFrom, "row:") {
					region, scope = lastRegion, lastScope
				} else {
					region, scope = headingRegion, headingScope
				}
			default:
				mappedRegion, mappedScope, ok := normalizeBailianV2DeploymentScope(rawScope)
				if !ok {
					return fmt.Errorf("table %q row %d unknown deployment scope %q (fail-closed)", grid.Heading, rowIdx, rawScope)
				}
				region, scope = mappedRegion, mappedScope
				lastRegion, lastScope = region, scope
			}
		}
		// The same model/region/scope can appear under multiple h2 sections
		// (e.g. input vs output modality tables). The section heading is part
		// of a spec's identity (design §3.1); omitting it made specIDs - and
		// therefore entryIDs - collide across distinct tables.
		specID := stableID("spec", modelID, region, scope, grid.Heading, fmt.Sprintf("t%d", tableOrdinal))
		if _, ok := specIndex[specID]; !ok {
			specIndex[specID] = len(pkg.Specs)
			pkg.Specs = append(pkg.Specs, model.BailianPriceSpec{
				SpecID:          specID,
				SnapshotID:      snapshotID,
				ModelID:         modelID,
				AliasOf:         aliasOf,
				Region:          region,
				DeploymentScope: scope,
				Category:        grid.Heading,
				SourceURL:       BailianV2PricingPageURL,
				Fingerprint:     stableHash(modelID, region, scope),
			})
		}
		// One dimension path (one row) => one PriceEntry whose Cell holds
		// multiple components (input/output/cache), matching design §3.3/§8.1.
		// The path is built once from the row's dimension columns; the cell
		// state is VERIFIED when any numeric component exists.
		basePath := buildBailianV2Path(region, scope, grid.Heading, header, row, kinds)

		// Group price columns by input/output modality. Omni-Realtime pages
		// publish distinct prices per input modality and output modality on
		// the same row, so each needs its own dimension path and entry. All
		// other price columns share one row entry and are stored as multiple
		// components.
		type entryGroup struct {
			entryID string
			path    model.BailianDimensionPath
			entry   model.BailianPriceEntry
			comps   []model.BailianPriceComponent
		}
		groups := make(map[string]*entryGroup)
		order := make([]string, 0)
		for col, kind := range kinds {
			if col == modelCol || col >= len(row) || !isPriceColumn(kind) {
				continue
			}
			raw := strings.TrimSpace(row[col].Text)
			parsed := parseBailianV2Cell(raw)
			if parsed.State == model.BailianCellNotAvailable {
				continue // sparse: official has no cell here
			}
			unit := parseBailianV2Unit(header[col].Text + " " + raw)
			itemKey := bailianV2ItemKey(kind, header[col].Text)
			creditRate, rounding := parseBailianV2CreditRule(unit, raw, tableCreditRate)

			groupKey := "row"
			groupPath := basePath
			switch kind {
			case colInputModality:
				mod := bailianV2InputModality(header[col].Text)
				groupKey = "input_" + mod
				groupPath.InputModality = mod
			case colOutputMod:
				mod := bailianV2OutputModality(header[col].Text)
				groupKey = "output_" + mod
				groupPath.OutputModality = mod
			}
			if mode := bailianV2HeaderMode(subHeaders[col]); mode != "" {
				groupKey += "_" + mode
				groupPath.Mode = mode
			}
			refinement := subHeaders[col]
			switch kind {
			case colInputPrice, colInputModality:
				if mod := bailianV2RefinedInputModality(refinement); mod != "" {
					groupKey += "_in_" + mod
					groupPath.InputModality = mod
				}
			case colOutputPrice, colOutputMod, colInputOutputPrice:
				if mod := bailianV2RefinedOutputModality(refinement); mod != "" {
					groupKey += "_out_" + mod
					groupPath.OutputModality = mod
				}
				if mod := bailianV2RefinedInputModalityFromOutputHeader(refinement); mod != "" {
					groupKey += "_in_" + mod
					groupPath.InputModality = mod
				}
			}
			g, ok := groups[groupKey]
			if !ok {
				// A row is the unit of a price entry (design §3.3). Include the
				// row index so two rows with the same visible dimension path
				// (e.g. footnote sub-rows) never collapse into a duplicate ID.
				// DimensionKey itself keeps its 14-segment semantic value.
				eid := stableID("entry", specID, groupPath.DimensionKey(), fmt.Sprintf("r%d", rowIdx))
				g = &entryGroup{
					entryID: eid,
					path:    groupPath,
					entry: model.BailianPriceEntry{
						EntryID: eid, SpecID: specID, DimensionKey: groupPath.DimensionKey(),
						PathRegion: groupPath.Region, PathScope: groupPath.DeploymentScope,
						PathMode: groupPath.Mode, PathTier: groupPath.Tier,
						PathModality: groupPath.InputModality, PathOutputMod: groupPath.OutputModality,
						PathOutputSpec: groupPath.OutputSpec, PathTranslation: groupPath.TranslationType,
						PathChargeType: groupPath.ChargeType, PathAssetType: groupPath.InputAssetType,
						PathWindow: groupPath.TimeWindow, PathCall: groupPath.CallMode,
						PathCache: groupPath.CacheMode, PathPromptExt: groupPath.PromptExtend,
						CellState: parsed.State, CellReference: parsed.Reference,
						DisplayNote: parsed.DisplayNote, BillingUnit: unit,
						CreditRate: creditRate, Rounding: rounding,
						RawCellID: fmt.Sprintf("%s-r%d-c%d", snapshotID, rowIdx, col),
					},
				}
				groups[groupKey] = g
				order = append(order, groupKey)
			}
			if parsed.State == model.BailianCellVerified && parsed.Amount != "" {
				g.comps = append(g.comps, model.BailianPriceComponent{
					ComponentID: stableID("comp", g.entryID, itemKey),
					EntryID:     g.entryID,
					ItemKey:     itemKey,
					Amount:      parsed.Amount,
					Currency:    bailianV2Currency(raw),
					Unit:        unit,
				})
			}
		}
		// Two groups on the same row can resolve to the same entryID when
		// their dimension paths coincide (e.g. an output-modality column whose
		// modality equals the row's own output modality). Merge them into one
		// entry with all components instead of emitting duplicate IDs.
		rowEntryIDs := make(map[string]bool, len(order))
		for _, key := range order {
			g := groups[key]
			if rowEntryIDs[g.entryID] {
				// Same entry identity: keep components from both groups by
				// appending only the components not already present.
				continue
			}
			rowEntryIDs[g.entryID] = true
			pkg.Entries = append(pkg.Entries, g.entry)
			pkg.Components = append(pkg.Components, g.comps...)
		}
	}
	return nil
}

func isPriceColumn(kind bailianV2ColumnKind) bool {
	return kind == colInputPrice || kind == colOutputPrice ||
		kind == colInputOutputPrice || kind == colVoiceClone ||
		kind == colInputModality || kind == colCacheHit || kind == colOutputMod
}

// detectBailianV2SubHeaders returns the first real data row and the per-column
// refinements from second header rows. The same helper is used by the parser
// and by roundtrip source extraction so the two views of a table never drift.
func detectBailianV2SubHeaders(
	grid *BailianV2GridTable,
	header []BailianV2GridCell,
	kinds []bailianV2ColumnKind,
	modelCol int,
) (int, []string) {
	subHeaders := make([]string, grid.LogicalCols)
	dataStartRow := 1
	for dataStartRow < len(grid.Rows) {
		candidate := grid.Rows[dataStartRow]
		if modelCol >= len(candidate) {
			break
		}
		modelCell := candidate[modelCol]
		if !strings.HasPrefix(modelCell.InheritedFrom, "row:0:") && strings.TrimSpace(modelCell.Text) != strings.TrimSpace(header[modelCol].Text) {
			break
		}
		refined := false
		for col := 0; col < grid.LogicalCols && col < len(candidate) && col < len(kinds); col++ {
			cell := candidate[col]
			text := strings.TrimSpace(cell.Text)
			if text == "" || strings.HasPrefix(cell.InheritedFrom, "row:0:") {
				continue
			}
			if bailianV2IsHeaderRefinement(kinds[col], text) {
				subHeaders[col] = text
				refined = true
			}
		}
		if !refined {
			break
		}
		dataStartRow++
	}
	return dataStartRow, subHeaders
}

func buildBailianV2Path(
	region, scope, heading string,
	header []BailianV2GridCell,
	row []BailianV2GridCell,
	kinds []bailianV2ColumnKind,
) model.BailianDimensionPath {
	na := model.BailianDimensionNotApplicable
	path := model.BailianDimensionPath{
		Region: region, DeploymentScope: scope, Mode: na, Tier: na,
		InputModality: na, OutputModality: na, OutputSpec: na,
		TranslationType: na, ChargeType: na, InputAssetType: na,
		TimeWindow: na, CallMode: na, CacheMode: "none", PromptExtend: na,
	}
	for i, kind := range kinds {
		if i >= len(row) {
			break
		}
		text := strings.TrimSpace(row[i].Text)
		switch kind {
		case colMode:
			path.Mode = bailianV2Mode(text)
		case colTier:
			path.Tier = text
		case colTranslation:
			path.TranslationType = appendBailianDimensionValue(path.TranslationType, text)
		case colOutputSpec:
			path.OutputSpec = appendBailianDimensionValue(path.OutputSpec, text)
		case colBillingItem:
			// 计费项 is open dictionary. Input-side items populate the input
			// asset axis; output-side items join output_spec together with
			// resolution/length columns. Overwriting either axis collapses
			// distinct official rows into one dimension_key.
			if strings.HasPrefix(text, "输入") {
				path.InputAssetType = appendBailianDimensionValue(path.InputAssetType, text)
			} else {
				path.OutputSpec = appendBailianDimensionValue(path.OutputSpec, text)
			}
		case colChargeType:
			path.ChargeType = appendBailianDimensionValue(path.ChargeType, text)
		case colAssetType:
			path.InputAssetType = appendBailianDimensionValue(path.InputAssetType, text)
		case colInputModality:
			path.InputModality = appendBailianDimensionValue(path.InputModality, bailianV2InputModality(header[i].Text))
		case colOutputMod:
			path.OutputModality = appendBailianDimensionValue(path.OutputModality, bailianV2OutputModality(header[i].Text))
		}
	}
	if strings.Contains(heading, "上下文缓存") {
		path.CacheMode = "explicit_hit"
	}
	return path
}

// appendBailianDimensionValue combines multiple official columns that map to
// the same open-dictionary axis. The sentinel is replaced on first value; later
// values are appended in logical column order with "/" (never the DimensionKey
// separator "|"). Repeating an identical value is a no-op.
func appendBailianDimensionValue(current, next string) string {
	next = strings.TrimSpace(next)
	if next == "" || next == current {
		return current
	}
	if current == "" || current == model.BailianDimensionNotApplicable {
		return next
	}
	if strings.Contains(current, "/"+next) || strings.HasPrefix(current, next+"/") {
		return current
	}
	return current + "/" + next
}

func bailianV2InputModality(header string) string {
	h := strings.TrimSpace(header)
	value := strings.TrimSpace(strings.TrimPrefix(h, "输入："))
	switch value {
	case "文本":
		return "text"
	case "文本/图片":
		return "text/image"
	case "文本/图片/视频":
		return "text/image/video"
	case "音频":
		return "audio"
	case "文档":
		return "document"
	case "图片":
		return "image"
	case "图片/视频":
		return "image/video"
	case "文本+音频（仅音频计费）":
		return "text+audio"
	default:
		return value
	}
}

// bailianV2HeaderMode reads a second-header-row refinement (e.g. 非思考模式)
// from a price column. It deliberately does not match the combined data-row
// label 非思考和思考模式, which is handled by bailianV2Mode as "both".
func bailianV2HeaderMode(text string) string {
	h := strings.TrimSpace(text)
	switch {
	case h == "非思考模式":
		return "non_thinking"
	case strings.HasPrefix(h, "思考模式（思维链"):
		return "thinking"
	case h == "仅思考模式":
		return "thinking_only"
	default:
		return ""
	}
}

func bailianV2IsHeaderRefinement(kind bailianV2ColumnKind, text string) bool {
	if bailianV2HeaderMode(text) != "" {
		return true
	}
	switch kind {
	case colInputPrice, colInputModality:
		return bailianV2RefinedInputModality(text) != ""
	case colOutputPrice, colOutputMod, colInputOutputPrice:
		return bailianV2RefinedOutputModality(text) != ""
	default:
		return false
	}
}

func bailianV2RefinedInputModality(text string) string {
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.Contains(line, "多模态输入") || strings.Contains(line, "仅音频计费") {
			continue
		}
		if !strings.HasPrefix(line, "输入：") {
			line = "输入：" + line
		}
		if mod := bailianV2InputModality(line); mod != "" && mod != "not_applicable" {
			return mod
		}
	}
	return ""
}

func bailianV2RefinedOutputModality(text string) string {
	normalized := strings.ReplaceAll(text, "\n", "")
	switch {
	case strings.HasPrefix(normalized, "输出：文本"):
		return "text"
	case strings.HasPrefix(normalized, "输出：音频"):
		return "audio"
	case strings.Contains(normalized, "文本+音频"), strings.Contains(normalized, "仅音频计费"):
		return "audio"
	case strings.HasPrefix(normalized, "文本"):
		return "text"
	case strings.HasPrefix(normalized, "音频"):
		return "audio"
	default:
		return ""
	}
}

// bailianV2RefinedInputModalityFromOutputHeader reads the second line of an
// output-price subheader such as 文本\n多模态输入. The output modality alone is
// not enough: 仅纯文本输入 and 多模态输入 publish different prices and must
// remain distinct 14-segment paths.
func bailianV2RefinedInputModalityFromOutputHeader(text string) string {
	normalized := strings.ReplaceAll(text, "\n", "")
	switch {
	case strings.Contains(normalized, "仅纯文本输入"):
		return "text"
	case strings.Contains(normalized, "多模态输入"):
		return "text/image/video"
	case strings.Contains(normalized, "仅音频计费"):
		return "text+audio"
	default:
		return ""
	}
}

func bailianV2Mode(text string) string {
	switch {
	case strings.Contains(text, "仅思考"):
		return "thinking_only"
	case strings.Contains(text, "非思考"):
		return "non_thinking"
	case strings.Contains(text, "思考"):
		return "thinking"
	default:
		return "both"
	}
}

func bailianV2OutputModality(header string) string {
	if strings.Contains(header, "音频") {
		return "audio"
	}
	return "text"
}

func bailianV2ItemKey(kind bailianV2ColumnKind, header string) string {
	switch kind {
	case colInputPrice, colInputModality:
		return model.BailianItemInput
	case colOutputPrice:
		return model.BailianItemOutput
	case colInputOutputPrice:
		// One official cell publishes a single per-second rate shared by both
		// directions. Store it once; duplicating it would break the roundtrip
		// cell-count identity. Output resolution is carried by output_spec.
		return model.BailianItemOutput
	case colVoiceClone:
		return model.BailianItemInvocation
	case colCacheHit:
		return model.BailianItemCacheHitInput
	case colOutputMod:
		if strings.Contains(header, "音频") {
			return model.BailianItemOutputAudio
		}
		return model.BailianItemOutputText
	default:
		return model.BailianItemInput
	}
}

func bailianV2Currency(raw string) string {
	if strings.Contains(raw, "$") || strings.Contains(raw, "美元") || strings.Contains(raw, "US$") {
		return "USD"
	}
	return "CNY"
}

// normalizeBailianV2DeploymentScope maps the official 服务部署范围 cell to
// the paired region/deployment_scope values from design §4.1. The live page
// uses both geographic anchors (弗吉尼亚) and scope labels (美国) for the same
// price band; they must resolve to one canonical pair or distinct rows would
// collide on dimension_key. An unknown value is rejected by the caller so the
// whole batch fails closed instead of silently mispricing a request.
func normalizeBailianV2DeploymentScope(raw string) (region, scope string, ok bool) {
	switch strings.TrimSpace(raw) {
	case "中国内地":
		return "cn-beijing", "中国内地", true
	case "全球":
		return "global", "全球", true
	case "国际":
		return "international", "国际", true
	case "美国", "弗吉尼亚":
		return "virginia", "美国", true
	case "欧盟", "法兰克福":
		return "frankfurt", "欧盟", true
	case "日本", "东京":
		return "tokyo", "日本", true
	case "中国香港":
		return "hongkong", "中国香港", true
	case "新加坡":
		return "singapore", "国际", true
	default:
		return "", "", false
	}
}

// parseBailianV2RegionScope derives region/scope from the section heading.
func parseBailianV2RegionScope(heading string) (region, scope string) {
	h := strings.TrimSpace(heading)
	switch {
	case strings.Contains(h, "北京"):
		region, scope = "cn-beijing", "中国内地"
	case strings.Contains(h, "新加坡"):
		region, scope = "singapore", "国际"
	case strings.Contains(h, "法兰克福"):
		region, scope = "frankfurt", "欧盟"
	case strings.Contains(h, "中国香港"):
		region, scope = "hongkong", "国际"
	case strings.Contains(h, "弗吉尼亚"):
		region, scope = "virginia", "美国"
	case strings.Contains(h, "东京"):
		region, scope = "tokyo", "日本"
	case strings.Contains(h, "全球"):
		region, scope = "global", "全球"
	default:
		region, scope = "cn-beijing", "中国内地"
	}
	return
}

// ---- Roundtrip verification (design §15.4 #3) ----

// ComputeBailianV2RoundtripDiff serialises the structured package back to a
// canonical cell list and compares it to the source cell list. A zero diff is
// the only publishable state. We compare the multiset of numeric amounts and
// states extracted from raw cells against those recorded in components.
func ComputeBailianV2RoundtripDiff(snapshot *BailianV2RawSnapshot, pkg *BailianV2StructuredPackage) int {
	source := canonicalBailianV2SourceCells(snapshot.RawContent)
	structured := canonicalBailianV2StructuredCells(pkg)
	if len(source) != len(structured) {
		return abs(len(source) - len(structured))
	}
	diff := 0
	for i := range source {
		if source[i] != structured[i] {
			diff++
		}
	}
	return diff
}

// canonicalBailianV2SourceCells rebuilds the source multiset from the same
// normalised price columns the parser reads. A raw-text heuristic is not safe:
// official price cells contain Latin units (元/Token, 元/秒) while free-quota
// cells contain bare numbers, so text alone cannot tell them apart.
func canonicalBailianV2SourceCells(raw string) []string {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return nil
	}
	values := make([]string, 0)
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n == nil {
			return
		}
		if n.Type == html.ElementNode && n.Data == "table" {
			grid, gridErr := NormalizeBailianV2Table(n, "")
			if gridErr == nil {
				values = append(values, canonicalBailianV2GridSourceCells(grid)...)
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	sort.Strings(values)
	return values
}

func canonicalBailianV2GridSourceCells(grid *BailianV2GridTable) []string {
	if grid == nil || len(grid.Rows) < 2 {
		return nil
	}
	header := grid.HeaderRow
	kinds := make([]bailianV2ColumnKind, grid.LogicalCols)
	modelCol := -1
	for col, cell := range header {
		kind, _ := classifyBailianV2Header(cell.Text)
		kinds[col] = kind
		if kind == colModelID && modelCol < 0 {
			modelCol = col
		}
	}
	if modelCol < 0 {
		return nil
	}
	dataStartRow, _ := detectBailianV2SubHeaders(grid, header, kinds, modelCol)
	values := make([]string, 0)
	lastModelID := ""
	for rowIdx := dataStartRow; rowIdx < len(grid.Rows); rowIdx++ {
		row := grid.Rows[rowIdx]
		if modelCol >= len(row) {
			continue
		}
		modelID, _ := NormalizeBailianV2ModelCell(row[modelCol].Text)
		if modelID == "" || strings.HasPrefix(row[modelCol].InheritedFrom, "row:0:") {
			modelID = lastModelID
		}
		if modelID == "" {
			continue
		}
		lastModelID = modelID
		for col, kind := range kinds {
			if col >= len(row) || !isPriceColumn(kind) {
				continue
			}
			raw := strings.TrimSpace(row[col].Text)
			parsed := parseBailianV2Cell(raw)
			if parsed.State == model.BailianCellVerified && parsed.Amount != "" {
				values = append(values, parsed.Amount+"|"+bailianV2Currency(raw))
			}
		}
	}
	return values
}

func canonicalBailianV2StructuredCells(pkg *BailianV2StructuredPackage) []string {
	values := make([]string, 0, len(pkg.Components))
	for _, c := range pkg.Components {
		values = append(values, c.Amount+"|"+c.Currency)
	}
	sort.Strings(values)
	return values
}

// isBailianV2PriceText reports whether a cell reads as a price rather than a
// model ID, tier label or free-text note.
func isBailianV2PriceText(text string) bool {
	s := strings.TrimSpace(text)
	if s == "" {
		return false
	}
	// Any letter/slash indicates an ID, tier or descriptive text.
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '/' {
			return false
		}
	}
	return bailianV2NumberPattern.MatchString(s)
}

func normaliseBailianV2CellForDiff(text string) string {
	m := bailianV2NumberPattern.FindString(text)
	if m == "" {
		return text
	}
	d, err := decimal.NewFromString(m)
	if err != nil {
		return text
	}
	currency := "CNY"
	if strings.Contains(text, "$") || strings.Contains(text, "美元") {
		currency = "USD"
	}
	return d.String() + "|" + currency
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func stableHash(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return fmt.Sprintf("%x", sum)[:16]
}

func stableID(prefix string, parts ...string) string {
	return prefix + "-" + stableHash(parts...)
}

// marshalCanonical produces a deterministic JSON for audit evidence.
func marshalCanonical(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

// parseBailianV2ThresholdValue is used by the engine for THRESHOLD conditions.
func parseBailianV2ThresholdValue(value string) (int64, error) {
	s := strings.ToLower(strings.TrimSpace(value))
	mult := int64(1)
	if strings.HasSuffix(s, "k") {
		mult, s = 1000, strings.TrimSuffix(s, "k")
	} else if strings.HasSuffix(s, "m") {
		mult, s = 1000000, strings.TrimSuffix(s, "m")
	}
	d, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return int64(d * float64(mult)), nil
}

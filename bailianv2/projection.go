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
	"strings"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/model"
)

// BailianV2DisplayCell is one projected cell in the card matrix (design §8.1).
// DisplayText is derived directly from the mirrored component; no new price is
// computed here. CellState drives the five-state rendering (design §8.2).
type BailianV2DisplayCell struct {
	EntryID     string
	ItemKey     string
	CellState   string
	DisplayText string
	Amount      string
	Currency    string
	Unit        string
	DisplayNote string
	Reference   string
}

// BailianV2DisplayRow is one row of the card matrix. Rows are the variable
// dimensions of the path; columns are charge items.
type BailianV2DisplayRow struct {
	SpecID     string
	ModelID    string
	Region     string
	Scope      string
	Dimensions map[string]string
	Cells      []BailianV2DisplayCell
}

// BailianV2DisplayMatrix is the full projection of a spec set.
type BailianV2DisplayMatrix struct {
	Rows       []BailianV2DisplayRow
	SnapshotID string
	FetchedAt  int64
}

// ProjectDisplayMatrix builds the card matrix from L1 specs and components.
// It never derives a price from a rule or a percentage.
func ProjectDisplayMatrix(specs []model.BailianPriceSpec, entries []model.BailianPriceEntry, components []model.BailianPriceComponent) *BailianV2DisplayMatrix {
	compByEntry := make(map[string][]model.BailianPriceComponent)
	for _, c := range components {
		compByEntry[c.EntryID] = append(compByEntry[c.EntryID], c)
	}
	specByID := make(map[string]model.BailianPriceSpec)
	for _, s := range specs {
		specByID[s.SpecID] = s
	}
	matrix := &BailianV2DisplayMatrix{Rows: make([]BailianV2DisplayRow, 0)}
	for _, en := range entries {
		spec := specByID[en.SpecID]
		row := BailianV2DisplayRow{
			SpecID: en.SpecID, ModelID: spec.ModelID,
			Region: en.PathRegion, Scope: en.PathScope,
			Dimensions: map[string]string{
				"mode": en.PathMode, "tier": en.PathTier,
				"output_spec": en.PathOutputSpec, "time_window": en.PathWindow,
				"translation_type": en.PathTranslation, "output_modality": en.PathOutputMod,
				"charge_type": en.PathChargeType, "input_asset_type": en.PathAssetType,
				"cache_mode": en.PathCache, "prompt_extend": en.PathPromptExt,
			},
			Cells: make([]BailianV2DisplayCell, 0),
		}
		comps := compByEntry[en.EntryID]
		switch en.CellState {
		case model.BailianCellNotAvailable:
			row.Cells = append(row.Cells, BailianV2DisplayCell{
				EntryID: en.EntryID, CellState: en.CellState,
				DisplayText: "-", DisplayNote: "官方未提供",
			})
		case model.BailianCellFree:
			row.Cells = append(row.Cells, BailianV2DisplayCell{
				EntryID: en.EntryID, CellState: en.CellState, DisplayText: "免费",
				DisplayNote: en.DisplayNote,
			})
		case model.BailianCellNotCharged:
			row.Cells = append(row.Cells, BailianV2DisplayCell{
				EntryID: en.EntryID, CellState: en.CellState, DisplayText: "不计费",
				DisplayNote: en.DisplayNote,
			})
		case model.BailianCellReference:
			row.Cells = append(row.Cells, BailianV2DisplayCell{
				EntryID: en.EntryID, CellState: en.CellState,
				DisplayText: en.CellReference, Reference: en.CellReference,
			})
		default:
			for _, c := range comps {
				amount, err := decimal.NewFromString(c.Amount)
				text := c.Amount
				if err == nil {
					text = amount.String()
				}
				row.Cells = append(row.Cells, BailianV2DisplayCell{
					EntryID: en.EntryID, ItemKey: c.ItemKey, CellState: en.CellState,
					DisplayText: text, Amount: c.Amount, Currency: c.Currency,
					Unit: c.Unit, DisplayNote: en.DisplayNote,
				})
			}
		}
		matrix.Rows = append(matrix.Rows, row)
	}
	return matrix
}

// DisplayNoteIsOfficialDiscount reports whether a note is a display-only
// discount annotation. It must never enter a price calculation.
func DisplayNoteIsOfficialDiscount(note string) bool {
	return strings.Contains(note, "折") && strings.Contains(note, "限时")
}

// ---- L4 optional Uter strategy layer (design §9) ----

// BailianV2OverrideView is a separate-line Uter price. Unset overrides are
// deliberately NOT returned: they display empty, never the mirror price.
type BailianV2OverrideView struct {
	EntryID     string
	DisplayText string
	Mode        string
}

// ProjectOverrides renders L4 overrides on their own line. It reads only the
// override table and never falls back to L1 mirror prices.
func ProjectOverrides(overrides []model.BailianUterPriceOverride) []BailianV2OverrideView {
	out := make([]BailianV2OverrideView, 0, len(overrides))
	for _, o := range overrides {
		if strings.TrimSpace(o.Value) == "" {
			continue
		}
		prefix := "¥"
		if o.Currency == "USD" {
			prefix = "$"
		}
		text := prefix + o.Value
		if o.Mode == "MULTIPLIER" {
			text = o.Value + "×"
		}
		out = append(out, BailianV2OverrideView{EntryID: o.EntryID, DisplayText: text, Mode: o.Mode})
	}
	return out
}

// ---- L0b billing fact source gate (design §15.2 O1, §15.4 #6) ----

// ValidateBailianV2CredentialRef is the SINGLE validation source for a billing
// fact-source reference, shared by the status gate and the operator write path.
// It never reads a secret value: only a UPPER_SNAKE_CASE configuration key is
// accepted, and empty/masked/placeholder/value-shaped inputs are fail-closed.
func ValidateBailianV2CredentialRef(ref string) (bool, string) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return false, "L0b credential reference is empty"
	}
	placeholders := []string{"***", "xxxx", "changeme", "placeholder", "your_", "todo"}
	lower := strings.ToLower(trimmed)
	for _, p := range placeholders {
		if strings.Contains(lower, p) {
			return false, "L0b credential reference is a placeholder"
		}
	}
	// A real secret value must never be passed here: references are option keys
	// or environment variable names, which are UPPER_SNAKE_CASE identifiers.
	if !isConfigRef(trimmed) {
		return false, "L0b value is not a configuration reference"
	}
	return true, "configured"
}

// BailianV2BillingSourceGate validates an operator-configured source WITHOUT
// ever reading a secret value. It only checks the configuration reference and
// the enabled switch, both delegated to the shared validator above.
func BailianV2BillingSourceGate(ref string, enabled bool) (bool, string) {
	if !enabled {
		return false, "L0b disabled"
	}
	return ValidateBailianV2CredentialRef(ref)
}

func isConfigRef(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if (r >= 'A' && r <= 'Z') || r == '_' || (i > 0 && r >= '0' && r <= '9') {
			continue
		}
		return false
	}
	return true
}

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
	"testing"

	"github.com/uter-ai/uter/model"
)

func TestProjectDisplayMatrixFiveStates(t *testing.T) {
	specs := []model.BailianPriceSpec{{SpecID: "s1", ModelID: "m1"}}
	states := []struct {
		state     model.BailianPriceSpec
		cellState string
		want      string
	}{
		{model.BailianPriceSpec{}, model.BailianCellNotAvailable, "-"},
		{model.BailianPriceSpec{}, model.BailianCellFree, "免费"},
		{model.BailianPriceSpec{}, model.BailianCellNotCharged, "不计费"},
		{model.BailianPriceSpec{}, model.BailianCellReference, "见上方表格"},
	}
	entries := make([]model.BailianPriceEntry, 0)
	for i, tc := range states {
		entries = append(entries, model.BailianPriceEntry{
			EntryID: "e" + string(rune('A'+i)), SpecID: "s1",
			PathRegion: "cn-beijing", PathScope: "中国内地",
			PathMode: na, PathTier: na, PathModality: na, PathOutputMod: na,
			PathOutputSpec: na, PathTranslation: na, PathChargeType: na,
			PathAssetType: na, PathWindow: na, PathCall: na, PathCache: "none", PathPromptExt: na,
			CellState: tc.cellState, CellReference: func() string {
				if tc.cellState == model.BailianCellReference {
					return "见上方表格"
				}
				return ""
			}(),
		})
	}
	matrix := ProjectDisplayMatrix(specs, entries, nil)
	if len(matrix.Rows) != len(states) {
		t.Fatalf("expected %d rows, got %d", len(states), len(matrix.Rows))
	}
	for i, tc := range states {
		if len(matrix.Rows[i].Cells) != 1 {
			t.Fatalf("row %d should have one cell", i)
		}
		got := matrix.Rows[i].Cells[0].DisplayText
		if got != tc.want {
			t.Fatalf("state %s: want display %q got %q", tc.cellState, tc.want, got)
		}
	}
}

func TestProjectDisplayMatrixVerifiedUsesComponentAmount(t *testing.T) {
	specs := []model.BailianPriceSpec{{SpecID: "s1", ModelID: "m1"}}
	entries := []model.BailianPriceEntry{{
		EntryID: "e1", SpecID: "s1", PathRegion: "cn-beijing", PathScope: "中国内地",
		CellState: model.BailianCellVerified, BillingUnit: model.BailianUnitTokenPerMillion,
	}}
	comps := []model.BailianPriceComponent{{
		ComponentID: "c1", EntryID: "e1", ItemKey: model.BailianItemInput,
		Amount: "2.5", Currency: "CNY", Unit: "TOKEN",
	}}
	matrix := ProjectDisplayMatrix(specs, entries, comps)
	cell := matrix.Rows[0].Cells[0]
	if cell.DisplayText != "2.5" || cell.Amount != "2.5" || cell.Currency != "CNY" {
		t.Fatalf("verified cell must mirror component amount: %+v", cell)
	}
}

func TestDisplayNoteDiscountIsDisplayOnly(t *testing.T) {
	if !DisplayNoteIsOfficialDiscount("原价6元（限时8折）") {
		t.Fatal("limited-time discount note should be detected as display-only")
	}
	if DisplayNoteIsOfficialDiscount("限时免费") {
		t.Fatal("limited-time free is not a discount ratio note")
	}
}

func TestProjectOverridesSeparateFromMirror(t *testing.T) {
	overrides := []model.BailianUterPriceOverride{
		{EntryID: "e1", Mode: "ABSOLUTE", Value: "1.5", Currency: "CNY"},
		{EntryID: "e2", Mode: "MULTIPLIER", Value: "0.8"},
		{EntryID: "e3", Mode: "ABSOLUTE", Value: ""}, // unset: no override
	}
	views := ProjectOverrides(overrides)
	if len(views) != 2 {
		t.Fatalf("unset override must not appear, expected 2 got %d", len(views))
	}
	if views[0].DisplayText != "¥1.5" {
		t.Fatalf("absolute override display: got %q", views[0].DisplayText)
	}
	if views[1].DisplayText != "0.8×" {
		t.Fatalf("multiplier override display: got %q", views[1].DisplayText)
	}
}

func TestL0bBillingSourceGateFailClosed(t *testing.T) {
	cases := []struct {
		ref     string
		enabled bool
		want    bool
	}{
		{"", true, false},
		{"***", true, false},
		{"changeme", true, false},
		{"YOUR_API_KEY", true, false},
		{"sk-abc123secret", true, false}, // a raw secret must be rejected
		{"BAILIAN_BILLING_OPTION_KEY", true, true},
		{"", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.ref, func(t *testing.T) {
			ok, _ := BailianV2BillingSourceGate(tc.ref, tc.enabled)
			if ok != tc.want {
				t.Fatalf("ref %q enabled=%v: want %v got %v", tc.ref, tc.enabled, tc.want, ok)
			}
		})
	}
}

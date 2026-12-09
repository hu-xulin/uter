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
package model

import (
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newBailianV2TestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := EnsureBailianV2Tables(db); err != nil {
		t.Fatalf("AutoMigrate bailian v2 tables: %v", err)
	}
	return db
}

func TestBailianV2AutoMigrateAllTables(t *testing.T) {
	db := newBailianV2TestDB(t)
	tables := []string{
		"bailian_snapshot", "bailian_price_spec", "bailian_price_entry",
		"bailian_price_component", "bailian_free_quota", "bailian_rule_set",
		"bailian_raw_cell", "bailian_uter_price_override", "bailian_billing_source",
	}
	for _, name := range tables {
		if !db.Migrator().HasTable(name) {
			t.Errorf("table %s was not created", name)
		}
	}
}

func TestBailianDimensionPathKeyAndValidation(t *testing.T) {
	p := BailianDimensionPath{
		Region: "cn-beijing", DeploymentScope: "中国内地", Mode: "thinking",
		Tier: "128K<Token≤256K", InputModality: "text", OutputModality: "text",
		OutputSpec: BailianDimensionNotApplicable, TranslationType: BailianDimensionNotApplicable,
		ChargeType: BailianDimensionNotApplicable, InputAssetType: BailianDimensionNotApplicable,
		TimeWindow: BailianDimensionNotApplicable, CallMode: BailianDimensionNotApplicable,
		CacheMode: "none", PromptExtend: BailianDimensionNotApplicable,
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("valid path rejected: %v", err)
	}
	if len(p.Segments()) != 14 {
		t.Fatalf("expected 14 segments, got %d", len(p.Segments()))
	}
	key := p.DimensionKey()
	if strings.Count(key, "|") != 13 {
		t.Fatalf("dimension key should have 13 separators: %s", key)
	}
	p.PromptExtend = ""
	if err := p.Validate(); err == nil {
		t.Fatal("empty segment must be rejected")
	}
}

// validBailianFixture returns a minimal batch satisfying all eight invariants.
func validBailianFixture() ([]BailianPriceSpec, []BailianPriceEntry, []BailianPriceComponent, []BailianFreeQuota, []BailianRuleSet) {
	specs := []BailianPriceSpec{{SpecID: "s1", ModelID: "qwen3.7-plus", Region: "cn-beijing", DeploymentScope: "中国内地"}}
	entries := []BailianPriceEntry{{
		EntryID: "e1", SpecID: "s1", DimensionKey: "k1", BillingUnit: BailianUnitCredit,
		CellState: BailianCellVerified, CreditRate: "0.025", Rounding: "ROUND_UP",
	}}
	comps := []BailianPriceComponent{{ComponentID: "c1", EntryID: "e1", ItemKey: BailianItemInput, Amount: "2.0", Currency: "CNY", Unit: "TOKEN"}}
	return specs, entries, comps, nil, nil
}

func TestBailianSnapshotInvariantsAcceptValidBatch(t *testing.T) {
	s, e, c, q, r := validBailianFixture()
	if err := ValidateBailianSnapshot(s, e, c, q, r); err != nil {
		t.Fatalf("valid batch rejected: %v", err)
	}
}

func TestBailianSnapshotInvariantsRejectViolations(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*[]BailianPriceSpec, *[]BailianPriceEntry, *[]BailianPriceComponent, *[]BailianRuleSet)
		want   string
	}{
		{
			name: "NOT_AVAILABLE with components",
			mutate: func(s *[]BailianPriceSpec, e *[]BailianPriceEntry, c *[]BailianPriceComponent, r *[]BailianRuleSet) {
				(*e)[0].CellState = BailianCellNotAvailable
			},
			want: "NOT_AVAILABLE but has components",
		},
		{
			name: "VERIFIED without components",
			mutate: func(s *[]BailianPriceSpec, e *[]BailianPriceEntry, c *[]BailianPriceComponent, r *[]BailianRuleSet) {
				*c = nil
			},
			want: "VERIFIED but has no components",
		},
		{
			name: "REFERENCE without target",
			mutate: func(s *[]BailianPriceSpec, e *[]BailianPriceEntry, c *[]BailianPriceComponent, r *[]BailianRuleSet) {
				(*e)[0].CellState = BailianCellReference
			},
			want: "REFERENCE without cell_reference",
		},
		{
			name: "alias cycle",
			mutate: func(s *[]BailianPriceSpec, e *[]BailianPriceEntry, c *[]BailianPriceComponent, r *[]BailianRuleSet) {
				*s = append(*s, BailianPriceSpec{SpecID: "s2", ModelID: "m2", AliasOf: "s1"})
				(*s)[0].AliasOf = "s2"
			},
			want: "alias cycle",
		},
		{
			name: "BATCH_HALF with cache rule",
			mutate: func(s *[]BailianPriceSpec, e *[]BailianPriceEntry, c *[]BailianPriceComponent, r *[]BailianRuleSet) {
				*r = append(*r,
					BailianRuleSet{RuleID: "r1", SpecID: "s1", RuleName: "BATCH_HALF"},
					BailianRuleSet{RuleID: "r2", SpecID: "s1", RuleName: "CACHE_EXPLICIT_HIT"},
				)
			},
			want: "BATCH_HALF and a cache rule",
		},
		{
			name: "CREDIT without rate",
			mutate: func(s *[]BailianPriceSpec, e *[]BailianPriceEntry, c *[]BailianPriceComponent, r *[]BailianRuleSet) {
				(*e)[0].CreditRate = ""
			},
			want: "is CREDIT without rate/rounding",
		},
		{
			name: "unstructured free tier params",
			mutate: func(s *[]BailianPriceSpec, e *[]BailianPriceEntry, c *[]BailianPriceComponent, r *[]BailianRuleSet) {
				*r = append(*r, BailianRuleSet{RuleID: "r3", SpecID: "s1", RuleName: "FREE_TIER", RuleParams: "5"})
			},
			want: "has unstructured params",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, e, c, q, r := validBailianFixture()
			tc.mutate(&s, &e, &c, &r)
			err := ValidateBailianSnapshot(s, e, c, q, r)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestBailianSnapshotInvariantsRejectOverlappingThresholds(t *testing.T) {
	s, e, c, q, r := validBailianFixture()
	c = append(c,
		BailianPriceComponent{ComponentID: "c1", EntryID: "e1", ItemKey: BailianItemInput, Amount: "2.1", CondKind: "THRESHOLD", CondField: "input_tokens", CondOp: "le", CondValue: "512k"},
		BailianPriceComponent{ComponentID: "c2", EntryID: "e1", ItemKey: BailianItemInput, Amount: "4.2", CondKind: "THRESHOLD", CondField: "input_tokens", CondOp: "gt", CondValue: "256k"},
	)
	err := ValidateBailianSnapshot(s, e, c, q, r)
	if err == nil || !strings.Contains(err.Error(), "overlapping threshold") {
		t.Fatalf("expected overlapping threshold error, got %v", err)
	}
}

func TestBailianL4OverrideNeverWritesL1(t *testing.T) {
	db := newBailianV2TestDB(t)
	if err := db.Create(&BailianUterPriceOverride{OverrideID: "o1", EntryID: "e1", Mode: "ABSOLUTE", Value: "1.5"}).Error; err != nil {
		t.Fatalf("create override: %v", err)
	}
	var specs int64
	if err := db.Model(&BailianPriceSpec{}).Count(&specs).Error; err != nil {
		t.Fatalf("count specs: %v", err)
	}
	if specs != 0 {
		t.Fatalf("L4 override must not create L1 spec rows, got %d", specs)
	}
}

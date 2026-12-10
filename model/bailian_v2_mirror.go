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
	"gorm.io/gorm"
)

// This file implements the L1 mirror layer of the "优特-Bailian 价格镜像体系
// V2" design (docs-dev/channel/BAILIAN-PRICING-MATRIX-SYSTEM.md v2.4).
// It mirrors Alibaba Model Studio's published price tables cell-for-cell.
// It deliberately contains NO conversion factor: no cost ratio, FX rate,
// group multiplier or Uter sale multiplier. L4 overrides live in a separate
// table and never write back into these structures.

// ---- Enumerations (closed dictionaries; see design §3-§5) ----

// CellState distinguishes a verified numeric cell from the other four
// published states. FREE and NOT_CHARGED are usable at amount zero;
// NOT_AVAILABLE is fail-closed and must never be rendered as 0.
const (
	BailianCellVerified     = "VERIFIED"
	BailianCellFree         = "FREE"
	BailianCellNotCharged   = "NOT_CHARGED"
	BailianCellNotAvailable = "NOT_AVAILABLE"
	BailianCellReference    = "REFERENCE"
)

var validBailianCellStates = map[string]struct{}{
	BailianCellVerified:     {},
	BailianCellFree:         {},
	BailianCellNotCharged:   {},
	BailianCellNotAvailable: {},
	BailianCellReference:    {},
}

func IsValidBailianCellState(s string) bool {
	_, ok := validBailianCellStates[s]
	return ok
}

// Billing units (11 classes, design §5). A unit is stored on the entry, not
// on the spec: Qwen-MT-Uni has four units under one model.
const (
	BailianUnitTokenPerMillion         = "TOKEN_PER_MILLION"
	BailianUnitCacheTokenPerMillion    = "CACHE_TOKEN_PER_MILLION"
	BailianUnitAudioTokenPerMillion    = "AUDIO_TOKEN_PER_MILLION"
	BailianUnitCharacterPerTenThousand = "CHARACTER_PER_TEN_THOUSAND"
	BailianUnitImagePerPic             = "IMAGE_PER_PIC"
	BailianUnitVideoPerSecond          = "VIDEO_PER_SECOND"
	BailianUnitCredit                  = "CREDIT"
	BailianUnitSecond                  = "SECOND"
	BailianUnitInvocation              = "INVOCATION"
	BailianUnitPerPage                 = "PER_PAGE"
	BailianUnitPerMinute               = "PER_MINUTE"
	BailianUnitCreditRate              = "CREDIT_RATE"
)

// Charge item keys (design §3.4).
const (
	BailianItemInput              = "input"
	BailianItemOutput             = "output"
	BailianItemCacheCreationInput = "cache_creation_input"
	BailianItemCacheHitInput      = "cache_hit_input"
	BailianItemImageInput         = "image_input"
	BailianItemImageOutput        = "image_output"
	BailianItemVideoInput         = "video_input"
	BailianItemVideoOutput        = "video_output"
	BailianItemCreditInput        = "credit_input"
	BailianItemCreditOutput       = "credit_output"
	BailianItemAudioOutputSecond  = "audio_output_second"
	BailianItemInvocation         = "invocation"
	BailianItemOutputText         = "output_text"
	BailianItemOutputAudio        = "output_audio"
	BailianItemPage               = "page"
	BailianItemMinute             = "minute"
	BailianItemCreditRate         = "credit_rate"
)

// Dimension sentinel for axes that do not apply to a given row (design §6.3).
// A path segment is never empty; it is an explicit sentinel instead.
const BailianDimensionNotApplicable = "not_applicable"

// ---- Core tables (design §7.1) ----

// BailianPriceSpec is one "region subtable + model + unit" block from the
// official pricing page. AliasOf is resolved BEFORE spec lookup (design §6.1).
//
// The primary key is (SnapshotID, SpecID), not SpecID alone: SpecID is a
// content-derived stable hash, so a new upstream version reuses the same
// SpecID. A single-column key made every version bump fail with
// "UNIQUE constraint failed: bailian_price_spec.spec_id" and kept prices
// frozen at the first published version. Scoping the key by snapshot keeps
// history (design §10.3) and lets a new version insert its own rows.
type BailianPriceSpec struct {
	SnapshotID      string `gorm:"primaryKey;size:64"`
	SpecID          string `gorm:"primaryKey;size:64"`
	ModelID         string `gorm:"size:128;index:idx_bailian_spec_model;not null"`
	AliasOf         string `gorm:"size:128"`
	Region          string `gorm:"size:32;not null"`
	DeploymentScope string `gorm:"size:64;not null"`
	Category        string `gorm:"size:128"`
	SourceURL       string `gorm:"size:512"`
	FetchedAt       int64
	Fingerprint     string `gorm:"size:64;index:idx_bailian_spec_fp"`
	UnitSet         string `gorm:"size:512"` // JSON array of billing units
}

func (BailianPriceSpec) TableName() string { return "bailian_price_spec" }

// BailianPriceEntry is a sparse row: only dimension combinations that really
// exist in the official table are present. The 14 path columns form the
// DimensionKey (design §3.2, §6.3).
//
// DimensionKey is unique ONLY within a SpecID, not globally: two different
// specs (e.g. two models sharing the same 14-dimension path, or the same model
// in two regions) legitimately produce identical DimensionKeys. The uniqueness
// contract is therefore the composite (SpecID, DimensionKey). A global unique
// index on DimensionKey alone made the first publish fail with
// "UNIQUE constraint failed: bailian_price_entry.dimension_key" and rolled the
// whole snapshot back, leaving bailian_snapshot empty forever.
// DimensionKey is NOT unique: two different specs (e.g. two models sharing the
// same 14-dimension path, or the same model in two regions) legitimately
// produce identical keys, the same spec may hold several rows with the same
// visible path (footnote sub-rows, distinguished by row index), and the same
// row repeats once per published snapshot. Row identity is the primary key
// (SnapshotID, EntryID); this index only accelerates path lookups.
type BailianPriceEntry struct {
	SnapshotID      string `gorm:"primaryKey;size:64"`
	EntryID         string `gorm:"primaryKey;size:64"`
	SpecID          string `gorm:"size:64;index:idx_bailian_entry_spec;index:idx_bailian_entry_dim,priority:1;not null"`
	DimensionKey    string `gorm:"size:160;index:idx_bailian_entry_dim,priority:2;not null"`
	PathRegion      string `gorm:"size:32;not null"`
	PathScope       string `gorm:"size:64;not null"`
	PathMode        string `gorm:"size:32;not null"`
	PathTier        string `gorm:"size:64;not null"`
	PathModality    string `gorm:"size:64;not null"`
	PathOutputMod   string `gorm:"size:32;not null"`
	PathOutputSpec  string `gorm:"size:64;not null"`
	PathTranslation string `gorm:"size:64;not null"`
	PathChargeType  string `gorm:"size:32;not null"`
	PathAssetType   string `gorm:"size:64;not null"`
	PathWindow      string `gorm:"size:16;not null"`
	PathCall        string `gorm:"size:16;not null"`
	PathCache       string `gorm:"size:32;not null"`
	PathPromptExt   string `gorm:"size:16;not null"`
	BillingUnit     string `gorm:"size:32;not null"`
	// CreditRate/rounding are per-entry. No code default is allowed (§7.3 #5).
	CreditRate    string `gorm:"size:40"` // decimal string, empty = not applicable
	Rounding      string `gorm:"size:16"`
	DurationRule  string `gorm:"size:256"`
	CellState     string `gorm:"size:24;not null"`
	CellReference string `gorm:"size:128"`
	DisplayNote   string `gorm:"size:256"`
	RawCellID     string `gorm:"size:64;index:idx_bailian_entry_raw"`
}

func (BailianPriceEntry) TableName() string { return "bailian_price_entry" }

// BailianPriceComponent is one priced component inside a cell. A cell may hold
// more than one component (e.g. Kimi: standard input 13 + cache hit 1.3), and
// each component may carry a THRESHOLD/ENUM/TOGGLE condition (design §3.3).
type BailianPriceComponent struct {
	SnapshotID    string `gorm:"primaryKey;size:64"`
	ComponentID   string `gorm:"primaryKey;size:64"`
	EntryID       string `gorm:"size:64;index:idx_bailian_comp_entry;not null"`
	ItemKey       string `gorm:"size:48;not null"`
	Amount        string `gorm:"size:40;not null"` // decimal string; empty only for FREE/NOT_CHARGED
	Currency      string `gorm:"size:8;not null;default:CNY"`
	Unit          string `gorm:"size:48;not null"`
	CondKind      string `gorm:"size:16"` // THRESHOLD / ENUM / TOGGLE / empty
	CondField     string `gorm:"size:48"`
	CondOp        string `gorm:"size:8"` // le / gt / eq
	CondValue     string `gorm:"size:64"`
	BillingTiming string `gorm:"size:64"` // immediate / first_use_of_cloned_voice / ...
}

func (BailianPriceComponent) TableName() string { return "bailian_price_component" }

// BailianFreeQuota is the structured FREE_QUOTA rule (design §3.5, §7.2).
type BailianFreeQuota struct {
	SnapshotID    string `gorm:"primaryKey;size:64"`
	QuotaID       string `gorm:"primaryKey;size:64"`
	SpecID        string `gorm:"size:64;index:idx_bailian_quota_spec;not null"`
	Quantity      string `gorm:"size:40;not null"`
	Unit          string `gorm:"size:32;not null"` // Token/秒/字符/张/个/分钟
	Scope         string `gorm:"size:64"`          // per_account/per_model/per_channel
	ResetCycle    string `gorm:"size:32"`          // monthly/one_time
	ValidityDays  int
	GrantSchedule string `gorm:"size:128"`
	EffectiveFrom string `gorm:"size:128"`
	SharedIO      bool
}

func (BailianFreeQuota) TableName() string { return "bailian_free_quota" }

// BailianRuleSet records which selection behaviors apply to a spec. Rules are
// behaviors, not scalar coefficients (design §3.5).
type BailianRuleSet struct {
	SnapshotID string `gorm:"primaryKey;size:64"`
	RuleID     string `gorm:"primaryKey;size:64"`
	SpecID     string `gorm:"size:64;index:idx_bailian_rule_spec;not null"`
	RuleName   string `gorm:"size:64;not null"`
	RuleParams string `gorm:"size:1024"` // structured JSON, never code defaults
}

func (BailianRuleSet) TableName() string { return "bailian_rule_set" }

// BailianRawCell preserves the original published cell for traceability.
type BailianRawCell struct {
	SnapshotID      string `gorm:"primaryKey;size:64"`
	RawCellID       string `gorm:"primaryKey;size:64"`
	SectionHeading  string `gorm:"size:256"`
	TableHeading    string `gorm:"size:512"`
	LogicalCol      int
	PhysicalTdIndex int
	InheritedFrom   string `gorm:"size:64"` // empty = original, else source row/col
	RawText         string `gorm:"type:text"`
}

func (BailianRawCell) TableName() string { return "bailian_raw_cell" }

// BailianSnapshot is one immutable collection batch with all four fingerprints
// (design §15.4 #1). Content is stored verbatim for roundtrip verification.
type BailianSnapshot struct {
	SnapshotID       string `gorm:"primaryKey;size:64"`
	SourceURL        string `gorm:"size:512;not null"`
	Version          string `gorm:"size:128"`
	LastModified     string `gorm:"size:128"`
	ContentSHA256    string `gorm:"size:64;index:idx_bailian_snapshot_sha"`
	ETag             string `gorm:"size:128"`
	HTTPLastModified string `gorm:"size:128"`
	RawContent       string `gorm:"type:text"`
	FetchedAt        int64  `gorm:"index"`
	ParseVersion     string `gorm:"size:32"`
	RoundtripDiff    int    // 0 = publishable
	// StructuredSHA256 hashes only the price-bearing fields of the parsed
	// package. The official page embeds per-request dynamic content, so
	// ContentSHA256 changes on every fetch even when every price is identical;
	// without this signal the scheduler would publish a new snapshot every
	// cycle and grow the mirror tables without bound.
	StructuredSHA256 string `gorm:"size:64;index:idx_bailian_snapshot_structured"`
	Published        bool
	PublishError     string `gorm:"size:512"`
	CreatedAt        int64
}

func (BailianSnapshot) TableName() string { return "bailian_snapshot" }

// ---- L4 optional Uter strategy layer (design §9) ----

// BailianUterPriceOverride is an ADD-ONLY override. Unset entries have no Uter
// price and display empty; they never fall back to the mirror price. Overrides
// are rendered on a separate line and never modify L1 tables.
type BailianUterPriceOverride struct {
	OverrideID string `gorm:"primaryKey;size:64"`
	EntryID    string `gorm:"size:64;uniqueIndex:idx_bailian_override_entry;not null"`
	Mode       string `gorm:"size:16;not null"` // ABSOLUTE or MULTIPLIER
	Value      string `gorm:"size:40;not null"` // decimal string
	Currency   string `gorm:"size:8"`
	Note       string `gorm:"size:256"`
	UpdatedAt  int64
	UpdatedBy  string `gorm:"size:64"`
}

func (BailianUterPriceOverride) TableName() string { return "bailian_uter_price_override" }

// ---- L0b billing fact source (design §15.2 O1) ----

// BailianBillingSource holds ONLY a reference to operator-managed credentials.
// It never stores a key, token or password. The actual credential must be
// configured by the operator in system settings; empty/masked/placeholder
// references are fail-closed. No code path generates a key.
type BailianBillingSource struct {
	SourceID      string `gorm:"primaryKey;size:64"`
	ChannelID     int    `gorm:"index:idx_bailian_bill_source_channel"`
	CredentialRef string `gorm:"size:256"` // e.g. option key name, never a secret value
	Enabled       bool
	Status        string `gorm:"size:32"` // DISABLED / CONFIGURED / UNAVAILABLE
	LastCheckedAt int64
	Note          string `gorm:"size:512"`
	UpdatedAt     int64
}

func (BailianBillingSource) TableName() string { return "bailian_billing_source" }

// EnsureBailianV2Tables creates all V2 mirror tables. Kept separate from the
// startup AutoMigrate list so tests can build an isolated schema.
func EnsureBailianV2Tables(db *gorm.DB) error {
	return db.AutoMigrate(
		&BailianSnapshot{},
		&BailianPriceSpec{},
		&BailianPriceEntry{},
		&BailianPriceComponent{},
		&BailianFreeQuota{},
		&BailianRuleSet{},
		&BailianRawCell{},
		&BailianUterPriceOverride{},
		&BailianBillingSource{},
	)
}

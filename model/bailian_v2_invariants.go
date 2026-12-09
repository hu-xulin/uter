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
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

// BailianDimensionPath is the 14-segment coordinate from design §3.2. Every
// segment must have a value; inapplicable axes use BailianDimensionNotApplicable.
type BailianDimensionPath struct {
	Region          string
	DeploymentScope string
	Mode            string
	Tier            string
	InputModality   string
	OutputModality  string
	OutputSpec      string
	TranslationType string
	ChargeType      string
	InputAssetType  string
	TimeWindow      string
	CallMode        string
	CacheMode       string
	PromptExtend    string
}

// Segments returns the 14 path values in fixed order.
func (p BailianDimensionPath) Segments() []string {
	return []string{
		p.Region, p.DeploymentScope, p.Mode, p.Tier,
		p.InputModality, p.OutputModality, p.OutputSpec, p.TranslationType,
		p.ChargeType, p.InputAssetType, p.TimeWindow, p.CallMode,
		p.CacheMode, p.PromptExtend,
	}
}

// Validate rejects a path with an empty segment (design §6.3: all 14 must be
// present) or a value that contains the separator used in DimensionKey.
func (p BailianDimensionPath) Validate() error {
	for i, seg := range p.Segments() {
		if seg == "" {
			return fmt.Errorf("bailian dimension segment %d is empty", i)
		}
		if strings.Contains(seg, "|") {
			return fmt.Errorf("bailian dimension segment %d contains separator", i)
		}
	}
	return nil
}

// DimensionKey is the canonical hash key of a path. It is stable across runs
// and is the unique key within a spec.
func (p BailianDimensionPath) DimensionKey() string {
	return strings.Join(p.Segments(), "|")
}

// ValidateBailianSnapshot enforces the eight invariants from design §7.3.
// It works on in-memory rows so the collection pipeline can reject a bad batch
// before any database write.
func ValidateBailianSnapshot(
	specs []BailianPriceSpec,
	entries []BailianPriceEntry,
	components []BailianPriceComponent,
	quotas []BailianFreeQuota,
	rules []BailianRuleSet,
) error {
	specByID := make(map[string]BailianPriceSpec, len(specs))
	for _, s := range specs {
		if s.SpecID == "" {
			return errors.New("bailian spec has empty spec_id")
		}
		if _, dup := specByID[s.SpecID]; dup {
			return fmt.Errorf("bailian duplicate spec_id %s", s.SpecID)
		}
		specByID[s.SpecID] = s
	}

	// Invariant 7: alias_of must resolve and must not form a cycle.
	// AliasOf may be either a spec ID or a model ID: the collector records the
	// model name declared by "当前能力等同于 X", while the engine resolves
	// aliases by ModelID. Both forms are accepted so producer and consumer
	// agree; a dangling alias still fails the batch (fail-closed).
	specByModel := make(map[string][]BailianPriceSpec, len(specs))
	for _, s := range specs {
		specByModel[s.ModelID] = append(specByModel[s.ModelID], s)
	}
	resolveAlias := func(ref string) (BailianPriceSpec, bool) {
		if s, ok := specByID[ref]; ok {
			return s, true
		}
		if byModel := specByModel[ref]; len(byModel) > 0 {
			return byModel[0], true
		}
		return BailianPriceSpec{}, false
	}
	for _, s := range specs {
		if s.AliasOf == "" {
			continue
		}
		if _, ok := resolveAlias(s.AliasOf); !ok {
			return fmt.Errorf("bailian spec %s alias %s does not exist", s.SpecID, s.AliasOf)
		}
		seen := map[string]bool{s.SpecID: true}
		cur := s
		for cur.AliasOf != "" {
			next, ok := resolveAlias(cur.AliasOf)
			if !ok {
				return fmt.Errorf("bailian spec %s alias %s does not exist", s.SpecID, cur.AliasOf)
			}
			if seen[next.SpecID] {
				return fmt.Errorf("bailian alias cycle at spec %s", s.SpecID)
			}
			seen[next.SpecID] = true
			cur = next
		}
	}

	// Invariant 3: dimension_key unique within spec; component condition combo unique.
	entryByID := make(map[string]BailianPriceEntry, len(entries))
	entryKeys := make(map[string]map[string]bool)
	componentsByEntry := make(map[string][]BailianPriceComponent)
	for _, e := range entries {
		if e.EntryID == "" || e.SpecID == "" {
			return errors.New("bailian entry has empty entry_id or spec_id")
		}
		if _, dup := entryByID[e.EntryID]; dup {
			return fmt.Errorf("bailian duplicate entry_id %s", e.EntryID)
		}
		entryByID[e.EntryID] = e
		if _, ok := specByID[e.SpecID]; !ok {
			return fmt.Errorf("bailian entry %s references missing spec %s", e.EntryID, e.SpecID)
		}
		if entryKeys[e.SpecID] == nil {
			entryKeys[e.SpecID] = make(map[string]bool)
		}
		if entryKeys[e.SpecID][e.DimensionKey] {
			return fmt.Errorf("bailian duplicate dimension_key %s in spec %s", e.DimensionKey, e.SpecID)
		}
		entryKeys[e.SpecID][e.DimensionKey] = true
		if !IsValidBailianCellState(e.CellState) {
			return fmt.Errorf("bailian entry %s has invalid cell_state %s", e.EntryID, e.CellState)
		}
		if e.CellState == BailianCellReference && strings.TrimSpace(e.CellReference) == "" {
			return fmt.Errorf("bailian entry %s is REFERENCE without cell_reference", e.EntryID)
		}
	}

	compCombos := make(map[string]map[string]bool)
	for _, c := range components {
		if c.EntryID == "" {
			return errors.New("bailian component has empty entry_id")
		}
		if _, ok := entryByID[c.EntryID]; !ok {
			return fmt.Errorf("bailian component references missing entry %s", c.EntryID)
		}
		componentsByEntry[c.EntryID] = append(componentsByEntry[c.EntryID], c)
		combo := c.ItemKey + "|" + c.CondKind + "|" + c.CondField + "|" + c.CondValue
		if compCombos[c.EntryID] == nil {
			compCombos[c.EntryID] = make(map[string]bool)
		}
		if compCombos[c.EntryID][combo] {
			return fmt.Errorf("bailian duplicate component condition combo %s in entry %s", combo, c.EntryID)
		}
		compCombos[c.EntryID][combo] = true
	}

	// Invariant 1: NOT_AVAILABLE iff no components; FREE/NOT_CHARGED allow amount 0.
	for _, e := range entries {
		comps := componentsByEntry[e.EntryID]
		if e.CellState == BailianCellNotAvailable && len(comps) != 0 {
			return fmt.Errorf("bailian entry %s is NOT_AVAILABLE but has components", e.EntryID)
		}
		if e.CellState == BailianCellVerified && len(comps) == 0 {
			return fmt.Errorf("bailian entry %s is VERIFIED but has no components", e.EntryID)
		}
	}

	// Invariant 5: CREDIT entries must carry a per-entry credit_rate and rounding.
	for _, e := range entries {
		if e.BillingUnit != BailianUnitCredit && e.BillingUnit != BailianUnitCreditRate {
			continue
		}
		if strings.TrimSpace(e.CreditRate) == "" || strings.TrimSpace(e.Rounding) == "" {
			return fmt.Errorf("bailian entry %s is CREDIT without rate/rounding", e.EntryID)
		}
		if _, err := decimal.NewFromString(e.CreditRate); err != nil {
			return fmt.Errorf("bailian entry %s has invalid credit_rate: %w", e.EntryID, err)
		}
	}

	// Invariant 4: BATCH_HALF must not coexist with any CACHE_* in one rule_set.
	rulesBySpec := make(map[string][]string)
	for _, r := range rules {
		if _, ok := specByID[r.SpecID]; !ok {
			return fmt.Errorf("bailian rule references missing spec %s", r.SpecID)
		}
		rulesBySpec[r.SpecID] = append(rulesBySpec[r.SpecID], r.RuleName)
	}
	for specID, names := range rulesBySpec {
		hasBatch := false
		hasCache := false
		for _, n := range names {
			if n == "BATCH_HALF" {
				hasBatch = true
			}
			if strings.HasPrefix(n, "CACHE_") || n == "SESSION_CACHE" || n == "PROMPT_CACHE" {
				hasCache = true
			}
		}
		if hasBatch && hasCache {
			return fmt.Errorf("bailian spec %s has BATCH_HALF and a cache rule (invariant 4)", specID)
		}
	}

	// Invariant 6: THRESHOLD conditions on the same item must not overlap.
	thresholdRanges := make(map[string][]thresholdInterval)
	for _, c := range components {
		if c.CondKind != "THRESHOLD" || c.CondField != "input_tokens" {
			continue
		}
		lo, hi, err := parseBailianThreshold(c.CondOp, c.CondValue)
		if err != nil {
			return fmt.Errorf("bailian component %s: %w", c.ComponentID, err)
		}
		key := c.EntryID + "|" + c.ItemKey
		thresholdRanges[key] = append(thresholdRanges[key], thresholdInterval{lo: lo, hi: hi, id: c.ComponentID})
	}
	for key, ranges := range thresholdRanges {
		sort.Slice(ranges, func(i, j int) bool { return ranges[i].lo < ranges[j].lo })
		for i := 1; i < len(ranges); i++ {
			if ranges[i].lo < ranges[i-1].hi {
				return fmt.Errorf("bailian overlapping threshold conditions in %s (%s and %s)", key, ranges[i-1].id, ranges[i].id)
			}
		}
	}

	// Invariant 8: free-tier / credit-zero-fallback params must be structured JSON.
	for _, r := range rules {
		if r.RuleName != "FREE_TIER" && r.RuleName != "CREDIT_ZERO_FALLBACK" {
			continue
		}
		params := strings.TrimSpace(r.RuleParams)
		if params == "" || !strings.HasPrefix(params, "{") {
			return fmt.Errorf("bailian rule %s of spec %s has unstructured params", r.RuleName, r.SpecID)
		}
	}

	// Quota references must point to an existing spec.
	for _, q := range quotas {
		if _, ok := specByID[q.SpecID]; !ok {
			return fmt.Errorf("bailian quota %s references missing spec %s", q.QuotaID, q.SpecID)
		}
	}

	return nil
}

type thresholdInterval struct {
	lo, hi int64
	id     string
}

// parseBailianThreshold converts a closed-dictionary condition (op le/gt and a
// token value such as "512k") into a half-open numeric interval.
func parseBailianThreshold(op, value string) (int64, int64, error) {
	v, err := parseBailianTokenCount(value)
	if err != nil {
		return 0, 0, err
	}
	switch op {
	case "le":
		return 0, v, nil
	case "gt":
		return v, int64(^uint64(0) >> 1), nil
	default:
		return 0, 0, fmt.Errorf("invalid threshold op %q", op)
	}
}

func parseBailianTokenCount(value string) (int64, error) {
	s := strings.ToLower(strings.TrimSpace(value))
	mult := int64(1)
	switch {
	case strings.HasSuffix(s, "k"):
		mult = 1000
		s = strings.TrimSuffix(s, "k")
	case strings.HasSuffix(s, "m"):
		mult = 1000000
		s = strings.TrimSuffix(s, "m")
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return 0, fmt.Errorf("invalid token count %q: %w", value, err)
	}
	return d.Mul(decimal.NewFromInt(mult)).IntPart(), nil
}

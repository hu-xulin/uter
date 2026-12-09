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
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// sourceFiles returns all .go files in this package directory.
func sourceFiles(t *testing.T) map[string]string {
	t.Helper()
	files := make(map[string]string)
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(".", e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		files[e.Name()] = string(data)
	}
	return files
}

// Guard: L1 mirror layer must not contain any conversion coefficient or
// generated secret (design §11.2).
func TestStaticGuardNoConversionFactorsInMirror(t *testing.T) {
	files := sourceFiles(t)
	// engine.go legitimately applies published rules (cache 1.25/0.10, batch
	// 0.5). Those are published selection behaviors, not L1 conversion factors.
	// collector/parser/publisher/projection are the L1 mirror path and must be
	// free of cost-ratio / FX / group-multiplier concepts.
	mirrorFiles := []string{"collector.go", "parser.go", "publisher.go", "projection.go", "scheduler.go"}
	banned := []string{
		"cost_ratio", "costRate", "CostRate", "group_ratio", "groupRatio",
		"billing_expr", "BillingExpr", "出售价倍率", "成本率",
	}
	for _, name := range mirrorFiles {
		src := files[name]
		for _, token := range banned {
			if strings.Contains(src, token) {
				t.Errorf("%s must not contain L1 conversion concept %q", name, token)
			}
		}
	}
}

// Guard: no generated or hardcoded sk- key anywhere in the V2 package.
func TestStaticGuardNoGeneratedSecrets(t *testing.T) {
	files := sourceFiles(t)
	// Allow the literal only inside the L0b placeholder-detection list where
	// it appears as a rejected example, never as a key value.
	skPattern := regexp.MustCompile(`(?i)"sk-[A-Za-z0-9]{8,}"`)
	for name, src := range files {
		for _, m := range skPattern.FindAllString(src, -1) {
			if name == "projection.go" && strings.Contains(m, "sk-abc123secret") {
				continue // explicit rejected placeholder example
			}
			t.Errorf("%s contains a hardcoded secret literal %q", name, m)
		}
	}
}

// Guard: collector must not map physical td index directly to header index.
func TestStaticGuardNoPhysicalTdHeaderMapping(t *testing.T) {
	src := sourceFiles(t)["collector.go"]
	patterns := []string{
		"headers[cell.tdIndex]", "header[cell.tdIndex]",
		"cell.text = header[", "HeaderRow[cell.PhysicalTdIndex]",
	}
	for _, p := range patterns {
		if strings.Contains(src, p) {
			t.Errorf("collector.go must not map physical td index to header: %s", p)
		}
	}
	// The correct pattern must exist: logical column scan.
	if !strings.Contains(src, "LogicalCol") || !strings.Contains(src, "occupied[col]") {
		t.Error("collector.go must use logical-column normalisation")
	}
}

// Guard: FREE and NOT_AVAILABLE must remain distinct states.
func TestStaticGuardFreeAndNotAvailableDistinct(t *testing.T) {
	src := sourceFiles(t)["projection.go"]
	if !strings.Contains(src, "BailianCellNotAvailable") || !strings.Contains(src, "BailianCellFree") {
		t.Error("projection must distinguish FREE and NOT_AVAILABLE")
	}
	if !strings.Contains(src, "DisplayText: \"-\"") {
		t.Error("NOT_AVAILABLE must render as dash, never a number")
	}
}

// Guard: no per-percent cache reverse-derivation of missing prices.
func TestStaticGuardNoCachePercentReverseDerivation(t *testing.T) {
	files := sourceFiles(t)
	banned := []string{"1.25 *", "0.10 *", "deriveMissingCache", "反推缓存"}
	for name, src := range files {
		if name == "engine.go" {
			continue // published cache factors are allowed in the engine
		}
		for _, token := range banned {
			if strings.Contains(src, token) {
				t.Errorf("%s must not reverse-derive cache prices: %s", name, token)
			}
		}
	}
}

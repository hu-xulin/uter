package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// priceWritePath 描述一条会写价格数据（官方价/渠道报价/采购成本/销售价）
// 的生产函数，以及该函数必须携带的守卫标记。
type priceWritePath struct {
	file    string
	fn      string
	guards  []string
	comment string
}

// priceWritePathInventory 是 model 包内价格写入路径的全量清单（方案 §2.3）。
//
// 新增写价格表的函数必须登记到本清单并接入守卫，否则静态测试失败——这是
// 「扫描全部写入路径」的可执行形式，而不是只扫监测与百炼两个模块。
var priceWritePathInventory = []priceWritePath{
	{
		file: "channel_model_pricing.go", fn: "UpsertChannelOfficialPricingInTx",
		guards:  []string{"guardOfficialSyncSalePriceWrite(", "applyOfficialPriceEvidence("},
		comment: "官方价同步唯一写入入口，必须同时守卫销售价与官方字段身份",
	},
	{
		file: "channel_model_pricing.go", fn: "SetChannelInternalPricingFor",
		guards:  []string{"GuardPriceWriteBySource("},
		comment: "销售价写入唯一入口",
	},
	{
		file: "channel_model_pricing.go", fn: "SetChannelPurchaseCostFor",
		guards:  []string{"GuardPriceWriteBySource("},
		comment: "采购成本写入入口",
	},
	{
		file: "channel_model_pricing.go", fn: "UpdateChannelOfficialPricingView",
		guards:  []string{"GuardOfficialFieldWrite("},
		comment: "官方价视图覆写入口",
	},
	{
		file: "channel_model_pricing.go", fn: "ClearAutoDerivedChannelPricing",
		guards:  []string{"pricingReplaceableByOwner("},
		comment: "只清理自动派生销售价，人工价必须保留（H5）",
	},
	{
		file: "channel_model_pricing.go", fn: "ClearAutoDerivedInternalForModels",
		guards:  []string{"pricingReplaceableByOwner("},
		comment: "按模型清理自动派生销售价，人工价必须保留（H5）",
	},
	{
		file: "channel_model_pricing.go", fn: "ClearAutoDerivedInternalExcept",
		guards:  []string{"pricingReplaceableByOwner("},
		comment: "保留指定模型清理其余自动派生价，人工价必须保留（H5）",
	},
	{
		file: "channel_model_pricing.go", fn: "EnforcePricingReviewGate",
		guards:  []string{"pricingReplaceableByOwner("},
		comment: "审核门禁清空未通过审核的自动派生价，人工价必须保留（H5）",
	},
	{
		file: "channel_model_pricing.go", fn: "MarkChannelPricingNeedsReviewForModels",
		guards:  []string{"pricingReplaceableByOwner("},
		comment: "标记审核状态时可清空自动派生价，但不得覆盖人工价（H5）",
	},
	{
		file: "channel_model_pricing.go", fn: "SetChannelInternalPricingWithAudit",
		guards:  []string{"GuardPriceWriteBySource("},
		comment: "带审计的销售价写入入口",
	},
	{
		file: "channel_model_pricing.go", fn: "SetChannelInternalPricingIfVersionFor",
		guards:  []string{"GuardPriceWriteBySource("},
		comment: "带版本校验的销售价写入入口",
	},
	{
		file: "channel_model_pricing.go", fn: "ClearChannelPurchaseCostFor",
		// 清空采购成本是移除证据而不是写入成本金额，不产生新的价格身份；
		// 但仍要求它是「显式清理」语义（只写空值），故豁免守卫而非豁免登记。
		guards:  nil,
		comment: "显式清空采购成本（移除证据，不写入新金额）",
	},
	{
		file: "channel_model_pricing.go", fn: "ClearChannelPricingReviewForReason",
		guards:  nil,
		comment: "仅移除审核原因，不改写价格金额或价格身份",
	},
	{
		file: "purchase_cost_audit.go", fn: "ConfirmManualPurchaseCostWithAudit",
		guards:  []string{"ErrPurchaseCostPermissionDenied", "ErrPurchaseCostEvidenceRequired"},
		comment: "人工确认采购成本必须同时过权限与证据门禁；改价后清空发布绑定",
	},
	{
		file: "purchase_cost_channel_confirm.go", fn: "ConfirmChannelPurchaseCostWithAudit",
		guards: []string{
			"ErrPurchaseCostPermissionDenied",
			"ErrPurchaseCostChannelScopeDenied",
			"ErrPurchaseCostEvidenceRequired",
		},
		comment: "渠道级人工确认整条渠道的采购合同：权限、渠道范围、证据三门禁缺一不可；金额仍逐行取自己的镜像",
	},
}

// extractGoFunctionBody 返回以 "func <name>(" 开头的函数体（到下一个顶层 func）。
func extractGoFunctionBody(source, name string) (string, bool) {
	marker := "func " + name + "("
	start := strings.Index(source, marker)
	if start < 0 {
		// 接收者方法：func (x T) Name(
		idx := strings.Index(source, ") "+name+"(")
		if idx < 0 {
			return "", false
		}
		start = strings.LastIndex(source[:idx], "func ")
		if start < 0 {
			return "", false
		}
	}
	rest := source[start+len("func "):]
	if next := strings.Index(rest, "\nfunc "); next >= 0 {
		rest = rest[:next]
	}
	return rest, true
}

func TestPriceWritePathInventoryIsGuarded(t *testing.T) {
	cache := map[string]string{}
	for _, path := range priceWritePathInventory {
		t.Run(path.file+"/"+path.fn, func(t *testing.T) {
			source, ok := cache[path.file]
			if !ok {
				raw, err := os.ReadFile(path.file)
				require.NoError(t, err)
				source = string(raw)
				cache[path.file] = source
			}
			body, found := extractGoFunctionBody(source, path.fn)
			require.True(t, found, "%s 中找不到价格写入函数 %s", path.file, path.fn)
			if len(path.guards) == 0 {
				// 显式豁免：函数只移除证据/审核原因，不写入新的价格金额。
				assert.NotEmpty(t, path.comment, "%s 的豁免必须写明理由", path.fn)
				return
			}
			for _, guard := range path.guards {
				if strings.Contains(body, guard) {
					return
				}
			}
			t.Fatalf("%s 未接入任何价格写入守卫（%s）：%s", path.fn, strings.Join(path.guards, " / "), path.comment)
		})
	}
}

// TestPriceWriteFunctionsAreInventoried 扫描 model 包中所有会写价格列的函数名，
// 要求它们出现在清单里。新增写入函数不登记即失败，避免守卫覆盖悄悄退化。
func TestPriceWriteFunctionsAreInventoried(t *testing.T) {
	inventoried := map[string]bool{}
	for _, path := range priceWritePathInventory {
		inventoried[path.fn] = true
	}
	// 价格列写入的判定标记：既要覆盖 `x.InternalPricing =` 赋值，也要覆盖
	// 结构体字面量 `InternalPricing:`，否则字面量直写可绕过清单（审计 §3.2）。
	priceColumnTokens := []string{
		"row.InternalPricing =",
		"row.PurchasePricing =",
		"row.NormalizedPricing =",
		"existing.InternalPricing =",
		"existing.NormalizedPricing =",
		"existing.PurchasePricing =",
		"InternalPricing:",
		"PurchasePricing:",
		"NormalizedPricing:",
	}
	missing := []string{}
	// 递归扫描 model/ 全部子目录（审计 §3.2：原实现只扫顶层，新增子目录即失护）。
	err := filepath.Walk(".", func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		name := info.Name()
		if info.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(raw)
		if !containsAny(source, priceColumnTokens) {
			return nil
		}
		for _, fn := range declaredFunctions(source) {
			body, ok := extractGoFunctionBody(source, fn)
			if !ok || !containsAny(body, priceColumnTokens) {
				continue
			}
			if !inventoried[fn] {
				missing = append(missing, path+":"+fn)
			}
		}
		return nil
	})
	require.NoError(t, err)
	assert.Empty(t, missing, "以下函数写入价格列（含结构体字面量）但未登记到 priceWritePathInventory，无法保证守卫覆盖：%v", missing)
}

func containsAny(text string, tokens []string) bool {
	for _, token := range tokens {
		if strings.Contains(text, token) {
			return true
		}
	}
	return false
}

// declaredFunctions 返回源码中声明的所有函数名（含方法）。
func declaredFunctions(source string) []string {
	names := []string{}
	lines := strings.Split(source, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "func ") {
			continue
		}
		// func Name(...)
		rest := strings.TrimPrefix(trimmed, "func ")
		if strings.HasPrefix(rest, "(") {
			// 方法：func (r T) Name(
			if idx := strings.Index(rest, ") "); idx >= 0 {
				rest = rest[idx+2:]
			}
		}
		if idx := strings.Index(rest, "("); idx > 0 {
			names = append(names, rest[:idx])
		}
	}
	return names
}

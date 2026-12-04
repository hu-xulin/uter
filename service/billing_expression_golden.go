package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// Golden Case 验证状态。它们描述「表达式引擎在已知算例上的正确性」，
// 与同一请求的对账状态（matched/unverified）和四级账单证据链正交。
// 同引擎重复计算只能得到 PARTIALLY_VERIFIED，不得自动升级为 VERIFIED。
const (
	ExpressionGoldenVerified          = "VERIFIED"
	ExpressionGoldenPartiallyVerified = "PARTIALLY_VERIFIED"
	ExpressionGoldenFailed            = "FAILED"
	ExpressionGoldenBlocked           = "BLOCKED"
)

// BillingExpressionGoldenCase 是一个与生产扣费解耦的固定算例：金额用字符串
// 保存，禁止用浮点数当预期真值。
type BillingExpressionGoldenCase struct {
	Name             string
	Expression       string
	Usage            map[string]any
	Params           billingexpr.TokenParams
	TaskUsageBilling bool
	ExpectedUSD      string
	ExpectedTier     string
	ExpectedUnit     billingexpr.BillingUnit
	ExpressionHash   string
}

// DefaultBillingExpressionGoldenCases 是监测报告使用的固定算例集。
// 它们是引擎自检基线，不来自任何真实渠道或供应商账单；因此接入监测报告时
// supplierEvidence 固定为 false，结论最高只能到 PARTIALLY_VERIFIED。
func DefaultBillingExpressionGoldenCases() []BillingExpressionGoldenCase {
	return []BillingExpressionGoldenCase{
		{
			Name:           "token tier",
			Expression:     `tier("base", p * 2 + c * 10)`,
			Params:         billingexpr.TokenParams{P: 1_000_000},
			ExpectedUSD:    "2",
			ExpectedTier:   "base",
			ExpectedUnit:   billingexpr.BillingUnitToken,
			ExpressionHash: billingexpr.ExprHashString(`tier("base", p * 2 + c * 10)`),
		},
		{
			Name:         "fixed request fee",
			Expression:   `tier("request", fixed(0.02))`,
			Params:       billingexpr.TokenParams{P: 1_000_000},
			ExpectedUSD:  "0.02",
			ExpectedTier: "request",
			ExpectedUnit: billingexpr.BillingUnitRequest,
		},
		{
			Name:             "task usage seconds",
			Expression:       `tier("base", u("seconds") * 0.02)`,
			Usage:            map[string]any{"seconds": float64(10)},
			TaskUsageBilling: true,
			ExpectedUSD:      "0.2",
			ExpectedTier:     "base",
		},
	}
}

// VerifyBillingExpressionGoldenCase 在已知输入上独立验证表达式引擎的结果。
// 它不是第二套扣费引擎：正式执行仍由 pkg/billingexpr 负责，验证器检查的是
// 引擎输出是否符合事先固定的期望值，从而能发现引擎自身的计算错误——
// 这是「同一引擎算两遍再比较」做不到的。
func VerifyBillingExpressionGoldenCase(tc BillingExpressionGoldenCase) error {
	expression := strings.TrimSpace(tc.Expression)
	if expression == "" {
		return errors.New("golden expression is empty")
	}
	actualHash := billingexpr.ExprHashString(expression)
	if tc.ExpressionHash != "" && actualHash != tc.ExpressionHash {
		return errors.New("golden expression hash mismatch")
	}
	validation := billingexpr.ValidatePricingExpression(expression)
	if validation.Status != billingexpr.ExpressionExecutable {
		return fmt.Errorf("golden expression is not executable: %s", validation.Error)
	}

	input := billingexpr.RequestInputForUsage(tc.Usage)
	raw, trace, err := billingexpr.RunExprWithRequest(expression, tc.Params, input)
	if err != nil {
		return fmt.Errorf("golden expression execution failed: %w", err)
	}
	// 与生产 quotaConversion 同构：任务用量表达式的系数是真实 USD，
	// 不除 1e6；普通表达式系数是每百万单价，fixed() 已在引擎内乘到
	// 百万倍口径，统一只除一次。
	actual := decimal.NewFromFloat(raw)
	if !tc.TaskUsageBilling {
		actual = actual.Div(decimal.NewFromInt(1_000_000))
	}
	expected, err := decimal.NewFromString(tc.ExpectedUSD)
	if err != nil {
		return fmt.Errorf("invalid golden expected USD: %w", err)
	}
	if !actual.Equal(expected) {
		return fmt.Errorf("billing expression mismatch: expected %s USD, got %s USD",
			expected.String(), actual.String())
	}
	if tc.ExpectedTier != "" && trace.MatchedTier != tc.ExpectedTier {
		return fmt.Errorf("billing tier mismatch: expected %s, got %s", tc.ExpectedTier, trace.MatchedTier)
	}
	if tc.ExpectedUnit != "" && trace.BillingUnit != tc.ExpectedUnit {
		return fmt.Errorf("billing unit mismatch: expected %s, got %s", tc.ExpectedUnit, trace.BillingUnit)
	}
	return nil
}

// ExpressionGoldenVerdict 汇总一组 Golden Case 的结论，供监测报告使用。
// 全部通过且附带真实供应商账单时才能是 VERIFIED；只有算例通过、没有外部
// 账单证据时维持 PARTIALLY_VERIFIED；缺少算例定义则是 BLOCKED。
func ExpressionGoldenVerdict(cases []BillingExpressionGoldenCase, supplierEvidence bool) string {
	if len(cases) == 0 {
		return ExpressionGoldenBlocked
	}
	for _, tc := range cases {
		if err := VerifyBillingExpressionGoldenCase(tc); err != nil {
			return ExpressionGoldenFailed
		}
	}
	if supplierEvidence {
		return ExpressionGoldenVerified
	}
	return ExpressionGoldenPartiallyVerified
}

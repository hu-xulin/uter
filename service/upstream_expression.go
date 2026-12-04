package service

import (
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// 状态值统一取自 pkg/billingexpr，避免与唯一校验入口形成第二套枚举。
const (
	UpstreamExpressionExecutable  = billingexpr.ExpressionExecutable
	UpstreamExpressionUnsupported = billingexpr.ExpressionUnsupported
	UpstreamExpressionMissing     = billingexpr.ExpressionMissing
)

// UpstreamExpression is the normalized result of an upstream billing rule.
// Raw is always retained; Executable means Uter's own engine compiled it and
// can execute it without rewriting its semantics.
type UpstreamExpression struct {
	Raw        string `json:"raw"`
	Hash       string `json:"hash,omitempty"`
	Status     string `json:"status"`
	Error      string `json:"error,omitempty"`
	Executable bool   `json:"executable"`
}

// NormalizeUpstreamExpression validates a New API-style billing
// expression with Uter's billing engine. Unsupported syntax is never reduced
// to a flat token price.
func NormalizeUpstreamExpression(raw string) UpstreamExpression {
	validation := billingexpr.ValidatePricingExpression(raw)
	// 保留历史行为：空表达式只在 Status 中体现，Raw 不回写空串，避免
	// 覆盖调用方原有的“无表达式”字段语义。
	if validation.Status == billingexpr.ExpressionMissing {
		return UpstreamExpression{Status: UpstreamExpressionMissing}
	}
	return UpstreamExpression{
		Raw:        validation.Raw,
		Hash:       validation.Hash,
		Status:     validation.Status,
		Error:      validation.Error,
		Executable: validation.Status == billingexpr.ExpressionExecutable,
	}
}

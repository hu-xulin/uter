package billingexpr

import (
	"sort"
	"strings"

	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
)

// Canonical expression statuses. These values are shared by every production
// write path (upstream sync, Uter Route, Bailian, channel pricing). The service
// layer's UpstreamExpression* constants alias these exact values, so there is
// one status vocabulary rather than a second enum.
const (
	ExpressionExecutable  = "EXECUTABLE"
	ExpressionUnsupported = "UNSUPPORTED"
	ExpressionMissing     = "MISSING"
)

// ExpressionValidation is the single result every expression write path must
// consume. Raw is the normalized expression text, Hash always comes from
// ExprHashString (the only hash implementation), Status is one of the
// constants above, and UsedVars/UsedUsageKeys expose the compiled capabilities
// so callers can gate u()/param()/fixed() without re-parsing by regex.
type ExpressionValidation struct {
	Raw           string
	Hash          string
	Status        string
	Error         string
	UsedVars      map[string]bool
	UsedUsageKeys map[string]bool
}

// ValidatePricingExpression compiles and classifies a pricing expression with
// one entry point. An empty expression is MISSING (never executable), a compile
// failure is UNSUPPORTED (syntax the engine cannot run is never reduced to a
// flat token price), and a compiled expression is EXECUTABLE.
//
// Hash is deliberately computed from the trimmed Raw text so the value written
// to a price row always matches the value recomputed by settlement from that
// row's BillingExpr.
// ExpressionMetadata is the static, AST-derived description of an expression.
// It is used by the pricing page so a complex rule is never reduced to the
// first `p * number` coefficient. BillingUnit is only reported as definite
// when the whole expression is a fixed-request rule; mixed branches stay
// UNKNOWN because the actual unit is chosen at runtime.
type ExpressionMetadata struct {
	Variables       []string
	UsageKeys       []string
	TierLabels      []string
	HasFixedPrice   bool
	HasRequestRules bool
	HasTaskUsage    bool
	HasDuration     bool
	BillingUnit     BillingUnit // empty/unknown when the branch depends on input
}

// InspectExpression derives structural facts from the compiled AST. It never
// guesses semantics by regex matching price coefficients.
func InspectExpression(expression string) ExpressionMetadata {
	validation := ValidatePricingExpression(expression)
	meta := ExpressionMetadata{}
	if validation.Status != ExpressionExecutable {
		return meta
	}
	for name := range validation.UsedVars {
		meta.Variables = append(meta.Variables, name)
		switch name {
		case "param", "header", "hour", "minute", "weekday", "month", "day":
			meta.HasRequestRules = true
		case "u":
			meta.HasTaskUsage = true
		case "duration":
			meta.HasDuration = true
		}
	}
	for name := range validation.UsedUsageKeys {
		meta.UsageKeys = append(meta.UsageKeys, name)
	}
	sort.Strings(meta.Variables)
	sort.Strings(meta.UsageKeys)

	_, body := ParseExprVersion(validation.Raw)
	tree, err := parser.Parse(body)
	if err == nil {
		ast.Find(tree.Node, func(node ast.Node) bool {
			call, ok := node.(*ast.CallNode)
			if !ok {
				return false
			}
			callee, ok := call.Callee.(*ast.IdentifierNode)
			if !ok {
				return false
			}
			switch callee.Value {
			case "tier":
				if len(call.Arguments) > 0 {
					if label, ok := call.Arguments[0].(*ast.StringNode); ok {
						meta.TierLabels = append(meta.TierLabels, label.Value)
					}
				}
			case "fixed":
				meta.HasFixedPrice = true
			}
			return false
		})
	}
	sort.Strings(meta.TierLabels)
	// A fixed-request rule with no contextual branch is deterministically a
	// request unit. Otherwise the default token unit applies unless a runtime
	// branch (fixed()/u()/duration) can change it, in which case it stays
	// unknown and the renderer must show every branch rather than one unit.
	if !meta.HasFixedPrice && !meta.HasTaskUsage && !meta.HasDuration {
		meta.BillingUnit = BillingUnitToken
	} else if meta.HasFixedPrice && !meta.HasTaskUsage && !meta.HasDuration && !meta.HasRequestRules {
		meta.BillingUnit = BillingUnitRequest
	}
	return meta
}

// MissingUsageKeys returns the u("key") names an expression reads that are
// absent from the supplied usage facts. A missing key makes u() evaluate to
// nil and silently bill as zero, so callers must fail closed when this list is
// non-empty. duration-based expressions are unaffected: duration is a first
// class variable bound by RequestInputForUsage, not a u() key.
func MissingUsageKeys(expression string, usage map[string]any) []string {
	keys := UsedUsageKeys(expression)
	missing := make([]string, 0, len(keys))
	for key := range keys {
		if _, ok := usage[key]; !ok {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	return missing
}

func ValidatePricingExpression(expression string) ExpressionValidation {
	raw := strings.TrimSpace(expression)
	if raw == "" {
		return ExpressionValidation{
			Raw:    raw,
			Status: ExpressionMissing,
			Error:  "billing expression is empty",
		}
	}
	hash := ExprHashString(raw)
	if _, err := CompileFromCacheByHash(raw, hash); err != nil {
		return ExpressionValidation{
			Raw:    raw,
			Hash:   hash,
			Status: ExpressionUnsupported,
			Error:  err.Error(),
		}
	}
	return ExpressionValidation{
		Raw:           raw,
		Hash:          hash,
		Status:        ExpressionExecutable,
		UsedVars:      UsedVarsByHash(raw, hash),
		UsedUsageKeys: UsedUsageKeys(raw),
	}
}

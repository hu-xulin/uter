package billingexpr

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidatePricingExpression(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantStatus string
	}{
		{
			name:       "valid token expression",
			expression: `tier("base", p * 2 + c * 5)`,
			wantStatus: ExpressionExecutable,
		},
		{
			name:       "valid fixed expression",
			expression: `tier("request", fixed(0.02))`,
			wantStatus: ExpressionExecutable,
		},
		{
			name:       "valid task usage expression",
			expression: `tier("base", u("seconds") * 0.02)`,
			wantStatus: ExpressionExecutable,
		},
		{
			name:       "empty expression",
			expression: "",
			wantStatus: ExpressionMissing,
		},
		{
			name:       "whitespace expression",
			expression: "   \t ",
			wantStatus: ExpressionMissing,
		},
		{
			name:       "invalid expression",
			expression: `tier("base", p * )`,
			wantStatus: ExpressionUnsupported,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := ValidatePricingExpression(tc.expression)
			assert.Equal(t, tc.wantStatus, result.Status)
			if result.Status == ExpressionExecutable {
				assert.NotEmpty(t, result.Raw)
				assert.Equal(t, ExprHashString(result.Raw), result.Hash,
					"hash must come from the only hash implementation")
				assert.NotEmpty(t, result.UsedVars)
			}
			if result.Status == ExpressionUnsupported {
				assert.NotEmpty(t, result.Error, "unsupported expression must carry a reason")
			}
		})
	}
}

func TestValidatePricingExpressionHashIsStable(t *testing.T) {
	expression := `tier("base", p * 2)`
	first := ValidatePricingExpression(expression)
	second := ValidatePricingExpression(expression)
	require.Equal(t, ExpressionExecutable, first.Status)
	require.Equal(t, first.Hash, second.Hash)
	require.Equal(t, ExprHashString(expression), first.Hash)
}

func TestValidatePricingExpressionHashTracksWhitespaceNormalization(t *testing.T) {
	trimmed := ValidatePricingExpression(`tier("base", p * 2)`)
	padded := ValidatePricingExpression("  tier(\"base\", p * 2)  ")
	require.Equal(t, ExpressionExecutable, trimmed.Status)
	require.Equal(t, ExpressionExecutable, padded.Status)
	require.Equal(t, trimmed.Raw, padded.Raw)
	require.Equal(t, trimmed.Hash, padded.Hash,
		"stored expression and its hash must be computed from the same normalized text")
}

func TestMissingUsageKeysFailsClosed(t *testing.T) {
	expression := `tier("base", u("seconds") * 0.02 + u("clips") * 0.1)`
	assert.Empty(t, MissingUsageKeys(expression, map[string]any{"seconds": float64(3), "clips": float64(2)}))
	assert.Equal(t, []string{"clips"}, MissingUsageKeys(expression, map[string]any{"seconds": float64(3)}))

	missing := MissingUsageKeys(expression, nil)
	assert.Len(t, missing, 2, "every u() key missing from facts must be reported")

	// duration and enumeration expressions do not use u() keys.
	assert.Empty(t, MissingUsageKeys(`tier("720p", duration * 0.06)`, nil))
}

func TestValidatePricingExpressionExposesTaskUsageKeys(t *testing.T) {
	result := ValidatePricingExpression(`tier("base", u("seconds") * 0.02 + u("clips") * 0.1)`)
	require.Equal(t, ExpressionExecutable, result.Status)
	require.True(t, result.UsedVars["u"], "u() capability must be visible to the caller")
	require.True(t, result.UsedUsageKeys["seconds"], "u() literal keys come from UsedUsageKeys, not UsedVars")
	require.True(t, result.UsedUsageKeys["clips"])
}

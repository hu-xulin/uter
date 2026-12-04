package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func goldenCases() []BillingExpressionGoldenCase {
	return DefaultBillingExpressionGoldenCases()
}

func TestVerifyBillingExpressionGoldenCase(t *testing.T) {
	for _, tc := range goldenCases() {
		t.Run(tc.Name, func(t *testing.T) {
			require.NoError(t, VerifyBillingExpressionGoldenCase(tc))
		})
	}
}

func TestVerifyBillingExpressionGoldenCaseDetectsWrongExpectation(t *testing.T) {
	tc := goldenCases()[0]
	tc.ExpectedUSD = "9" // a wrong independent expectation must fail
	assert.Error(t, VerifyBillingExpressionGoldenCase(tc))
}

func TestVerifyBillingExpressionGoldenCaseRejectsBadHash(t *testing.T) {
	tc := goldenCases()[0]
	tc.ExpressionHash = "deadbeef"
	assert.Error(t, VerifyBillingExpressionGoldenCase(tc))
}

func TestExpressionGoldenVerdictNeverUpgradesWithoutSupplierEvidence(t *testing.T) {
	assert.Equal(t, ExpressionGoldenPartiallyVerified, ExpressionGoldenVerdict(goldenCases(), false))
	assert.Equal(t, ExpressionGoldenVerified, ExpressionGoldenVerdict(goldenCases(), true))
	assert.Equal(t, ExpressionGoldenBlocked, ExpressionGoldenVerdict(nil, true),
		"no independent cases is BLOCKED even with supplier evidence")

	bad := goldenCases()
	bad[0].ExpectedUSD = "999"
	assert.Equal(t, ExpressionGoldenFailed, ExpressionGoldenVerdict(bad, true))
}

func TestReconcileBillingIncludesExpressionGoldenVerdict(t *testing.T) {
	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{}, 10, 5, 10)
	assert.Equal(t, ExpressionGoldenPartiallyVerified, recon.ExpressionGolden)
	assert.Equal(t, BillingReconUnverified, recon.Status,
		"expression self-check must never upgrade the request charge verdict")
	assert.False(t, recon.Match)
}

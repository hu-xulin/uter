package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestProviderAdapterContractCoversFourImplementations 锁定方案 §5.1 的显式
// ProviderAdapter 类型体系：专用渠道走自己的适配器，手工价渠道走统一的
// manual 适配器；未注册上游必须 fail-closed。
func TestProviderAdapterContractCoversFourImplementations(t *testing.T) {
	snapshot := ProviderAdapterSnapshot()
	require.NotEmpty(t, snapshot)

	cases := []struct {
		providerID string
		wantType   ProviderAdapter
	}{
		{"uterroute", UterRouteProviderAdapter{}},
		{UterBailianProviderID, BailianProviderAdapter{}},
		{"uterapi", UterAPIProviderAdapter{}},
		{"uterclaude", brandedUterAPIAdapter{}},
		{"utergpt", brandedUterAPIAdapter{}},
		{"openai", ManualProviderAdapter{}},
	}
	for _, tc := range cases {
		t.Run(tc.providerID, func(t *testing.T) {
			adapter, ok := ProviderAdapterFor(tc.providerID)
			require.True(t, ok)
			assert.IsType(t, tc.wantType, adapter)
			assert.Equal(t, tc.providerID, adapter.Descriptor().ID)
		})
	}

	_, ok := ProviderAdapterFor("unregistered-provider")
	assert.False(t, ok)
}

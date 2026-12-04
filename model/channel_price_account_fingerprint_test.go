package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// 第 13.2.4 节：账号指纹隔离矩阵（test.each 风格表驱动）。
func TestChannelPriceEvidenceIsolatedByAccount(t *testing.T) {
	cases := []struct {
		name   string
		buildA func() (string, error)
		buildB func() (string, error)
		equal  bool
	}{
		{
			name:   "不同账号必须不同指纹",
			buildA: func() (string, error) { return BuildAccountFingerprint(100, "provider-a", "account-a") },
			buildB: func() (string, error) { return BuildAccountFingerprint(100, "provider-a", "account-b") },
			equal:  false,
		},
		{
			name:   "不同渠道不得共享账号身份",
			buildA: func() (string, error) { return BuildAccountFingerprint(100, "provider-a", "account-a") },
			buildB: func() (string, error) { return BuildAccountFingerprint(200, "provider-a", "account-a") },
			equal:  false,
		},
		{
			name:   "不同渠道类型必须隔离",
			buildA: func() (string, error) { return BuildAccountFingerprint(100, "provider-a", "account-a") },
			buildB: func() (string, error) { return BuildAccountFingerprint(100, "provider-b", "account-a") },
			equal:  false,
		},
		{
			name:   "同一账号重复生成必须稳定（凭证轮换不换账号）",
			buildA: func() (string, error) { return BuildAccountFingerprint(100, "provider-a", "account-a") },
			buildB: func() (string, error) { return BuildAccountFingerprint(100, "provider-a", "account-a") },
			equal:  true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := tc.buildA()
			require.NoError(t, err)
			b, err := tc.buildB()
			require.NoError(t, err)
			require.Len(t, a, 64)
			require.Len(t, b, 64)
			if tc.equal {
				require.Equal(t, a, b)
			} else {
				require.NotEqual(t, a, b)
			}
		})
	}
}

// 第 13.2.3 节：非法输入与凭证冒充 fail-closed。
func TestBuildAccountFingerprintRejectsInvalidAndCredentials(t *testing.T) {
	cases := []struct {
		name     string
		channel  int64
		provider string
		account  string
		wantErr  error
	}{
		{"渠道 ID 为零", 0, "provider-a", "account-a", ErrInvalidChannelID},
		{"渠道 ID 为负", -1, "provider-a", "account-a", ErrInvalidChannelID},
		{"provider 为空", 100, "  ", "account-a", ErrProviderRequired},
		{"账号 ID 为空", 100, "provider-a", "  ", ErrAccountIdentityRequired},
		{"禁止 API Key 明文作为账号身份", 100, "provider-a", "sk-1234567890abcdef", ErrCredentialUsedAsAccountID},          // git-sec-allow: synthetic_negative_test_fixture_not_real_credential,owner=lincolnhu,expires=2026-12-31
		{"禁止 Bearer 头作为账号身份", 100, "provider-a", "Bearer abc.def", ErrCredentialUsedAsAccountID},                 // git-sec-allow: synthetic_negative_test_fixture_not_real_credential,owner=lincolnhu,expires=2026-12-31
		{"禁止 BEGIN KEY 头作为账号身份", 100, "provider-a", "-----BEGIN PRIVATE KEY-----", ErrCredentialUsedAsAccountID}, // git-sec-allow: synthetic_negative_test_fixture_not_real_credential,owner=lincolnhu,expires=2026-12-31
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fp, err := BuildAccountFingerprint(tc.channel, tc.provider, tc.account)
			require.ErrorIs(t, err, tc.wantErr)
			require.Empty(t, fp)
		})
	}
}

// 第 13.2.3 节：真实稳定账号 ID 不得被凭证检测误伤。
func TestBuildAccountFingerprintAcceptsStableIDs(t *testing.T) {
	cases := []string{
		"acct_01H8Z9K2M4",
		"tenant-7f3c9a21",
		"1a2b3c4d5e6f7890",
		"user@example.com",
	}
	for _, account := range cases {
		t.Run(account, func(t *testing.T) {
			fp, err := BuildAccountFingerprint(100, "provider-a", account)
			require.NoError(t, err)
			require.Len(t, fp, 64)
		})
	}
}

// 第 13.2 节：账号切换/删除/重新绑定/渠道复制的历史读取隔离。
// 核心语义：历史指纹不会因当前账号变化而改变，二者永不相等。
func TestAccountLifecycleFingerprintIsolation(t *testing.T) {
	fingerprintA := MustBuildAccountFingerprint(100, "provider-a", "account-a")
	// 账号凭证轮换但账号不变：指纹稳定。
	rotated := MustBuildAccountFingerprint(100, "provider-a", "account-a")
	require.Equal(t, fingerprintA, rotated, "凭证轮换不应改变稳定账号指纹")

	// 切换到账号 B：当前指纹改变，历史指纹仍保留归属 A。
	switched := MustBuildAccountFingerprint(100, "provider-a", "account-b")
	require.NotEqual(t, fingerprintA, switched)

	// 账号删除后重新绑定到同一稳定 ID：指纹恢复，但运营需重新验证（由状态机保证）。
	rebound := MustBuildAccountFingerprint(100, "provider-a", "account-a")
	require.Equal(t, fingerprintA, rebound)

	// 渠道复制得到新 channelID：即使账号相同，指纹也不同（禁止跨渠道复用）。
	copied := MustBuildAccountFingerprint(999, "provider-a", "account-a")
	require.NotEqual(t, fingerprintA, copied)
}

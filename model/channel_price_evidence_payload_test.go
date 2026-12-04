package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// 第 13.4.4 节：NormalizeJSONForEvidence 确定性矩阵。
func TestNormalizeJSONForEvidenceDeterministic(t *testing.T) {
	cases := []struct {
		name     string
		left     string
		right    string
		sameHash bool
	}{
		{
			name:     "相同响应内容重复解析哈希稳定",
			left:     `{"model":"m1","input":1,"output":2}`,
			right:    `{"model":"m1","input":1,"output":2}`,
			sameHash: true,
		},
		{
			name:     "JSON 字段顺序变化不产生无意义差异",
			left:     `{"model":"m1","input":1,"output":2}`,
			right:    `{"output":2,"input":1,"model":"m1"}`,
			sameHash: true,
		},
		{
			name:     "价格金额变化哈希变化",
			left:     `{"input":1,"output":2}`,
			right:    `{"input":1.5,"output":2}`,
			sameHash: false,
		},
		{
			name:     "计费单位变化哈希变化",
			left:     `{"price":1,"unit":"per_1m_token"}`,
			right:    `{"price":1,"unit":"per_1k_token"}`,
			sameHash: false,
		},
		{
			name:     "币种变化哈希变化",
			left:     `{"price":1,"currency":"USD"}`,
			right:    `{"price":1,"currency":"CNY"}`,
			sameHash: false,
		},
		{
			name:     "价格条件变化哈希变化",
			left:     `{"price":1,"tier":"standard"}`,
			right:    `{"price":1,"tier":"premium"}`,
			sameHash: false,
		},
		{
			name:     "数组顺序必须保留语义",
			left:     `{"tiers":[1,2,3]}`,
			right:    `{"tiers":[3,2,1]}`,
			sameHash: false,
		},
		{
			name:     "字符串金额不得被转成浮点导致精度丢失",
			left:     `{"amount":"0.10000000000000000001"}`,
			right:    `{"amount":"0.10000000000000000002"}`,
			sameHash: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := HashNormalizedPayload([]byte(tc.left))
			require.NoError(t, err)
			b, err := HashNormalizedPayload([]byte(tc.right))
			require.NoError(t, err)
			require.Len(t, a, 64)
			require.Len(t, b, 64)
			if tc.sameHash {
				require.Equal(t, a, b)
			} else {
				require.NotEqual(t, a, b)
			}
		})
	}
}

// 第 13.4.4 节：敏感字段脱敏，禁止进入持久化证据。
func TestNormalizeJSONForEvidenceRedactsSensitiveFields(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		absent string
	}{
		{"api_key 脱敏", `{"api_key":"sk-secret-value","price":1}`, "sk-secret-value"},
		{"authorization 脱敏", `{"authorization":"Bearer abc","price":1}`, "Bearer abc"},
		{"cookie 脱敏", `{"cookie":"session=xyz","price":1}`, "session=xyz"},
		{"password 脱敏", `{"password":"p@ss","price":1}`, "p@ss"},
		{"嵌套敏感字段脱敏", `{"data":{"api_key":"sk-nested","input":1}}`, "sk-nested"},
		{"数组元素敏感字段脱敏", `{"list":[{"token":"tok-1"}]}`, "tok-1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			normalized, err := NormalizeJSONForEvidence([]byte(tc.input))
			require.NoError(t, err)
			require.NotContains(t, string(normalized), tc.absent)
			require.Contains(t, string(normalized), evidenceRedacted)
		})
	}
}

// 第 13.4.5 节：usage 的 token 维度是价格字段，禁止被 token 关键字误脱敏。
func TestNormalizeJSONForEvidenceKeepsUsageTokenDimensions(t *testing.T) {
	input := `{"prompt_tokens":100,"completion_tokens":50,"cache_read_tokens":20}`
	normalized, err := NormalizeJSONForEvidence([]byte(input))
	require.NoError(t, err)
	require.Contains(t, string(normalized), "prompt_tokens")
	require.Contains(t, string(normalized), "completion_tokens")
	require.Contains(t, string(normalized), "cache_read_tokens")
	require.NotContains(t, string(normalized), evidenceRedacted)
}

// 第 13.4.5 节：原始响应缺失/解析失败/篡改处理。
func TestEvidenceHashFailureAndTamperDetection(t *testing.T) {
	t.Run("原始响应缺失不得伪造证据", func(t *testing.T) {
		_, err := HashNormalizedPayload([]byte("  "))
		require.ErrorIs(t, err, ErrInvalidEvidencePayload)
	})

	t.Run("解析失败保留失败原因", func(t *testing.T) {
		_, err := HashNormalizedPayload([]byte(`{"broken":`))
		require.ErrorIs(t, err, ErrInvalidEvidencePayload)
	})

	t.Run("尾随内容视为非法文档", func(t *testing.T) {
		_, err := HashNormalizedPayload([]byte(`{"a":1}{"b":2}`))
		require.ErrorIs(t, err, ErrInvalidEvidencePayload)
	})

	t.Run("证据内容被篡改哈希验证失败", func(t *testing.T) {
		hash, err := HashNormalizedPayload([]byte(`{"price":1,"currency":"USD"}`))
		require.NoError(t, err)
		require.True(t, VerifyNormalizedPayloadHash([]byte(`{"price":1,"currency":"USD"}`), hash))
		require.False(t, VerifyNormalizedPayloadHash([]byte(`{"price":2,"currency":"USD"}`), hash))
	})

	t.Run("非法哈希格式验证失败", func(t *testing.T) {
		require.False(t, VerifyNormalizedPayloadHash([]byte(`{"price":1}`), "not-a-hash"))
	})
}

package billingexpr

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTimeTierUsesInjectedClock 锁定方案 §7.4：时间档位测试必须使用明确
// 时区和固定测试时间，不能依赖测试机器当前时间。注入时钟后，同一表达式在
// 不同固定时刻必须稳定命中不同档位。
func TestTimeTierUsesInjectedClock(t *testing.T) {
	expression := `hour("Asia/Shanghai") < 12 ? tier("am", p * 0.000001) : tier("pm", p * 0.000002)`

	morning := time.Date(2026, 12, 4, 2, 30, 0, 0, time.UTC) // 上海 10:30
	cost, trace, err := RunExprWithRequestAt(expression, TokenParams{P: 1_000_000}, RequestInput{}, morning)
	require.NoError(t, err)
	assert.Equal(t, "am", trace.MatchedTier)
	assert.InDelta(t, 1.0, cost, 1e-9)

	evening := time.Date(2026, 12, 4, 14, 30, 0, 0, time.UTC) // 上海 22:30
	cost, trace, err = RunExprWithRequestAt(expression, TokenParams{P: 1_000_000}, RequestInput{}, evening)
	require.NoError(t, err)
	assert.Equal(t, "pm", trace.MatchedTier)
	assert.InDelta(t, 2.0, cost, 1e-9)
}

// TestTimeTierHandlesDayBoundary 覆盖跨日边界：UTC 23:30 在上海已是次日 07:30。
func TestTimeTierHandlesDayBoundary(t *testing.T) {
	expression := `day("Asia/Shanghai") == 5 ? tier("fifth", p * 0.000001) : tier("other", p * 0.000003)`

	// UTC 2026-12-04 23:30 = 上海 2026-12-05 07:30
	at := time.Date(2026, 12, 4, 23, 30, 0, 0, time.UTC)
	_, trace, err := RunExprWithRequestAt(expression, TokenParams{P: 1_000_000}, RequestInput{}, at)
	require.NoError(t, err)
	assert.Equal(t, "fifth", trace.MatchedTier, "跨日边界必须按目标时区计算，而不是 UTC 日期")
}

// TestTimeTierHandlesDSTTransition 覆盖夏令时切换：2026-03-08 美东进入夏令时，
// UTC 06:30 仍是 EST（01:30），UTC 07:30 已是 EDT（03:30）。
func TestTimeTierHandlesDSTTransition(t *testing.T) {
	expression := `hour("America/New_York") < 2 ? tier("before", p * 0.000001) : tier("after", p * 0.000002)`

	beforeDST := time.Date(2026, 3, 8, 6, 30, 0, 0, time.UTC)
	_, trace, err := RunExprWithRequestAt(expression, TokenParams{P: 1_000_000}, RequestInput{}, beforeDST)
	require.NoError(t, err)
	assert.Equal(t, "before", trace.MatchedTier)

	afterDST := time.Date(2026, 3, 8, 7, 30, 0, 0, time.UTC)
	_, trace, err = RunExprWithRequestAt(expression, TokenParams{P: 1_000_000}, RequestInput{}, afterDST)
	require.NoError(t, err)
	assert.Equal(t, "after", trace.MatchedTier, "夏令时切换后小时数必须按新偏移计算")
}

// TestTimeTierInvalidTimezoneFallsBackToUTC 证明非法时区不会 panic，
// 而是按 UTC 求值（与既有 timeInZone 行为一致）。
func TestTimeTierInvalidTimezoneFallsBackToUTC(t *testing.T) {
	expression := `hour("Not/AZone") == 8 ? tier("eight", p * 0.000001) : tier("other", p * 0.000002)`
	at := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	_, trace, err := RunExprWithRequestAt(expression, TokenParams{P: 1_000_000}, RequestInput{}, at)
	require.NoError(t, err)
	assert.Equal(t, "eight", trace.MatchedTier)
}

// TestSettlementKeepsFrozenExpressionAtDSTBoundary 覆盖方案 §14「夏令时」的
// 结算侧语义：冻结的是同一份表达式与哈希，结算时刻决定命中哪个时间档。
// DST 切换前后同一 usage 必须得到不同结论；同一时刻重复求值必须稳定，
// 否则重试结算会因时钟漂移得到不同价格。
func TestSettlementKeepsFrozenExpressionAtDSTBoundary(t *testing.T) {
	const expression = `hour("America/New_York") < 2 ? tier("offpeak", p * 0.000001) : tier("peak", p * 0.000002)`
	const frozenHash = "frozen-expression-hash-dst-20260308"
	params := TokenParams{P: 1_000_000}

	// 2026-03-08 美东进入夏令时：UTC 06:30 = 01:30 EST，UTC 07:30 = 03:30 EDT。
	before := time.Date(2026, 3, 8, 6, 30, 0, 0, time.UTC)
	after := time.Date(2026, 3, 8, 7, 30, 0, 0, time.UTC)

	beforeCost, beforeTrace, err := RunExprByHashWithRequestAt(expression, frozenHash, params, RequestInput{}, before)
	require.NoError(t, err)
	afterCost, afterTrace, err := RunExprByHashWithRequestAt(expression, frozenHash, params, RequestInput{}, after)
	require.NoError(t, err)

	assert.Equal(t, "offpeak", beforeTrace.MatchedTier)
	assert.Equal(t, "peak", afterTrace.MatchedTier)
	assert.InDelta(t, 1.0, beforeCost, 1e-9)
	assert.InDelta(t, 2.0, afterCost, 1e-9)

	// 同一冻结表达式 + 同一时刻重复结算必须完全一致（重试幂等）。
	retryCost, retryTrace, err := RunExprByHashWithRequestAt(expression, frozenHash, params, RequestInput{}, after)
	require.NoError(t, err)
	assert.Equal(t, afterCost, retryCost)
	assert.Equal(t, afterTrace.MatchedTier, retryTrace.MatchedTier)
	assert.Equal(t, afterTrace.BillingUnit, retryTrace.BillingUnit)
}

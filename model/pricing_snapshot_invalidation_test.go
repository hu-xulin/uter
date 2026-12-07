package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedPricingSnapshot 把一个哨兵快照塞进 /api/pricing 的整表缓存，模拟
// 「上一次请求已经填充过缓存」的状态。返回的清理函数用于恢复全局状态。
func seedPricingSnapshot(t *testing.T) {
	t.Helper()
	updatePricingLock.Lock()
	pricingMap = []Pricing{{ModelName: "stale-sentinel-model"}}
	pricingChannelsList = []PricingChannel{{ID: 1, Name: "stale-sentinel-channel"}}
	vendorsList = []PricingVendor{{ID: 1, Name: "stale-sentinel-vendor"}}
	lastGetPricingTime = time.Now()
	updatePricingLock.Unlock()
	t.Cleanup(func() {
		updatePricingLock.Lock()
		pricingMap = nil
		pricingChannelsList = nil
		vendorsList = nil
		lastGetPricingTime = time.Time{}
		updatePricingLock.Unlock()
	})
}

// assertPricingSnapshotDropped 断言整表快照已被清空，GetPricing 会重新查库。
func assertPricingSnapshotDropped(t *testing.T) {
	t.Helper()
	updatePricingLock.Lock()
	defer updatePricingLock.Unlock()
	assert.Nil(t, pricingMap, "pricing snapshot must be dropped")
	assert.Nil(t, pricingChannelsList, "channel filter snapshot must be dropped")
	assert.Nil(t, vendorsList, "vendor snapshot must be dropped")
	assert.True(t, lastGetPricingTime.IsZero(), "snapshot timestamp must be reset")
}

// TestChannelPricingRowWriteDropsPricingSnapshot 锁住一条真实故障：
// channel_model_pricing 写入后只清了 channelPricingCache，没有清 /api/pricing
// 的 60 秒整表快照，于是数据库已经是新价、定价页与折扣角标却继续按旧表达式
// 渲染，最多持续一分钟。批量定价从 0.3 改到 0.7 再改回 0.3 时，comparison
// 接口持续返回上一轮的 0.7 就是这个窗口。
func TestChannelPricingRowWriteDropsPricingSnapshot(t *testing.T) {
	setupChannelModelPricingDB(t)
	input, output := 1.0, 2.0
	identity := ChannelPricingIdentity{ChannelId: 7, Provider: "test", ModelName: "snapshot-model"}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 7, Provider: "test", ModelName: "snapshot-model",
		Currency: "USD", Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)

	seedPricingSnapshot(t)
	require.NoError(t, SetChannelInternalPricingFor(identity, ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
	}))
	assertPricingSnapshotDropped(t)

	seedPricingSnapshot(t)
	require.NoError(t, SetChannelInternalPricingWithAudit(identity, ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(&output), OutputUSDPerMillion: MoneyFromFloatPtr(&input),
	}, "", ChannelPricingHistory{Source: "manual"}))
	assertPricingSnapshotDropped(t)
}

// TestBulkChannelPricingInvalidationDropsPricingSnapshot 覆盖批量路径：
// 批量定价逐条写入后由 InvalidateChannelPricingCache 统一清全表，它同样
// 必须把整表快照一起清掉，否则批量改价后定价页仍显示旧价。
func TestBulkChannelPricingInvalidationDropsPricingSnapshot(t *testing.T) {
	seedPricingSnapshot(t)
	InvalidateChannelPricingCache()
	assertPricingSnapshotDropped(t)
}

// TestFullPricingCacheInvalidationDropsPricingSnapshot 保证 InvalidatePricingCache
// 复用的清理函数与快照字段集合一致：新增快照字段却漏清会让全量失效失效。
func TestFullPricingCacheInvalidationDropsPricingSnapshot(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	// 全量失效要把八维版本写进共享 epoch 行，缺少该表时它会如实返回错误。
	require.NoError(t, db.AutoMigrate(&PricingCacheEpochRow{}))
	seedPricingSnapshot(t)
	require.NoError(t, InvalidatePricingCacheWithError())
	assertPricingSnapshotDropped(t)
}

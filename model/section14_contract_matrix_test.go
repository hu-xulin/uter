/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
)

func jsonUnmarshalSection14(raw string, target any) error {
	return json.Unmarshal([]byte(raw), target)
}

func errorsIsCAS(err error) bool {
	return errors.Is(err, ErrChannelPublishCASFailed)
}

func setupSection14DB(t *testing.T, tables ...any) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(tables...))
	// sqlite :memory: 每个连接是独立数据库；CAS 并发测试必须共用单连接，
	// 否则不同 goroutine 看到的是不同空库。
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
}

// TestSection14OfficialPriceZeroAndNonFiniteRejected 覆盖 §14「官方价为 0 /
// NaN / Inf 拒绝」。Money 的不可表示值统一归零，零金额不得进入证据链。
func TestSection14OfficialPriceZeroAndNonFiniteRejected(t *testing.T) {
	for _, value := range []float64{0, math.NaN(), math.Inf(1), math.Inf(-1)} {
		price := MoneyFromFloat(value)
		assert.False(t, moneyPositive(&price), "price %v must be rejected", value)
	}

	record := ChannelOfficialPricingRecord{
		ChannelId: 1, ModelName: "zero-price", ModelProvider: "test-provider",
		Currency: "USD", FetchedAt: time.Now().Unix(), Source: "official",
		OfficialPricing:   `{"input":0}`,
		NormalizedPricing: fmt.Sprintf(`{"currency":"USD","unit":"per_1m_token","source":"official","fetched_at":%d,"tiers":[{"range_name":"default","input_per_million_usd":0}]}`, time.Now().Unix()),
	}
	applyOfficialPriceEvidence(&record, nil)
	var view ChannelOfficialPricing
	require.NoError(t, jsonUnmarshalSection14(record.NormalizedPricing, &view))
	assert.Empty(t, view.Evidence, "a zero official price must not produce evidence")
	assert.NotEqual(t, string(PriceVerificationVerified), view.VerificationStatus)
}

// TestSection14HundredFoldIncreaseRequiresReview 覆盖 §14「官方价突然上涨
// 100 倍」：必须判为 DIFFERENCE 并落到 NEEDS_REVIEW，不得静默采用新价。
func TestSection14HundredFoldIncreaseRequiresReview(t *testing.T) {
	old := OfficialPriceEvidence{
		ModelKey: "test:model", Dimension: DimensionInput, SourceType: "official",
		// §10.3：身份字段必须先于金额成立，否则属于待复核证据而不是可比较价格。
		TierKey: "default", BillingUnit: "per_1m_token",
		RawCurrency: "USD", RawUnit: "per_1m_token", NormalizedUSD: "1",
		EffectiveFrom: 100,
	}
	current := old
	current.NormalizedUSD = "100"
	current.EffectiveFrom = 200

	result := (PriceConsistencyGuard{}).Compare(old, current)
	assert.Equal(t, ConsistencyDifference, result.Outcome)
	assert.True(t, IsBlocking(result), "a 100x jump must block automatic adoption")
}

// TestSection14StaleHistoryNeverBecomesCurrent 覆盖 §14「历史价格过期」：
// 即使历史上 VERIFIED，过期后只能是 LAST_KNOWN_GOOD/STALE，不得冒充当前价。
func TestSection14StaleHistoryNeverBecomesCurrent(t *testing.T) {
	// VERIFIED 本身就是当前验证态，不依赖历史；knownGood 只在 STALE 时
	// 用于区分 LAST_KNOWN_GOOD 与 STALE。
	assert.Equal(t, PriceFreshnessCurrentVerified, ResolvePriceFreshness(PriceVerificationVerified, true))
	assert.Equal(t, PriceFreshnessCurrentVerified, ResolvePriceFreshness(PriceVerificationVerified, false))
	// 过期状态即使有 last-known-good 也只能降级，不得回到 CURRENT_VERIFIED。
	for _, knownGood := range []bool{true, false} {
		state := ResolvePriceFreshness(PriceVerificationStale, knownGood)
		assert.NotEqual(t, PriceFreshnessCurrentVerified, state)
		assert.False(t, state.CanPublish(), "stale with knownGood=%v must not publish", knownGood)
	}
	assert.Equal(t, PriceFreshnessLastKnownGood, ResolvePriceFreshness(PriceVerificationStale, true))
}

// TestSection14DerivedRatioNeverOfficial 覆盖 §14「官方价 × 倍率推导渠道
// 报价」与 H1：推导价只能是 UPSTREAM_QUOTE + UNVERIFIED，不得晋升官方价。
func TestSection14DerivedRatioNeverOfficial(t *testing.T) {
	for _, kind := range []string{"OFFICIAL_RATIO", "RATIO_ONLY", "DERIVED_FROM_RATIOS", "HISTORICAL_SNAPSHOT"} {
		info := ClassifyPriceKind(kind)
		assert.Equal(t, PriceKindClassUpstreamQuote, info.Class, kind)
		assert.False(t, info.OfficialEligible, kind)
		assert.True(t, info.DerivedFromOfficial, kind)
	}
}

// TestSection14ConcurrentPublishCAS 覆盖 §14「并发两次发布 CAS 只有一个版本
// 生效」。事务内 WHERE status=0 保证第二个实例拿到 RowsAffected=0 并失败。
func TestSection14ConcurrentPublishCAS(t *testing.T) {
	setupSection14DB(t, &Channel{}, &Ability{})

	channel := Channel{Id: 92001, Name: "cas-draft", Type: 1}
	require.NoError(t, DB.Create(&channel).Error)
	// Channel.Status 有 gorm default:1，Create 会把零值改成 1；必须显式
	// 写回 0 才能构造草稿夹具。
	require.NoError(t, DB.Model(&Channel{}).Where("id = ?", 92001).Update("status", 0).Error)
	var before Channel
	require.NoError(t, DB.First(&before, 92001).Error)
	assert.Equal(t, 0, before.Status, "fixture must start as a draft")

	const contenders = 8
	results := make(chan error, contenders)
	var wg sync.WaitGroup
	for i := 0; i < contenders; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results <- ActivateChannelDraftWithAbilities(92001, map[string]any{
				"settings": fmt.Sprintf(`{"attempt":%d}`, i),
			})
		}(i)
	}
	wg.Wait()
	close(results)

	success, conflict := 0, 0
	for err := range results {
		switch {
		case err == nil:
			success++
		case errorsIsCAS(err):
			conflict++
		default:
			t.Errorf("unexpected publish error: %v", err)
		}
	}
	assert.Equal(t, 1, success, "exactly one concurrent publish must win")
	assert.Equal(t, contenders-1, conflict)

	var after Channel
	require.NoError(t, DB.First(&after, 92001).Error)
	assert.Equal(t, common.ChannelStatusEnabled, after.Status)
}

// TestSection14RollbackRejectsStaleActiveVersion 覆盖 §14「回滚时存在新人工
// 修改 → 不得覆盖」。回滚用 currentActiveVersion 做 CAS，版本号落后即拒绝。
func TestSection14RollbackRejectsStaleActiveVersion(t *testing.T) {
	setupSection14DB(t, &PricingRelease{})

	require.NoError(t, DB.Create(&PricingRelease{
		ReleaseID: "target-v1", ChannelID: 92002, Version: 1,
		Status: PricingReleaseStatusStaged, CreatedAt: time.Now().Unix(),
	}).Error)
	require.NoError(t, DB.Create(&PricingRelease{
		ReleaseID: "current-v3", ChannelID: 92002, Version: 3,
		Status: PricingReleaseStatusActive, CreatedAt: time.Now().Unix(),
	}).Error)

	// 调用方看到的是 v2，但库里已经有 v3（新人工修改/新发布）→ 必须拒绝。
	_, err := RollbackPricingRelease(DB, 92002, "target-v1", 2)
	require.ErrorIs(t, err, ErrPricingReleaseVersionConflict)

	var count int64
	require.NoError(t, DB.Model(&PricingRelease{}).Where("channel_id = ?", 92002).Count(&count).Error)
	assert.Equal(t, int64(2), count, "a rejected rollback must not create a release row")

	// 版本一致时允许回滚，且新版本必须单调递增。
	rolled, err := RollbackPricingRelease(DB, 92002, "target-v1", 3)
	require.NoError(t, err)
	assert.Greater(t, rolled.Version, int64(3))
	assert.Equal(t, "target-v1", rolled.RolledBackFrom)
}

// TestSection14PurchaseCostNeverUsesSaleGroupRatio 以静态守卫验证 §14
// 「Uter 用户分组倍率误用于采购成本 → 测试失败」：采购成本写入函数体
// 不得出现销售侧倍率组合入口。分组倍率只允许作用于销售价层。
func TestSection14PurchaseCostNeverUsesSaleGroupRatio(t *testing.T) {
	entries, err := os.ReadDir(".")
	require.NoError(t, err)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		raw, err := os.ReadFile(entry.Name())
		require.NoError(t, err)
		source := string(raw)
		if !strings.Contains(source, "PurchasePricing =") {
			continue
		}
		// 只看包含采购成本写入的函数体，不能扫整个文件：
		// ResolveChannelUsageDiscountFor 的定义本身也在同一文件里。
		for _, body := range strings.Split(source, "\nfunc ")[1:] {
			if !strings.Contains(body, "PurchasePricing =") {
				continue
			}
			for _, forbidden := range []string{
				"ComposeSaleQuotaRatio(", "userGroupRatio", "GroupRatioInfo",
			} {
				assert.NotContains(t, body, forbidden,
					"%s writes purchase cost and must not reference sale-layer ratio %s",
					entry.Name(), forbidden)
			}
		}
	}
}

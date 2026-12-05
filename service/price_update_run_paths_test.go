package service

import (
	"context"
	"os"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// TestAllAutomaticPricingPathsTrackRuns 是 §15.3 的静态回归锁：
// 四条自动同步路径必须全部走同一套 run 追踪辅助函数，禁止再出现
// 「只有 generic 有 run、其它路径裸发布」的回退。
func TestAllAutomaticPricingPathsTrackRuns(t *testing.T) {
	cases := []struct {
		file              string
		markers           []string
		runIdentityMarker string
	}{
		{
			file: "generic_upstream_pricing.go",
			runIdentityMarker: "withPriceUpdateRunID(ctx, run.RunID)",
			markers: []string{
				"BeginPriceUpdateRun(",
				"MarkPriceUpdatePublished(",
				"CompletePriceUpdateRun(",
				"MarkPriceUpdateRunFailure(",
			},
		},
		{
			file: "uterapi_upstream_task.go",
			runIdentityMarker: "withPriceUpdateRunID(ctx, run.RunID)",
			markers: []string{
				"BeginPriceUpdateRun(",
				"MarkPriceUpdatePublished(",
				"CompletePriceUpdateRun(",
				"MarkPriceUpdateRunFailure(",
			},
		},
		{
			file: "bailian_upstream_task.go",
			runIdentityMarker: "SourceRunID: run.RunID",
			markers: []string{
				"BeginPriceUpdateRun(",
				"MarkPriceUpdatePublished(",
				"CompletePriceUpdateRun(",
				"MarkPriceUpdateRunFailure(",
			},
		},
		{
			file: "uterroute_upstream_task.go",
			runIdentityMarker: "runs[channel.Id].RunID",
			markers: []string{
				"BeginPriceUpdateRun(",
				"MarkPriceUpdatePublished(",
				"CompletePriceUpdateRun(",
				"MarkPriceUpdateRunFailure(",
			},
		},
	}
	for _, tt := range cases {
		t.Run(tt.file, func(t *testing.T) {
			raw, err := os.ReadFile(tt.file)
			require.NoError(t, err)
			source := string(raw)
			for _, marker := range tt.markers {
				require.Contains(t, source, marker)
			}
			require.Contains(t, source, tt.runIdentityMarker, "sync task must pass its exact run identity to the price writer")
		})
	}
	// Uter Route uses a provider-specific activation transaction, so it must
	// explicitly call the shared frozen-snapshot guard before that transaction.
	routeCommit, err := os.ReadFile("uterroute_pricing_version_commit.go")
	require.NoError(t, err)
	require.Contains(t, string(routeCommit), "GuardActiveRunBeforeAutomaticPublish(")
	require.Contains(t, string(routeCommit), "candidate.IdentityCommit")
	require.Contains(t, string(routeCommit), "ChannelConfigFingerprint(&live)")
	routeTask, err := os.ReadFile("uterroute_upstream_task.go")
	require.NoError(t, err)
	require.Contains(t, string(routeTask), "CommitUterRoutePricingVersionWithIdentity(")
	require.Contains(t, string(routeTask), "runs[channel.Id].RunID")
	require.Contains(t, string(routeCommit), "SourceRunID:  firstNonEmptyRunID(sourceRunIDs)")
	genericPricing, err := os.ReadFile("generic_upstream_pricing.go")
	require.NoError(t, err)
	require.Contains(t, string(genericPricing), "CommitUterRoutePricingVersionWithIdentity(")
	require.Contains(t, string(genericPricing), "priceUpdateRunIDFromContext(ctx)")
	require.Contains(t, string(genericPricing), "withPriceUpdateRunID(ctx, run.RunID)")
}

// TestUterAPISyncTracksRealRun 验证 run 追踪不是静态标记：真实同步后
// 数据库必须留下已完成的 run，且冻结快照与配置哈希可回读。
func TestUterAPISyncTracksRealRun(t *testing.T) {
	db := setupUterAPIFixDB(t)
	require.NoError(t, db.AutoMigrate(&model.PriceUpdateRun{}))

	model.WaitCacheSyncForTest()
	redisServer := miniredis.RunT(t)
	prevEnabled, prevRDB := common.RedisEnabled, common.RDB
	common.RedisEnabled = true
	common.RDB = redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() {
		model.WaitCacheSyncForTest()
		common.RedisEnabled = prevEnabled
		common.RDB = prevRDB
	})

	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	RunUterAPIUpstreamSyncOnce(context.Background())

	var latest model.PriceUpdateRun
	require.NoError(t, db.Where("channel_id = ?", channel.Id).Order("id desc").First(&latest).Error)
	require.NotEmpty(t, latest.RunID)
	require.NotEmpty(t, latest.ConfigHash)
	snapshot, err := latest.DecodeSnapshot()
	require.NoError(t, err)
	require.Equal(t, channel.Id, snapshot.ChannelID)
	require.Equal(t, latest.ConfigHash, snapshot.ConfigHash)
	require.Contains(t, []model.PriceUpdateRunStatus{
		model.RunCompleted, model.RunPartiallyCompleted,
	}, latest.Status)
	rows, err := model.ListChannelModelPricing(channel.Id)
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	require.Equal(t, latest.RunID, rows[0].SourceRunID,
		"price row must point to this exact run, not the static task family name")
}

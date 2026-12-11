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
			file:              "generic_upstream_pricing.go",
			runIdentityMarker: "withPriceUpdateRunID(ctx, run.RunID)",
			markers: []string{
				"BeginPriceUpdateRun(",
				"MarkPriceUpdatePublished(",
				"CompletePriceUpdateRun(",
				"MarkPriceUpdateRunFailure(",
			},
		},
		{
			file:              "uterapi_upstream_task.go",
			runIdentityMarker: "withPriceUpdateRunID(ctx, run.RunID)",
			markers: []string{
				"BeginPriceUpdateRun(",
				"MarkPriceUpdatePublished(",
				"CompletePriceUpdateRun(",
				"MarkPriceUpdateRunFailure(",
			},
		},
		{
			file:              "bailian_upstream_task.go",
			runIdentityMarker: "SourceRunID: run.RunID",
			markers: []string{
				"BeginPriceUpdateRun(",
				"MarkPriceUpdatePublished(",
				"CompletePriceUpdateRun(",
				"MarkPriceUpdateRunFailure(",
			},
		},
		{
			file:              "uterroute_upstream_task.go",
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
	// UterRoute (65) owns an isolated snapshot/version write path and MUST NOT
	// enter the shared Uter catalog engine. The shared engine may not call the
	// dedicated commit; the dedicated task file must; the main program must
	// start the dedicated scheduled task. Historical compatibility helpers may
	// remain, but the active path is the isolated one.
	genericPricing, err := os.ReadFile("generic_upstream_pricing.go")
	require.NoError(t, err)
	require.NotContains(t, string(genericPricing), "CommitUterRoutePricingVersionWithIdentity(")
	require.NotContains(t, string(genericPricing), "UterRouteChannelPricingRecordsWithMapping(")
	require.NotContains(t, string(genericPricing), "UterRouteChannelPricingRecordsForAllGroupsWithMapping(")
	require.Contains(t, string(genericPricing), "priceUpdateRunIDFromContext(ctx)")
	require.Contains(t, string(genericPricing), "withPriceUpdateRunID(ctx, run.RunID)")
	require.Contains(t, string(genericPricing), "case constant.ChannelTypeUterRoute: // Uter-Router (优特-精选) — dedicated sync path")
	preview, err := os.ReadFile("channel_price_preview.go")
	require.NoError(t, err)
	require.Contains(t, string(preview), "UterRouteChannelPricingRecordsForAllGroupsWithMapping(")
	require.NotContains(t, string(preview), "UterRouteChannelPricingRecordsWithMapping(")
	routeTask, err := os.ReadFile("uterroute_upstream_task.go")
	require.NoError(t, err)
	require.Contains(t, string(routeTask), "CommitUterRoutePricingVersionWithIdentity(")
	require.Contains(t, string(routeTask), "runs[channel.Id].RunID")
	mainSource, err := os.ReadFile("../main.go")
	require.NoError(t, err)
	require.Contains(t, string(mainSource), "go service.UterRouteUpstreamSyncTask()")

	// Manual sync and create-wizard bootstrap are also write paths. Both must
	// enter the dedicated Uter Route task; the shared Uter catalog writer must
	// not appear in this controller at all.
	controllerSource, err := os.ReadFile("../controller/upstream_pricing.go")
	require.NoError(t, err)
	require.Contains(t, string(controllerSource), "RunUterRouteBootstrapSyncForChannelWithGroup(")
	require.Contains(t, string(controllerSource), "RunUterRouteUpstreamSyncForChannelWithGroup(")
	require.NotContains(t, string(controllerSource), "SyncUterAPIChannelPricing(")
	require.NotContains(t, string(controllerSource), "RefreshUterAPIChannelPricing(")
}

// TestUterAPISyncTracksRealRun 验证 run 追踪不是静态标记：真实同步后
// 数据库必须留下已完成的 run，且冻结快照与配置哈希可回读。
func TestUterAPISyncTracksRealRun(t *testing.T) {
	db := setupUterAPIFixDB(t)
	require.NoError(t, db.AutoMigrate(&model.PriceUpdateRun{}, &model.ChannelSetting{}))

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

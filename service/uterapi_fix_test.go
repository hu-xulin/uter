package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/glebarez/sqlite"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

const uterAPIFixPricing = `{"success":true,"data":[
	{"model_name":"model-a","enable_groups":["Group A"],"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 2 + c * 10)","pricing_version":"v1"},
	{"model_name":"model-b","enable_groups":["Group B"],"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 3 + c * 15)","pricing_version":"v1"}
],"group_ratio":{"Group A":0.8,"Group B":0.7},"group_display":{"Group A":{"name":"Group A Display"}},"quota_per_unit":500000}`

func setupUterAPIFixDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelSetting{}, &model.ChannelModelPricing{},
		&model.ChannelPricingHistory{},
		&model.ChannelSyncState{}, &model.Option{}, &model.BillingPriceSnapshot{},
		&model.BillingCostBreakdown{}, &model.BillingFinancialLedger{},
		&model.SystemTask{}, &model.SystemTaskLock{}, &model.PricingRelease{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	previousFX := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousFX })
	return db
}

func newUterAPIFixServer(t *testing.T, pricingByKey map[string]string, modelsByKey map[string][]string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch r.URL.Path {
		case "/api/pricing":
			payload, ok := pricingByKey[auth]
			if !ok {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(payload))
		case "/v1/models":
			ids, ok := modelsByKey[auth]
			if !ok {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			items := make([]map[string]string, 0, len(ids))
			for _, id := range ids {
				items = append(items, map[string]string{"id": id})
			}
			encoded, err := common.Marshal(map[string]any{"data": items})
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write(encoded)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func newUterAPIFixChannel(db *gorm.DB, baseURL string, models string, group string) *model.Channel {
	channel := &model.Channel{
		Type:    constant.ChannelTypeUterAPI,
		Name:    "Uter-API fix",
		BaseURL: &baseURL,
		Key:     "sk-fix",
		Models:  models,
		Group:   "default",
		Status:  common.ChannelStatusEnabled,
	}
	if err := db.Create(channel).Error; err != nil {
		panic(err)
	}
	if err := SetGenericUpstreamBillingGroup(channel.Id, group); err != nil {
		panic(err)
	}
	return channel
}

func TestDiscoverAuthorizedUterAPIModelsRequiresAllKeysToAgree(t *testing.T) {
	conflict := newUterAPIFixServer(t, map[string]string{
		"sk-1": uterAPIFixPricing,
		"sk-2": strings.Replace(uterAPIFixPricing, `"Group A":0.8`, `"Group A":0.5`, 1),
	}, map[string][]string{"sk-1": {"model-a"}, "sk-2": {"model-a"}})

	_, err := DiscoverAuthorizedUterAPIModels(context.Background(), conflict.URL, "Group A", []string{"sk-1", "sk-2"})
	require.ErrorContains(t, err, "inconsistent ratios")

	subset := newUterAPIFixServer(t, map[string]string{
		"sk-1": uterAPIFixPricing,
		"sk-2": strings.Replace(uterAPIFixPricing, `"Group A"],"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 2`, `"Group A"],"billing_mode":"tiered_expr","billing_expr":"tier(\"base\", p * 2`, 1),
	}, map[string][]string{"sk-1": {"model-a", "model-b"}, "sk-2": {"model-a"}})
	// Remove model-a from Group B in the second key: only model-a remains
	// authorized for Group A in both documents, and both keys see it.
	subsetPayload := strings.Replace(uterAPIFixPricing, `{"model_name":"model-b","enable_groups":["Group B"]`, `{"model_name":"model-b","enable_groups":[]`, 1)
	subset = newUterAPIFixServer(t, map[string]string{"sk-1": uterAPIFixPricing, "sk-2": subsetPayload},
		map[string][]string{"sk-1": {"model-a", "model-b"}, "sk-2": {"model-a", "model-b"}})
	models, err := DiscoverAuthorizedUterAPIModels(context.Background(), subset.URL, "Group A", []string{"sk-1", "sk-2"})
	require.NoError(t, err)
	assert.Equal(t, []string{"model-a"}, models)
}

// TestFetchChannelParityCatalogUsesAuthorizedUterAPISubset locks the catalog
// universe used by both the manual parity endpoint and the post-sync verifier.
// The account-wide document contains Group B's model, but a Group A channel
// must not be told that it has no Uter pricing row for it.
func TestFetchChannelParityCatalogUsesAuthorizedUterAPISubset(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	channel := newUterAPIFixChannel(db, server.URL, "model-a,model-b", "Group A")

	models, err := FetchChannelParityCatalog(context.Background(), channel)
	require.NoError(t, err)
	assert.Equal(t, []string{"model-a"}, models)
	assert.NotContains(t, models, "model-b", "another group's model must not be counted as missing")
}

func TestFetchChannelParityCatalogFailsClosedWithoutBillingGroup(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	base := server.URL
	channel := &model.Channel{
		Type: constant.ChannelTypeUterAPI, Name: "no group", BaseURL: &base,
		Key: "sk-fix", Status: common.ChannelStatusEnabled,
	}
	require.NoError(t, db.Create(channel).Error)

	models, err := FetchChannelParityCatalog(context.Background(), channel)
	require.ErrorContains(t, err, "billing group is not configured")
	assert.Empty(t, models, "no catalog claim may be made without an authorized group")
}

func TestFetchChannelParityCatalogFailsClosedWithoutKey(t *testing.T) {
	db := setupUterAPIFixDB(t)
	base := "https://uter.example.invalid"
	channel := &model.Channel{
		Type: constant.ChannelTypeUterAPI, Name: "no key", BaseURL: &base,
		Status: common.ChannelStatusEnabled,
	}
	require.NoError(t, db.Create(channel).Error)
	require.NoError(t, SetGenericUpstreamBillingGroup(channel.Id, "Group A"))

	models, err := FetchChannelParityCatalog(context.Background(), channel)
	require.ErrorContains(t, err, "no usable API key")
	assert.Empty(t, models, "a channel without a usable key cannot claim catalog parity")
}

func TestNormalizeParityRowsForChannelResolvesAliasesForUterAPI(t *testing.T) {
	db := setupUterAPIFixDB(t)
	base := "https://uter.example.invalid"
	mapping := `{"alias-a":"model-a"}`
	channel := &model.Channel{
		Type: constant.ChannelTypeUterAPI, Name: "mapping", BaseURL: &base, ModelMapping: &mapping,
	}
	require.NoError(t, db.Create(channel).Error)
	rows := []model.ChannelModelPricing{{ModelName: "alias-a"}}

	out := NormalizeParityRowsForChannel(channel, rows)
	require.Equal(t, "model-a", out[0].ModelName)
	assert.Equal(t, "alias-a", rows[0].ModelName, "an audit must not mutate stored pricing rows")
}

// Service callers may pass an API response projection with the secret Key
// masked. The sync must load endpoint and enabled keys from the persisted row,
// then fetch and commit under that same identity snapshot.
func TestUterAPISyncUsesPersistedKeyWhenCallerProjectionIsMasked(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	masked := *channel
	masked.Key = ""
	written, _, _, err := SyncUterAPIChannelPricing(context.Background(), &masked, "Group A")
	require.NoError(t, err)
	require.Equal(t, 1, written)
	rows, err := model.ListChannelModelPricing(channel.Id)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "model-a", rows[0].ModelName)
}

func TestUterAPIRefreshKeepsOfficialOnlyWhenSalePriceWasRemoved(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	written, _, _, err := SyncUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	require.Equal(t, 1, written)
	require.NoError(t, db.Model(&model.ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", channel.Id, "model-a").
		Updates(map[string]any{
			"internal_pricing": "",
			"pricing_owner":    "",
			"pricing_status":   model.ChannelPricingStatusOfficialOnly,
		}).Error)

	written, _, _, _, err = RefreshUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	require.Equal(t, 1, written)
	rows, err := model.ListChannelModelPricing(channel.Id)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, model.ChannelPricingStatusOfficialOnly, rows[0].PricingStatus)
	assert.Empty(t, rows[0].InternalPricing)
}

// 编辑重验证必须重新派生 AUTO 售价，与定时刷新「保持 official_only」的分工
// 相反。否则分组倍率改写来源后 owner=AUTO，编辑重定价用 Refresh 会清空售价，
// 使渠道永久停在 pending/disabled。
func TestUterAPIReverifyReDerivesSalePrice(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	// 先清掉售价，模拟 owner=AUTO 的行被上次 Refresh 清空后的状态。
	_, _, _, err := SyncUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	require.NoError(t, db.Model(&model.ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", channel.Id, "model-a").
		Updates(map[string]any{
			"internal_pricing": "",
			"pricing_owner":    "",
			"pricing_status":   model.ChannelPricingStatusOfficialOnly,
		}).Error)

	written, err := ReverifyUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	require.Equal(t, 1, written)
	rows, err := model.ListChannelModelPricing(channel.Id)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.NotEmpty(t, rows[0].InternalPricing, "编辑重验证应重新派生可计费售价")
	assert.Equal(t, model.ChannelPricingStatusConfigured, rows[0].PricingStatus)
}

// 编辑重验证只重建 AUTO 价；配置价格面板由手工规则写入的 BATCH 价属于显式
// 授权，不能被重新派生覆盖，否则自动更新会绕过用户手工配置的价格规则。
func TestUterAPIReverifyPreservesBatchPanelPrice(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	_, _, _, err := SyncUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)

	const batchInternal = `{"mode":"per_1m_token","input_per_million_usd":1.25,"output_per_million_usd":2.5,"source":"batch"}`
	require.NoError(t, db.Model(&model.ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", channel.Id, "model-a").
		Updates(map[string]any{
			"internal_pricing": batchInternal,
			"pricing_owner":    model.ChannelPricingOwnerBatch,
			"pricing_status":   model.ChannelPricingStatusConfigured,
		}).Error)

	written, err := ReverifyUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	require.Equal(t, 1, written)
	rows, err := model.ListChannelModelPricing(channel.Id)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.JSONEq(t, batchInternal, rows[0].InternalPricing, "编辑重验证不得覆盖手工面板规则写入的售价")
	assert.Equal(t, model.ChannelPricingOwnerBatch, rows[0].PricingOwner)
	assert.Equal(t, model.ChannelPricingStatusConfigured, rows[0].PricingStatus)
}

func TestUterAPISyncParksModelWhoseGroupAuthorizationWasRemoved(t *testing.T) {
	db := setupUterAPIFixDB(t)
	payload := strings.Replace(uterAPIFixPricing,
		`{"model_name":"model-b","enable_groups":["Group B"]`,
		`{"model_name":"model-b","enable_groups":[]`, 1)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": payload},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a,model-b", "Group A")
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId:         channel.Id,
		Provider:          "uterapi",
		ModelName:         "model-b",
		Currency:          "USD",
		NormalizedPricing: `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base","input_per_million_usd":3,"output_per_million_usd":15,"unit":"per_1m_token"}]}`,
		InternalPricing:   `{"mode":"tiered_expr","billing_expr":"p * 3","source":"newapi-expression","updated_at":1}`,
		PricingSource:     "newapi:/api/pricing",
		PricingOwner:      model.ChannelPricingOwnerAuto,
		PricingStatus:     model.ChannelPricingStatusConfigured,
		FetchedAt:         1,
		UpdatedAt:         1,
		LifecycleStatus:   model.ChannelModelLifecycleActive,
	}).Error)

	_, _, _, err := SyncUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	rows, err := model.ListChannelModelPricing(channel.Id)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	byName := map[string]model.ChannelModelPricing{}
	for _, row := range rows {
		byName[row.ModelName] = row
	}
	require.Equal(t, model.ChannelPricingStatusConfigured, byName["model-a"].PricingStatus)
	assert.NotEmpty(t, byName["model-a"].InternalPricing)
	require.Equal(t, model.ChannelPricingStatusNeedsReview, byName["model-b"].PricingStatus)
	assert.Empty(t, byName["model-b"].InternalPricing)
}

// 分组倍率非 1 时 Uter-API 售价来源被改写为 "uterapi:/api/pricing#group=..."。
// 失去分组授权时该自动价必须被清除，不能因来源前缀不识别而被当作人工价保留。
func TestUterAPISyncClearsGroupRatioSourcePriceOnAuthRemoval(t *testing.T) {
	db := setupUterAPIFixDB(t)
	payload := strings.Replace(uterAPIFixPricing,
		`{"model_name":"model-b","enable_groups":["Group B"]`,
		`{"model_name":"model-b","enable_groups":[]`, 1)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": payload},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-b", "Group B")
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId:         channel.Id,
		Provider:          "uterapi",
		ModelName:         "model-b",
		Currency:          "USD",
		NormalizedPricing: `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base","input_per_million_usd":3,"output_per_million_usd":15,"unit":"per_1m_token"}]}`,
		InternalPricing:   `{"mode":"tiered_expr","billing_expr":"p * 3 * 0.7","source":"uterapi:/api/pricing#group=Group B","updated_at":1}`,
		PricingSource:     "uterapi:/api/pricing",
		PricingOwner:      model.ChannelPricingOwnerAuto,
		PricingStatus:     model.ChannelPricingStatusConfigured,
		FetchedAt:         1,
		UpdatedAt:         1,
		LifecycleStatus:   model.ChannelModelLifecycleActive,
	}).Error)

	// 唯一模型失权时同步返回错误（无法派生可售价），但清价/待审标记发生在
	// 返回之前，fail-closed 仍必须生效。
	_, _, _, _ = SyncUterAPIChannelPricing(context.Background(), channel, "Group B")
	row, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{ChannelId: channel.Id, ModelName: "model-b"})
	require.NoError(t, err)
	require.Equal(t, model.ChannelPricingStatusNeedsReview, row.PricingStatus)
	assert.Empty(t, row.InternalPricing, "失权的自动价必须被清除，不得继续计费")
}

func TestPreviewUterAPIPriceCatalogUsesAuthenticatedCatalogWhenKeysProvided(t *testing.T) {
	setupUterAPIFixDB(t)
	publicPayload := strings.Replace(uterAPIFixPricing, `"Group A":0.8`, `"Group A":0.5`, 1)
	server := newUterAPIFixServer(t,
		map[string]string{"": publicPayload, "sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL

	preview, err := PreviewUterAPIPriceCatalog(context.Background(), "Group A", "sk-fix")
	require.NoError(t, err)
	assert.InDelta(t, 0.8, preview.Ratio, 1e-12)
	assert.Equal(t, "Group A Display", preview.GroupName)
	assert.True(t, preview.Authenticated)
	require.Len(t, preview.Records, 1)
	assert.Equal(t, "model-a", preview.Records[0].ModelName)

	publicPreview, err := PreviewUterAPIPriceCatalog(context.Background(), "Group A")
	require.NoError(t, err)
	assert.InDelta(t, 0.5, publicPreview.Ratio, 1e-12)
	assert.False(t, publicPreview.Authenticated)
}

func TestRunUterAPIUpstreamSyncOnceRefreshesStalePrices(t *testing.T) {
	db := setupUterAPIFixDB(t)
	// The cross-instance sync lock now fails closed without Redis. Supply a
	// real (in-process) Redis so this test exercises the production path
	// instead of relying on the old fail-open behaviour.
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

	_, _, _, err := SyncUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	stale := time.Now().Add(-72 * time.Hour).Unix()
	require.NoError(t, db.Model(&model.ChannelModelPricing{}).
		Where("channel_id = ?", channel.Id).Update("fetched_at", stale).Error)

	RunUterAPIUpstreamSyncOnce(context.Background())

	rows, err := model.ListChannelModelPricing(channel.Id)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Greater(t, rows[0].FetchedAt, stale)
	assert.Greater(t, uterAPISyncStateFor(channel.Id), int64(0))
	assert.Zero(t, genericSyncStateFor(channel.Id))
}

func TestUterAPISyncStateAndBackoffAreIsolatedFromGeneric(t *testing.T) {
	setupUterAPIFixDB(t)
	const channelID = 4242
	now := time.Unix(1_000_000, 0)

	setGenericSyncState(channelID, 100)
	setUterAPISyncState(channelID, 200)
	assert.Equal(t, int64(100), genericSyncStateFor(channelID))
	assert.Equal(t, int64(200), uterAPISyncStateFor(channelID))

	recordGenericSyncFailure(channelID, now)
	assert.True(t, genericBackoffActive(channelID, now))
	assert.False(t, uterAPIBackoffActive(channelID, now))

	recordUterAPISyncFailure(channelID, now)
	assert.True(t, uterAPIBackoffActive(channelID, now))
	clearUterAPISyncFailure(channelID)
	assert.False(t, uterAPIBackoffActive(channelID, now))
	assert.True(t, genericBackoffActive(channelID, now))
}

func TestUterAPIObservabilityEventsAreBoundedAndDeduplicated(t *testing.T) {
	setupUterAPIFixDB(t)
	now := time.Unix(1_700_000, 0)
	for i := 0; i < 205; i++ {
		AppendUterAPIObservabilityEvent(
			fmt.Sprintf("TYPE_%03d", i), "warn", 1, fmt.Sprintf("subject-%03d", i), "first", now,
		)
	}
	AppendUterAPIObservabilityEvent("TYPE_100", "warn", 1, "subject-100", "updated", now.Add(time.Second))

	events := loadUterAPIObservabilityEvents()
	require.Len(t, events, uterAPIObservabilityEventLimit)
	found := false
	for _, event := range events {
		if event.ID != "TYPE_100:1:subject-100" {
			continue
		}
		found = true
		assert.Equal(t, 2, event.Count)
		assert.Equal(t, "updated", event.Message)
	}
	assert.True(t, found)
}

func TestReportUterAPIExpiredPricesEmitsBillingGateReason(t *testing.T) {
	db := setupUterAPIFixDB(t)
	channel := newUterAPIFixChannel(db, "http://127.0.0.1", "model-a", "Group A")
	input, output := 2.0, 4.0
	internal, err := common.Marshal(model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  model.MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
	})
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId:       channel.Id,
		ModelName:       "model-a",
		Provider:        "uterapi",
		PricingStatus:   model.ChannelPricingStatusConfigured,
		PricingOwner:    model.ChannelPricingOwnerAuto,
		PricingSource:   "uterroute-official",
		InternalPricing: string(internal),
		FetchedAt:       time.Now().Add(-72 * time.Hour).Unix(),
		LifecycleStatus: model.ChannelModelLifecycleActive,
	}).Error)

	reportUterAPIExpiredPrices(channel.Id, "", time.Now())
	for _, event := range loadUterAPIObservabilityEvents() {
		if event.Type != UterAPIEventPriceExpired {
			continue
		}
		assert.Equal(t, "model-a", event.Subject)
		return
	}
	t.Fatal("PRICE_EXPIRED event was not recorded")
}

func TestUterAPIRefreshUsesHealthyKeySubsetButCreationStaysStrict(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-good": uterAPIFixPricing},
		map[string][]string{"sk-good": {"model-a"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL

	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")
	channel.Key = "sk-good\nsk-bad"
	require.NoError(t, db.Model(&model.Channel{}).Where("id = ?", channel.Id).Update("key", channel.Key).Error)

	strictChannel := *channel
	_, _, _, err := SyncUterAPIChannelPricing(context.Background(), &strictChannel, "Group A")
	require.Error(t, err, "creation must fail when any enabled key is unusable")

	written, _, _, _, err := RefreshUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	assert.Greater(t, written, 0)

	eventKey := UterAPIKeyHealthEventPrefix + fmt.Sprintf("%d", channel.Id)
	raw := strings.TrimSpace(common.GetOption(eventKey))
	require.NotEmpty(t, raw)
	var event UterAPIKeyHealthEvent
	require.NoError(t, common.UnmarshalJsonStr(raw, &event))
	assert.True(t, event.Degraded)
	assert.Equal(t, 2, event.EnabledKeys)
	assert.Equal(t, 1, event.HealthyKeys)
	require.Len(t, event.Unhealthy, 1)
	assert.Equal(t, uterAPIKeyFingerprint("sk-bad"), event.Unhealthy[0].Fingerprint)

	health := loadUterAPIKeyHealth(channel.Id)
	assert.Equal(t, uterAPIKeyHealthy, health[uterAPIKeyFingerprint("sk-good")].Status)
	assert.Equal(t, uterAPIKeyUnhealthy, health[uterAPIKeyFingerprint("sk-bad")].Status)

	observed := false
	for _, item := range loadUterAPIObservabilityEvents() {
		if item.Type != UterAPIEventKeyDegraded || item.ChannelID != channel.Id {
			continue
		}
		observed = true
		assert.Contains(t, item.Subject, uterAPIKeyFingerprint("sk-bad"))
	}
	assert.True(t, observed, "a degraded refresh must emit an observable event")
}

func TestUterAPIRefreshFailsClosedWithoutAnyHealthyKey(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{},
		map[string][]string{},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	_, _, _, _, err := RefreshUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.Error(t, err)

	eventKey := UterAPIKeyHealthEventPrefix + fmt.Sprintf("%d", channel.Id)
	raw := strings.TrimSpace(common.GetOption(eventKey))
	require.NotEmpty(t, raw)
	var event UterAPIKeyHealthEvent
	require.NoError(t, common.UnmarshalJsonStr(raw, &event))
	assert.Equal(t, 0, event.HealthyKeys)
	assert.True(t, event.Degraded)
}

func TestUterAPIVerificationHappensAtOperationBoundary(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	verifyKey := ChannelPricingAutoVerifyPrefix + fmt.Sprintf("%d", channel.Id)
	sentinel := `{"sentinel":true}`
	require.NoError(t, model.UpdateOption(verifyKey, sentinel))

	written, _, _, _, err := RefreshUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	assert.Greater(t, written, 0)
	assert.Equal(t, sentinel, common.GetOption(verifyKey), "refresh kernel must not verify by itself")

	_, _, _, err = SyncUterAPIChannelPricing(context.Background(), channel, "Group A")
	require.NoError(t, err)
	assert.NotEqual(t, sentinel, common.GetOption(verifyKey), "creation boundary must verify once")
}

func TestUterAPIOperationCacheReusesUpstreamSnapshots(t *testing.T) {
	setupUterAPIFixDB(t)
	var pricingCalls, modelCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if auth != "sk-fix" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/pricing":
			atomic.AddInt32(&pricingCalls, 1)
			_, _ = w.Write([]byte(uterAPIFixPricing))
		case "/v1/models":
			atomic.AddInt32(&modelCalls, 1)
			_, _ = w.Write([]byte(`{"data":[{"id":"model-a"},{"id":"model-b"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	ctx, _ := WithUterAPIUpstreamCache(context.Background())
	for i := 0; i < 2; i++ {
		models, err := DiscoverAuthorizedUterAPIModels(ctx, server.URL, "Group A", []string{"sk-fix"})
		require.NoError(t, err)
		assert.Equal(t, []string{"model-a"}, models)
	}
	assert.Equal(t, int32(1), atomic.LoadInt32(&pricingCalls))
	assert.Equal(t, int32(1), atomic.LoadInt32(&modelCalls))

	freshCtx, _ := WithUterAPIUpstreamCache(context.Background())
	models, err := DiscoverAuthorizedUterAPIModels(freshCtx, server.URL, "Group A", []string{"sk-fix"})
	require.NoError(t, err)
	assert.Equal(t, []string{"model-a"}, models)
	assert.Equal(t, int32(2), atomic.LoadInt32(&pricingCalls))
	assert.Equal(t, int32(2), atomic.LoadInt32(&modelCalls))
}

func TestAutoVerifyCatalogUsesAuthorizedSubsetForType64Channel(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server := newUterAPIFixServer(t,
		map[string]string{"sk-fix": uterAPIFixPricing},
		map[string][]string{"sk-fix": {"model-a", "model-b"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId: channel.Id, Provider: "uterapi", ModelName: "model-a", Currency: "USD",
	}).Error)

	// Only Group A's model-a is in the upstream catalogue for this key; model-b
	// exists in /v1/models but enable_groups excludes it from Group A.
	autoVerifyChannelCatalogWithContext(context.Background(), channel.Id)

	raw := common.GetOption(ChannelPricingCatalogVerifyPrefix + strconv.Itoa(channel.Id))
	require.NotEmpty(t, raw, "type-64 Uter-API channel must persist a catalog verification report")
	var report UpstreamParityReport
	require.NoError(t, common.UnmarshalJsonStr(raw, &report))
	assert.True(t, report.CatalogCompared, "report must be marked as compared against an upstream catalog")
	assert.Equal(t, 1, report.UpstreamModelCount, "catalog must be the authorized subset, not the whole account catalogue")
	assert.Zero(t, report.Summary[UpstreamParityModelMissing], "authorized model-a already has a pricing row")
}

func TestPreviewUterAPIPriceCatalogUsesDocumentQuotaBasis(t *testing.T) {
	setupUterAPIFixDB(t)
	// Pin the credit purchase-cost rate and FX so the assertion isolates the
	// document-level quota_per_unit conversion from operator FX settings.
	previousCreditRate := operation_setting.GetUterAPICreditPurchaseCostRate()
	operation_setting.SetUterAPICreditPurchaseCostRate(1)
	previousUSDExchangeRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() {
		operation_setting.SetUterAPICreditPurchaseCostRate(previousCreditRate)
		operation_setting.USDExchangeRate = previousUSDExchangeRate
	})
	payload := `{"success":true,"data":[{"model_name":"ratio-model","enable_groups":["Group A"],"model_ratio":1,"completion_ratio":2}],"group_ratio":{"Group A":1},"quota_per_unit":500000}`
	server := newUterAPIFixServer(t,
		map[string]string{"uterapi-preview-fixture": payload},
		map[string][]string{"uterapi-preview-fixture": {"ratio-model"}},
	)
	common.OptionMap[UterAPIUpstreamURLOption] = server.URL

	preview, err := PreviewUterAPIPriceCatalog(context.Background(), "Group A", "uterapi-preview-fixture")
	require.NoError(t, err)
	require.Len(t, preview.Records, 1)
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(preview.Records[0].NormalizedPricing, &view))
	// A gateway ratio is an upstream account quote, never a vendor-published
	// official reference. It must land in ChannelPrice with the document-level
	// quota basis applied, while the official Tiers side stays empty.
	assert.Equal(t, "CHANNEL_RATIO", view.PriceKind)
	assert.Empty(t, view.Tiers)
	require.NotNil(t, view.ChannelPrice)
	require.NotNil(t, view.ChannelPrice.InputPerMillionUSD)
	assert.InDelta(t, 2, view.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, view.ChannelPrice.OutputPerMillionUSD)
	assert.InDelta(t, 4, view.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)
	assert.False(t, view.NeedsReview, fmt.Sprintf("unexpected reasons: %v", view.ReviewReasons))
}

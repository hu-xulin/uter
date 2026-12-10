package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// setupModelSettingChannelTestDB seeds channel_settings and channels with
// deliberately different rows. If the model-settings channel tab ever reads
// the gateway channels table again, these assertions fail.
func setupModelSettingChannelTestDB(t *testing.T) {
	t.Helper()
	originalDB := DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelSetting{}, &Channel{}, &Ability{}))

	remark := "settings-page channel"
	dbSetting := ChannelSetting{
		Id: 7, Name: "设置页渠道", Type: 40, Group: "default", Status: 1,
		Models: "gpt-4o,claude-3,gpt-4o", Remark: &remark,
	}
	gwRemark := "gateway channel"
	gwChannel := Channel{
		Id: 99, Name: "网关渠道", Type: 1, Group: "internal", Status: 1,
		Models: "unrelated-model", Remark: &gwRemark,
	}
	require.NoError(t, db.Create(&dbSetting).Error)
	require.NoError(t, db.Create(&gwChannel).Error)
	DB = db
	t.Cleanup(func() { DB = originalDB })
}

func TestSearchModelSettingChannelsReadsChannelSettingsOnly(t *testing.T) {
	setupModelSettingChannelTestDB(t)

	items, total, err := SearchModelSettingChannels("", 0, 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	require.Equal(t, "设置页渠道", items[0].Name)
	require.Equal(t, 3, items[0].ModelCount, "逗号清单计数，同名模型各计一次")
}

func TestSearchModelSettingChannelsKeywordAndTypeFilters(t *testing.T) {
	setupModelSettingChannelTestDB(t)

	items, total, err := SearchModelSettingChannels("settings", 0, 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), total, "remark 参与搜索")
	require.Equal(t, "设置页渠道", items[0].Name)

	items, total, err = SearchModelSettingChannels("", 40, 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Equal(t, "设置页渠道", items[0].Name)

	items, total, err = SearchModelSettingChannels("", 1, 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(0), total, "type 过滤必须生效，且不能命中网关渠道")
	require.Empty(t, items)
}

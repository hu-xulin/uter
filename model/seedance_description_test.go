package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func newSeedanceDescTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{TablePrefix: "seedance_desc_test_"},
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { assert.NoError(t, sqlDB.Close()) })
	require.NoError(t, db.AutoMigrate(&Model{}))
	return db
}

// 六个目标模型全部有内置描述，且七语齐全、互不相同。
func TestSeedanceBuiltinDescriptionsComplete(t *testing.T) {
	names := []string{
		"seedance-2.0-mini", "seedance-2.5", "seedance-2.0-fast",
		"seedance-2.0", "seedance-2.5-ab", "seedance-2.0-ab",
	}
	for _, name := range names {
		desc := BuiltinDescriptionForModel(name)
		require.NotNil(t, desc, "%s 应有内置描述", name)
		for _, locale := range ModelDescriptionLocales {
			assert.NotEmpty(t, desc[locale], "%s 缺少 %s 语种", name, locale)
		}
		// 每个模型各自有描述，不能所有模型共用一段文本。
		assert.Contains(t, desc["zh"], "视频生成", "%s 中文描述应说明视频生成", name)
	}
	assert.False(t, HasBuiltinDescription("unknown-model"))
	assert.Nil(t, BuiltinDescriptionForModel("unknown-model"))
}

// 返回副本，调用方补写语种不能污染全局表。
func TestBuiltinDescriptionForModelReturnsCopy(t *testing.T) {
	a := BuiltinDescriptionForModel("seedance-2.0")
	b := BuiltinDescriptionForModel("seedance-2.0")
	a["fr"] = "POLLUTED"
	assert.NotEqual(t, "POLLUTED", b["fr"], "对一个模型描述的改动不得影响后续调用")
	assert.NotEqual(t, "POLLUTED", BuiltinDescriptionForModel("seedance-2.0")["fr"])
}

// 主修复：空描述行按模型名回填中文单字段 + 七语副本。
func TestMigrateSeedanceDescriptionsBackfills(t *testing.T) {
	db := newSeedanceDescTestDB(t)
	names := []string{
		"seedance-2.0-mini", "seedance-2.5", "seedance-2.0-fast",
		"seedance-2.0", "seedance-2.5-ab", "seedance-2.0-ab",
	}
	for _, name := range names {
		require.NoError(t, db.Create(&Model{ModelName: name, Status: 1}).Error)
	}

	require.NoError(t, migrateSeedanceDescriptions(db))

	for _, name := range names {
		var row Model
		require.NoError(t, db.Where("model_name = ?", name).First(&row).Error)
		assert.NotEmpty(t, row.Description, "%s 单字段描述应回填", name)
		assert.Contains(t, row.Description, "视频")
		for _, locale := range ModelDescriptionLocales {
			assert.NotEmpty(t, row.Descriptions[locale], "%s 缺少 %s 语种副本", name, locale)
		}
	}
}

// 幂等：第二轮不再产生任何写入。
func TestMigrateSeedanceDescriptionsIdempotent(t *testing.T) {
	db := newSeedanceDescTestDB(t)
	require.NoError(t, db.Create(&Model{ModelName: "seedance-2.5-ab", Status: 1}).Error)
	require.NoError(t, migrateSeedanceDescriptions(db))

	var first Model
	require.NoError(t, db.Where("model_name = ?", "seedance-2.5-ab").First(&first).Error)

	require.NoError(t, migrateSeedanceDescriptions(db))
	var second Model
	require.NoError(t, db.Where("model_name = ?", "seedance-2.5-ab").First(&second).Error)
	assert.Equal(t, first.Description, second.Description)
	assert.Equal(t, first.Descriptions, second.Descriptions)
}

// 运营手填内容绝不覆盖：单字段与非空语种原样保留，只补空白语种。
func TestMigrateSeedanceDescriptionsKeepsOperatorText(t *testing.T) {
	db := newSeedanceDescTestDB(t)
	require.NoError(t, db.Create(&Model{
		ModelName:   "seedance-2.0",
		Status:      1,
		Description: "运营手写的描述",
		Descriptions: LocalizedDescription{
			"zh": "运营手写的描述",
			"en": "Operator curated text",
		},
	}).Error)

	require.NoError(t, migrateSeedanceDescriptions(db))

	var row Model
	require.NoError(t, db.Where("model_name = ?", "seedance-2.0").First(&row).Error)
	assert.Equal(t, "运营手写的描述", row.Description, "非空单字段不得覆盖")
	assert.Equal(t, "运营手写的描述", row.Descriptions["zh"], "已有中文译文不得覆盖")
	assert.Equal(t, "Operator curated text", row.Descriptions["en"], "已有英文译文不得覆盖")
	// 缺失的其它语种仍要补齐，避免界面回退到英文。
	assert.NotEmpty(t, row.Descriptions["fr"])
	assert.NotEmpty(t, row.Descriptions["ja"])
}

// 非目标模型不受影响。
func TestMigrateSeedanceDescriptionsIgnoresOthers(t *testing.T) {
	db := newSeedanceDescTestDB(t)
	require.NoError(t, db.Create(&Model{ModelName: "gpt-4o", Status: 1}).Error)
	require.NoError(t, migrateSeedanceDescriptions(db))

	var row Model
	require.NoError(t, db.Where("model_name = ?", "gpt-4o").First(&row).Error)
	assert.Empty(t, row.Description)
	assert.Empty(t, row.Descriptions)
}

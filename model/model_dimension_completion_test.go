package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newDimensionTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dimension-test.db")
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&Option{}, &Model{}, &Vendor{}, &Channel{}, &ChannelSetting{},
		&ModelDimensionFillAudit{},
	))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
	return db
}

func TestResolveModelAliasTargetsFromBothChannelTables(t *testing.T) {
	db := newDimensionTestDB(t)

	mapping := `{"seedance-2.5":"doubao-seedance-2-5-260628"}`
	require.NoError(t, db.Create(&ChannelSetting{
		Id:            2001,
		Status:        1,
		Name:          "Uter-Router",
		Models:        "seedance-2.5",
		Group:         "default",
		ModelMapping:  &mapping,
		OtherSettings: "{}",
	}).Error)

	relayMapping := `{"service-model":"upstream-service-v9"}`
	require.NoError(t, db.Create(&Channel{
		Id:           1283,
		Status:       1,
		Name:         "relay",
		Models:       "service-model",
		Group:        "default",
		ModelMapping: &relayMapping,
	}).Error)

	got := ResolveModelAliasTargets([]string{"seedance-2.5", "service-model", "unknown"})
	require.Equal(t, []string{"doubao-seedance-2-5-260628"}, got["seedance-2.5"])
	require.Equal(t, []string{"upstream-service-v9"}, got["service-model"])
	require.NotContains(t, got, "unknown")
}

func TestChannelSettingSweepCoversAllFiveChannels(t *testing.T) {
	db := newDimensionTestDB(t)
	cases := []struct {
		id      int
		name    string
		model   string
		mapping string
	}{
		{2000, "优特-Router", "seedance-2.5", `{"seedance-2.5":"doubao-seedance-2-5-260628"}`},
		{2001, "优特-API", "api-route-model", `{"api-route-model":"upstream-api-v1"}`},
		{2002, "优特-Claude", "claude-route-model", `{"claude-route-model":"upstream-claude-v1"}`},
		{2003, "优特-GPT", "gpt-route-model", `{"gpt-route-model":"upstream-gpt-v1"}`},
		{2004, "百炼", "bailian-route-model", `{"bailian-route-model":"upstream-bailian-v1"}`},
	}
	for _, tc := range cases {
		mapping := tc.mapping
		require.NoError(t, db.Create(&ChannelSetting{
			Id:            tc.id,
			Status:        1,
			Name:          tc.name,
			Models:        tc.model,
			Group:         "default",
			ModelMapping:  &mapping,
			OtherSettings: "{}",
		}).Error)
	}

	names := GetAllChannelSettingModelNames()
	require.Equal(t, []string{
		"api-route-model", "bailian-route-model", "claude-route-model",
		"gpt-route-model", "seedance-2.5",
	}, names)

	aliases := ResolveModelAliasTargets(names)
	require.Equal(t, []string{"upstream-api-v1"}, aliases["api-route-model"])
	require.Equal(t, []string{"upstream-bailian-v1"}, aliases["bailian-route-model"])
	require.Equal(t, []string{"upstream-claude-v1"}, aliases["claude-route-model"])
	require.Equal(t, []string{"upstream-gpt-v1"}, aliases["gpt-route-model"])
	require.Equal(t, []string{"doubao-seedance-2-5-260628"}, aliases["seedance-2.5"])
}

func TestInternalModelDocDescription(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MODEL_DIMENSION_DOC_DIR", dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ai-model-videos-seedance.mdx"), []byte(`---
title: Seedance
---

# Seedance格式

Seedance 视频生成（Dreamina）：支持文生视频、图生视频、视频续写 / 编辑。

## 支持的模型
`), 0o600))

	description, path := InternalModelDocDescription("seedance-2.5")
	require.Equal(t, "Seedance 视频生成（Dreamina）：支持文生视频、图生视频、视频续写 / 编辑。", description)
	require.Contains(t, path, "ai-model-videos-seedance.mdx")

	empty, _ := InternalModelDocDescription("completely-unrelated-model")
	require.Empty(t, empty)
}

func TestDimensionCompletionFillsBlankFieldsWithSourcePriority(t *testing.T) {
	db := newDimensionTestDB(t)
	require.NoError(t, db.Create(&Model{
		ModelName:    "seedance-2.5",
		Description:  "",
		Tags:         "视频",
		Status:       1,
		SyncOfficial: 1,
	}).Error)

	candidates := map[string][]DimensionCandidate{
		"seedance-2.5": {
			{
				ModelName: "seedance-2.5",
				Source:    DimensionSourceInternal,
				URL:       "internal:ai-model-videos-seedance.mdx",
				Values:    MetadataValues{Description: "Seedance 视频生成模型，支持文生视频与图生视频。"},
			},
			{
				ModelName: "seedance-2.5",
				Source:    DimensionSourceOfficial,
				URL:       "https://models.dev/api.json#bytedance/seedance-2.5",
				Values: MetadataValues{
					Description:      "official fallback must not overwrite internal doc",
					Tags:             "Vision",
					ReleaseDate:      "2026-07",
					InputModalities:  "text",
					OutputModalities: "video",
				},
			},
			{
				ModelName: "seedance-2.5",
				Source:    DimensionSourceLLM,
				URL:       "llm:description-generation",
				Values: MetadataValues{
					Description:   "LLM fallback must not overwrite internal doc",
					ContextLength: 999999,
				},
			},
		},
	}

	result, err := ApplyDimensionCompletions(candidates)
	require.NoError(t, err)
	require.Equal(t, []string{"seedance-2.5"}, result.Updated)

	var row Model
	require.NoError(t, db.First(&row, "model_name = ?", "seedance-2.5").Error)
	require.Equal(t, "Seedance 视频生成模型，支持文生视频与图生视频。", row.Description)
	require.Equal(t, "视频", row.Tags, "运营手填标签不得被官网覆盖")
	require.Equal(t, "2026-07", row.ReleaseDate)
	require.Equal(t, "text", row.InputModalities)
	require.Equal(t, "video", row.OutputModalities)
	require.Zero(t, row.ContextLength, "LLM 候选里的规格数字必须被忽略")
	require.Equal(t, row.Description, row.Descriptions.Resolve("zh"))

	var audits []ModelDimensionFillAudit
	require.NoError(t, db.Order("id").Find(&audits).Error)
	require.Len(t, audits, 1)
	require.Equal(t, DimensionSourceInternal, audits[0].Source)
	require.True(t, strings.Contains(audits[0].Fields, "release_date"))

	// 全字段齐备后重复执行必须完全收敛，不重复写库、不追加审计。
	again, err := ApplyDimensionCompletions(candidates)
	require.NoError(t, err)
	require.Empty(t, again.Updated)
	require.NoError(t, db.Order("id").Find(&audits).Error)
	require.Len(t, audits, 1)
}

func TestDimensionCompletableFieldsContainNoPriceOrVisibility(t *testing.T) {
	forbidden := []string{"price", "quota", "ratio", "billing", "vendor", "status", "name_rule"}
	for _, field := range DimensionCompletableFields {
		for _, word := range forbidden {
			require.NotContains(t, field, word, "维度补全不得触碰价格或运营归属字段")
		}
	}
}

func TestDimensionCompletionSkipsSyncOptOut(t *testing.T) {
	db := newDimensionTestDB(t)
	require.NoError(t, db.Create(&Model{
		ModelName:   "opt-out-model",
		Description: "",
		Status:      1,
	}).Error)
	// GORM 会省略零值并套用 default:1，必须显式写 0 才能构造 opt-out 场景。
	require.NoError(t, db.Model(&Model{}).Where("model_name = ?", "opt-out-model").
		UpdateColumn("sync_official", 0).Error)

	result, err := ApplyDimensionCompletions(map[string][]DimensionCandidate{
		"opt-out-model": {{
			ModelName: "opt-out-model",
			Source:    DimensionSourceInternal,
			Values:    MetadataValues{Description: "不该写入"},
		}},
	})
	require.NoError(t, err)
	require.Empty(t, result.Updated)

	var row Model
	require.NoError(t, db.First(&row, "model_name = ?", "opt-out-model").Error)
	require.Empty(t, row.Description)
}

// TestInternalDocDescriptionMiniNoFalseMatch 锁定真实 bug：子串匹配时
// seedance-2.0-mini 的 "mini" 命中 gemini（Gemini 音频文档），把视频模型
// 错配成音频接口说明。改用文档名 token 整词相等后，必须稳定命中 seedance。
func TestInternalDocDescriptionMiniNoFalseMatch(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MODEL_DIMENSION_DOC_DIR", dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ai-model-audio-gemini.mdx"), []byte(`# Gemini 音频

Gemini 原生音频生成接口，用于语音合成，返回 PCM / WAV 数据。`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ai-model-videos-seedance.mdx"), []byte(`# Seedance

Seedance 视频生成，支持文生视频、图生视频与视频续写。`), 0o600))

	for _, name := range []string{
		"seedance-2.0-mini", "seedance-2.0-fast", "seedance-2.0",
		"seedance-2.5", "seedance-2.5-ab", "seedance-2.0-ab",
	} {
		desc, path := InternalModelDocDescription(name)
		require.Contains(t, desc, "视频生成", "%s 不应误配到 Gemini 音频文档", name)
		require.NotContains(t, desc, "音频", "%s 描述不应含音频内容", name)
		require.Contains(t, path, "ai-model-videos-seedance.mdx")
	}
}

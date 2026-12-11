package controller

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestAddInternalDocCandidateUsesInternalSource(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MODEL_DIMENSION_DOC_DIR", dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ai-model-videos-seedance.mdx"), []byte(`# Seedance

Seedance 视频生成模型，支持文生视频、图生视频与视频续写。`), 0o600))

	candidates := make(map[string][]model.DimensionCandidate)
	addInternalDocCandidate(candidates, "seedance-2.5", "seedance-2.5")
	require.Len(t, candidates["seedance-2.5"], 1)
	require.Equal(t, model.DimensionSourceInternal, candidates["seedance-2.5"][0].Source)
	require.Contains(t, candidates["seedance-2.5"][0].URL, "ai-model-videos-seedance.mdx")
	require.Equal(t, "Seedance 视频生成模型，支持文生视频、图生视频与视频续写。",
		candidates["seedance-2.5"][0].Values.Description)
}

func TestAddBuiltinDescriptionCandidatePriority(t *testing.T) {
	candidates := make(map[string][]model.DimensionCandidate)
	addBuiltinDescriptionCandidate(candidates, "seedance-2.0-mini")
	require.Len(t, candidates["seedance-2.0-mini"], 1)
	require.Equal(t, model.DimensionSourceBuiltin, candidates["seedance-2.0-mini"][0].Source)
	require.Contains(t, candidates["seedance-2.0-mini"][0].Values.Description, "视频生成")

	// 非内置模型不产生候选。
	addBuiltinDescriptionCandidate(candidates, "gpt-4o")
	require.Empty(t, candidates["gpt-4o"])
}

func TestMergeDimensionModelNamesCoversAllSettingsChannels(t *testing.T) {
	got := mergeDimensionModelNames(
		[]string{"seedance-2.5", "api-route-model"},
		[]string{"claude-route-model", "seedance-2.5", "gpt-route-model", "bailian-route-model"},
	)
	require.Equal(t, []string{
		"api-route-model", "bailian-route-model", "claude-route-model",
		"gpt-route-model", "seedance-2.5",
	}, got)
}

func TestDimensionFactsExcludePrices(t *testing.T) {
	facts := dimensionFacts([]model.DimensionCandidate{{
		Source: model.DimensionSourceOfficial,
		Values: model.MetadataValues{
			Vendor:           "ByteDance",
			Tags:             "Vision",
			InputModalities:  "text",
			OutputModalities: "video",
			ReleaseDate:      "2026-07",
		},
	}})
	require.Contains(t, facts, "vendor=ByteDance")
	require.Contains(t, facts, "output=video")
	require.NotContains(t, facts, "price")
	require.NotContains(t, facts, "quota")
}

func TestGeneratedDescriptionDisabledHasNoNetworkCall(t *testing.T) {
	// 未显式开启时，即便给出事实也不能生成文本；这条锁防止默认开启后
	// 同步链路在管理员不知情的情况下消耗 LLM 额度。
	setGenerateOption := func(value string) {
		common.OptionMapRWMutex.Lock()
		if common.OptionMap == nil {
			common.OptionMap = make(map[string]string)
		}
		common.OptionMap[modelDescriptionGenerateEnabledOptionKey] = value
		common.OptionMapRWMutex.Unlock()
	}
	previous := common.GetOption(modelDescriptionGenerateEnabledOptionKey)
	t.Cleanup(func() { setGenerateOption(previous) })
	setGenerateOption("false")

	text, ok := generatedDescriptionFromFacts(nil, "", "vendor=ByteDance; output=video")
	require.False(t, ok)
	require.Empty(t, text)
}

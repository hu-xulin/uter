package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// The Model Settings surface exposed "Sync metadata" while its handlers only
// answered with a fixed refusal. Both endpoints must consume the same sync
// implementation as the Models page: one preview, one write path, one catalog.
func TestModelSettingSyncHandlersUseSharedImplementation(t *testing.T) {
	db := modelManagementDB(t, "sqlite", "")

	basellm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload any
		if strings.HasSuffix(r.URL.Path, "vendors.json") {
			payload = []upstreamVendor{}
		} else {
			payload = []upstreamModel{{
				ModelName:   "setting-page-metadata-model",
				Description: "Shared upstream description",
				Status:      1,
				Endpoints:   []byte(`{"openai":"/v1/chat/completions"}`),
			}}
		}
		encoded, err := common.Marshal(payload)
		require.NoError(t, err)
		_, _ = w.Write(encoded)
	}))
	defer basellm.Close()
	modelsDev := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	defer modelsDev.Close()
	t.Setenv("SYNC_UPSTREAM_BASE", basellm.URL)
	t.Setenv("SYNC_MODELSDEV_URL", modelsDev.URL)
	t.Setenv("SYNC_HTTP_RETRY", "1")

	const refused = "upstream sync is available on the Models page only"
	type previewData struct {
		Success bool `json:"success"`
		Data    struct {
			Source     metadataSyncSource      `json:"source"`
			Candidates []metadataSyncCandidate `json:"candidates"`
		} `json:"data"`
	}

	var preview previewData
	result := modelManagementRequest(t, ModelSettingUpstreamSyncPreview, http.MethodGet,
		"/api/model-setting/models/sync_upstream/preview?locale=zh", nil, &preview)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	require.True(t, preview.Success, result.Body.String())
	require.NotContains(t, result.Body.String(), refused)

	var candidate *metadataSyncCandidate
	for i := range preview.Data.Candidates {
		if preview.Data.Candidates[i].ModelName == "setting-page-metadata-model" {
			candidate = &preview.Data.Candidates[i]
			break
		}
	}
	require.NotNil(t, candidate, "preview must expose the upstream model: %s", result.Body.String())

	body := map[string]any{
		"locale":         "zh",
		"source_version": preview.Data.Source.Version,
		"selections": []model.MetadataSyncSelection{{
			ModelName:     candidate.ModelName,
			RecordVersion: candidate.RecordVersion,
			Create:        candidate.Kind == "create",
			Fields:        []string{"description"},
		}},
	}
	applied := modelManagementRequest(t, ModelSettingUpstreamSync, http.MethodPost,
		"/api/model-setting/models/sync_upstream", body, nil)
	require.Equal(t, http.StatusOK, applied.Code, applied.Body.String())
	require.NotContains(t, applied.Body.String(), refused)

	var persisted model.Model
	require.NoError(t, db.Where("model_name = ?", "setting-page-metadata-model").First(&persisted).Error)
	assert.Equal(t, "Shared upstream description", persisted.Description)
}

// The missing-models endpoint was another fixed-empty placeholder on this
// surface. It must report the same channel-referenced models as the Models
// page, otherwise the "Sync metadata" wizard never sees what needs metadata.
func TestModelSettingMissingModelsUsesSharedImplementation(t *testing.T) {
	db := modelManagementDB(t, "sqlite", "")
	require.NoError(t, db.Create(&model.Ability{
		Group: "default", Model: "setting-missing-model", ChannelId: 1, Enabled: true,
	}).Error)

	var response struct {
		Success bool     `json:"success"`
		Data    []string `json:"data"`
	}
	result := modelManagementRequest(t, GetMissingModelSettings, http.MethodGet,
		"/api/model-setting/models/missing", nil, &response)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	require.True(t, response.Success, result.Body.String())
	assert.Contains(t, response.Data, "setting-missing-model")
}

package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 同步版本号只应代表上游快照。预览之后本地库新增/变化了别的模型，或
// models.dev 合并把本地记录注入目录，都不能让运营已经看过的预览失效；
// 选中模型自身的并发修改仍必须由 record_version 精确拦截。
func TestSyncUpstreamSourceVersionIsIndependentOfLocalCatalog(t *testing.T) {
	db := modelManagementDB(t, "sqlite", "")

	local := &model.Model{ModelName: "version-target", Description: "Local copy", Status: 1, SyncOfficial: 1}
	require.NoError(t, local.Insert())

	var revision atomic.Int32
	basellm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload any
		if strings.HasSuffix(r.URL.Path, "vendors.json") {
			payload = []upstreamVendor{}
		} else {
			payload = []upstreamModel{{
				ModelName:   "version-target",
				Description: fmt.Sprintf("Upstream %d", revision.Load()),
				Status:      1,
				Endpoints:   []byte(`{"openai":"/v1/chat/completions"}`),
			}}
		}
		encoded, err := common.Marshal(payload)
		require.NoError(t, err)
		_, _ = w.Write(encoded)
	}))
	defer basellm.Close()

	var modelsDevContext atomic.Int32
	modelsDevContext.Store(4000)
	modelsDev := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		payload := fmt.Sprintf(`{"openai":{"models":{"version-unrelated":{"id":"version-unrelated","limit":{"context":%d}}}}}`, modelsDevContext.Load())
		_, _ = w.Write([]byte(payload))
	}))
	defer modelsDev.Close()

	t.Setenv("SYNC_UPSTREAM_BASE", basellm.URL)
	t.Setenv("SYNC_MODELSDEV_URL", modelsDev.URL)
	t.Setenv("SYNC_HTTP_RETRY", "1")

	type previewData struct {
		Success bool
		Data    struct {
			Source     metadataSyncSource
			Candidates []metadataSyncCandidate
		}
	}
	preview := func() previewData {
		t.Helper()
		var response previewData
		result := modelManagementRequest(t, SyncUpstreamPreview, http.MethodGet, "/api/models/sync_upstream/preview?locale=zh", nil, &response)
		require.Equal(t, http.StatusOK, result.Code, result.Body.String())
		require.True(t, response.Success, result.Body.String())
		return response
	}
	candidateFor := func(data previewData, name string) metadataSyncCandidate {
		t.Helper()
		for _, candidate := range data.Data.Candidates {
			if candidate.ModelName == name {
				return candidate
			}
		}
		t.Fatalf("preview 缺少候选模型 %s", name)
		return metadataSyncCandidate{}
	}
	apply := func(sourceVersion string, candidate metadataSyncCandidate) *httptest.ResponseRecorder {
		t.Helper()
		body := map[string]any{
			"locale":         "zh",
			"source_version": sourceVersion,
			"selections": []model.MetadataSyncSelection{{
				ModelName:     candidate.ModelName,
				RecordVersion: candidate.RecordVersion,
				Fields:        []string{"description"},
			}},
		}
		return modelManagementRequest(t, SyncUpstreamModels, http.MethodPost, "/api/models/sync_upstream", body, nil)
	}

	first := preview()
	target := candidateFor(first, "version-target")
	require.Equal(t, "update", target.Kind)

	// 预览之后才落库的同名 models.dev 模型会被合并进目录。旧实现把合并结果
	// 纳入版本号，因此这里会把纯本地变化误判成上游变化。
	unrelated := &model.Model{ModelName: "version-unrelated", Status: 1, SyncOfficial: 1}
	require.NoError(t, unrelated.Insert())

	response := apply(first.Data.Source.Version, target)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var persisted model.Model
	require.NoError(t, db.Where("model_name = ?", "version-target").First(&persisted).Error)
	assert.Equal(t, "Upstream 0", persisted.Description)

	// 真正的上游文案变化仍必须让旧预览失效。
	second := preview()
	response = apply(second.Data.Source.Version, candidateFor(second, "version-target"))
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	revision.Add(1)
	response = apply(second.Data.Source.Version, candidateFor(second, "version-target"))
	require.Equal(t, http.StatusConflict, response.Code)
	assert.Contains(t, response.Body.String(), "Upstream metadata changed")

	// 版本号不再掺入本地数据后，选中记录自身的并发修改仍由 record_version 拦截。
	third := preview()
	stale := candidateFor(third, "version-target")
	require.NoError(t, db.Model(&model.Model{}).Where("id = ?", local.Id).Update("description", "Manual edit").Error)
	response = apply(third.Data.Source.Version, stale)
	require.Equal(t, http.StatusConflict, response.Code)
	assert.Contains(t, response.Body.String(), "metadata changed; preview again before applying")

	// 第二个上游的规范内容真的变化时，旧预览仍必须失效。
	fourth := preview()
	modelsDevContext.Store(8000)
	response = apply(fourth.Data.Source.Version, candidateFor(fourth, "version-target"))
	require.Equal(t, http.StatusConflict, response.Code)
	assert.Contains(t, response.Body.String(), "Upstream metadata changed")
}

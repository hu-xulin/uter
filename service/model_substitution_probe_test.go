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
package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProbeModelSubstitutionsUsesMappingAndDetectsSubstitution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Model string `json:"model"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[],"usage":{},"model":"` + responseModelForProbe(t, request.Model) + `"}`))
	}))
	defer server.Close()

	results := ProbeModelSubstitutions(
		context.Background(),
		server.URL,
		"sk-test",
		UpstreamProtocolOpenAI,
		map[string]string{"selling-alias": "mapped-upstream"},
		[]string{"selling-alias", "plain-model"},
	)
	require.Len(t, results, 2)

	assert.Equal(t, "selling-alias", results[0].RequestedModel)
	assert.Equal(t, "mapped-upstream", results[0].UpstreamModel)
	assert.Equal(t, "different-model", results[0].ReturnedModel)
	assert.True(t, results[0].Substituted, "上游返回不同模型必须判为替换")

	assert.Equal(t, "plain-model", results[1].RequestedModel)
	assert.Equal(t, "plain-model", results[1].ReturnedModel)
	assert.False(t, results[1].Substituted, "返回请求模型本身不能误判为替换")
}

func TestSubstitutedMonitorResultFailsClosedWithoutSpend(t *testing.T) {
	result := substitutedMonitorResult("claude-haiku-5-5", "claude-haiku-4-5-20251001")
	assert.Equal(t, UpstreamVerdictFail, result.Verdict)
	assert.Equal(t, 0, result.Score)
	assert.Contains(t, result.Error, "MODEL_SUBSTITUTED")
	assert.Empty(t, result.Probes, "已证实替换的模型不能进入任何上游探针")
}

func responseModelForProbe(t *testing.T, requested string) string {
	t.Helper()
	switch requested {
	case "mapped-upstream":
		return "different-model"
	case "plain-model":
		return "plain-model"
	default:
		t.Fatalf("unexpected probe model %q", requested)
		return ""
	}
}

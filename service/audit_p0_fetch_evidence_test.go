package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// P0-D：错误 HTML 页（登录页/错误页）即使返回 200 也不能被当作官方价格
// 文档；抓取必须记录可审计证据（HTTP 状态、content-type、响应哈希）。
func TestAuditP0FetchEvidenceAndErrorPageDetection(t *testing.T) {
	resetOfficialFetchEvidenceForTest()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!doctype html><html><body><h1>Sign in to continue</h1><form>password</form></body></html>`))
	}))
	defer srv.Close()

	doc, err := fetchOfficialPricingDocumentOnce(context.Background(), srv.URL)
	require.Error(t, err, "登录/错误 HTML 页返回 200 也不得被当作价格文档")
	require.Empty(t, doc)

	evidence := RecentOfficialFetchEvidence()
	require.NotEmpty(t, evidence, "抓取必须留下可审计证据")
	last := evidence[len(evidence)-1]
	require.Equal(t, srv.URL, last.URL)
	require.Equal(t, 200, last.HTTPStatus)
	require.Contains(t, last.ContentType, "text/html")
	require.Len(t, last.ResponseHash, 64, "响应哈希必须是 SHA256")
	require.NotEmpty(t, last.Reason, "被拒文档必须记录拒绝原因")
}

// P0-D：正常 Markdown 价格表可抓取，并记录模型数与维度证据。
func TestAuditP0FetchEvidenceForValidDocument(t *testing.T) {
	resetOfficialFetchEvidenceForTest()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = w.Write([]byte("| Model | Input | Output |\n|---|---|---|\n| m1 | $1 | $2 |\n| m2 | $3 | $4 |\n"))
	}))
	defer srv.Close()

	doc, err := fetchOfficialPricingDocumentOnce(context.Background(), srv.URL+"/prices.md")
	require.NoError(t, err)
	require.True(t, strings.Contains(doc, "m1"))

	evidence := RecentOfficialFetchEvidence()
	require.NotEmpty(t, evidence)
	last := evidence[len(evidence)-1]
	require.Equal(t, 200, last.HTTPStatus)
	require.Empty(t, last.Reason, "正常文档不得被标记拒绝")
}

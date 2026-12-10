package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestModelSettingVendorCollectionRouteMatches(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	SetRouter(engine, WebAssets{IndexPage: []byte("ok")})

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, "/api/model-setting/vendors/", nil),
	)

	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
}

// 模型设置厂商接口必须存在，且与 /api/vendors 是不同路由；未授权时都不应 404。
func TestModelSettingVendorRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	SetRouter(engine, WebAssets{IndexPage: []byte("ok")})

	for _, path := range []string{
		"/api/model-setting/vendors/",
		"/api/model-setting/vendors/search",
		"/api/model-setting/vendors/merge-rules",
		"/api/vendors/",
		"/api/vendors/search",
	} {
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		assert.NotEqual(t, http.StatusNotFound, recorder.Code, path)
	}
}

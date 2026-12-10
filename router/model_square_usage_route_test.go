package router

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestModelSquareUsageRouteIsRegistered asserts the admin model square order
// endpoint has its own route. Regression: the frontend calls
// /api/models/square_usage but the backend omitted the route, so Gin matched
// /api/models/:id and GetModelMeta parsed "square_usage" with strconv.Atoi,
// returning `strconv.Atoi: parsing "square_usage": invalid syntax`.
func TestModelSquareUsageRouteIsRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	SetApiRouter(engine)

	var handler string
	for _, route := range engine.Routes() {
		if route.Method == "GET" && route.Path == "/api/models/square_usage" {
			handler = route.Handler
			break
		}
	}

	require.NotEmpty(t, handler, "GET /api/models/square_usage must be registered")
	require.False(t, strings.HasSuffix(handler, "controller.GetModelMeta"),
		"the route must not fall through to the /api/models/:id handler, got %s", handler)
	require.True(t, strings.HasSuffix(handler, "controller.GetModelSquareUsage"),
		"the route must map to GetModelSquareUsage, got %s", handler)
}

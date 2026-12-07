package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// 运营只能配置有符号偏移 PriceAdjustmentRate；A（自动行情）与 B（派生价）
// 都不能通过通用配置接口直接写值，否则下一次 10 分钟同步就会把手填值冲掉。
func TestUpdateOptionRejectsDirectExchangeRateWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, key := range []string{"USDExchangeRate", "Price"} {
		t.Run(key, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			body := fmt.Sprintf(`{"key":%q,"value":"7.5"}`, key)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/api/option/", strings.NewReader(body))

			UpdateOption(ctx)

			assert.Contains(t, recorder.Body.String(), "updated automatically")
			assert.NotContains(t, recorder.Body.String(), `"success":true`)
		})
	}
}

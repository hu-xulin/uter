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
package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
)

// TestGetModelSquareUsageDaysParameter covers the admin model square order
// preview endpoint over the days input matrix. A rejected value must be a
// visible 400 rather than reaching a handler that parses the path segment as
// an id.
func TestGetModelSquareUsageDaysParameter(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	// The usage preview aggregates quota_data; the shared model-list fixture
	// does not migrate it because listing models never needs it.
	require.NoError(t, db.AutoMigrate(&model.QuotaData{}))

	cases := []struct {
		name       string
		query      string
		wantStatus int
	}{
		{name: "default seven days", query: "", wantStatus: http.StatusOK},
		{name: "one day", query: "?days=1", wantStatus: http.StatusOK},
		{name: "thirty days", query: "?days=30", wantStatus: http.StatusOK},
		{name: "missing from allowed set", query: "?days=3", wantStatus: http.StatusBadRequest},
		{name: "non numeric", query: "?days=square_usage", wantStatus: http.StatusBadRequest},
		{name: "negative", query: "?days=-7", wantStatus: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodGet,
				"/api/models/square_usage"+tc.query, nil)

			GetModelSquareUsage(ctx)

			require.Equal(t, tc.wantStatus, recorder.Code)
			if tc.wantStatus == http.StatusOK {
				require.Contains(t, recorder.Body.String(), `"success":true`)
			}
		})
	}
}

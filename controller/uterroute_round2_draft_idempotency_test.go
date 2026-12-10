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
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func round2CreateDraftRequest(t *testing.T, key, body string) int {
	t.Helper()
	rec := postJSON(t, CreateChannelDraft, "/api/channel/draft", body)
	var payload struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			ID     int  `json:"id"`
			Reused bool `json:"reused"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &payload), rec.Body.String())
	require.True(t, payload.Success, "draft creation failed for %s: %s", key, rec.Body.String())
	require.Positive(t, payload.Data.ID)
	return payload.Data.ID
}

// R2-06e: a retried create request with the same idempotency key must reuse the
// draft instead of leaving a duplicate abandoned channel row.
func TestRound2CreateDraftReusesIdempotencyKey(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	body := `{"type":1002,"name":"idempotent draft","base_url":"https://dreamrouter.ai","key":"sk-audit","models":"m-a","idempotency_key":"wizard-session-42"}`

	first := round2CreateDraftRequest(t, "first", body)
	second := round2CreateDraftRequest(t, "second", body)

	assert.Equal(t, first, second, "the same key must return the same draft id")
	var count int64
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("name = ?", "idempotent draft").Count(&count).Error)
	assert.Equal(t, int64(1), count, "a retried request must not create a second draft")
}

// R2-06f: distinct keys are independent create requests.
func TestRound2CreateDraftDistinctKeysAreIndependent(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	first := round2CreateDraftRequest(t, "first",
		`{"type":1002,"name":"draft one","base_url":"https://dreamrouter.ai","key":"sk-audit","models":"m-a","idempotency_key":"key-one"}`)
	second := round2CreateDraftRequest(t, "second",
		`{"type":1002,"name":"draft two","base_url":"https://dreamrouter.ai","key":"sk-audit","models":"m-b","idempotency_key":"key-two"}`)
	require.NotEqual(t, first, second)
}

// R2-06g: a key whose draft has already been published must not reuse a live
// channel; the next wizard session creates a fresh draft.
func TestRound2CreateDraftDoesNotReusePublishedChannel(t *testing.T) {
	setupUterRouteFlowTestDB(t)
	first := round2CreateDraftRequest(t, "first",
		`{"type":1002,"name":"published draft","base_url":"https://dreamrouter.ai","key":"sk-audit","models":"m-a","idempotency_key":"key-published"}`)
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("id = ?", first).
		Update("status", 1).Error)
	second := round2CreateDraftRequest(t, "second",
		fmt.Sprintf(`{"type":1002,"name":"published draft","base_url":"https://dreamrouter.ai","key":"sk-audit","models":"m-a","idempotency_key":"key-published"}`))
	require.NotEqual(t, first, second, "a published channel must not be reused as a draft")
}

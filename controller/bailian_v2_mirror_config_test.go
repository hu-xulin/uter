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
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/bailianv2"
	"github.com/uter-ai/uter/model"
)

func setupMirrorConfigTestDB(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.BailianBillingSource{},
		&model.BailianUterPriceOverride{},
	))
	model.DB = db
	t.Cleanup(func() { model.DB = nil })
}

func postMirrorConfig(t *testing.T, handler gin.HandlerFunc, body any) map[string]any {
	t.Helper()
	payload, err := json.Marshal(body)
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(payload))
	ctx.Request.Header.Set("Content-Type", "application/json")
	handler(ctx)
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	return out
}

// L0b write input is tested across input source, value shape, field linkage,
// state flow and end-to-end persistence. Credential values must be rejected;
// only reference names are accepted, and no credential value is echoed.
func TestSetBailianV2BillingSourceMatrix(t *testing.T) {
	type l0bCase struct {
		name       string
		ref        string
		enabled    bool
		wantOK     bool
		wantEnable bool
	}
	cases := []l0bCase{
		{name: "empty ref disabled rejected", ref: "", enabled: false, wantOK: false},
		{name: "empty ref enabled rejected", ref: "", enabled: true, wantOK: false},
		{name: "placeholder rejected", ref: "changeme", enabled: true, wantOK: false},
		{name: "masked rejected", ref: "***", enabled: true, wantOK: false},
		{name: "raw secret rejected", ref: "sk-abc123secret", enabled: true, wantOK: false},
		{name: "lowercase ref rejected", ref: "bailian_ref", enabled: true, wantOK: false},
		{name: "valid ref enabled", ref: "BAILIAN_BILLING_OPTION_KEY", enabled: true, wantOK: true, wantEnable: true},
		{name: "valid ref disabled", ref: "BAILIAN_BILLING_OPTION_KEY", enabled: false, wantOK: true, wantEnable: false},
		{name: "ref with digit valid", ref: "BAILIAN_BILLING_KEY_2", enabled: true, wantOK: true, wantEnable: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupMirrorConfigTestDB(t)
			out := postMirrorConfig(t, SetBailianV2BillingSource, map[string]any{
				"credential_ref": tc.ref,
				"enabled":        tc.enabled,
				"channel_id":     42,
				"note":           "operator configured",
			})
			require.Equal(t, tc.wantOK, out["success"], out)
			if !tc.wantOK {
				require.NotContains(t, out, "credential_ref")
				require.NotContains(t, out, tc.ref)
				return
			}
			require.Equal(t, tc.wantEnable, out["l0b_enabled"])
			var count int64
			require.NoError(t, model.DB.Model(&model.BailianBillingSource{}).Count(&count).Error)
			require.Equal(t, int64(1), count)
			var stored model.BailianBillingSource
			require.NoError(t, model.DB.First(&stored).Error)
			require.Equal(t, tc.ref, stored.CredentialRef)
			storedOK, _ := bailianv2.BailianV2BillingSourceGate(stored.CredentialRef, stored.Enabled)
			require.Equal(t, tc.wantEnable, storedOK)
		})
	}
}

// L4 override write is tested across entry id shape, mode enum, value shape,
// state flow (upsert/delete) and end-to-end persistence. Non-positive,
// non-numeric and Infinity values must be rejected; mirror rows stay untouched.
func TestSetBailianV2OverrideMatrix(t *testing.T) {
	type overrideCase struct {
		name    string
		entryID string
		mode    string
		value   string
		wantOK  bool
		wantVal string
	}
	cases := []overrideCase{
		{name: "empty entry rejected", entryID: "", mode: "ABSOLUTE", value: "1", wantOK: false},
		{name: "unknown mode rejected", entryID: "e1", mode: "PERCENT", value: "1", wantOK: false},
		{name: "zero value rejected", entryID: "e1", mode: "ABSOLUTE", value: "0", wantOK: false},
		{name: "negative value rejected", entryID: "e1", mode: "MULTIPLIER", value: "-1", wantOK: false},
		{name: "non numeric rejected", entryID: "e1", mode: "ABSOLUTE", value: "abc", wantOK: false},
		{name: "infinity rejected", entryID: "e1", mode: "ABSOLUTE", value: "Inf", wantOK: false},
		{name: "absolute valid", entryID: "e1", mode: "ABSOLUTE", value: "0.5", wantOK: true, wantVal: "0.5"},
		{name: "multiplier valid", entryID: "e2", mode: "multiplier", value: "1.25", wantOK: true, wantVal: "1.25"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupMirrorConfigTestDB(t)
			out := postMirrorConfig(t, SetBailianV2Override, map[string]any{
				"entry_id": tc.entryID,
				"mode":     tc.mode,
				"value":    tc.value,
				"currency": "USD",
				"note":     "operator override",
			})
			require.Equal(t, tc.wantOK, out["success"], out)
			if !tc.wantOK {
				var count int64
				require.NoError(t, model.DB.Model(&model.BailianUterPriceOverride{}).Count(&count).Error)
				require.Equal(t, int64(0), count)
				return
			}
			require.Equal(t, tc.wantVal, out["value"])
			var stored model.BailianUterPriceOverride
			require.NoError(t, model.DB.Where("entry_id = ?", tc.entryID).First(&stored).Error)
			require.Equal(t, tc.wantVal, stored.Value)
			require.Equal(t, "USD", stored.Currency)
		})
	}
}

// Upsert and delete must be idempotent and must preserve override-mode value.
func TestBailianV2OverrideUpsertAndDelete(t *testing.T) {
	setupMirrorConfigTestDB(t)
	first := postMirrorConfig(t, SetBailianV2Override, map[string]any{
		"entry_id": "e1", "mode": "MULTIPLIER", "value": "1.2", "currency": "USD",
	})
	require.Equal(t, true, first["success"])
	second := postMirrorConfig(t, SetBailianV2Override, map[string]any{
		"entry_id": "e1", "mode": "ABSOLUTE", "value": "0.9", "currency": "CNY",
	})
	require.Equal(t, true, second["success"])
	var count int64
	require.NoError(t, model.DB.Model(&model.BailianUterPriceOverride{}).Count(&count).Error)
	require.Equal(t, int64(1), count)
	var stored model.BailianUterPriceOverride
	require.NoError(t, model.DB.First(&stored).Error)
	require.Equal(t, "ABSOLUTE", stored.Mode)
	require.Equal(t, "0.9", stored.Value)
	require.Equal(t, "CNY", stored.Currency)

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Params = gin.Params{{Key: "entry_id", Value: "e1"}}
	DeleteBailianV2Override(ctx)
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, true, out["success"])
	require.NoError(t, model.DB.Model(&model.BailianUterPriceOverride{}).Count(&count).Error)
	require.Equal(t, int64(0), count)
}

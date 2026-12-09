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
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/model"
)

// The L0b status helper must never enable an unconfigured or placeholder
// billing source, must stay fail-closed, and must never surface the credential
// reference value in its reason (only a generic status string).
func TestBailianV2BillingSourceStatusFailClosed(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.BailianBillingSource{}))

	// No source at all: disabled, generic reason.
	enabled, reason := bailianV2BillingSourceStatus(db)
	assert.False(t, enabled)
	assert.Equal(t, "billing source not configured", reason)

	// Placeholder reference: still disabled, reason must not echo the secret.
	require.NoError(t, db.Create(&model.BailianBillingSource{
		SourceID: "s-placeholder", CredentialRef: "changeme", Enabled: true,
	}).Error)
	enabled, reason = bailianV2BillingSourceStatus(db)
	assert.False(t, enabled)
	assert.NotContains(t, reason, "changeme")

	// A real raw secret value must be rejected, never enabled.
	require.NoError(t, db.Create(&model.BailianBillingSource{
		SourceID: "s-raw-secret", CredentialRef: "sk-abc123secret", Enabled: true,
	}).Error)
	enabled, reason = bailianV2BillingSourceStatus(db)
	assert.False(t, enabled)
	assert.NotContains(t, reason, "sk-abc123secret")

	// Only a configuration-reference name enables L0b; reason stays generic.
	require.NoError(t, db.Create(&model.BailianBillingSource{
		SourceID: "s-ok", CredentialRef: "BAILIAN_BILLING_OPTION_KEY", Enabled: true,
	}).Error)
	enabled, reason = bailianV2BillingSourceStatus(db)
	assert.True(t, enabled)
	assert.Equal(t, "configured", reason)
	assert.NotContains(t, reason, "BAILIAN_BILLING_OPTION_KEY")
}

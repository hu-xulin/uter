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
package model

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
)

// Root-cause regression: without driver.Valuer/sql.Scanner, GORM hands the
// ChannelSettingInfo struct straight to the SQL driver and every channel
// insert from the Channel Settings page fails with
// "unsupported type model.ChannelSettingInfo, a struct".
func TestChannelSettingInfoJSONRoundTrip(t *testing.T) {
	original := ChannelSettingInfo{
		IsMultiKey:           true,
		MultiKeySize:         3,
		MultiKeyPollingIndex: 1,
		MultiKeyMode:         constant.MultiKeyModePolling,
	}
	value, err := original.Value()
	require.NoError(t, err)
	require.IsType(t, string(""), value, "JSON columns must receive a string, not []byte")

	var decoded ChannelSettingInfo
	require.NoError(t, decoded.Scan(value))
	require.Equal(t, original, decoded)
}

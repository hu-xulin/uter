/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or at your option) any later version.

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
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// The web wizard caps channel names at 100 characters (channel-form.ts).
// The API must enforce the same ceiling so direct API callers cannot persist
// names that break channel lists and pricing cards. validateChannel is the
// single validation entry point for both add and update paths.
func TestValidateChannelNameLength(t *testing.T) {
	cases := []struct {
		name    string
		channel string
		wantErr bool
	}{
		{name: "empty name allowed for auto-naming", channel: "", wantErr: false},
		{name: "one character", channel: "A", wantErr: false},
		{name: "exactly 100 ascii", channel: strings.Repeat("A", 100), wantErr: false},
		{name: "101 ascii rejected", channel: strings.Repeat("A", 101), wantErr: true},
		{name: "200 ascii rejected", channel: strings.Repeat("A", 200), wantErr: true},
		{name: "exactly 100 multibyte runes", channel: strings.Repeat("优", 100), wantErr: false},
		{name: "101 multibyte runes rejected", channel: strings.Repeat("优", 101), wantErr: true},
	}
	for _, isAdd := range []bool{true, false} {
		mode := "update"
		if isAdd {
			mode = "add"
		}
		for _, tc := range cases {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				ch := &model.Channel{Name: tc.channel, Type: constant.ChannelTypeOpenAI}
				if isAdd {
					ch.Key = "sk-test-key"
				}
				err := validateChannel(ch, isAdd)
				if tc.wantErr {
					require.Error(t, err)
					assert.Contains(t, err.Error(), "100 characters")
					return
				}
				require.NoError(t, err)
			})
		}
	}
}

// Guard the counting unit: the limit is characters (runes), matching the
// frontend zod max(100), not bytes. A 100-rune Chinese name is 300 bytes.
func TestValidateChannelNameLengthCountsRunes(t *testing.T) {
	chinese := strings.Repeat("中", 100)
	require.Equal(t, 300, len(chinese))
	assert.Equal(t, 100, utf8.RuneCountInString(chinese))
	require.NoError(t, validateChannel(&model.Channel{Name: chinese, Type: constant.ChannelTypeOpenAI}, false))
}

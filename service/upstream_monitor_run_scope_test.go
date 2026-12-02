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
package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 按次授权模型范围：scope 只能缩小已配置的可测模型，不能扩大，也不能绕过。
// 空 scope（nil）表示不限制，保持原行为。空交集必须 fail-closed，绝不回退到全量。
func TestRestrictProbeModelsByScopeMatrix(t *testing.T) {
	all := []string{"claude-haiku-5-5", "claude-opus-4-5", "claude-sonnet-4-6"}
	cases := []struct {
		name    string
		allowed []string
		scope   []string
		want    []string
		wantErr bool
	}{
		{name: "nil范围不限制", allowed: all, scope: nil, want: all},
		{name: "空范围不限制", allowed: all, scope: []string{}, want: all},
		{name: "单模型授权只留该模型", allowed: all, scope: []string{"claude-haiku-5-5"}, want: []string{"claude-haiku-5-5"}},
		{name: "多模型子集按allowed顺序", allowed: all, scope: []string{"claude-sonnet-4-6", "claude-haiku-5-5"}, want: []string{"claude-haiku-5-5", "claude-sonnet-4-6"}},
		{name: "范围外的模型必须拒绝", allowed: all, scope: []string{"gpt-6"}, wantErr: true},
		{name: "混入一个范围外模型整体拒绝", allowed: all, scope: []string{"claude-haiku-5-5", "gpt-6"}, wantErr: true},
		{name: "纯空格scope视为不限制", allowed: all, scope: []string{"   "}, want: all},
		{name: "重复scope去重", allowed: all, scope: []string{"claude-haiku-5-5", "claude-haiku-5-5"}, want: []string{"claude-haiku-5-5"}},
		{name: "allowed为空且scope为空", allowed: nil, scope: nil, want: nil},
		{name: "allowed为空但scope有值拒绝", allowed: nil, scope: []string{"claude-haiku-5-5"}, wantErr: true},
		{name: "scope前后空格被清理", allowed: all, scope: []string{"  claude-haiku-5-5  "}, want: []string{"claude-haiku-5-5"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := restrictProbeModelsByScope(tc.allowed, tc.scope)
			if tc.wantErr {
				require.Error(t, err, "范围越界必须 fail-closed，禁止扩大到未授权模型")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

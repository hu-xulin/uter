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
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// parseSavedPreviewModels 的五维矩阵：输入来源（换行/逗号/空格/混合）、
// 值形态（空白/CJK/重复）、字段联动（无）、状态流（无）、端到端（模型裁剪输入）。
// 精确断言结果值，禁止只断言调用成功。
func TestParseSavedPreviewModelsMatrix(t *testing.T) {
	type modelCase struct {
		name string
		raw  string
		want []string
	}
	cases := []modelCase{
		{
			name: "empty raw yields empty",
			raw:  "",
			want: []string{},
		},
		{
			name: "newline separated models",
			raw:  "gpt-4o\nclaude-sonnet",
			want: []string{"gpt-4o", "claude-sonnet"},
		},
		{
			name: "comma separated models",
			raw:  "gpt-4o,claude-sonnet",
			want: []string{"gpt-4o", "claude-sonnet"},
		},
		{
			name: "mixed whitespace and blanks are trimmed",
			raw:  "  gpt-4o  ,\n  claude-sonnet  \n   ",
			want: []string{"gpt-4o", "claude-sonnet"},
		},
		{
			name: "duplicates dropped preserving first order",
			raw:  "gpt-4o\nclaude\ngpt-4o\nqwen",
			want: []string{"gpt-4o", "claude", "qwen"},
		},
		{
			name: "CJK model names preserved",
			raw:  "通义千问\n文心一言",
			want: []string{"通义千问", "文心一言"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, parseSavedPreviewModels(tc.raw))
		})
	}
}

// 编辑态预览的请求体只携带模型名，不接受任何凭据字段；这保证浏览器
// 无法借该端点把掩码密钥或伪造 key 送到服务端（失败关闭的静态契约）。
// 用反射精确断言字段集合，任何新增凭据字段都会让本用例失败并强制评审。
func TestPreviewSavedChannelPricesRequestHasNoCredentialFields(t *testing.T) {
	typ := reflect.TypeOf(previewSavedChannelPricesRequest{})
	require.Equal(t, 1, typ.NumField(), "request must carry exactly one field")
	field := typ.Field(0)
	require.Equal(t, "Models", field.Name)
	require.Equal(t, "models", field.Tag.Get("json"))
}

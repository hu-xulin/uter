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
package bailianv2

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Real 2026-12-09 official page cells carry footnote lines and alias
// declarations inside the model-ID <td>. The first line is the model ID;
// footnotes are display metadata and must never enter the ID or the price.
func TestNormalizeBailianV2ModelCellMatrix(t *testing.T) {
	cases := []struct {
		name      string
		raw       string
		wantID    string
		wantAlias string
	}{
		{name: "plain id", raw: "qwen-plus", wantID: "qwen-plus", wantAlias: ""},
		{
			name:      "batch footnote",
			raw:       "qwen4-max\nBatch调用半价\n\n上下文缓存享有折扣",
			wantID:    "qwen4-max",
			wantAlias: "",
		},
		{
			name:      "alias declaration",
			raw:       "qwen-vl-ocr\n当前能力等同于qwen-vl-ocr-2025-11-20\n\nBatch调用半价",
			wantID:    "qwen-vl-ocr",
			wantAlias: "qwen-vl-ocr-2025-11-20",
		},
		{
			name:      "alias with spaces",
			raw:       "qwen3-coder-flash\n当前能力等同于 qwen3-coder-flash-2025-07-28",
			wantID:    "qwen3-coder-flash",
			wantAlias: "qwen3-coder-flash-2025-07-28",
		},
		{name: "empty", raw: "  \n  ", wantID: "", wantAlias: ""},
		{
			name:      "reference-only cell yields no id",
			raw:       "参见模型列表",
			wantID:    "",
			wantAlias: "",
		},
		{
			name:      "parenthesised status stripped",
			raw:       "happyoyster-1.0-acting（邀测中）",
			wantID:    "happyoyster-1.0-acting",
			wantAlias: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id, alias := NormalizeBailianV2ModelCell(tc.raw)
			assert.Equal(t, tc.wantID, id)
			assert.Equal(t, tc.wantAlias, alias)
		})
	}
}

// The live page prefixes input-modality headers with "输入：". They are known
// informational columns (design §4.4), not new semantic price headers, so they
// must not trip the unknown-header fail-closed gate.
func TestClassifyLiveInputModalityHeaders(t *testing.T) {
	for _, header := range []string{
		"输入：文本", "输入：文本/图片", "输入：文本/图片/视频", "输入：音频",
		"输入：文档", "输入：图片", "输入：图片/视频",
	} {
		t.Run(header, func(t *testing.T) {
			kind, unknown := classifyBailianV2Header(header)
			assert.False(t, unknown, "known input-modality header must not be unknown")
			assert.Equal(t, colInputModality, kind)
		})
	}
	// A genuinely new header must still be flagged unknown (fail-closed).
	_, unknown := classifyBailianV2Header("某个全新的计价语义列")
	assert.True(t, unknown)
}

// The live page uses 服务部署范围 as a price dimension. It must be classified
// as such, never as an informational column, or same-model rows from different
// scopes collapse into one dimension_key.
func TestClassifyLiveDeploymentScopeHeader(t *testing.T) {
	kind, unknown := classifyBailianV2Header("服务部署范围")
	assert.False(t, unknown)
	assert.Equal(t, colDeploymentScope, kind)
}

func TestClassifyLiveSemanticPriceAndBillingHeaders(t *testing.T) {
	cases := []struct {
		header string
		kind   bailianV2ColumnKind
	}{
		{header: "计费项", kind: colBillingItem},
		{header: "复刻一个音色", kind: colVoiceClone},
		{header: "输入和输出视频单价", kind: colInputOutputPrice},
	}
	for _, tc := range cases {
		t.Run(tc.header, func(t *testing.T) {
			kind, unknown := classifyBailianV2Header(tc.header)
			assert.False(t, unknown)
			assert.Equal(t, tc.kind, kind)
		})
	}
}

func TestBailianV2InputModalityMappingMatrix(t *testing.T) {
	cases := map[string]string{
		"输入：文本":        "text",
		"输入：文本/图片":     "text/image",
		"输入：文本/图片/视频":  "text/image/video",
		"输入：音频":        "audio",
		"输入：文档":        "document",
		"输入：图片":        "image",
		"输入：图片/视频":     "image/video",
		"文本+音频（仅音频计费）": "text+audio",
	}
	for header, want := range cases {
		t.Run(header, func(t *testing.T) {
			assert.Equal(t, want, bailianV2InputModality(header))
		})
	}
}

func TestBuildBailianV2PathComposesOpenDictionaryAxes(t *testing.T) {
	header := []BailianV2GridCell{
		{Text: "计费项"}, {Text: "长图长度"}, {Text: "输出图像分辨率"},
	}
	row := []BailianV2GridCell{
		{Text: "输出长图：电商详情页"}, {Text: "短（short）"}, {Text: "1K"},
	}
	kinds := []bailianV2ColumnKind{colBillingItem, colOutputSpec, colOutputSpec}
	path := buildBailianV2Path("cn-beijing", "中国内地", "", header, row, kinds)
	assert.Equal(t, "输出长图：电商详情页/短（short）/1K", path.OutputSpec)
	assert.Equal(t, "not_applicable", path.InputAssetType)

	row = []BailianV2GridCell{
		{Text: "输入参考主体"}, {Text: "-"}, {Text: "-"},
	}
	path = buildBailianV2Path("cn-beijing", "中国内地", "", header, row, kinds)
	assert.Equal(t, "输入参考主体", path.InputAssetType)
	assert.Equal(t, "-", path.OutputSpec)
}

func TestNormalizeBailianV2DeploymentScopeMatrix(t *testing.T) {
	cases := []struct {
		raw    string
		region string
		scope  string
		ok     bool
	}{
		{raw: "中国内地", region: "cn-beijing", scope: "中国内地", ok: true},
		{raw: "全球", region: "global", scope: "全球", ok: true},
		{raw: "国际", region: "international", scope: "国际", ok: true},
		{raw: "美国", region: "virginia", scope: "美国", ok: true},
		{raw: "弗吉尼亚", region: "virginia", scope: "美国", ok: true},
		{raw: "欧盟", region: "frankfurt", scope: "欧盟", ok: true},
		{raw: "法兰克福", region: "frankfurt", scope: "欧盟", ok: true},
		{raw: "日本", region: "tokyo", scope: "日本", ok: true},
		{raw: "东京", region: "tokyo", scope: "日本", ok: true},
		{raw: "中国香港", region: "hongkong", scope: "中国香港", ok: true},
		{raw: "新加坡", region: "singapore", scope: "国际", ok: true},
		{raw: "某个新地域", region: "", scope: "", ok: false},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			region, scope, ok := normalizeBailianV2DeploymentScope(tc.raw)
			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.region, region)
			assert.Equal(t, tc.scope, scope)
		})
	}
}

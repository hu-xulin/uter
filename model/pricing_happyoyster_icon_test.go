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

import "testing"

// happyhorse 是阿里百炼的视频生成模型系列，@lobehub/icons 有 HappyHorse
// 品牌（仅 Avatar 变体）。定价页有 7 个 happyhorse 型号因元数据重复行覆盖
// 而丢失手工图标，回落首字母占位；按名归因必须能兜底到 HappyHorse。
func TestDefaultProductIconForModelHappyHorseSeries(t *testing.T) {
	cases := []struct{ name, want string }{
		{"happyhorse-1.0-t2v", "HappyHorse"},
		{"happyhorse-1.0-i2v", "HappyHorse"},
		{"happyhorse-1.0-r2v", "HappyHorse"},
		{"happyhorse-1.0-video-edit", "HappyHorse"},
		{"happyhorse-1.1-t2v", "HappyHorse"},
		{"happyhorse-1.1-i2v", "HappyHorse"},
		{"happyhorse-1.1-r2v", "HappyHorse"},
		{"HAPPYHORSE-1.1-T2V", "HappyHorse"},
	}
	for _, c := range cases {
		if got := defaultProductIconForModel(c.name); got != c.want {
			t.Errorf("defaultProductIconForModel(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

// happyoyster 是阿里百炼的开放式世界模型系列，@lobehub/icons 没有独立的
// HappyOyster 品牌。运营已人工确认 happyoyster-1.0-adventure 使用 HappyHorse
// 图标（models.icon=HappyHorse）显示正确，因此整个 happyoyster 系列都应归因
// 到同一个可渲染的品牌图标，未手动设置图标的型号不能再回落首字母占位。
func TestDefaultProductIconForModelHappyOysterSeries(t *testing.T) {
	cases := []struct{ name, want string }{
		{"happyoyster-1.0-adventure", "HappyHorse"},
		{"happyoyster-1.0", "HappyHorse"},
		{"happyoyster-2.0-explore", "HappyHorse"},
		{"HAPPYOYSTER-1.0-ADVENTURE", "HappyHorse"},
	}
	for _, c := range cases {
		if got := defaultProductIconForModel(c.name); got != c.want {
			t.Errorf("defaultProductIconForModel(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

// happyoyster 归因到的图标键必须真实可渲染，否则映射形同虚设。
func TestHappyOysterIconKeyIsRenderable(t *testing.T) {
	if !isRenderableIconKey("HappyHorse") {
		t.Fatal("HappyHorse 图标键不可渲染，happyoyster 归因将回落首字母占位")
	}
}

// resolvePricingIcon 的既有契约：模型自带的手工图标优先于按名归因。
// 运营手动为 adventure 调整的图标不能被默认规则覆盖。
func TestResolvePricingIconHappyOysterManualIconWins(t *testing.T) {
	manual := &Model{Icon: "HappyHorse"}
	if got := resolvePricingIcon("happyoyster-1.0-adventure", manual, nil, redirectAliasView{}); got != "HappyHorse" {
		t.Errorf("手工图标应优先，resolvePricingIcon = %q, want HappyHorse", got)
	}
}

// 历史同步把阿里百炼的通义/语音模型误归因为 Yi（零一万物）：短品牌词 "yi"
// 作为子串命中了 tongyi、zhiying。这些错误的 Yi.Color 已落库，定价页把阿里
// 模型显示成零一万物 logo。按名纠正必须只作用于「明确属于阿里系且图标恰为
// Yi 变体」的记录，真正的 yi-* 模型不受影响。
func TestResolvePricingIconCorrectsYiMisattributionForAlibabaModels(t *testing.T) {
	cases := []struct {
		name   string
		stored string
		want   string
	}{
		{"tongyi-intent-detect-v3", "Yi.Color", "Qwen"},
		{"tongyi-embedding-vision-plus", "Yi.Color", "Qwen"},
		{"sambert-zhiying-v1", "Yi.Color", "Qwen"},
		{"tongyi-xiaomi-analysis-pro", "Yi.Avatar", "Qwen"},
	}
	for _, c := range cases {
		meta := &Model{Icon: c.stored}
		if got := resolvePricingIcon(c.name, meta, nil, redirectAliasView{}); got != c.want {
			t.Errorf("resolvePricingIcon(%q, icon=%q) = %q, want %q", c.name, c.stored, got, c.want)
		}
	}
}

// 真正的零一万物 yi 模型图标不能被上面的纠正规则误伤。
func TestResolvePricingIconKeepsYiLogoForRealYiModels(t *testing.T) {
	meta := &Model{Icon: "Yi.Color"}
	if got := resolvePricingIcon("yi-lightning", meta, nil, redirectAliasView{}); got != "Yi.Color" {
		t.Errorf("真正的 yi 模型图标应保留，got %q, want Yi.Color", got)
	}
}

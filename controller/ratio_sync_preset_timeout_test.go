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
	"testing"
	"time"
)

// 内置定价预设（official -100 / models.dev -101）的整包拉取必须有独立的、
// 足够容纳大响应的超时。models.dev/api.json 约 6.9MB，实测 5.6–9.2s；
// 通用抓取的 defaultTimeoutSeconds=10s 是整请求（含 body 读取）硬超时，
// 波动时必然 context deadline exceeded，使官网/官方价预设长期为空/STALE，
// 进而让官方价维度缺失、卡片显示 "-"。
//
// 这里锁定：预设专用超时必须显著大于通用超时，且不小于厂商官网抓取所用
// 的 30s（与 service/vendor_official_pricing.go 保持一致）。任何把预设拉取
// 退回 10s 的改动都会让这条用例失败。
func TestPresetFetchTimeoutAccommodatesLargeCatalog(t *testing.T) {
	if presetFetchTimeoutSeconds <= defaultTimeoutSeconds {
		t.Fatalf(
			"preset fetch timeout (%ds) must exceed the generic upstream timeout (%ds)",
			presetFetchTimeoutSeconds, defaultTimeoutSeconds,
		)
	}
	if presetFetchTimeoutSeconds < 30 {
		t.Fatalf(
			"preset fetch timeout (%ds) is too short for the ~6.9MB models.dev catalog; want >= 30s",
			presetFetchTimeoutSeconds,
		)
	}
	// The constant must remain a real duration, not a mis-scaled value.
	if time.Duration(presetFetchTimeoutSeconds)*time.Second < 30*time.Second {
		t.Fatal("preset fetch timeout duration is below 30s")
	}
}

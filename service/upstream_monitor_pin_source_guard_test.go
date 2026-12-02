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
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// 源码守卫：生产构造点必须把被测渠道 ID 传进 UpstreamProbeConfig，
// 否则 throughUterChat 的 pin 会 fail-closed 或回退到错误渠道。这条守卫
// 固定"监测转发绑定被测渠道"的契约，防止未来重构时漏传 ChannelID。
func TestMonitorRunBuildsProbeConfigWithPinnedChannel(t *testing.T) {
	raw, err := os.ReadFile("upstream_monitor_run.go")
	require.NoError(t, err)
	src := string(raw)
	require.Contains(t, src, "ChannelID:         task.ChannelId",
		"生产构造点必须把被测渠道 ID 传入 UpstreamProbeConfig")
}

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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 源码守卫：授权范围必须是一次性的，绝不写回任务配置。
// 手动 run 带 scope 但不落库；定时 run 不带 scope，永远按完整配置跑。
func TestProbeScopeIsSingleRunNeverPersisted(t *testing.T) {
	runSrc, err := os.ReadFile("upstream_monitor_run.go")
	require.NoError(t, err)
	run := string(runSrc)
	assert.NotContains(t, run, `"models": scope`,
		"按次 scope 禁止写回任务 models")
	assert.NotContains(t, run, `"model": scope`,
		"按次 scope 禁止写回任务 model")
	assert.Contains(t, run, "restrictProbeModelsByScope(models, scope)",
		"scope 必须在 endpoint∩channel 之后应用，只能缩小")

	// 定时任务入口必须继续调用无 scope 版本，避免授权意外影响后续自动运行。
	schedSrc, err := os.ReadFile("upstream_monitor.go")
	require.NoError(t, err)
	sched := string(schedSrc)
	assert.Contains(t, sched, "RunAndPersistUpstreamMonitor(ctx, task)",
		"定时任务不带 scope，按完整任务配置运行")

	// controller 手动 run 必须把请求体 models 传入 scoped 版本。
	ctrlSrc, err := os.ReadFile(filepath.Join("..", "controller", "upstream_monitor.go"))
	require.NoError(t, err)
	ctrl := string(ctrlSrc)
	assert.Contains(t, ctrl, "RunAndPersistUpstreamMonitorScopedWithOptions(c.Request.Context(), task, req.Models",
		"手动 run 必须把一次性 scope 传入执行层（带选项版本仍保留 scope 参数）")
	assert.Contains(t, ctrl, "service.RunOptions{ForceRefresh: req.Force}",
		"强制刷新只能作为一次性请求选项，不能写回任务配置")
}

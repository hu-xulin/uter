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
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestUterRouteSyncInvokesPostSyncHook 锁定根因：价格同步成功后必须触发
// runPricingPostSyncHook。此前该钩子只被定义、从未被任何同步路径调用，
// controller/model_desc_sync.go 里注册的描述补全实现始终空转，导致上游
// 新增、官方目录没有的模型在 models 表无记录、定价页卡片长期显示
// 「暂无描述」。用 AST 锁定调用存在，避免只修症状或未来再次断开接线。
func TestUterRouteSyncInvokesPostSyncHook(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "uterroute_upstream_task.go", nil, 0)
	require.NoError(t, err)

	var syncFn *ast.FuncDecl
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Name.Name == "runUterRouteUpstreamSync" {
			syncFn = fn
			break
		}
	}
	require.NotNil(t, syncFn, "runUterRouteUpstreamSync must exist")

	called := false
	ast.Inspect(syncFn.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "runPricingPostSyncHook" {
			called = true
		}
		return true
	})
	require.True(t, called,
		"runUterRouteUpstreamSync must call runPricingPostSyncHook after a successful price sync so model metadata and descriptions get completed")
}

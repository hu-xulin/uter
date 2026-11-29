# >>> uter lobe-icon gate >>>
# 本地提交门禁 —— LobeHub 图标扩展名契约。
#
# 由 `web/scripts/setup-git-hooks.mjs` 追加到 .git/hooks/pre-commit。
# 与设计令牌门禁一样插在身份守卫之前：身份守卫的 origin 不匹配分支会
# `exit 0` 提前结束整个钩子，排在它之后的片段会变成死代码。
#
# 检查器以 node_modules 下真实存在的文件为唯一事实源，刻意不读取
# package.json 入口与任何测试断言 —— 历史上 .mjs -> .js 的误改同步改写了
# 测试期望路径，使 bun run test 全绿但图标全部降级。
#
# 只在本次提交涉及 web/ 时运行，避免纯后端提交被无谓打扰。
lobe_staged="$(git diff --cached --name-only 2>/dev/null || true)"

if printf '%s\n' "$lobe_staged" | grep -q '^web/'; then
  if command -v node >/dev/null 2>&1; then
    lobe_runner="node"
  elif command -v bun >/dev/null 2>&1; then
    lobe_runner="bun"
  else
    echo "⚠️ 找不到 node / bun，跳过本地图标契约检查（CI 门禁仍然会拦截）。" >&2
    lobe_runner=""
  fi

  if [ -n "$lobe_runner" ]; then
    if ! "$lobe_runner" web/scripts/check-lobe-icon-extension.mjs; then
      echo "" >&2
      echo "✗ LobeHub 图标契约不合规，本次提交已阻断。" >&2
      echo "  · 动态 import 模板与 webpackInclude 注释必须与已安装包无固定扩展名一致。" >&2
      echo "  · 禁止凭 package.json 入口或测试断言推断扩展名：二者都可能被同次提交改写。" >&2
      exit 1
    fi
  fi
fi
# <<< uter lobe-icon gate <<<

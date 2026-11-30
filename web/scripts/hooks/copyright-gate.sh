# >>> uter copyright gate >>>
# 本地提交门禁 —— 版权头自动补齐。
#
# 由 `web/scripts/setup-git-hooks.mjs` 插入到 `.git/hooks/pre-commit`，位置在
# 身份守卫之前（身份守卫的 origin 不匹配分支会 `exit 0` 提前结束整个钩子）。
#
# 与 `copyright:check`（CI / verify-all 下游门禁）共用同一个检查器，但这里是
# **提交前自动修复**：只对本次暂存、且位于 web/src 或 web/scripts 的源文件
# 补版权头并重新暂存，避免「先提交、再补头、再提交」的重复劳动。
#
# 并发安全由 `copyright-precommit.mjs` 保证：目标文件若同时存在未暂存改动，
# 阻断提交而不是覆盖别人的 WIP。
copyright_staged="$(git diff --cached --name-only 2>/dev/null || true)"

if printf '%s\n' "$copyright_staged" | grep -q '^web/'; then
  if command -v node >/dev/null 2>&1; then
    copyright_runner="node"
  elif command -v bun >/dev/null 2>&1; then
    copyright_runner="bun"
  else
    echo "⚠️ 找不到 node / bun，跳过本地版权头门禁（CI 门禁仍会拦截）。" >&2
    copyright_runner=""
  fi

  if [ -n "$copyright_runner" ]; then
    if ! "$copyright_runner" web/scripts/copyright-precommit.mjs; then
      echo "" >&2
      echo "✗ 版权头门禁未通过，本次提交已阻断。" >&2
      echo "  · 新增 web/src 或 web/scripts 源文件时应带项目 AGPL 版权头。" >&2
      echo "  · 可手动执行 bun run copyright 后重新暂存，禁止 --no-verify 绕过。" >&2
      exit 1
    fi
  fi
fi
# <<< uter copyright gate <<<

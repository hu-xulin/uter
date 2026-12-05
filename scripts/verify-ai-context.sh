#!/usr/bin/env bash
#
# verify-ai-context.sh — 跨账号 / 跨 AI 客户端上下文一致性门禁
#
# 检查唯一真相源是否存在、可入版本库、已脱敏、被所有客户端入口引用，
# 且 .claude/skills 适配器仍指向 canonical skill。退出码 0=PASS，1=FAIL，2=环境不满足。

set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT" || exit 2

FAIL=0
ok()  { printf '  [OK]   %s\n' "$1"; }
bad() { printf '  [FAIL] %s\n' "$1"; FAIL=1; }

ENTRY_FILES="AGENTS.md CLAUDE.md .qoder/rules/uter-context.md"
TRUTH_FILES=".agents/context/PROJECT-CONTEXT.md .agents/context/PROJECT-CONTEXT-DETAIL.md"

printf '%s\n' 'AI 上下文一致性检查'

# 1. 客户端入口与真相源文件存在
for f in $ENTRY_FILES $TRUTH_FILES; do
  if [ -f "$f" ]; then ok "存在 $f"; else bad "缺失 $f"; fi
done

# 2. 所有客户端入口都指向同一真相源
for f in $ENTRY_FILES; do
  if [ -f "$f" ] && grep -Fq 'PROJECT-CONTEXT.md' "$f"; then
    ok "$f 引用共享真相源"
  else
    bad "$f 未引用 PROJECT-CONTEXT.md"
  fi
done

# 3. 真相源不得被 gitignore 排除
for f in $TRUTH_FILES .qoder/rules/uter-context.md; do
  if [ -f "$f" ] && git check-ignore -q "$f"; then
    bad "$f 被 gitignore 排除，无法跨账号共享"
  else
    ok "$f 可入版本库"
  fi
done

# 4. 敏感串不得进入版本库
for f in $TRUTH_FILES .qoder/rules/uter-context.md; do
  if [ -f "$f" ] && { grep -Fq 'Uter$AI@888!.' "$f" || grep -Fq 'Uter.ai2026' "$f" || grep -Fq 'huxulin.hxl@gmail.com' "$f"; }; then
    bad "$f 含未脱敏凭据或邮箱"
  else
    ok "$f 已脱敏"
  fi
done

# 5. skill 适配器指向 canonical（有意分层，不是字节副本）
for s in i18n-translate shadcn-ui vercel-react-best-practices; do
  canonical=".agents/skills/$s/SKILL.md"
  adapter=".claude/skills/$s/SKILL.md"
  if [ ! -f "$canonical" ]; then
    bad "canonical skill 缺失 $canonical"
  elif [ ! -f "$adapter" ]; then
    bad "Claude 适配器缺失 $adapter"
  elif grep -Fq "$canonical" "$adapter"; then
    ok "$s 适配器指向 canonical"
  else
    bad "$s 适配器未指向 canonical（禁止双写覆盖）"
  fi
done

# 6. 账号私有记忆目录必须继续被 gitignore
for f in .workbuddy/memory/MEMORY.md .workbuddy-ai/memory/MEMORY.md; do
  if git check-ignore -q "$f"; then
    ok "$f 保持本地未跟踪"
  else
    bad "$f 未被 gitignore，凭据可能进入版本库"
  fi
done

# 7. 不得出现第二套被跟踪的真相源
extra="$(git ls-files | grep -E '(^|/)PROJECT-CONTEXT' | grep -v '^\.agents/context/' || true)"
if [ -z "$extra" ]; then
  ok '无第二套被跟踪的上下文文件'
else
  bad "存在第二套上下文文件: $extra"
fi

if [ "$FAIL" -eq 0 ]; then
  printf '%s\n' 'AI 上下文一致性检查: PASS'
  exit 0
fi
printf '%s\n' 'AI 上下文一致性检查: FAIL'
exit 1

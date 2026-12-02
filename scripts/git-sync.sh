#!/usr/bin/env bash
#
# git-sync.sh — 显式路径 → 分类 → 暂存 → 安全扫描 → 提交 → 推送验证
#
# 安全约束：
#   1. 不再提供 git add -u / --all / --force。每次必须显式给出提交路径。
#   2. 任务开始前存在 staged 文件时立即停止，避免混入并发会话改动。
#   3. 暂存前调用统一文件分类器；B/E 类阻断，C 类交给内容扫描器复核。
#   4. 暂存后执行 git diff --cached --check 与统一秘密扫描器。
#   5. 推送前重新 fetch，发现远端领先立即停止；推送后核对远程 SHA。
#
# 用法：
#   ./scripts/git-sync.sh -m "说明" -- path/to/file.ts path/to/dir
#   ./scripts/git-sync.sh --dry -m "说明" -- path/to/file.ts
#
set -euo pipefail

MSG=""
DRY=0
PATHS=()
PARSE_PATHS=0

while [ $# -gt 0 ]; do
  if [ "$PARSE_PATHS" -eq 1 ]; then
    PATHS+=("$1")
    shift
    continue
  fi
  case "$1" in
    -m|--message) MSG="${2:-}"; shift 2 ;;
    --dry) DRY=1; shift ;;
    --all|--force|-f)
      echo "❌ $1 已禁用：必须显式列出提交路径，且不得绕过安全检查。" >&2
      exit 1 ;;
    --) PARSE_PATHS=1; shift ;;
    -h|--help)
      sed -n '2,20p' "$0" | sed 's/^#\{1,2\} //'
      exit 0 ;;
    *) echo "未知参数: $1（用 -h 查看用法）" >&2; exit 1 ;;
  esac
done

if [ "${#PATHS[@]}" -eq 0 ]; then
  echo "❌ 必须通过 -- 显式给出至少一个提交路径。" >&2
  exit 1
fi
if [ -z "$MSG" ]; then
  echo "❌ 必须用 -m/--message 提供提交信息。" >&2
  exit 1
fi

ROOT="$(git rev-parse --show-toplevel)"
cd "$ROOT"
BRANCH="$(git branch --show-current)"
if [ "$BRANCH" != "main" ]; then
  echo "❌ 当前分支为 $BRANCH；本流程只允许 main。" >&2
  exit 1
fi

HEAD_BEFORE="$(git rev-parse HEAD)"
STAGED_BEFORE="$(git diff --cached --name-only)"
if [ -n "$STAGED_BEFORE" ]; then
  echo "❌ 索引中已有暂存改动，拒绝混入：" >&2
  echo "$STAGED_BEFORE" >&2
  exit 1
fi

echo "▶ 基线 HEAD=$HEAD_BEFORE branch=$BRANCH"
echo "▶ 显式路径（${#PATHS[@]}）："
printf '   %s\n' "${PATHS[@]}"

node scripts/git-security/classify-paths.mjs -- "${PATHS[@]}"

for p in "${PATHS[@]}"; do
  if [ ! -e "$p" ] && ! git ls-files --error-unmatch -- "$p" >/dev/null 2>&1; then
    echo "❌ 路径不存在且不是已跟踪文件：$p" >&2
    exit 1
  fi
done

git fetch origin "$BRANCH"
AHEAD_BEHIND="$(git rev-list --left-right --count "HEAD...origin/$BRANCH")"
LOCAL_AHEAD="${AHEAD_BEHIND%%[[:space:]]*}"
REMOTE_AHEAD="${AHEAD_BEHIND##*[[:space:]]}"
if [ "$REMOTE_AHEAD" -ne 0 ]; then
  echo "❌ 远程 main 领先 $REMOTE_AHEAD 个提交，请先安全整合后再提交。" >&2
  exit 1
fi

git add -- "${PATHS[@]}"

TO_COMMIT="$(git diff --cached --name-only)"
if [ -z "$TO_COMMIT" ]; then
  echo "❌ 暂存后没有待提交内容。" >&2
  exit 1
fi
echo "▶ 暂存文件（$(printf '%s\n' "$TO_COMMIT" | wc -l | tr -d ' ')）："
printf '%s\n' "$TO_COMMIT" | sed 's/^/   /'

git diff --cached --check
node scripts/git-security/scan.mjs --root="$ROOT" --mode=staged

if [ "$DRY" -eq 1 ]; then
  echo "✅ --dry：仅预览，未提交/未推送。"
  git diff --cached --stat
  exit 0
fi

git commit -m "$MSG"
HEAD_AFTER="$(git rev-parse HEAD)"
if [ "$HEAD_AFTER" = "$HEAD_BEFORE" ]; then
  echo "❌ 提交后 HEAD 未变化。" >&2
  exit 1
fi
echo "✅ 已提交: ${HEAD_AFTER:0:9} $MSG"

git fetch origin "$BRANCH"
AHEAD_BEHIND_AFTER="$(git rev-list --left-right --count "HEAD...origin/$BRANCH")"
LOCAL_AHEAD_AFTER="${AHEAD_BEHIND_AFTER%%[[:space:]]*}"
REMOTE_AHEAD_AFTER="${AHEAD_BEHIND_AFTER##*[[:space:]]}"
if [ "$REMOTE_AHEAD_AFTER" -ne 0 ] || [ "$LOCAL_AHEAD_AFTER" -ne 1 ]; then
  echo "❌ 推送前分支状态异常（ahead=$LOCAL_AHEAD_AFTER behind=$REMOTE_AHEAD_AFTER）。" >&2
  exit 1
fi

git push origin "HEAD:$BRANCH"
REMOTE_SHA="$(git ls-remote origin "refs/heads/$BRANCH" | awk '{print $1}')"
if [ "$REMOTE_SHA" != "$HEAD_AFTER" ]; then
  echo "❌ 推送后远程 SHA 不匹配：local=$HEAD_AFTER remote=$REMOTE_SHA" >&2
  exit 1
fi

echo "🎉 已推送并核对远程 HEAD=$REMOTE_SHA"

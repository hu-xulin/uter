#!/usr/bin/env bash
#
# verify-all.sh — uter 统一质量门禁入口
#
# 目的：把散落在 web/package.json、makefile、CI workflow 里的检查收敛为
#      一条本地命令，并强制输出「实际运行的命令 + 退出码 + 耗时」。
#      对应《AGENTS.md → AI Agent Operating Discipline》第 2、3 条：
#      门禁必须真跑，报告必须带证据，不得口头宣称通过。
#
# 用法：
#   ./scripts/verify-all.sh            # 全量
#   ./scripts/verify-all.sh --quick    # 跳过慢套件（Go test / vitest / 生产构建）
#   ./scripts/verify-all.sh --help
#
# 退出码：0 = 全部通过；1 = 至少一个门禁失败；2 = 环境不满足（命令缺失）
#
# 注意：本脚本只做「检查」，不执行 git 写操作。唯一例外是 Go embed 前置步骤
#      （scripts/quality/ensure-go-embed-artifacts.sh）——它只在缺失时补一个
#      空 web/dist/index.html，让 //go:embed 可被解析；与 CI 后端作业的做法
#      一致，且不会覆盖已有真实前端产物。前端构建步骤本身也会写 web/dist。

set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
QUICK=0
FRONTEND_TIMEOUT=${FRONTEND_TIMEOUT:-900}

for arg in "$@"; do
  case "$arg" in
    --quick) QUICK=1 ;;
    -h|--help)
      sed -n '3,17p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      printf '未知参数: %s（用 --help 查看用法）\n' "$arg" >&2
      exit 2
      ;;
  esac
done

cd "$ROOT" || exit 2

# ---------- 输出辅助 ----------
C_RESET=$'\033[0m'; C_BOLD=$'\033[1m'; C_DIM=$'\033[2m'
C_GREEN=$'\033[32m'; C_RED=$'\033[31m'; C_YELLOW=$'\033[33m'

STEP_NO=0
NAMES=(); STATUSES=(); CODES=(); SECS=(); CMDS=()

# step <名称> <命令> [工作目录]
step() {
  local name="$1" cmd="$2" workdir="${3:-$ROOT}"
  STEP_NO=$((STEP_NO + 1))
  printf '\n%s[%d] %s%s\n' "$C_BOLD" "$STEP_NO" "$name" "$C_RESET" >&2
  printf '%s  $ (cd %s)%s\n' "$C_DIM" "${workdir#$ROOT/}" "$C_RESET" >&2
  printf '%s     %s%s\n' "$C_DIM" "$cmd" "$C_RESET" >&2

  local t0 rc t1
  t0=$(date +%s)
  ( cd "$workdir" && eval "$cmd" )
  rc=$?
  t1=$(date +%s)

  NAMES+=("$name"); CODES+=("$rc"); SECS+=($((t1 - t0))); CMDS+=("$cmd")
  if [ "$rc" -eq 0 ]; then
    STATUSES+=("PASS")
    printf '  %s✓ PASS%s (%ds)\n' "$C_GREEN" "$C_RESET" "$((t1 - t0))" >&2
  else
    STATUSES+=("FAIL")
    printf '  %s✗ FAIL%s (exit %d, %ds)\n' "$C_RED" "$C_RESET" "$rc" "$((t1 - t0))" >&2
  fi
  return 0
}

skip() {
  local name="$1" why="$2"
  STEP_NO=$((STEP_NO + 1))
  printf '\n%s[%d] %s%s\n' "$C_BOLD" "$STEP_NO" "$name" "$C_RESET" >&2
  printf '  %s- SKIP%s (%s)\n' "$C_YELLOW" "$C_RESET" "$why" >&2
  NAMES+=("$name"); STATUSES+=("SKIP"); CODES+=("-"); SECS+=(0); CMDS+=("(skipped) ${why}")
}

# ---------- 环境预检 ----------
printf '%s== uter 统一质量门禁 ==%s\n' "$C_BOLD" "$C_RESET"
printf '根目录: %s\n' "$ROOT"
printf '模式:   %s\n' "$([ "$QUICK" -eq 1 ] && echo 'quick（跳过慢套件）' || echo 'full（全量）')"

MISSING=()
command -v go  >/dev/null 2>&1 || MISSING+=("go")
command -v bun >/dev/null 2>&1 || MISSING+=("bun")

# ---------- 变更保护：开工前快照工作区 ----------
DIRTY_COUNT=$(git status --porcelain 2>/dev/null | wc -l | tr -d ' ')
BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo '(unknown)')
HEAD_SHA=$(git rev-parse --short HEAD 2>/dev/null || echo '(unknown)')
printf '分支:   %s @ %s\n' "$BRANCH" "$HEAD_SHA"
printf '工作区: %s 处未提交改动（本脚本不会修改其中任何内容）\n' "$DIRTY_COUNT"

# ---------- Go //go:embed 前置产物（必须先于 Go vet / Go test） ----------
# main.go 的 //go:embed web/dist 与 //go:embed web/dist/index.html 要求
# web/dist/index.html 在编译期可读。CI 后端作业在 go vet 前调用
# make-frontend-placeholder.sh；本地此前没有这一步，导致 Go vet 因「前端尚未
# 构建」而报 no matching files found（假阴性，与 UEQE compute_verdict 同类）。
# 这里与 CI 对齐：先补最小骨架，再跑 Go 门禁；真实前端产物仍由 build:check 与
# 原生文档产物校验负责，骨架不覆盖已有产物、也不代表前端构建通过。
if command -v go >/dev/null 2>&1; then
  step "AI 上下文一致性" '"$ROOT/scripts/verify-ai-context.sh" 2>&1'
  step "项目名拼写门禁" "bun \"$ROOT/scripts/check-project-spelling.mjs\" 2>&1"
  step "Go embed 前置产物" '"$ROOT/scripts/quality/ensure-go-embed-artifacts.sh" 2>&1'
fi

# ---------- Go 后端 ----------
if command -v go >/dev/null 2>&1; then
  step "Go 格式"   'gofmt_files=$(gofmt -l . 2>/dev/null | grep -v "^vendor/" || true); if [ -n "$gofmt_files" ]; then echo "以下文件未 gofmt:"; echo "$gofmt_files"; exit 1; fi'
  step "Go vet (all three modules)" 'GOWORK=off go vet ./... 2>&1 && (cd relaykit && GOWORK=off go vet ./...) && (cd tokenkit && GOWORK=off go vet ./...)'
  if [ "$QUICK" -eq 1 ]; then
    skip "Go 测试 (make test)" "--quick 模式跳过"
  else
    step "Go 测试 (make test)" 'make test 2>&1'
  fi
else
  skip "Go 后端全部门禁" "未检测到 go 命令"
fi

# ---------- 前端 ----------
if command -v bun >/dev/null 2>&1 && [ -d "$ROOT/web" ]; then
  step "前端 类型检查 (tsgo)"    'bun run typecheck 2>&1'                 "$ROOT/web"
  step "前端 Lint (oxlint+i18n)" 'bun run lint 2>&1'                      "$ROOT/web"
  step "设计令牌门禁 (strict)"   'bun run lint:design:strict 2>&1'        "$ROOT/web"
  # §28.3：规范声明 ↔ 运行真源 ↔ 展示页（含 file:// 单文件内联快照）逐值一致。
  # 这道门禁缺失时，改了规范值但没刷新快照，离线打开核查页只会看到旧值。
  step "设计展示页数据链校验"   'bun run design:showcase:check 2>&1'      "$ROOT/web"
  step "版权头检查"              'bun run copyright:check 2>&1'           "$ROOT/web"
  step "格式检查"                'bun run format:check 2>&1'              "$ROOT/web"
  if [ "$QUICK" -eq 1 ]; then
    skip "前端 单元测试 (vitest)"      "--quick 模式跳过"
    skip "前端 生产构建 (build:check)" "--quick 模式跳过"
  else
    step "前端 单元测试 (vitest)"      "bun run test 2>&1"                 "$ROOT/web"
    step "前端 生产构建 (build:check)" "bun run build:check 2>&1"          "$ROOT/web"
    # build:check 会清空并重建 web/dist，同时生成 7 份 docs-search 索引、
    # 把 web/public 下的 user-guide / apps-assets 等静态资产拷进 dist。
    # go:embed 对缺失路径是静默跳过的：少了这些产物，编译照样通过、服务能起，
    # 但 /docs 的搜索永远空、截图裂图。这里用发布链路共用的校验脚本把
    # 「缺产物」变成硬失败，而不是交给下游测试去间接暴露。文档站已退役，
    # 没有第二个构建步骤，也没有可以 SKIP 的独立工程。
    step "原生文档产物完整性" '"$ROOT/scripts/verify-docs-artifacts.sh" "$ROOT/web/dist" 2>&1'
    # 定价链路必须逐段交叉验证：上游表达式/落库自洽/比较 API/卡片 DOM。
    # 这里跑确定性链路；带真实登录态的浏览器逐卡复核用
    # ./scripts/verify-pricing-chain.sh --browser 单独执行并附截图。
    step "定价全链路只读交叉验证" '"$ROOT/scripts/verify-pricing-chain.sh" 2>&1'
  fi
else
  skip "前端全部门禁" "未检测到 bun 或 web/ 目录"
fi

# ---------- 安全扫描（UEQE security 引擎） ----------
# 整改项（验收报告 §10）：verify-all 此前不含 security 层，本地门禁缺
# govulncheck / gitleaks / 敏感文件抽查；工具缺失时 SKIP 不 FAIL（与 CI
# vulnscan job 互补，CI 为权威强制层）。
# ---------- UAP-QE 轻量自检（UAP 1.1.0）----------
# 只校验 QE 引擎/验证器真实可运行 + 门禁报告绑定当前 HEAD；
# 不把 NOT_TESTED 指标伪装成 PASS，也不因指标未达标阻断逐改动提交。
# 全量质量门禁仍由 CI 的 uap validate --all / uap test --all 承担。
if [ -f "$ROOT/scripts/quality/uap-qe-selfcheck.mjs" ]; then
  step "UAP-QE 自检 (引擎/验证器/HEAD 绑定)" "node \"$ROOT/scripts/quality/uap-qe-selfcheck.mjs\" 2>&1" "$ROOT"
else
  skip "UAP-QE 自检" "自检脚本不存在（UAP-QE 未安装）"
fi

if [ "$QUICK" -eq 1 ]; then
  skip "安全扫描 (UEQE security)" "--quick 模式跳过"
elif [ -x "$ROOT/scripts/quality/uter-quality.sh" ] \
     && command -v govulncheck >/dev/null 2>&1 \
     && command -v gitleaks >/dev/null 2>&1; then
  step "安全扫描 (UEQE security)" '"$ROOT/scripts/quality/uter-quality.sh" security 2>&1' "$ROOT"
else
  skip "安全扫描 (UEQE security)" "缺 govulncheck/gitleaks 或 uter-quality.sh（CI vulnscan job 兜底）"
fi

# ---------- 汇总 ----------
printf '\n%s== 门禁汇总 ==%s\n' "$C_BOLD" "$C_RESET"
printf '%s\n' "--------------------------------------------------------------------------------"
printf '%-30s %-8s %-6s %s\n' "检查项" "结果" "耗时" "退出码"
printf '%s\n' "--------------------------------------------------------------------------------"

PASSED=0; FAILED=0; SKIPPED=0
i=0
while [ "$i" -lt "${#NAMES[@]}" ]; do
  case "${STATUSES[$i]}" in
    PASS) PASSED=$((PASSED + 1)); color="$C_GREEN" ;;
    FAIL) FAILED=$((FAILED + 1)); color="$C_RED" ;;
    *)    SKIPPED=$((SKIPPED + 1)); color="$C_YELLOW" ;;
  esac
  printf '%-30s %s%-8s%s %-6ss %s\n' \
    "${NAMES[$i]}" "$color" "${STATUSES[$i]}" "$C_RESET" "${SECS[$i]}" "${CODES[$i]}"
  i=$((i + 1))
done
printf '%s\n' "--------------------------------------------------------------------------------"
printf '通过 %d / 失败 %d / 跳过 %d\n' "$PASSED" "$FAILED" "$SKIPPED"

# 失败项回显，便于直接复制复现
if [ "$FAILED" -gt 0 ]; then
  printf '\n%s失败项复现命令：%s\n' "$C_RED" "$C_RESET"
  i=0
  while [ "$i" -lt "${#NAMES[@]}" ]; do
    if [ "${STATUSES[$i]}" = "FAIL" ]; then
      printf '  # %s\n  %s\n' "${NAMES[$i]}" "${CMDS[$i]}"
    fi
    i=$((i + 1))
  done
fi

if [ "${#MISSING[@]}" -gt 0 ]; then
  printf '\n%s环境缺失: %s%s\n' "$C_YELLOW" "${MISSING[*]}" "$C_RESET"
fi

if [ "$FAILED" -gt 0 ]; then
  printf '\n%s✗ 门禁未通过%s — 请修复后重跑：./scripts/verify-all.sh\n' "$C_RED" "$C_RESET"
  exit 1
fi

# Full mode is a release/PR gate: missing tools, omitted suites, or unavailable
# project components must never be reported as a successful verification.
# --quick is explicitly a partial developer convenience and remains non-authoritative.
if [ "$SKIPPED" -gt 0 ] && [ "$QUICK" -eq 0 ]; then
  printf '\n%s✗ 全量门禁不完整%s — 存在 %d 项 SKIP；补齐环境并重新执行全量检查。\n' "$C_RED" "$C_RESET" "$SKIPPED"
  exit 2
fi

if [ "$QUICK" -eq 1 ]; then
  printf '\n%s⚠ 快速检查完成（非完整质量验收）%s\n' "$C_YELLOW" "$C_RESET"
  exit 0
fi

printf '\n%s✓ 全部门禁通过%s\n' "$C_GREEN" "$C_RESET"
exit 0

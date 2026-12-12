#!/usr/bin/env bash
#
# verify-pricing-chain.sh — 定价全链路只读交叉验证
#
# 目的：把「上游公开表达式 → 归一化/落库 → 生产自洽核验 → 比较 API 维度 →
#       卡片 DOM 渲染」的交叉验证收敛为一条真实执行的命令。所有步骤只读：
# 不改数据库、不改价格、不写业务数据。
#
# 覆盖两套六价体系，公式互不套用：
#   - 优特-Router（Dreamrouter）：渠道售价不除汇率，进价=售价×6.886÷6.69
#   - 优特-API / 优特-Claude / 优特-GPT（xxapi）：渠道售价=面值×r÷A，
#     进价=售价×充值成本率（成本率仅一次）
#
# 用法：
#   ./scripts/verify-pricing-chain.sh
#   ./scripts/verify-pricing-chain.sh --browser
#   ./scripts/verify-pricing-chain.sh --browser --base-url http://127.0.0.1:3001
#
# --browser 使用 web/.env.local 中的 VISUAL_TEST_EMAIL / VISUAL_TEST_PASSWORD
# 建立真实登录态，逐个模型核对角标与每条可见折扣行，并附加浏览器截图。
# 未配置凭据时浏览器用例显式 SKIPPED，不会被当作通过。
#
# 退出码：0 = 全部执行步骤通过；1 = 至少一步失败；2 = 参数错误。

set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BROWSER=0
BASE_URL="${VISUAL_BASE_URL:-http://127.0.0.1:3000}"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --browser)
      BROWSER=1
      shift
      ;;
    --base-url)
      if [ "$#" -lt 2 ]; then
        printf '%s\n' '--base-url 缺少参数' >&2
        exit 2
      fi
      BASE_URL="$2"
      shift 2
      ;;
    -h|--help)
      sed -n '3,17p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      printf '未知参数: %s（用 --help 查看用法）\n' "$1" >&2
      exit 2
      ;;
  esac
done

C_RESET=$'\033[0m'; C_BOLD=$'\033[1m'; C_DIM=$'\033[2m'
C_GREEN=$'\033[32m'; C_RED=$'\033[31m'

NAMES=(); STATUSES=(); CODES=(); CMDS=()

step() {
  local name="$1" workdir="$2"; shift 2
  printf '\n%s%s%s\n' "$C_BOLD" "$name" "$C_RESET" >&2
  printf '%s  $ (cd %s) %s%s\n' "$C_DIM" "${workdir#$ROOT/}" "$*" "$C_RESET" >&2
  ( cd "$workdir" && "$@" )
  local rc=$?
  if [ "$rc" -eq 0 ]; then
    STATUSES+=("PASS")
    printf '  %s✓ PASS%s (exit %d)\n' "$C_GREEN" "$C_RESET" "$rc" >&2
  else
    STATUSES+=("FAIL")
    printf '  %s✗ FAIL%s (exit %d)\n' "$C_RED" "$C_RESET" "$rc" >&2
  fi
  NAMES+=("$name"); CODES+=("$rc"); CMDS+=("$*")
  return 0
}

printf '%s== 定价全链路只读交叉验证 ==%s\n' "$C_BOLD" "$C_RESET"
printf '根目录: %s\n' "$ROOT"

step '上游表达式 → 落库 → 自洽核验 → 比较 API 维度' "$ROOT" \
  env GOWORK=off go -C "$ROOT" test ./service \
  -run 'TestDreamrouterPricingChainFixture|TestComparisonDimensionsCoverVisibleDiscountRows' \
  -count=1

step '后端比较结果 → 定价卡片 DOM 折扣行' "$ROOT/web" \
  npx vitest run src/features/pricing/__tests__/display-crosscheck-discount-rows.test.tsx

step 'xxapi 三渠道六价交叉验证（API/数据库/算术/范围/证据）' "$ROOT" \
  env GOWORK=off go -C "$ROOT" test ./service \
  -run 'TestXXAPISixPrice|TestXXAPIChannelScope|TestXXAPIFiveWay' \
  -count=1

if [ "$BROWSER" -eq 1 ]; then
  step '真实浏览器逐卡截图与 DOM 复核' "$ROOT/web" \
    env VISUAL_BASE_URL="$BASE_URL" npx playwright test \
    --config e2e/visual/playwright.config.ts \
    e2e/visual/pricing-chain.spec.ts
else
  printf '\n%s浏览器复核未执行%s（加 --browser 启用；这不是失败项）\n' \
    "$C_DIM" "$C_RESET" >&2
fi

printf '\n%s== 交叉验证汇总 ==%s\n' "$C_BOLD" "$C_RESET"
printf '%-48s %-8s %s\n' '检查项' '结果' '退出码'
i=0
FAILED=0
while [ "$i" -lt "${#NAMES[@]}" ]; do
  if [ "${STATUSES[$i]}" = 'FAIL' ]; then FAILED=$((FAILED + 1)); fi
  printf '%-48s %-8s %s\n' "${NAMES[$i]}" "${STATUSES[$i]}" "${CODES[$i]}"
  i=$((i + 1))
done

if [ "$FAILED" -gt 0 ]; then
  printf '\n%s✗ 定价全链路交叉验证未通过%s\n' "$C_RED" "$C_RESET" >&2
  exit 1
fi

printf '\n%s✓ 定价全链路交叉验证通过%s\n' "$C_GREEN" "$C_RESET"
exit 0

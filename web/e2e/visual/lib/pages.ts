import type { OpenOptions } from './harness'

export interface VisualRoute extends OpenOptions {
  /** 截图文件名前缀，一旦定下不要改，改了等于作废旧基线 */
  name: string
  /** 路由路径，相对 baseURL */
  path: string
  /** 是否截整页。默认 false（只截首屏），长页面按需打开 */
  fullPage?: boolean
  /** 暂不纳入日常比对（易变、依赖第三方、待修复），仍保留声明以便后续启用 */
  disabled?: boolean
  disabledReason?: string
}

/**
 * 免登录路由清单。
 *
 * 这是**视觉基线资产**而非随手清单：新增条目等于新增基线，删除条目必须同步删除
 * `*.spec.ts-snapshots/` 下对应 PNG，否则基线目录会堆积孤儿文件。
 */
export const PUBLIC_ROUTES: VisualRoute[] = [
  {
    name: 'home',
    path: '/',
    ready: 'header',
    // 首页统计数字是 IntersectionObserver 触发的 rAF count-up 动画，截图落在
    // 哪一帧不确定（99/198/79 vs 99/199/80），属动态内容而非 UI 回归。mask 在
    // 期望/实际两侧同区域覆盖，不改动基线、不放宽阈值。
    mask: ['[data-visual-dynamic="home-stat-value"]'],
  },
  { name: 'about', path: '/about', ready: 'main, [role="main"]' },
  // pricing / rankings 虽在公开导航里，但 HeaderNavModules.*.requireAuth=true
  // 时路由守卫会把未登录访问重定向到 /sign-in。放在公开轨只会截到登录页当
  // 基线（历史 8 个 diff 中有 4 个的根因）。这两页已移到 AUTH_GATED_PUBLIC_ROUTES，
  // 由鉴权轨在登录态采集真实的定价/排行页面。
  { name: 'docs', path: '/docs', ready: 'main, [role="main"]' },
  { name: 'sign-in', path: '/sign-in', ready: 'form' },
  { name: 'sign-up', path: '/sign-up', ready: 'form' },
  { name: 'forgot-password', path: '/forgot-password', ready: 'form' },
  { name: 'error-404', path: '/404' },
  { name: 'error-500', path: '/500' },
  { name: 'privacy-policy', path: '/privacy-policy' },
  { name: 'user-agreement', path: '/user-agreement' },
  { name: 'recharge-agreement', path: '/recharge-agreement' },
]

/**
 * 公开导航但受 `HeaderNavModules.*.requireAuth` 守卫的页面。
 *
 * 产品口径（2026-11-30 决策）：pricing / rankings 定位为「需登录访问」。
 * DB options.HeaderNavModules 中二者 requireAuth=true，路由守卫会把未登录
 * 访问重定向到 /sign-in。因此它们不能放进 PUBLIC_ROUTES 由公开轨采集——
 * 否则每张基线都是登录页（历史 8 个视觉 diff 中 4 个的根因）。
 *
 * 这里单独声明，由 authed.spec.ts 在真实登录态下串行采集，与 axe 轨的
 * AUTH_GATED_PUBLIC_ROUTES 保持同一口径：既覆盖真实 DOM，又不伪造公开语义。
 */
export const AUTH_GATED_PUBLIC_ROUTES: VisualRoute[] = [
  {
    name: 'pricing',
    path: '/pricing',
    ready: 'main, [role="main"]',
    // 定价页受 requireAuth 守卫，必须在登录态采集真实页面（公开轨只会截到
    // /sign-in）。模型列表数据来自定价目录快照，结构稳定，无需 mask。
  },
  {
    name: 'rankings',
    path: '/rankings',
    ready: 'main, [role="main"]',
    // 排行榜的 Token 用量 / 占比 / 涨跌 / 日期轴都是实时用量数据，每次请求
    // 都变。业务组件已用 data-visual-dynamic='ranking-value' 标记这些元素，
    // 这里显式交给 harness mask（与首页 home-stat-value 同款），否则基线
    // 重采后会立刻漂移（2026-11-30 实测 8 个历史 diff 中 2 个的根因）。
    mask: ['[data-visual-dynamic="ranking-value"]'],
  },
]

/**
 * 需要登录态的路由清单（第二阶段）。
 *
 * 这些页面要求先生成 .auth/readonly.json；缺凭据时整组标记 skipped，
 * 不是 passed —— 门禁产出必须能区分「测过没问题」和「没测」。
 */
export const AUTHENTICATED_ROUTES: VisualRoute[] = [
  {
    name: 'dashboard',
    path: '/dashboard',
    ready: 'main, [role="main"]',
    // 基线口径（2026-11-28 审核后刷新）：鉴权轨 15 张 PNG 对应隔离栈当前
    // 授权账号真实状态——已完成设置引导、已有 API Key、余额/充值档位更新、
    // 当前日期与默认模型。逐项差异比例、分类与证据见
    // .uap/reports/VISUAL-BASELINE-REFRESH.json；公开页基线未改。
  },
  { name: 'keys', path: '/keys', ready: 'main, [role="main"]' },
  { name: 'wallet', path: '/wallet', ready: 'main, [role="main"]' },
  { name: 'models', path: '/models', ready: 'main, [role="main"]' },
  { name: 'usage-logs', path: '/usage-logs', ready: 'main, [role="main"]' },
  {
    name: 'playground',
    path: '/playground',
    ready: 'main, [role="main"]',
    // 输入框底部的模型选择 trigger 显示的是运行时默认模型名（如
    // MiniMax-H3），随账号配置与定价目录变化，不是 UI 样式。它属于
    // harness 约定的 volatile 内容：截图时 mask 掉，避免快照绑定动态数据
    // （2026-12-06 实测 desktop/mobile 各 533px 漂移的根因）。
    // 只在此页 mask，不影响其他鉴权页的 combobox。
    mask: ['[role="combobox"]'],
  },
  // 下面三页是管理员页面：专用测试账号是 role=1 普通用户，基线预期为 403
  // 「禁止访问」空态（三页共用同一组件）。要截真实管理页内容需管理员账号，
  // 属于后续增强，不改变本组用例的门禁语义。
  { name: 'channels', path: '/channels', ready: 'main, [role="main"]' },
  { name: 'profile', path: '/profile', ready: 'main, [role="main"]' },
  {
    name: 'subscriptions',
    path: '/subscriptions',
    ready: 'main, [role="main"]',
  },
  {
    name: 'system-settings',
    path: '/system-settings',
    ready: 'main, [role="main"]',
    disabled: true,
    disabledReason:
      '依赖超管权限与站点配置数据，待专用只读账号权限方案确定后再启用',
  },
]

export function enabledRoutes(routes: VisualRoute[]): VisualRoute[] {
  return routes.filter((route) => !route.disabled)
}

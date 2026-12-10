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
import { useQuery } from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'
import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { statusQueryOptions } from '@/lib/status-query'

import {
  shouldShowCustomerService,
  type CustomerServicePageKey,
} from './page-keys'

import './CustomerServiceWidget.css'

// 智能客服挂件（uter-cs）的 Uter 原生实现。
// 通过 Go 网关的 /api/cs/* 反代访问 uter-cs 后端（本地 3200），对外单端口，
// 不再依赖外挂的 /cs/widget.js 与 Nginx 反代。
//
// 视觉：底色/描边/文字一律取自 shadcn 主题变量
//（--background / --card / --popover / --border / --muted-foreground …），
// 因此用户切换浅色/深色或使用主题预设时本挂件自动一致，无需维护第二套配色。
// 品牌色用于：面板头部徽标、悬浮气泡圆底、发送气泡与发送按钮。
// **一律读 `var(--primary)`**，不得写死色值——否则改品牌色 / 换主题预设时
// 挂件会停在旧颜色上，成为全站唯一不同步的地方。
// 样式集中在同目录 CustomerServiceWidget.css（UDS 8.0.0 语义 Token）。
//
// 文案配置（标题/欢迎语/预置问题）由后台「部署配置」实时下发。

// 智能客服标志（品牌交付 uter-cs-1.png / uter-cs-2.png 的同一几何形）：
// 对话气泡（正圆 + 左下尾巴）+ 字母 U + 两个圆点，801x800 画布。
//
// 两张设计稿是同一标志的正负形，因此**只保留一份 path**，靠 SVG mask 把字形
// 从气泡里挖空（真透明，不是盖一层卡片色），再让 `fill` 决定气泡本体颜色：
//  · 悬浮气泡（--primary 圆底）→ fill 取 --primary-foreground：
//    白色气泡 + 镂空透出品牌紫（= uter-cs-2）
//  · 面板头部（--card 卡底）→ fill 取 --primary：
//    品牌紫气泡 + 镂空透出卡片底色（= uter-cs-1）
// 这样换主题/改品牌色时标志自动跟随，不会像位图那样停在旧颜色上；
// 任意尺寸都是矢量，26–32px 下没有位图重采样导致的边缘发虚。
// path 由位图轮廓提取后按 1.5px 容差简化，与原图 IoU > 0.99（气泡 0.9977）。
const CS_MARK_BUBBLE =
  'M382 0L446 2L501 12L549 28L607 57L659 94L705 139L741 188L767 237L787 293L798 352L800 417L795 464L787 500L777 531L752 585L725 627L690 668L650 704L589 744L547 764L513 776L449 790L395 796L340 799L281 799L229 796L108 781L62 770L24 755L67 745L103 731L120 718L124 709L124 699L117 679L74 625L56 597L37 561L18 513L7 470L0 411L2 351L13 293L34 235L58 190L91 144L127 106L165 75L216 44L264 23L322 7L356 2L381 1Z'
const CS_MARK_GLYPH =
  'M248 322L268 322L283 326L298 335L309 349L312 360L312 483L316 497L323 509L336 523L357 536L375 542L397 545L422 543L452 532L464 524L476 512L486 495L489 484L489 361L491 352L500 338L516 327L533 322L559 323L582 334L592 345L597 358L597 487L587 525L578 542L564 561L533 589L500 608L467 620L422 628L379 628L338 621L297 606L264 586L238 562L219 535L209 511L204 485L205 354L212 341L222 332L233 326L247 323ZM531 171L551 171L562 174L577 183L591 200L597 219L597 234L592 251L585 262L573 273L562 279L551 282L531 282L518 278L508 272L493 256L485 232L485 221L489 205L495 194L504 184L518 175L530 172ZM248 171L268 171L281 175L295 184L306 197L313 215L314 232L310 248L300 264L281 278L267 282L248 282L226 273L209 255L202 234L202 218L206 204L214 191L223 182L237 174L247 172Z'

function CustomerServiceMark({
  size = 28,
  fill = 'currentColor',
  className,
}: {
  size?: number
  fill?: string
  className?: string
}) {
  // mask id 必须全局唯一：挂件可能同时渲染两处标志（悬浮入口 + 展开头部），
  // 复用同一个 id 在部分浏览器上会让后挂载的实例读到已卸载的 mask 定义。
  const maskId = `cs-mark-${useId().replaceAll(/[^a-zA-Z0-9]/g, '')}`
  return (
    <svg
      width={size}
      height={size}
      viewBox='0 0 801 800'
      aria-hidden='true'
      className={className}
    >
      <defs>
        <mask
          id={maskId}
          maskUnits='userSpaceOnUse'
          x='0'
          y='0'
          width='801'
          height='800'
        >
          <path d={CS_MARK_BUBBLE} fill='#fff' />
          <path d={CS_MARK_GLYPH} fill='#000' />
        </mask>
      </defs>
      <path d={CS_MARK_BUBBLE} fill={fill} mask={`url(#${maskId})`} />
    </svg>
  )
}

interface WidgetConfig {
  title?: string
  greeting?: string
  placeholder?: string
  powered?: string
  siteToken?: string
  presetQuestions?: string[]
}

type ChatMsg = { role: 'user' | 'bot'; text: string }

// 读取站点当前语言（i18next LanguageDetector 写入 i18nextLng）。
// Uter 文档站有 7 个语言版本且内容高度重复，把语言告诉后端才能保证访客
// 收到同语言的答案。取不到时返回空串，交由后端按字符集推断兜底。
//
// ⚠️ 必须做代码映射，不能直接透传 i18next 的值。本站 i18next 用的是**自定义代码**
// `zhCN` / `zhTW`（见 i18n/languages.ts 的 convertDetectedLanguage），而智能客服
// 知识库条目标记的是 `（zh）` / `（zh-TW）`（见其 server/embed.js#entryLang）。
// 检索层按**字符串全等**判定语种（`el !== wantLang` 即降权 0.35），所以把
// `zhCN` 原样发过去等于「没有一条文档同语种」⇒ 全部条目被同等降权 ⇒ 排序失去
// 语种对齐 ⇒ 可能命中英文文档、在离线模式下被原样回显成英文答案。
// 这正是「界面是中文、回答却偶尔变英文」的根因。
function currentLang(): string {
  try {
    const raw = localStorage.getItem('i18nextLng') || ''
    switch (raw) {
      case 'zhCN':
        return 'zh'
      case 'zhTW':
        return 'zh-TW'
      default:
        break
    }
    // 其余语种（en / fr / ru / ja / vi）i18next 与知识库标记一致；浏览器标签
    // 形如 `en-US` 时取主语言子标签。
    return raw ? raw.toLowerCase().split('-')[0] : ''
  } catch {
    return ''
  }
}

// 智能客服后端基地址：来自 /api/status 的 customer_service_url。
//
// 智能客服（uter-cs）是**独立仓库、独立部署**的 Node 服务，Uter 后端不代理它，
// 由浏览器直连（跨域，CORS 由 uter-cs 侧放开）。留空表示未启用挂件。
//
// 渲染入口需要**三个门**依次成立：
//  1. customer_service_enabled —— 总开关（「站点与品牌 → 智能客服」）；
//  2. customer_service_url     —— 服务地址（环境变量 CUSTOMER_SERVICE_URL）；
//  3. customer_service_pages   —— 页面级白名单，当前路由需命中其中一项。
// 任一不成立都返回空串，调用方 `if (!base) return null` 即隐藏入口。
//
// 第三个门是**递进**关系而非并列：总开关关掉时页面级配置不生效。
//
// ⚠️ 这里走项目统一的 statusQueryOptions（见 lib/status-query.ts）而不是裸 fetch：
// /api/status 的唯一数据源是 React Query 缓存，裸 fetch 会绕过缓存、造成重复请求，
// 且拿不到运营保存选项后的刷新——挂件已挂载时读的是旧快照，「保存后入口不变化」。
// 改用共享查询后，useUpdateOption 保存 CustomerServicePages 会触发 status 刷新，
// 挂件随之重渲染，入口显隐立即生效。
function useCustomerServiceGates(): {
  base: string
  pages: CustomerServicePageKey[] | null
} {
  const { data: status } = useQuery(statusQueryOptions)

  // null = 后端未下发该字段（未升级），与「已下发但空数组=一个页面都不开」区分开：
  // 前者沿用旧行为（全开），后者是真的全关。缺省 null 故「未升级」不会被误判成全关。
  const pages = useMemo(() => {
    const rawPages = status?.customer_service_pages
    if (!Array.isArray(rawPages)) return null
    // 后端已规整过（去空白/去未知键/固定顺序），这里只做类型收窄。
    return rawPages as CustomerServicePageKey[]
  }, [status])

  const base = useMemo(() => {
    // 只在显式为 false 时关闭：字段缺失（后端未升级）时保持旧行为，仍按地址判断。
    if (status?.customer_service_enabled === false) return ''
    return String(status?.customer_service_url || '').replace(/\/+$/, '')
  }, [status])

  return { base, pages }
}

export function CustomerServiceWidget() {
  // 空字符串 = 后端未配置客服地址，此时不渲染任何入口
  const { base, pages } = useCustomerServiceGates()
  const { t } = useTranslation()
  // 默认文案跟随界面语言：后台「部署配置」下发的标题/欢迎语仍优先生效。
  const defaults = useMemo<Required<Omit<WidgetConfig, 'siteToken'>>>(
    () => ({
      title: t('Uter Customer Service'),
      greeting: t("Hi, I'm Uter's assistant 👋\nHow can I help you?"),
      placeholder: t('Type your question and press Enter'),
      powered: t('Uter Customer Service · Online 24/7'),
      presetQuestions: [],
    }),
    [t]
  )
  // 只订阅 pathname：本组件只关心「当前在哪个页面」，订阅整个 location 会在
  // 每次导航时因 query/hash 变化而重渲染（与项目内 top-nav/nav-group 同一写法）。
  const pathname = useLocation({ select: (location) => location.pathname })
  const remoteCfg = useRef<WidgetConfig | null>(null)
  const [cfg, setCfg] = useState<WidgetConfig>(defaults)
  const [open, setOpen] = useState(false)
  const [messages, setMessages] = useState<ChatMsg[]>([])
  const [input, setInput] = useState('')
  const [typing, setTyping] = useState(false)
  const [history, setHistory] = useState<{ role: string; text: string }[]>([])
  const [showPresets, setShowPresets] = useState(true)
  const [sessionId] = useState(() =>
    typeof crypto !== 'undefined' && 'randomUUID' in crypto
      ? crypto.randomUUID()
      : `cs-${Date.now()}`
  )
  const bodyRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    setCfg(remoteCfg.current ? { ...defaults, ...remoteCfg.current } : defaults)
  }, [defaults])

  useEffect(() => {
    if (!base) return
    let alive = true
    fetch(`${base}/api/deploy/widget-config`)
      .then((r) => (r.ok ? r.json() : null))
      .then((j) => {
        if (alive && j) {
          remoteCfg.current = j as WidgetConfig
          setCfg({ ...defaults, ...j })
        }
      })
      .catch(() => {})
    return () => {
      alive = false
    }
  }, [base, defaults])

  useEffect(() => {
    if (bodyRef.current) {
      bodyRef.current.scrollTop = bodyRef.current.scrollHeight
    }
  }, [messages, typing])

  // 面板打开时把焦点交给输入框
  useEffect(() => {
    if (open) inputRef.current?.focus()
  }, [open])

  const send = async (text?: string) => {
    const q = (text ?? input).trim()
    if (!q || !base) return
    setInput('')
    setShowPresets(false)
    setMessages((m) => [...m, { role: 'user', text: q }])
    setTyping(true)
    try {
      const res = await fetch(`${base}/api/qa/public-chat`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          text: q,
          history,
          session_id: sessionId,
          // 站点当前语言：后端据此在 7 个语言版本的文档里做语种对齐，
          // 否则中文提问可能命中英文文档并回英文答案。
          lang: currentLang(),
          ...(cfg.siteToken ? { site_token: cfg.siteToken } : {}),
        }),
      })
      const data = await res.json()
      const reply =
        data && data.reply
          ? data.reply
          : t('Sorry, the service is busy. Please try again later.')
      setMessages((m) => [...m, { role: 'bot', text: reply }])
      setHistory((h) =>
        [
          ...h,
          { role: 'user', text: q },
          { role: 'assistant', text: reply },
        ].slice(-6)
      )
    } catch {
      setMessages((m) => [
        ...m,
        {
          role: 'bot',
          text: t('Sorry, the network seems unstable. Please try again later.'),
        },
      ])
    } finally {
      setTyping(false)
    }
  }

  // 页面级开关（递进于总开关）。判定逻辑收敛到纯函数 shouldShowCustomerService，
  // 组件与单测共用同一份实现，避免两边规则漂移。
  const pageEnabled = shouldShowCustomerService(pathname, pages)

  // 切到未开启的页面时收起面板。用「渲染期根据 props 变化调整 state」的标准
  // 模式（仅在 pageEnabled 翻转时更新），避免 effect 内的同步 setState。
  const [prevPageEnabled, setPrevPageEnabled] = useState(pageEnabled)

  if (pageEnabled !== prevPageEnabled) {
    setPrevPageEnabled(pageEnabled)
    if (!pageEnabled) setOpen(false)
  }

  // 两个门都通过才渲染入口：base 为空 = 后端未配置客服地址（未配置地址时即便
  // 页面开关全开也无从连接）；pageEnabled 为假 = 当前页面未开启。
  //
  // ⚠️ 这个提前 return 必须位于**所有 Hook 之后**：早于任何一个 useEffect 都会让
  // Hook 调用顺序随 base/pages 变化，触发 React 的 "Rendered fewer hooks than
  // expected" 并整页崩溃。上面的 useEffect 正是为此而下沉到此处之前。
  if (!base || !pageEnabled) return null

  return (
    <>
      {/* 悬浮气泡：品牌色圆底 + 白色标志（镂空透出品牌色，即 uter-cs-2） */}
      <button
        type='button'
        aria-label={cfg.title}
        title={cfg.title}
        onClick={() => setOpen((o) => !o)}
        className='cs-fab'
      >
        <CustomerServiceMark
          size={32}
          fill='var(--primary-foreground)'
          className='cs-mark'
        />
      </button>

      {open && (
        <div role='dialog' aria-label={cfg.title} className='cs-panel'>
          {/* 头部：品牌渐变细条 + 图标 + 标题 */}
          <div className='cs-header'>
            <span className='cs-logo'>
              <CustomerServiceMark
                size={26}
                fill='var(--primary)'
                className='cs-mark'
              />
            </span>
            <span className='cs-title'>{cfg.title}</span>
            <button
              type='button'
              onClick={() => setOpen(false)}
              aria-label={t('Close')}
              className='cs-close'
            >
              ✕
            </button>
          </div>

          {/* 消息区 */}
          <div ref={bodyRef} className='cs-messages'>
            <div className='cs-reply'>{cfg.greeting}</div>
            {messages.map((m) => (
              // 消息无业务 id，用「角色 + 内容」构造 key。不用数组索引：追加消息时
              // 索引会整体错位导致全列表重渲染（react/no-array-index-key）。
              <div
                key={`${m.role}:${m.text.slice(0, 24)}`}
                className={m.role === 'user' ? 'cs-bubble' : 'cs-reply'}
              >
                {m.text}
              </div>
            ))}
            {typing && (
              <div className='cs-typing'>
                {[0, 1, 2].map((i) => (
                  <span key={i} className='cs-dot' />
                ))}
              </div>
            )}
          </div>

          {/* 预置问题 */}
          {showPresets &&
            cfg.presetQuestions &&
            cfg.presetQuestions.length > 0 && (
              <div className='cs-presets'>
                {cfg.presetQuestions.map((q) => (
                  <button
                    type='button'
                    key={q}
                    onClick={() => send(q)}
                    className='cs-preset'
                  >
                    {q}
                  </button>
                ))}
              </div>
            )}

          {/* 输入区 */}
          <div className='cs-inputarea'>
            <input
              ref={inputRef}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') send()
              }}
              placeholder={cfg.placeholder}
              className='cs-input'
            />
            <button
              type='button'
              onClick={() => send()}
              disabled={!input.trim() || typing}
              aria-label={t('Send')}
              className='cs-send'
            >
              {t('Send')}
            </button>
          </div>

          {cfg.powered && <div className='cs-powered'>{cfg.powered}</div>}
        </div>
      )}
    </>
  )
}

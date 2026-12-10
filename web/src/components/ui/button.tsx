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
import { Button as ButtonPrimitive } from '@base-ui/react/button'
import { cva, type VariantProps } from 'class-variance-authority'
import { isValidElement, type ReactNode } from 'react'

import { Spinner } from '@/components/ui/spinner'
import { cn } from '@/lib/utils'

const buttonVariants = cva(
  // 圆角统一走 UDS 8.0 默认按钮令牌 `--ds-radius-lg`（= lg 8px），
  // 普通按钮与图标按钮同档。写在基类上会让调用方的 rounded-* 覆盖
  // 失效顺序不稳定，因此尺寸档内显式重申同一令牌。
  "group/button inline-flex shrink-0 items-center justify-center rounded-(--ds-radius-lg) border border-transparent bg-clip-padding text-sm font-medium whitespace-nowrap transition-all outline-none select-none focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring active:not-aria-[haspopup]:translate-y-px disabled:pointer-events-none aria-invalid:border-destructive aria-invalid:ring-2 aria-invalid:ring-destructive/20 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4.5 [&>[data-slot=button-spinner]]:size-4.5",
  {
    variants: {
      // Disabled 统一模式（3.0 §10.5）：禁止只依赖 opacity，必须保留明确的禁用
      // 状态且不被误认为普通状态。做法 = 各 variant 各自给 `disabled:` 态：终止
      // 品牌/强调色、落到 `bg-muted` + `text-muted-foreground`（ghost/link 为
      // 透明底 + 弱化文字），用底色 + 文字双重信号区分，而非 50% 透明蒙版。
      variant: {
        // 主按钮底用 `primary-strong`（规范 1.1.1）：浅色主题下与 primary
        // 同值，深色主题下它更亮，才配得上 `primary-foreground` 的深色文字。
        // 悬停/按下各有独立 Token，不用「常态色 + 透明度」凑 —— 那会在
        // 浅色底上泛白而不是变深。
        default:
          'bg-primary-strong text-primary-foreground hover:bg-primary-hover active:bg-primary-active disabled:bg-muted disabled:text-muted-foreground disabled:border-transparent',
        outline:
          'border-border bg-background hover:bg-muted hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground dark:border-input dark:bg-input/30 dark:hover:bg-input/50 disabled:bg-muted disabled:text-muted-foreground disabled:border-border dark:disabled:bg-input/30',
        secondary:
          'bg-secondary text-secondary-foreground hover:bg-secondary-hover aria-expanded:bg-secondary aria-expanded:text-secondary-foreground disabled:bg-muted disabled:text-muted-foreground disabled:border-transparent',
        ghost:
          'hover:bg-muted hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground dark:hover:bg-muted/50 disabled:bg-transparent disabled:text-muted-foreground',
        destructive:
          'bg-destructive-subtle text-destructive hover:bg-destructive-subtle-hover focus-visible:border-destructive/40 focus-visible:ring-destructive/20 dark:focus-visible:ring-destructive/40 disabled:bg-muted disabled:text-muted-foreground disabled:border-transparent',
        // 链接型按钮：品牌色 + 悬停加下划线。规范 1.1.2 要求文字链接
        // 「悬停/焦点必须提供颜色以外的反馈」，只变色不算。
        link: 'text-fg-link underline-offset-4 hover:underline focus-visible:underline disabled:text-muted-foreground disabled:no-underline',
      },
      size: {
        // 规范 2.1 Button 的尺寸档：md（36px）/ sm（32px）/ lg（40px）+ 四档
        // 方形图标按钮（icon / icon-xs / icon-sm / icon-lg）+ 两个内容档
        // （inline 文本行盒 / wrap 可折行）。
        // 横向内边距按 UDS8-S18 rule 9 固定：Small 12px / Medium 16px /
        // Large 20px，取 --ds-button-padding-x-*（px 常量，不随 --spacing
        // 主题缩放漂移）。图标与文字间距按 UDS8-S10 / UDS8-S18 统一为 8px
        // （gap-2），所有尺寸档同值。调用点不得再给按钮内图标加 mr-* / ml-*，
        // 否则会与组件间距叠加。
        // 图标在时的 pr/pl 比文字侧收 4px，让图标光学边缘与描边对齐。
        //
        // 原 `xs`（h-6 / text-xs）已删除：它是规范外的第三档，被 11 个调用点
        // 用来把按钮压到 24px、文字压到 12px。需要更小的纯图标按钮时用
        // `icon-xs`（24px 方形），文字按钮最低就是 sm。
        default:
          'h-(--ds-button-height-md) gap-2 px-(--ds-button-padding-x-md) has-data-[icon=inline-end]:pr-[calc(var(--ds-button-padding-x-md)_-_4px)] has-data-[icon=inline-start]:pl-[calc(var(--ds-button-padding-x-md)_-_4px)]',
        sm: "h-(--ds-button-height-sm) gap-2 rounded-(--ds-radius-lg) px-(--ds-button-padding-x-sm) text-xs in-data-[slot=button-group]:rounded-(--ds-radius-lg) has-data-[icon=inline-end]:pr-[calc(var(--ds-button-padding-x-sm)_-_4px)] has-data-[icon=inline-start]:pl-[calc(var(--ds-button-padding-x-sm)_-_4px)] [&_svg:not([class*='size-'])]:size-4.5 [&>[data-slot=button-spinner]]:size-4.5",
        lg: 'h-(--ds-button-height-lg) gap-2 px-(--ds-button-padding-x-lg) has-data-[icon=inline-end]:pr-[calc(var(--ds-button-padding-x-lg)_-_4px)] has-data-[icon=inline-start]:pl-[calc(var(--ds-button-padding-x-lg)_-_4px)]',
        icon: 'size-(--ds-button-height-md) rounded-(--ds-radius-lg)',
        'icon-xs':
          "size-(--ds-icon-md) rounded-(--ds-radius-lg) in-data-[slot=button-group]:rounded-(--ds-radius-lg) [&_svg:not([class*='size-'])]:size-4 [&>[data-slot=button-spinner]]:size-3",
        'icon-sm':
          'size-(--ds-button-height-sm) rounded-(--ds-radius-lg) in-data-[slot=button-group]:rounded-(--ds-radius-lg)',
        'icon-lg': 'size-(--ds-button-height-lg) rounded-(--ds-radius-lg)',
        // 内联文字按钮（规范 §2.1 Button 的 inline 档）。
        //
        // 高度退回文本行盒、左右内边距归零。用于表格单元格里的「查看详情」
        // 「重试」这类嵌在文字流里的入口 —— 它没有填充与描边，视觉上就是一段
        // 带色的文字，套 32px 的盒子会在行内排版里制造 12px 空白，还会与相邻
        // 的 `<a>` 文字对不齐。
        //
        // 只有 `variant='link'` 可以配这一档：有填充或描边的按钮必须有高度。
        //
        // 高度退回行盒后只剩 20–22px，低于 WCAG 2.2 AA 2.5.8 的 24×24 下限
        // （规范 §15.3），所以配 `.ds-touch-target`：它用居中伪元素把**命中区**
        // 扩到 24px，不改盒子，行内排版与文字基线都不动。
        inline: 'ds-touch-target h-auto gap-2 rounded-none px-0 py-0',
        // 内容型按钮（规范 §2.1 Button 的 wrap 档）。
        //
        // 高度退回内容高度、允许折行，`min-h` 兜住点按地板（默认 sm 档 32px）。
        // 用于「长中文标签会折成 2–3 行」的按钮：同步向导里的模型名、
        // 上游更新弹窗里的版本说明、仪表盘的快捷入口。固定 36px 会把第二行裁掉。
        //
        // `min-h` 只有三档，按场景选，不要在调用点自造第四档：
        //   24px（min-h-6）  表格单元格 / 徽标密度里的行内触发
        //   32px（默认）     工具栏、弹窗、卡片内的可折行按钮
        //   44px（min-h-11） 触屏列表里的整行按钮
        wrap: 'h-auto min-h-(--ds-button-height-sm) gap-2 px-(--ds-button-padding-x-md) py-1 whitespace-normal has-data-[icon=inline-end]:pr-[calc(var(--ds-button-padding-x-md)_-_4px)] has-data-[icon=inline-start]:pl-[calc(var(--ds-button-padding-x-md)_-_4px)]',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  }
)

function isNativeButtonRender(render: ButtonPrimitive.Props['render']) {
  if (!render || !isValidElement(render)) {
    return true
  }

  return render.type === 'button'
}

// UDS8-S18：两字按钮横向内边距 16px。只统计可见的汉字文本，图标 / spinner
// 的 aria-hidden 内容、条件分支里的空节点都不算字数；这样「预览」「应用」
// 命中，而「创建订单」「Apply」「12」和纯图标按钮保持各自尺寸档的内边距。
const TWO_HANZI_LABEL = /^[\u3400-\u4dbf\u4e00-\u9fff\uf900-\ufaff]{2}$/u

function collectVisibleLabelText(node: ReactNode): string {
  if (node === null || node === undefined || typeof node === 'boolean') {
    return ''
  }
  if (typeof node === 'string' || typeof node === 'number') {
    return String(node)
  }
  if (Array.isArray(node)) {
    return node.map(collectVisibleLabelText).join('')
  }
  if (isValidElement(node)) {
    // 图标 / spinner 由 aria-hidden 标出，不计入按钮文案。
    // React 中 aria-hidden='true' 会被 TSX 传成字符串 "true"，两种都要认。
    const ariaHidden = (node.props as { 'aria-hidden'?: boolean | string })[
      'aria-hidden'
    ]
    if (ariaHidden === true || ariaHidden === 'true') {
      return ''
    }
    return collectVisibleLabelText(
      (node.props as { children?: ReactNode }).children
    )
  }
  return ''
}

function hasTwoHanziLabel(children: ReactNode): boolean {
  return TWO_HANZI_LABEL.test(collectVisibleLabelText(children).trim())
}

function Button({
  className,
  variant = 'default',
  size = 'default',
  nativeButton,
  render,
  loading = false,
  disabled,
  children,
  ...props
}: ButtonPrimitive.Props &
  VariantProps<typeof buttonVariants> & {
    /**
     * 加载态。规范 components.md「状态与可访问性」：
     * 「加载态不能改变按钮尺寸（用 `loading` 属性，不要替换成 spinner 后丢掉文字宽度）」。
     * 这里文字**始终保留在 DOM 里**（宽度不塌缩），spinner 只作为前置图标追加，
     * 与全站现有的「spinner + 文字」写法视觉一致，迁移时几乎无感。
     * 同时自动 disabled + aria-busy，调用方不必再手写这两个状态。
     */
    loading?: boolean
  }) {
  return (
    <ButtonPrimitive
      data-slot='button'
      data-loading={loading || undefined}
      aria-busy={loading || undefined}
      disabled={disabled || loading}
      className={cn(
        buttonVariants({ variant, size }),
        hasTwoHanziLabel(children) && [
          'px-(--ds-button-2char-padding-x)',
          // 尺寸档的 has-data-[icon] pl/pr 选择器优先级高于普通 px，
          // 带图标的两字按钮要一并覆盖，左右才都是 16px。
          'has-data-[icon=inline-start]:pl-(--ds-button-2char-padding-x)',
          'has-data-[icon=inline-end]:pr-(--ds-button-2char-padding-x)',
        ],
        className
      )}
      nativeButton={nativeButton ?? isNativeButtonRender(render)}
      render={render}
      {...props}
    >
      {loading && (
        // `aria-hidden`：按钮的可访问名称必须保持稳定（「保存」而不是
        // 「Loading 保存」）。状态由 `aria-busy` 表达，spinner 只是视觉指示；
        // 独立使用 `<Spinner />` 时它自己的 `role="status"` 仍然有效。
        <Spinner
          data-slot='button-spinner'
          className='shrink-0'
          aria-hidden='true'
        />
      )}
      {children}
    </ButtonPrimitive>
  )
}

export { Button, buttonVariants }

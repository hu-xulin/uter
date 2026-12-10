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
/**
 * LobeHub Icon Loader
 * Dynamically load and render icons from @lobehub/icons
 *
 * Supports:
 * - Basic: "OpenAI", "OpenAI.Color"
 * - Chained properties: "OpenAI.Avatar.type={'platform'}"
 * - Size parameter: getLobeIcon("OpenAI", 20)
 *
 * The variant metadata (`@lobehub/icons/es/toc`, ≈100 KB) is imported
 * synchronously so `colorIconName` / `monoIconName` / `getLobeIconNames` stay
 * pure and synchronous (and unit-testable) without pulling the whole icon set
 * into the first-paint graph. Each icon component is then loaded lazily, one
 * SVG variant at a time, instead of importing the full brand index.
 */
import { toc } from '@lobehub/icons/es/toc'
import {
  lazy,
  Suspense,
  type ComponentType,
  type LazyExoticComponent,
  type ReactNode,
} from 'react'

import sglangLogo from '@/assets/brand-icons/sglang.svg'
import { IconKimi } from '@/assets/custom/icon-kimi'
import { IconSub2api } from '@/assets/custom/icon-sub2api'
import { IconUter } from '@/assets/custom/icon-uter'
import { IconUterBailian } from '@/assets/custom/icon-uter-bailian'
import { IconUterClaude } from '@/assets/custom/icon-uter-claude'
import { IconUterGPT } from '@/assets/custom/icon-uter-gpt'
import { IconWan } from '@/assets/custom/icon-wan'

type IconParam = {
  hasColor?: boolean
  hasAvatar?: boolean
  hasCombine?: boolean
  hasText?: boolean
  hasTextCn?: boolean
  hasBrand?: boolean
  hasBrandColor?: boolean
  hasTextColor?: boolean
}

type TocEntry = { id: string; param: IconParam }

const CUSTOM_ICONS: Record<string, ComponentType<{ size?: number }>> = {
  SGLang: (props) => (
    <img
      src={sglangLogo}
      alt=''
      aria-hidden='true'
      width={props.size ?? 20}
      height={props.size ?? 20}
      className='object-contain'
    />
  ),
  Sub2API: IconSub2api,
  Wan: IconWan,
  // Uter's own brand mark. `@lobehub/icons` has no "Uter" entry, so without
  // this registration every channel type that maps to it (58 Advanced Custom
  // and 60 New API) fell through to the grey single-letter placeholder circle.
  Uter: IconUter,
  // Branded Uter channel families (66/67/68). Each keeps its own glyph so the
  // three catalogues stay distinguishable wherever only the channel type is
  // known: provider cards, type filter chips, table type column and the
  // pricing sidebar. Without these registrations all three fell back to the
  // shared Uter mark (or, for 68, the Qwen logo).
  UterBailian: IconUterBailian,
  UterClaude: IconUterClaude,
  UterGPT: IconUterGPT,
  // `@lobehub/icons` ships no "ChatGLM" brand, but upstream model metadata
  // uses `ChatGLM.Color` for every GLM model. Without this registration each
  // GLM card fell back to a grey single-letter circle.
  ChatGLM: (props) => (
    <img
      src='/img/partners/glm.svg'
      alt=''
      aria-hidden='true'
      width={props.size ?? 20}
      height={props.size ?? 20}
      className='object-contain'
    />
  ),
  // Theme-adaptive Kimi product logo. Registered under its own key so the
  // upstream `Kimi`/`Kimi.Color` variants stay untouched for any surface that
  // explicitly asks for them; model surfaces resolve to this key instead.
  KimiAdaptive: IconKimi,
  // Branded Advanced Custom variants. Each keeps its own glyph so the shared /
  // aggregate / proxy channels stay distinguishable wherever only the channel
  // type is known (type filter chips, provider button, logo fallback).
}

const ICON_METADATA = new Map<string, TocEntry>(
  (toc as TocEntry[]).map((icon) => [icon.id, icon])
)
const ICON_VARIANTS = {
  Avatar: 'hasAvatar',
  Brand: 'hasBrand',
  BrandColor: 'hasBrandColor',
  Color: 'hasColor',
  Combine: 'hasCombine',
  Text: 'hasText',
  TextCn: 'hasTextCn',
  TextColor: 'hasTextColor',
} as const
const LAZY_ICONS = new Map<
  string,
  LazyExoticComponent<ComponentType<Record<string, unknown>>>
>()

function renderLobeIconFallback(
  name: string,
  size: number | string
): ReactNode {
  return (
    <div
      className='bg-muted text-muted-foreground flex items-center justify-center rounded-full text-xs font-medium'
      style={{ width: size, height: size }}
    >
      {name.charAt(0).toUpperCase() || '?'}
    </div>
  )
}

/**
 * Parse a property value from string to appropriate type
 * @param raw - Raw string value
 * @returns Parsed value (boolean, number, or string)
 */
function parseValue(raw: string | undefined | null): string | number | boolean {
  if (raw == null) return true

  let v = String(raw).trim()

  // Remove curly braces
  if (v.startsWith('{') && v.endsWith('}')) {
    v = v.slice(1, -1).trim()
  }

  // Remove quotes
  if (
    (v.startsWith('"') && v.endsWith('"')) ||
    (v.startsWith("'") && v.endsWith("'"))
  ) {
    return v.slice(1, -1)
  }

  // Boolean
  if (v === 'true') return true
  if (v === 'false') return false

  // Number
  if (/^-?\d+(?:\.\d+)?$/.test(v)) return Number(v)

  // Return as string
  return v
}

/**
 * Whether a brand ships the given chained variant (e.g. "Color", "Avatar").
 */
function iconHasVariant(baseKey: string, variant: string): boolean {
  if (CUSTOM_ICONS[baseKey]) return false
  const metadata = ICON_METADATA.get(baseKey)
  if (!metadata) return false
  const field = ICON_VARIANTS[variant as keyof typeof ICON_VARIANTS]
  if (!field) return false
  return metadata.param[field] === true
}

/**
 * Upgrade an icon key to its brand-color rendering.
 *
 * Prefers the `.Color` glyph; brands that only ship an `.Avatar` (brand
 * background + monochrome glyph) fall back to it so every model renders a
 * recognizable colored logo instead of a flat currentColor silhouette. Names
 * that already target a variant, and brands without any variant, are returned
 * untouched. An explicit `.Mono` key is also preserved: some surfaces (the
 * rankings leaderboard) intentionally use the transparent glyph rather than
 * Avatar's solid brand background.
 *
 * A missing icon key stays missing: the caller renders the same placeholder
 * `getLobeIcon` would render for an empty key.
 */
export function colorIconName(iconName: string | undefined | null): string {
  const segments = (iconName ?? '')
    .trim()
    .split('.')
    .filter((segment) => segment !== '')
  if (segments.length === 0) return ''
  const [baseKey, ...rest] = segments
  // Already an explicit rendering: color glyph, brand-background avatar, or
  // transparent mono glyph.
  if (rest[0] === 'Color' || rest[0] === 'Avatar' || rest[0] === 'Mono') {
    return segments.join('.')
  }
  if (iconHasVariant(baseKey, 'Color')) {
    return [baseKey, 'Color', ...rest].join('.')
  }
  if (iconHasVariant(baseKey, 'Avatar')) {
    return [baseKey, 'Avatar', ...rest].join('.')
  }
  return segments.join('.')
}

/**
 * Downgrade an icon key to its monochrome rendering.
 *
 * Pairs with the backend's icon-key normalizers: a bare "X.Color" or "X.Avatar"
 * key is rewritten to "X" so the glyph follows `currentColor`, which is what the
 * vendor filter chips want. Advanced chain forms such as
 * "Claude.Avatar.type={'platform'}" are never mangled — only a key whose sole
 * suffix is the variant name is stripped.
 *
 * Backend storage persists color keys (NormalizeColorIconKey upgrades bare
 * brand names on sync), so stripping ".Avatar" here keeps the sidebar
 * monochrome next to the colored model cards.
 */
export function monoIconName(iconName: string | undefined | null): string {
  const trimmed = (iconName ?? '').trim()
  const dot = trimmed.indexOf('.')
  if (dot === -1) return trimmed
  const suffix = trimmed.slice(dot + 1).trim()
  if (!isBareVariantSuffix(suffix)) return trimmed
  return trimmed.slice(0, dot).trim()
}

/** Whether the segment after the first dot is exactly a color variant name. */
function isBareVariantSuffix(suffix: string): boolean {
  const lower = suffix.toLowerCase()
  return lower === 'color' || lower === 'avatar'
}

/**
 * Brand-level overrides for model logos. Resolved here (not in `colorIconName`,
 * which is shared by vendor chips and the rankings leaderboard) so only model
 * surfaces are affected.
 */
const MODEL_ICON_BRAND_OVERRIDES: Record<string, string> = {
  // Kimi.Color paints its main glyph in #fff on a transparent canvas: it is a
  // dark-background asset, so on light surfaces only its tiny blue square
  // survives. Kimi.Avatar stays legible but its solid black disc melts into
  // dark surfaces. KimiAdaptive keeps the official geometry and brand blue
  // while the glyph follows currentColor, so both themes stay readable.
  kimi: 'KimiAdaptive',
  // kimi-k2.5 / k2.6 are stored with the vendor's company logo instead of the
  // product logo. Moonshot is a company, not a model product — normalize it to
  // Kimi so model surfaces never show a company mark.
  moonshot: 'KimiAdaptive',
  // Z.AI is the company behind GLM; its product logo is ChatGLM (glm.svg).
  // Upstream metadata persists `ZAI.Avatar` for glm-5.1/5.2/5.3, which renders
  // the company mark on model cards. Model surfaces use the product logo only.
  zai: 'ChatGLM.Color',
}

/**
 * Whether a model name belongs to the GLM family (智谱 GLM / ChatGLM).
 *
 * Matches a standalone `glm` segment at the start or after a separator, so
 * `glm-5.3`, `cmaas-glm-5.3` and `ZHIPU/GLM-5.3` match while an unrelated name
 * that merely contains those letters does not. GLM models must always render
 * their own product logo (ChatGLM / glm.svg); upstream metadata has persisted
 * both the Z.AI company mark and a stray Hunyuan mark on GLM rows, so the
 * brand is corrected by model name, not only by icon key.
 */
function isGlmModelName(modelName: string | undefined | null): boolean {
  return /(?:^|[^a-z])glm(?:[^a-z]|$)/i.test(modelName ?? '')
}

/**
 * Pick the icon for a model entry.
 *
 * A model renders **only its own product logo**, in a variant that is visible
 * on the surface it is used on. There is deliberately no vendor fallback: a
 * vendor's company logo (black-and-white, configured per-vendor in
 * 模型-供应商) belongs to vendor surfaces — filter chips, vendor lists, vendor
 * columns — and must never stand in for a model's logo on a model card. A
 * model without a product logo of its own renders the initial-letter
 * placeholder at the call site.
 *
 * This is a hard product rule, not a styling preference: silently substituting
 * the company logo is what repeatedly put company logos on pricing cards. The
 * single-parameter signature keeps the fallback from being reintroduced.
 */
export function resolveModelIconKey(
  modelIcon: string | undefined | null,
  modelName?: string | undefined | null
): string {
  // GLM models must show the GLM product logo regardless of what upstream
  // persisted in `icon`. A stray `Hunyuan.Color` on cmaas-glm-5.3 cannot be
  // caught by the icon-key override table (overriding `hunyuan` globally would
  // misbrand real Hunyuan models), so correct it by model name here.
  if (isGlmModelName(modelName)) return 'ChatGLM.Color'
  const key = colorIconName(modelIcon)
  const segments = key.split('.').filter((segment) => segment !== '')
  const baseKey = segments[0]
  if (!baseKey) return ''
  const override = MODEL_ICON_BRAND_OVERRIDES[baseKey.toLowerCase()]
  if (!override) return key
  // Preserve any chained rendering props (e.g. "type={'platform'}") that follow
  // the variant segment, while replacing the brand + variant prefix.
  const chainedProps = segments.slice(2)
  return chainedProps.length > 0
    ? `${override}.${chainedProps.join('.')}`
    : override
}

/**
 * 解析模型列表/卡片用的「透明」产品 logo 键。
 *
 * OpenAI 在 @lobehub/icons 只发布 Avatar / Mono / Text / Combine，没有 Color。
 * `resolveModelIconKey` 会把裸 `OpenAI` 升级成带实心品牌背景的 `OpenAI.Avatar`，
 * 在浅色表格里显示成黑块。定价卡片与模型设置列表都要求无背景字形，统一在
 * 这里把 OpenAI 收敛到 `OpenAI.Mono`（transparent glyph），其余品牌保持原样。
 */
export function resolveModelIconKeyTransparent(
  modelIcon: string | undefined | null,
  modelName?: string | undefined | null
): string {
  const key = resolveModelIconKey(modelIcon, modelName)
  const base = key.split('.')[0]?.trim().toLowerCase()
  return base === 'openai' ? 'OpenAI.Mono' : key
}

/**
 * Get LobeHub icon component by name
 * @param iconName - Icon name/description (e.g., "OpenAI", "OpenAI.Color", "Claude.Avatar")
 * @param size - Icon size (default: 20)
 * @returns Icon component or fallback
 *
 * @example
 * getLobeIcon("OpenAI", 24)
 * getLobeIcon("OpenAI.Color", 20)
 * getLobeIcon("Claude.Avatar.type={'platform'}", 32)
 */
export function getLobeIcon(
  iconName: string | undefined | null,
  size: number = 20
): ReactNode {
  const trimmedName = typeof iconName === 'string' ? iconName.trim() : ''
  const fallback = renderLobeIconFallback(trimmedName, size)
  if (!trimmedName) return fallback

  const segments = trimmedName.split('.')
  const baseKey = segments[0]
  const CustomIcon = CUSTOM_ICONS[baseKey]
  if (CustomIcon) return <CustomIcon size={size} />

  const metadata = ICON_METADATA.get(baseKey)
  if (!metadata) return fallback

  const variantKey = segments[1] as keyof typeof ICON_VARIANTS
  const variantFlag = ICON_VARIANTS[variantKey]
  let variant: string =
    variantFlag && metadata.param[variantFlag] ? variantKey : 'Mono'
  // These published variants are not represented by the package's toc flags.
  if (
    (baseKey === 'Gemma' && segments[1] === 'Simple') ||
    (baseKey === 'LobeHub' && segments[1] === 'Morden')
  ) {
    variant = segments[1]
  }
  const propStartIndex =
    segments.length > 1 && /^[A-Z]/.test(segments[1]) ? 2 : 1
  const cacheKey = `${baseKey}.${variant}`
  let IconComponent = LAZY_ICONS.get(cacheKey)
  if (!IconComponent) {
    // Load the selected SVG variant, avoiding the brand index's Avatar/UI dependencies.
    // Use the installed package path directly: the package exports map has no
    // directory entry for `@lobehub/icons/es`, which blocks a bare-specifier
    // dynamic context in Rspack. Rspack applies webpackInclude before
    // normalizing Windows path separators.
    //
    // `@lobehub/icons` publishes ES modules as `.mjs` only (no `.js` under
    // `es/`). Both the webpackInclude filter and this template must keep the
    // `.mjs` extension: a `.js` mismatch makes Rspack skip every chunk and
    // every channel/provider/model/vendor logo degrades to the initial circle.
    IconComponent = lazy(() =>
      import(
        /* webpackInclude: /[\\/]@lobehub[\\/]icons[\\/]es[\\/][^\\/]+[\\/]components[\\/](Mono|Avatar|Brand|BrandColor|Color|Combine|Text|TextCn|TextColor|Simple|Morden)\.mjs$/ */
        `../../node_modules/@lobehub/icons/es/${baseKey}/components/${variant}.mjs`
      ).catch(() => ({
        default: (props: Record<string, unknown>) =>
          renderLobeIconFallback(
            baseKey,
            typeof props.size === 'number' || typeof props.size === 'string'
              ? props.size
              : 20
          ),
      }))
    )
    LAZY_ICONS.set(cacheKey, IconComponent)
  }

  // Parse chained properties (e.g., "type={'platform'}", "shape='square'")
  const props: Record<string, string | number | boolean> = {}

  for (let i = propStartIndex; i < segments.length; i++) {
    const seg = segments[i]
    if (!seg) continue

    const eqIdx = seg.indexOf('=')
    if (eqIdx === -1) {
      props[seg.trim()] = true
      continue
    }

    const key = seg.slice(0, eqIdx).trim()
    const valRaw = seg.slice(eqIdx + 1).trim()
    props[key] = parseValue(valRaw)
  }

  // Set size if not explicitly specified in the string
  if (props.size == null && size != null) {
    props.size = size
  }

  return (
    <Suspense
      fallback={renderLobeIconFallback(
        baseKey,
        typeof props.size === 'number' || typeof props.size === 'string'
          ? props.size
          : size
      )}
    >
      <IconComponent {...props} />
    </Suspense>
  )
}

// The selector uses the same installed icon registry as the renderer.
export function getLobeIconNames(): string[] {
  const names = (toc as TocEntry[]).flatMap((icon) =>
    icon.param.hasColor ? [icon.id, `${icon.id}.Color`] : [icon.id]
  )
  return [...new Set([...names, ...Object.keys(CUSTOM_ICONS)])].sort()
}

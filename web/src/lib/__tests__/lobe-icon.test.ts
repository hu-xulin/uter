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
import { describe, expect, test } from 'vitest'

import { colorIconName, monoIconName, resolveModelIconKey } from '../lobe-icon'

describe('colorIconName', () => {
  test('upgrades a monochrome brand key to its color variant', () => {
    // Claude ships a ".Color" glyph, so the pricing cards get brand colors.
    expect(colorIconName('Claude')).toBe('Claude.Color')
    expect(colorIconName('Gemini')).toBe('Gemini.Color')
    expect(colorIconName('Qwen')).toBe('Qwen.Color')
  })

  test('falls back to the avatar variant for brands without a color glyph', () => {
    // OpenAI / Moonshot only ship ".Avatar" (brand background + glyph), which
    // is still a colored rendering rather than a currentColor silhouette.
    expect(['OpenAI.Avatar', 'OpenAI.Color']).toContain(colorIconName('OpenAI'))
    expect(['Moonshot.Avatar', 'Moonshot.Color']).toContain(
      colorIconName('Moonshot')
    )
  })

  test('leaves keys that already target an explicit rendering untouched', () => {
    expect(colorIconName('Claude.Color')).toBe('Claude.Color')
    expect(colorIconName('OpenAI.Avatar')).toBe('OpenAI.Avatar')
    // GPT/OpenAI rankings use the transparent Mono glyph instead of Avatar's
    // solid brand background, so an explicit Mono key must stay untouched.
    expect(colorIconName('OpenAI.Mono')).toBe('OpenAI.Mono')
    expect(colorIconName(`Claude.Avatar.type={'platform'}`)).toBe(
      `Claude.Avatar.type={'platform'}`
    )
  })

  test('passes through empty and unknown keys', () => {
    expect(colorIconName('')).toBe('')
    expect(colorIconName('   ')).toBe('')
    expect(colorIconName('NotABrand')).toBe('NotABrand')
  })
})

describe('monoIconName', () => {
  test('strips a bare color variant so the icon follows currentColor', () => {
    expect(monoIconName('Gemini.Color')).toBe('Gemini')
    expect(monoIconName('  Qwen.Color ')).toBe('Qwen')
  })

  test('strips a bare avatar variant (backend now persists color keys)', () => {
    // Sync writes "OpenAI.Avatar" / "Anthropic.Avatar" for brands without a
    // ".Color" glyph; the sidebar must still render them monochrome.
    expect(monoIconName('OpenAI.Avatar')).toBe('OpenAI')
    expect(monoIconName(' Anthropic.Avatar ')).toBe('Anthropic')
  })

  test('leaves monochrome and advanced chain forms untouched', () => {
    expect(monoIconName('OpenAI')).toBe('OpenAI')
    expect(monoIconName(`Claude.Avatar.type={'platform'}`)).toBe(
      `Claude.Avatar.type={'platform'}`
    )
  })

  test('handles empty input', () => {
    expect(monoIconName('')).toBe('')
    expect(monoIconName('   ')).toBe('')
  })
})

describe('resolveModelIconKey', () => {
  test("renders a model's own product logo in brand colors", () => {
    // Model logos stay colored: Claude.Color for the model, Anthropic for the
    // company that serves it.
    expect(resolveModelIconKey('Claude')).toBe('Claude.Color')
    expect(resolveModelIconKey('Qwen')).toBe('Qwen.Color')
  })

  test('never falls back to the vendor company logo', () => {
    // Hard product rule: a vendor's company logo (set per-vendor in
    // 模型-供应商) belongs to vendor surfaces only. A model without its own
    // product logo resolves to no icon, and the call site renders the
    // initial-letter placeholder. Regressions here repeatedly put company
    // logos on pricing cards — keep this assertion failing loudly.
    expect(resolveModelIconKey('')).toBe('')
    expect(resolveModelIconKey(undefined)).toBe('')
    expect(resolveModelIconKey('   ')).toBe('')
  })

  test('keeps an already-colored key untouched', () => {
    expect(resolveModelIconKey('Claude.Color')).toBe('Claude.Color')
    expect(resolveModelIconKey('OpenAI.Avatar')).toBe('OpenAI.Avatar')
  })

  test('uses the theme-adaptive Kimi glyph so the logo is visible in both themes', () => {
    // Kimi.Color draws its main glyph in #fff on a transparent canvas (a
    // dark-background asset): on light surfaces only its small blue square
    // survives. Kimi.Avatar is legible but its solid black disc melts into
    // dark surfaces. KimiAdaptive keeps the geometry and brand blue while the
    // glyph follows currentColor, so light and dark both stay readable.
    expect(resolveModelIconKey('Kimi')).toBe('KimiAdaptive')
    expect(resolveModelIconKey('Kimi.Color')).toBe('KimiAdaptive')
    expect(resolveModelIconKey('Kimi.Avatar')).toBe('KimiAdaptive')
  })

  test('normalizes a misconfigured Moonshot company logo to the Kimi product logo', () => {
    // kimi-k2.5 / k2.6 carry the vendor's company logo as their model icon.
    // Model surfaces must show the product's own logo, never the vendor mark.
    expect(resolveModelIconKey('Moonshot')).toBe('KimiAdaptive')
    expect(resolveModelIconKey('Moonshot.Avatar')).toBe('KimiAdaptive')
    expect(resolveModelIconKey('Moonshot.Color')).toBe('KimiAdaptive')
  })

  test('normalizes the Z.AI company logo to the ChatGLM product logo', () => {
    // Upstream persists `ZAI.Avatar` (the company mark) for glm-5.1/5.2/5.3.
    // Model cards must show the GLM product logo (glm.svg), never the company.
    expect(resolveModelIconKey('ZAI.Avatar')).toBe('ChatGLM.Color')
    expect(resolveModelIconKey('ZAI')).toBe('ChatGLM.Color')
    expect(resolveModelIconKey('ZAI.Color')).toBe('ChatGLM.Color')
  })

  test('forces the GLM product logo by model name even when the icon is a wrong brand', () => {
    // cmaas-glm-5.3 carries a stray Hunyuan.Color icon. It cannot be fixed by
    // icon-key override (that would misbrand real Hunyuan models), so the GLM
    // product logo is forced by model name.
    expect(resolveModelIconKey('Hunyuan.Color', 'cmaas-glm-5.3')).toBe(
      'ChatGLM.Color'
    )
    expect(resolveModelIconKey('ZAI.Avatar', 'glm-5.3')).toBe('ChatGLM.Color')
    expect(resolveModelIconKey('ZAI.Avatar', 'ZHIPU/GLM-5.3')).toBe(
      'ChatGLM.Color'
    )
  })

  test('does not touch non-GLM models when correcting by model name', () => {
    // A Hunyuan model, or a name that merely contains "glm"-like letters
    // inside a word, must keep its own product logo.
    expect(resolveModelIconKey('Hunyuan.Color', 'hunyuan-turbo')).toBe(
      'Hunyuan.Color'
    )
    expect(resolveModelIconKey('Claude.Color', 'claude-3')).toBe('Claude.Color')
  })
})

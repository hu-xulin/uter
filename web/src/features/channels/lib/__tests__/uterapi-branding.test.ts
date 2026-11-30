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
import { expect, test } from 'vitest'

import {
  getUterapiGroupBranding,
  UTERAPI_BRANDING_LOGOS,
} from '../uterapi-branding'

test('Claude 分组使用 Claude 的浅色与深色内置 logo', () => {
  for (const group of ['Claude-max', 'Claude-kiro', 'CLAUDE Code · 标准']) {
    expect(getUterapiGroupBranding(group)).toEqual({
      logo: UTERAPI_BRANDING_LOGOS.claude.light,
      logoDark: UTERAPI_BRANDING_LOGOS.claude.dark,
    })
  }
})

test('Codex 分组使用 OpenAI 的浅色与深色内置 logo', () => {
  for (const group of ['Codex Pro', 'codex-企业稳定', 'CODEX · 标准']) {
    expect(getUterapiGroupBranding(group)).toEqual({
      logo: UTERAPI_BRANDING_LOGOS.codex.light,
      logoDark: UTERAPI_BRANDING_LOGOS.codex.dark,
    })
  }
})

test('其他分组与含糊分组不自动设置 logo', () => {
  for (const group of ['', '   ', 'Grok', 'Gemini', 'Claude-Codex 混合', '生图']) {
    expect(getUterapiGroupBranding(group)).toBeNull()
  }
})

test('内置 logo 路径与后端校验白名单一致', () => {
  expect(UTERAPI_BRANDING_LOGOS).toEqual({
    claude: {
      light: '/brand-logos/claude-light.png',
      dark: '/brand-logos/claude-dark.png',
    },
    codex: {
      light: '/brand-logos/openai-light.png',
      dark: '/brand-logos/openai-dark.png',
    },
  })
})

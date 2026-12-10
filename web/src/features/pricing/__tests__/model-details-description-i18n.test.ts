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
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const DETAILS_SOURCE = join(
  process.cwd(),
  'src/features/pricing/components/model-details.tsx'
)

describe('模型详情页描述多语言与卡片同口径', () => {
  const source = readFileSync(DETAILS_SOURCE, 'utf8')

  it('详情页从 @/lib/localized-text 导入 resolveLocalizedText', () => {
    expect(source).toContain(
      "import { resolveLocalizedText } from '@/lib/localized-text'"
    )
  })

  it('ModelHeader 使用 i18n.language 解析多语描述副本', () => {
    expect(source).toContain('const { t, i18n } = useTranslation()')
    expect(source).toMatch(
      /resolveLocalizedText\(\s*model\.descriptions,\s*i18n\.language\s*\)/
    )
  })

  it('描述回退链包含后端已解析的单值 description，保证历史模型不空白', () => {
    expect(source).toMatch(
      /resolveLocalizedText\([\s\S]{0,120}\)\s*\|\|\s*model\.description/
    )
  })
})

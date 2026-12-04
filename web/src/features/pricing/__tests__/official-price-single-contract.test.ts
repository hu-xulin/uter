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
import { resolve } from 'node:path'

import { describe, expect, it } from 'vitest'

const modelCardSource = readFileSync(
  resolve(process.cwd(), 'src/features/pricing/components/model-card.tsx'),
  'utf8'
)

describe('唯一官方价契约静态守卫', () => {
  it('禁止重新引入 timeTierScale 这类官方价二次缩放规则', () => {
    expect(modelCardSource).not.toMatch(/\btimeTierScale\b/)
    expect(modelCardSource).not.toMatch(/usd\s*\*\s*timeTierScale/)
  })
})

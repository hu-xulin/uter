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
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const SRC = join(process.cwd(), 'src')

function sourceFilesIn(dir: string): string[] {
  const absolute = join(SRC, dir)
  return readdirSync(absolute).flatMap((entry) => {
    const path = join(absolute, entry)
    if (statSync(path).isDirectory()) return sourceFilesIn(join(dir, entry))
    return /\.(ts|tsx)$/.test(entry) && !/__tests__/.test(path) ? [path] : []
  })
}

function sourceOf(dir: string): string {
  return sourceFilesIn(dir)
    .map((path) => readFileSync(path, 'utf8'))
    .join('\n')
}

describe('system settings feature route API ids', () => {
  it('channel settings uses its own route id instead of the channels route id', () => {
    const source = sourceOf('features/channel-settings')
    expect(source).toContain(
      "getRouteApi('/_authenticated/system-settings/channel-settings/')"
    )
    expect(source).not.toContain("getRouteApi('/_authenticated/channels/')")
  })

  it('model settings uses its own route id instead of the models route id', () => {
    const source = sourceOf('features/model-settings')
    expect(source).toContain(
      "getRouteApi('/_authenticated/system-settings/model-settings/$section')"
    )
    expect(source).not.toContain(
      "getRouteApi('/_authenticated/models/$section')"
    )
  })
})

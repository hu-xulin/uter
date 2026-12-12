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

/**
 * UDS8-S10 §2.6 / UDS8-S18 §2.9：按钮内图标与文字间距恒为 8px。
 *
 * 间距由 `Button` 的 `gap-2` 唯一提供。调用点若再给图标写 `mr-*` / `ml-*`，
 * 就会与组件 gap 叠加（公告设置页曾出现 4px + 8px ≈ 12px）；若 Button 外层
 * 又把 gap 覆盖成 `gap-1` / `gap-1.5`，图标与文字会被压回 4–6px。
 *
 * `Badge` 不是图标：按钮里的计数徽标保留自身 `ml-0.5`，不属于本守卫范围。
 */

const SRC = join(process.cwd(), 'src')
const HORIZONTAL_MARGIN =
  /(?:^|\s)((?:mr|ml)-(?:px|[\d.]+|\[[^\]]+\]))(?=\s|$)/g
const SMALL_GAP = /\bgap-(?:0(?:\.5)?|1(?:\.5)?)(?=\s|$)/g
const NON_ICON_TAGS = new Set(['Button', 'Badge'])

type Hit = { file: string; line: number; text: string }

function walk(dir: string, out: string[] = []): string[] {
  for (const entry of readdirSync(dir)) {
    if (entry === 'node_modules' || entry === '__tests__') continue
    const full = join(dir, entry)
    if (statSync(full).isDirectory()) {
      walk(full, out)
    } else if (/\.tsx$/.test(full)) {
      out.push(full)
    }
  }
  return out
}

const FILES = walk(SRC).map((abs) => ({
  rel: abs
    .slice(SRC.length + 1)
    .split('\\')
    .join('/'),
  text: readFileSync(abs, 'utf8'),
}))

function lineOf(text: string, index: number): number {
  return text.slice(0, index).split('\n').length
}

function fmt(hits: Hit[]): string {
  return hits
    .slice(0, 20)
    .map((hit) => `${hit.file}:${hit.line}  ${hit.text}`)
    .join('\n')
}

function collectIconMarginHits(): Hit[] {
  const hits: Hit[] = []
  for (const file of FILES) {
    const buttons = /<Button\b[\s\S]*?<\/Button>/g
    let block
    while ((block = buttons.exec(file.text))) {
      const blockStart = block.index
      const tags =
        /<([A-Za-z][\w.]*)\b[^>]*?\bclassName=(['"])([\s\S]*?)\2[^>]*>/g
      let tag
      while ((tag = tags.exec(block[0]))) {
        if (NON_ICON_TAGS.has(tag[1])) continue
        HORIZONTAL_MARGIN.lastIndex = 0
        const margins = [...tag[3].matchAll(HORIZONTAL_MARGIN)].map(
          (match) => match[1]
        )
        if (!margins.length) continue
        hits.push({
          file: file.rel,
          line: lineOf(file.text, blockStart + tag.index),
          text: `<${tag[1]}> ${margins.join(',')} :: ${tag[3].trim().slice(0, 120)}`,
        })
      }
    }
  }
  return hits
}

function collectGapOverrideHits(): Hit[] {
  const hits: Hit[] = []
  for (const file of FILES) {
    const openings = /<Button\b(?:(?!<\/Button>)[\s\S])*?>/g
    let opening
    while ((opening = openings.exec(file.text))) {
      const cls = opening[0].match(/\bclassName=(['"])([\s\S]*?)\1/)
      if (!cls) continue
      SMALL_GAP.lastIndex = 0
      const gaps = [...cls[2].matchAll(SMALL_GAP)].map((match) => match[0])
      if (!gaps.length) continue
      hits.push({
        file: file.rel,
        line: lineOf(file.text, opening.index),
        text: `Button ${gaps.join(',')} :: ${cls[2].trim().slice(0, 120)}`,
      })
    }
  }
  return hits
}

describe('button icon spacing', () => {
  it('按钮内图标不得自带横向 margin', () => {
    const hits = collectIconMarginHits()
    expect(
      hits,
      `图标与文字间距必须由 Button 的 gap-2 唯一提供：\n${fmt(hits)}`
    ).toEqual([])
  })

  it('Button 外层不得把图文间距覆盖成小于 8px', () => {
    const hits = collectGapOverrideHits()
    expect(
      hits,
      `UDS8-S18 要求图标与文字间距 8px，请用 gap-2：\n${fmt(hits)}`
    ).toEqual([])
  })
})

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
import { describe, expect, it } from 'vitest'

import { CHAPTER_ICONS } from '../chapter-icons'
import { USER_GUIDE_CHAPTER_SLUGS } from '../user-guide-identity'

/**
 * The guide's cards are an index of the console, so each chapter must carry
 * the same glyph as the console entry it links to. This test locks that
 * contract: a chapter silently falling back to the generic book icon, or a
 * stale mapping surviving a sidebar icon change, fails here.
 */
const EXPECTED_GLYPHS: Record<string, string> = {
  auth: 'LogIn',
  playground: 'FlaskConical',
  overview: 'LayoutDashboard',
  dashboard: 'AreaChart',
  'api-keys': 'Key',
  'usage-logs': 'FileText',
  'audit-logs': 'Audit01Icon',
  'task-logs': 'TaskDone01Icon',
  wallet: 'Wallet',
  redeem: 'Ticket',
  referral: 'Share2',
  checkin: 'CalendarCheck01Icon',
  profile: 'UserCog',
  security: 'ShieldCheck',
  pricing: 'DiscountTag01Icon',
  ranking: 'Trophy',
}

describe('user guide chapter icons', () => {
  it('covers every chapter slug', () => {
    for (const slug of USER_GUIDE_CHAPTER_SLUGS) {
      expect(
        CHAPTER_ICONS[slug],
        `missing icon for chapter "${slug}"`
      ).toBeDefined()
    }
  })

  it('binds each chapter to the glyph used by its console entry', () => {
    for (const slug of USER_GUIDE_CHAPTER_SLUGS) {
      const icon = CHAPTER_ICONS[slug] as { displayName?: string } | undefined
      expect(icon?.displayName, `chapter "${slug}"`).toBe(EXPECTED_GLYPHS[slug])
    }
  })

  it('has no mapping left over for retired chapter slugs', () => {
    const known = new Set<string>(USER_GUIDE_CHAPTER_SLUGS)
    const orphans = Object.keys(CHAPTER_ICONS).filter(
      (slug) => !known.has(slug)
    )
    expect(orphans).toEqual([])
  })
})

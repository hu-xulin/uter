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

const DRAWER = join(
  process.cwd(),
  'src/features/channel-settings/components/drawers/channel-mutate-drawer.tsx'
)

describe('editing rediscovers upstream models on first model-step visit', () => {
  const source = readFileSync(DRAWER, 'utf8')

  it('gates automatic discovery on editing, the model step and an idle discovery', () => {
    const match = source.match(
      /const editedDiscoveryRef[\s\S]{0,700}?void discoveryFetchModels\(\)/
    )
    if (!match) throw new Error('edited discovery effect not found')
    const effect = match[0]
    expect(effect).toContain('if (!isEditing')
    // The six-step wizard maps the old `models` section to `connection`.
    expect(effect).toContain(
      "toWizardStep(configurationSection) !== 'connection'"
    )
    expect(effect).toContain("discovery.status !== 'idle'")
  })

  it('deduplicates per channel so revisiting the step does not refetch', () => {
    const match = source.match(
      /const editedDiscoveryRef[\s\S]{0,700}?void discoveryFetchModels\(\)/
    )
    if (!match) throw new Error('edited discovery effect not found')
    expect(match[0]).toContain(
      'editedDiscoveryRef.current === effectiveChannelId'
    )
  })

  it('renders the saved selection as checked after discovery succeeds', () => {
    // The picker's checked state is driven by `selected`; the drawer must pass
    // the restored form models so a reopened channel shows its prior picks.
    expect(source).toMatch(
      /<UpstreamModelSelection[\s\S]{0,300}?selected=\{currentModelsArray\}/
    )
  })
})

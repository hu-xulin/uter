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
import assert from 'node:assert/strict'

import { describe, test } from 'vitest'

import {
  CHANNEL_TYPE_ALI,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  NEW_API_COMPATIBLE_CHANNEL_TYPES,
  UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES,
} from '../../constants'

// OpenAI is the ordinary OpenAI-compatible channel type (1); the relay task
// plugin set must never include it.
const CHANNEL_TYPE_OPENAI = 1

// The set is the Uter relay protocol family that can host upstream task
// plugins: 60 (Uter relay), 64 (Uter-API), 65 (Uter-Router), 66 (Uter-Claude)
// and 67 (Uter-GPT). It is NOT the "New API channel" set (type 60 only).
// Naming it after New API invites maintainers to route Uter family channels
// through the New API catalogue or /api/pricing endpoints, which is forbidden.
describe('channel identity isolation: relay task-plugin set', () => {
  test('semantic set is exactly the Uter relay family 60/64/65/66/67', () => {
    assert.deepEqual(
      [...UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES].sort((a, b) => a - b),
      [
        CHANNEL_TYPE_UTER,
        CHANNEL_TYPE_UTER_API,
        CHANNEL_TYPE_UTER_ROUTE,
        CHANNEL_TYPE_UTER_CLAUDE,
        CHANNEL_TYPE_UTER_GPT,
      ].sort((a, b) => a - b)
    )
  })

  test('semantic set excludes Bailian and ordinary OpenAI-compatible channels', () => {
    assert.equal(
      UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES.has(CHANNEL_TYPE_ALI),
      false
    )
    assert.equal(
      UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES.has(CHANNEL_TYPE_OPENAI),
      false
    )
  })

  test('legacy export remains an alias so existing imports keep working', () => {
    assert.deepEqual(
      [...NEW_API_COMPATIBLE_CHANNEL_TYPES].sort((a, b) => a - b),
      [...UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES].sort((a, b) => a - b)
    )
  })
})

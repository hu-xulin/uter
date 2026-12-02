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

import { normalizeOllamaModels } from '../ollama-utils'

// Input-space matrix for the upstream /api/tags response: different Ollama
// versions return string ids, capitalized keys, or nested metadata. Every
// shape must yield a usable model id without inventing one.
describe('normalizeOllamaModels', () => {
  test.each([
    { label: '非数组返回空', input: null, expected: [] },
    { label: '对象返回空', input: { models: [] }, expected: [] },
    {
      label: '字符串项转 id',
      input: ['llama3'],
      expected: [{ id: 'llama3', owned_by: 'ollama' }],
    },
    {
      label: '空字符串项被丢弃',
      input: [''],
      expected: [],
    },
    {
      label: '标准对象项',
      input: [{ id: 'qwen', owned_by: 'library' }],
      expected: [{ id: 'qwen', owned_by: 'library' }],
    },
    {
      label: '大写 ID 键',
      input: [{ ID: 'mistral' }],
      expected: [{ id: 'mistral', owned_by: 'ollama' }],
    },
    {
      label: 'name 作为 id 回退',
      input: [{ name: 'deepseek' }],
      expected: [{ id: 'deepseek', owned_by: 'ollama' }],
    },
    {
      label: 'model 作为 id 回退',
      input: [{ model: 'phi' }],
      expected: [{ id: 'phi', owned_by: 'ollama' }],
    },
    {
      label: '无可用 id 的对象被丢弃',
      input: [{ size: 100 }],
      expected: [],
    },
    {
      label: 'null 项被丢弃',
      input: [null, 'ok'],
      expected: [{ id: 'ok', owned_by: 'ollama' }],
    },
    {
      label: '数字项被丢弃',
      input: [42],
      expected: [],
    },
    {
      label: 'metadata 合并 size/digest',
      input: [
        {
          id: 'gemma',
          metadata: {
            size: 2048,
            digest: 'sha256:abc',
            modified_at: '2026-01-01',
          },
        },
      ],
      expected: [
        {
          id: 'gemma',
          owned_by: 'ollama',
          size: 2048,
          digest: 'sha256:abc',
          modified_at: '2026-01-01',
        },
      ],
    },
  ])('$label', ({ input, expected }) => {
    // The normalizer intentionally spreads the original upstream item, so
    // assert only the normalized contract fields, not the absence of raw keys.
    if (expected.length === 0) {
      expect(normalizeOllamaModels(input)).toEqual([])
    } else {
      expect(normalizeOllamaModels(input)).toMatchObject(expected)
    }
  })
})

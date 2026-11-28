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

import {
  categorizeModelsBySection,
  getModelCategoryPath,
} from '../bailian-model-sections'
import { BAILIAN_CATALOG_MODEL_IDS } from './bailian-catalog-model-ids'

describe('official Bailian model sections', () => {
  test('follows the page guide hierarchy instead of a single brand bucket', () => {
    expect(getModelCategoryPath('qwen-max')).toEqual({
      primary: '文本生成-千问',
      secondary: '千问Max',
    })
    expect(getModelCategoryPath('qwen3.8-27b')).toEqual({
      primary: '文本生成-千问-开源版',
      secondary: 'Qwen3.8',
    })
    expect(getModelCategoryPath('deepseek-v4-pro')).toEqual({
      primary: '文本生成-第三方模型',
      secondary: 'DeepSeek',
    })
    expect(getModelCategoryPath('cosyvoice-v2')).toEqual({
      primary: '语音合成',
      secondary: 'CosyVoice',
    })
    expect(getModelCategoryPath('sambert-beth-v1')).toEqual({
      primary: '语音合成',
      secondary: 'Sambert',
    })
    expect(getModelCategoryPath('fun-asr')).toEqual({
      primary: '语音识别',
      secondary: 'Fun-ASR',
    })
    expect(getModelCategoryPath('video-style-transform')).toEqual({
      primary: '视频生成',
      secondary: '视频风格重绘',
    })
  })

  test('every captured catalog model receives an official section', () => {
    const sectionOnly = new Set(['文本向量', '多模态向量'])
    for (const model of BAILIAN_CATALOG_MODEL_IDS) {
      const category = getModelCategoryPath(model)
      expect(category.primary, model).not.toBe('Other')
      if (!sectionOnly.has(category.primary)) {
        expect(category.secondary, model).toBeTruthy()
      }
    }
  })

  test('groups models in official page order and keeps unknown providers as fallback', () => {
    const groups = categorizeModelsBySection(
      ['videoretalk', 'cosyvoice-v2', 'qwen-max', 'gpt-4o'],
      { 'gpt-4o': 'openai' }
    )
    expect(groups.map((group) => [group.primary, group.secondary])).toEqual([
      ['文本生成-千问', '千问Max'],
      ['语音合成', 'CosyVoice'],
      ['视频生成', '声动人像VideoRetalk'],
      ['OpenAI', undefined],
    ])
    expect(groups[0].models).toEqual(['qwen-max'])
  })
})

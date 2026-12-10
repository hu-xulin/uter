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

import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test, vi } from 'vitest'

import { JsonCodeEditor } from '../../json-code-editor'

describe('JsonCodeEditor component', () => {
  test('forwards form attributes and the textarea ref', () => {
    const textareaRef = vi.fn()
    const rendered = render(
      <JsonCodeEditor
        value='{"model":"gpt"}'
        onChange={() => undefined}
        id='json-input'
        name='model_config'
        placeholder='{"model":"gpt"}'
        disabled
        ariaLabel='Model configuration'
        aria-describedby='model-help'
        aria-invalid
        data-form-root='settings-form'
        textareaRef={textareaRef}
      />
    )
    const textarea = screen.getByRole('textbox', {
      name: 'Model configuration',
    })

    expect(textarea).toHaveAttribute('id', 'json-input')
    expect(textarea).toHaveAttribute('name', 'model_config')
    expect(textarea).toHaveAttribute('placeholder', '{"model":"gpt"}')
    expect(textarea).toBeDisabled()
    expect(textarea).toHaveAttribute('aria-describedby', 'model-help')
    expect(textarea).toHaveAttribute('aria-invalid', 'true')
    expect(textarea).toHaveAttribute('data-form-root', 'settings-form')
    expect(textareaRef).toHaveBeenCalledWith(textarea)

    rendered.unmount()
    expect(textareaRef).toHaveBeenLastCalledWith(null)
  })

  test('calls onBlur when focus leaves the editor', () => {
    const onBlur = vi.fn()
    render(
      <JsonCodeEditor
        value='{}'
        onChange={() => undefined}
        onBlur={onBlur}
        ariaLabel='Model configuration'
      />
    )

    fireEvent.blur(screen.getByRole('textbox', { name: 'Model configuration' }))

    expect(onBlur).toHaveBeenCalledOnce()
  })

  test('emits user edits and synchronizes a controlled value', () => {
    const onChange = vi.fn()
    const rendered = render(
      <JsonCodeEditor
        value='{"count":1}'
        onChange={onChange}
        ariaLabel='Model configuration'
      />
    )
    const textarea = screen.getByRole('textbox', {
      name: 'Model configuration',
    })

    fireEvent.input(textarea, { target: { value: '{"count":2}' } })
    expect(onChange).toHaveBeenCalledWith('{"count":2}')

    rendered.rerender(
      <JsonCodeEditor
        value='{"count":3}'
        onChange={onChange}
        ariaLabel='Model configuration'
      />
    )
    expect(textarea).toHaveValue('{"count":3}')
  })

  test('formats valid JSON through the public toolbar action', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    render(<JsonCodeEditor value='{"model":{"ratio":2}}' onChange={onChange} />)

    await user.click(screen.getByRole('button', { name: 'Format JSON' }))

    expect(onChange).toHaveBeenCalledWith(
      '{\n  "model": {\n    "ratio": 2\n  }\n}'
    )
  })

  // 回归锁（根因：Yace 的 styles 是内联 style，会压过外层 Tailwind 字号类）。
  // 编辑器视口必须走 UDS 8.0.0 §1.5「mono-base」14/22（2026-12-10 用户裁定），
  // 任何硬编码 rem/px 都会让所有 JSON 配置框（全局配置 / Gemini / Claude /
  // 渠道高级编辑 / 插件配置）重新掉回小字号，且改 Tailwind 类无法修复。
  test('reads its font size from the mono-base token, never a hardcoded value', () => {
    const source = readFileSync(
      resolve(process.cwd(), 'src/components/json-code-editor.tsx'),
      'utf8'
    )

    expect(source).toContain("fontSize: 'var(--text-mono-base)'")
    expect(source).toContain("lineHeight: 'var(--text-mono-base--line-height)'")
    expect(source).not.toMatch(/fontSize:\s*'\d/)
    expect(source).not.toMatch(/lineHeight:\s*'\d/)
  })
})

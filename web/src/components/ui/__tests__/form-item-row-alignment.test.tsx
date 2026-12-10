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
import { render } from '@testing-library/react'
import { useForm } from 'react-hook-form'
import { describe, expect, it } from 'vitest'

import { Form, FormField, FormItem, FormLabel } from '../form'
import { Input } from '../input'

/**
 * 同一行表单框的上下对齐契约。
 *
 * FormItem 是 `display: grid`。同一个 grid 行里，内容较多的 FormItem
 * （例如密码框下方多一行「已保存密码」提示）会把内容较少的那个 stretch
 * 到等高；grid 默认 `align-content: stretch` 会拉伸内部 auto 行，把
 * Label / Input 往下推，于是同一行出现「一个框高、一个框低」。
 *
 * 修复点在 FormItem 根部加 `content-start`：所有 FormItem 内容贴顶排布，
 * 内容量差异只影响行高，不再影响控件纵向位置。这条链路是纯 CSS 行为，
 * 视觉回归抓不到源码退化，故用运行时 class 断言锁死。
 */

function TwoColumnFields() {
  const form = useForm({
    defaultValues: { username: '', password: '' },
  })
  return (
    <Form {...form}>
      <div className='grid grid-cols-2 gap-4'>
        <FormField
          control={form.control}
          name='username'
          render={({ field }) => (
            <FormItem>
              <FormLabel>Console username</FormLabel>
              <Input {...field} />
            </FormItem>
          )}
        />
        <FormField
          control={form.control}
          name='password'
          render={({ field }) => (
            <FormItem>
              <FormLabel>Console password</FormLabel>
              <Input type='password' {...field} />
              <span>Password saved</span>
            </FormItem>
          )}
        />
      </div>
    </Form>
  )
}

describe('同行表单框对齐', () => {
  it('每个 FormItem 都贴顶排布，不被同行更多内容拉伸', () => {
    const { container } = render(<TwoColumnFields />)
    const items = container.querySelectorAll('[data-slot="form-item"]')
    expect(items).toHaveLength(2)
    for (const item of items) {
      expect(item).toHaveClass('content-start')
    }
  })

  it('同行输入框共用同一个高度令牌，不出现一个高一个低', () => {
    const { container } = render(<TwoColumnFields />)
    const inputs = container.querySelectorAll('input')
    expect(inputs).toHaveLength(2)
    for (const input of inputs) {
      expect(input).toHaveClass('h-(--ds-control-height-md)')
    }
  })
})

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
import { render, screen } from '@testing-library/react'
import { expect, test } from 'vitest'

import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../select'

test('SelectValue shows the localized label instead of the raw enum value', () => {
  render(
    <Select value='manual'>
      <SelectTrigger>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value='manual'>跟手动选择保持一致</SelectItem>
        <SelectItem value='upstream'>跟上游渠道保持一致</SelectItem>
      </SelectContent>
    </Select>
  )

  const trigger = screen.getByRole('combobox')
  expect(trigger).toHaveTextContent('跟手动选择保持一致')
  expect(trigger).not.toHaveTextContent('manual')
})

test('SelectValue derives labels from items nested in SelectGroup', () => {
  render(
    <Select value='b'>
      <SelectTrigger>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectGroup>
          <SelectItem value='a'>选项 A</SelectItem>
          <SelectItem value='b'>选项 B</SelectItem>
        </SelectGroup>
      </SelectContent>
    </Select>
  )

  expect(screen.getByRole('combobox')).toHaveTextContent('选项 B')
})

test('an explicit items prop still takes precedence over derived labels', () => {
  render(
    <Select value='manual' items={{ manual: '显式标签' }}>
      <SelectTrigger>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value='manual'>派生标签</SelectItem>
      </SelectContent>
    </Select>
  )

  expect(screen.getByRole('combobox')).toHaveTextContent('显式标签')
})

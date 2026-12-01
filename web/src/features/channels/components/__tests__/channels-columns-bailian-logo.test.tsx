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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createTable,
  flexRender,
  getCoreRowModel,
  type TableState,
} from '@tanstack/react-table'
import { render, screen } from '@testing-library/react'
import { expect, test, vi } from 'vitest'

import { channelSchema, type Channel } from '../../types'
import { useChannelsColumns } from '../channels-columns'
import { ChannelsProvider } from '../channels-provider'

vi.mock('@/lib/lobe-icon', () => ({
  getLobeIcon: (name: string) => <svg data-testid={name} />,
}))

function ExampleTypeCell(props: { channel: Channel }) {
  const table = createTable({
    data: [props.channel],
    columns: useChannelsColumns({ enableSelection: false }),
    getCoreRowModel: getCoreRowModel(),
    state: {} as TableState,
    onStateChange: () => {},
    renderFallbackValue: null,
  })
  const cell = table
    .getRowModel()
    .rows[0]?.getAllCells()
    .find((item) => item.column.id === 'type')

  return cell ? flexRender(cell.column.columnDef.cell, cell.getContext()) : null
}

function renderTypeCell(channel: Channel) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <ChannelsProvider>
        <ExampleTypeCell channel={channel} />
      </ChannelsProvider>
    </QueryClientProvider>
  )
}

function bailianChannel(settings?: Record<string, unknown>): Channel {
  return channelSchema.parse({
    id: 1345,
    type: 17,
    key: 'test-key',
    name: '阿里百炼',
    status: 1,
    created_time: 1,
    test_time: 0,
    response_time: 0,
    balance_updated_time: 0,
    other_info: '',
    ...(settings ? { settings: JSON.stringify(settings) } : {}),
  })
}

test('渠道列表的阿里百炼类型使用百炼官方 logo，而不是千问 logo', () => {
  renderTypeCell(bailianChannel())

  expect(screen.getByTestId('BailianLogo')).toBeInTheDocument()
  expect(screen.queryByTestId('Qwen.Color')).not.toBeInTheDocument()
})

test('渠道列表其它供应商类型仍使用原有类型 logo', () => {
  const channelItem = channelSchema.parse({
    id: 1,
    type: 1,
    key: 'test-key',
    name: 'OpenAI',
    status: 1,
    created_time: 1,
    test_time: 0,
    response_time: 0,
    balance_updated_time: 0,
    other_info: '',
  })
  renderTypeCell(channelItem)

  expect(screen.getByTestId('OpenAI.Color')).toBeInTheDocument()
  expect(screen.queryByTestId('BailianLogo')).not.toBeInTheDocument()
})

test('渠道列表保留用户手填的渠道 logo，不被百炼内置 logo 覆盖', () => {
  renderTypeCell(
    bailianChannel({ branding: { logo: 'data:image/png;base64,CUSTOM' } })
  )

  const img = document.querySelector('img')
  expect(img).not.toBeNull()
  expect(img).toHaveAttribute('src', 'data:image/png;base64,CUSTOM')
  expect(screen.queryByTestId('BailianLogo')).not.toBeInTheDocument()
  expect(screen.queryByTestId('Qwen.Color')).not.toBeInTheDocument()
})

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
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { fetchModels } from '../../api'
import {
  PRICE_ANOMALY_CHANNEL_UNAVAILABLE,
  PRICE_ANOMALY_OFFICIAL_UNAVAILABLE,
} from '../../lib'
import { ChannelsProvider } from '../channels-provider'
import { FetchModelsDialog } from '../dialogs/fetch-models-dialog'
import { UpstreamModelSelection } from '../upstream-model-selection'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

test.each([
  {
    result: 'nonempty',
    models: ['gpt-existing', 'gpt-new'],
    removedCount: 1,
    savedModels: ['gpt-existing', 'alias', 'gpt-new'],
  },
  {
    result: 'empty',
    models: [],
    removedCount: 2,
    savedModels: ['alias'],
  },
])(
  'removed models stay available after batch deselection with a $result upstream list and only checked models are saved',
  async ({ models, removedCount, savedModels }) => {
    vi.spyOn(api, 'post').mockResolvedValue({
      data: { success: true, data: models },
    })
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    const select = vi.fn()
    const close = vi.fn()
    const user = userEvent.setup()
    const view = render(
      <QueryClientProvider client={client}>
        <ChannelsProvider>
          <FetchModelsDialog
            open
            onOpenChange={close}
            onModelsSelected={select}
            existingModelsOverride={['gpt-existing', 'alias', 'manual-model']}
            redirectSourceModels={['alias']}
            customFetcher={async () =>
              (
                await fetchModels({
                  type: 1,
                  base_url: 'https://example.com',
                  key: 'test-key',
                })
              ).data ?? []
            }
          />
        </ChannelsProvider>
      </QueryClientProvider>
    )
    const removedTab = await screen.findByRole('tab', {
      name: `Removed Models (${removedCount})`,
    })
    if (models.length > 0) {
      await user.click(screen.getByRole('checkbox', { name: 'gpt-new' }))
    }
    await user.click(removedTab)
    expect(
      screen.queryByRole('checkbox', { name: 'alias' })
    ).not.toBeInTheDocument()
    await user.click(
      screen.getByRole('checkbox', { name: 'Select all models in Removed' })
    )
    expect(removedTab).toHaveAttribute('aria-selected', 'true')
    const manualModel = screen.getByRole('checkbox', { name: 'manual-model' })
    expect(manualModel).not.toBeChecked()
    await user.click(manualModel)
    expect(manualModel).toBeChecked()
    await user.click(manualModel)
    expect(manualModel).not.toBeChecked()
    expect(
      screen.getByRole('tab', { name: `Removed Models (${removedCount})` })
    ).toHaveAttribute('aria-selected', 'true')
    expect(select).not.toHaveBeenCalled()
    await user.click(screen.getByRole('button', { name: 'Save Models' }))
    expect(select).toHaveBeenCalledWith(savedModels)
    expect(close).toHaveBeenCalledWith(false)
    view.unmount()
    client.clear()
  }
)

function InlineSelection() {
  const [selected, setSelected] = useState(['manual-model'])
  return (
    <>
      <UpstreamModelSelection
        models={['gpt-one', 'gpt-two', 'another-model']}
        selected={selected}
        existingModels={[]}
        showChanges={false}
        onChange={setSelected}
      />
      <output aria-label='Selected models'>{selected.join(',')}</output>
    </>
  )
}

test('category headers keep a transparent background while expanding and collapsing without changing selection', async () => {
  const user = userEvent.setup()
  render(<InlineSelection />)
  const header = screen.getByRole('button', { name: /^OpenAI \(2\)/ })

  expect(header).toHaveAttribute('aria-expanded', 'true')
  expect(header).toHaveClass(
    'aria-expanded:bg-transparent',
    'hover:bg-transparent',
    'dark:hover:bg-transparent'
  )
  await user.click(header)
  expect(header).toHaveAttribute('aria-expanded', 'false')
  expect(
    screen.queryByRole('checkbox', { name: 'gpt-one' })
  ).not.toBeInTheDocument()
  await user.keyboard('{Enter}')
  expect(header).toHaveAttribute('aria-expanded', 'true')
  expect(screen.getByRole('checkbox', { name: 'gpt-one' })).toBeVisible()
  expect(header).toHaveFocus()
  expect(screen.getByLabelText('Selected models')).toHaveTextContent(
    'manual-model'
  )
})

test('the matching-model action only appears for a nonblank search and disappears when cleared', async () => {
  const user = userEvent.setup()
  render(<InlineSelection />)
  const search = screen.getByRole('textbox', { name: 'Search models...' })
  expect(
    screen.queryByRole('button', { name: 'Select all matching models' })
  ).not.toBeInTheDocument()

  await user.type(search, '  ')
  expect(
    screen.queryByRole('button', { name: 'Select all matching models' })
  ).not.toBeInTheDocument()

  await user.type(search, 'gpt-')
  expect(
    screen.getByRole('button', { name: 'Select all matching models' })
  ).toBeEnabled()
  await user.clear(search)
  expect(
    screen.queryByRole('button', { name: 'Select all matching models' })
  ).not.toBeInTheDocument()

  await user.type(search, 'missing')
  expect(
    screen.getByRole('button', { name: 'Select all matching models' })
  ).toBeDisabled()
})

test('official sections group models by the page guide hierarchy', () => {
  render(
    <UpstreamModelSelection
      models={['cosyvoice-v2', 'happyhorse-1.0-t2v']}
      selected={[]}
      existingModels={[]}
      showChanges={false}
      onChange={() => undefined}
      providerByModel={{
        'cosyvoice-v2': 'qwen-domain-model',
        'happyhorse-1.0-t2v': 'happyhorse',
      }}
    />
  )
  expect(screen.getByText('语音合成')).toBeVisible()
  expect(screen.getByRole('button', { name: /^CosyVoice \(1\)/ })).toBeVisible()
  expect(screen.getByText('视频生成')).toBeVisible()
  expect(
    screen.getByRole('button', { name: /^HappyHorse-文生视频 \(1\)/ })
  ).toBeVisible()
  expect(screen.queryByRole('button', { name: /^Other \(/ })).toBeNull()
})

test('selecting search results adds only matching models and retains the manual selection', async () => {
  const user = userEvent.setup()
  render(<InlineSelection />)
  await user.type(
    screen.getByRole('textbox', { name: 'Search models...' }),
    'gpt-'
  )
  await user.click(
    screen.getByRole('button', { name: 'Select all matching models' })
  )
  expect(screen.getByLabelText('Selected models')).toHaveTextContent(
    'manual-model,gpt-one,gpt-two'
  )
  expect(
    screen.queryByRole('checkbox', { name: 'another-model' })
  ).not.toBeInTheDocument()
  await user.click(screen.getByRole('checkbox', { name: 'gpt-one' }))
  expect(screen.getByLabelText('Selected models')).toHaveTextContent(
    'manual-model,gpt-two'
  )
})

test('global select-all selects every model regardless of the search keyword and retains the manual selection', async () => {
  const user = userEvent.setup()
  render(<InlineSelection />)
  const search = screen.getByRole('textbox', { name: 'Search models...' })

  // The global action is always present, even with no search term.
  await user.click(screen.getByRole('button', { name: 'Select all models' }))
  expect(screen.getByLabelText('Selected models')).toHaveTextContent(
    'manual-model,gpt-one,gpt-two,another-model'
  )

  // It flips to "Clear selection" once every model is selected.
  const clear = screen.getByRole('button', { name: 'Clear selection' })
  await user.click(clear)
  expect(screen.getByLabelText('Selected models')).toHaveTextContent('')

  // With an active (narrowing) search, the global action still selects the
  // full upstream set (not just the matching rows).
  await user.type(search, 'gpt-')
  await user.click(screen.getByRole('button', { name: 'Select all models' }))
  expect(screen.getByLabelText('Selected models')).toHaveTextContent(
    'gpt-one,gpt-two,another-model'
  )
})

test('clear-selection button appears only in the fully-selected state', async () => {
  const user = userEvent.setup()
  render(<InlineSelection />)
  // InlineSelection starts with one of three models selected.
  expect(
    screen.queryByRole('button', { name: 'Clear selection' })
  ).not.toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: 'Select all models' }))
  expect(
    screen.getByRole('button', { name: 'Clear selection' })
  ).toBeInTheDocument()
  expect(
    screen.queryByRole('button', { name: 'Select all models' })
  ).not.toBeInTheDocument()
})

test('the redirect action appears per model only when a handler is provided and reports the model without toggling it', async () => {
  const user = userEvent.setup()
  const onRedirect = vi.fn()
  const view = render(
    <UpstreamModelSelection
      models={['gpt-one']}
      selected={[]}
      existingModels={[]}
      showChanges={false}
      onChange={() => undefined}
    />
  )
  expect(
    screen.queryByRole('button', { name: 'Redirect gpt-one' })
  ).not.toBeInTheDocument()

  view.rerender(
    <UpstreamModelSelection
      models={['gpt-one']}
      selected={[]}
      existingModels={[]}
      showChanges={false}
      onChange={() => undefined}
      onRedirectModel={onRedirect}
    />
  )
  await user.click(screen.getByRole('button', { name: 'Redirect gpt-one' }))
  expect(onRedirect).toHaveBeenCalledWith('gpt-one')
  expect(screen.getByRole('checkbox', { name: 'gpt-one' })).not.toBeChecked()
})

test('models published under another name show that name as a badge next to the row', () => {
  render(
    <UpstreamModelSelection
      models={['gpt-4o-all', 'o3']}
      selected={[]}
      existingModels={[]}
      showChanges={false}
      onChange={() => undefined}
      aliases={{ 'gpt-4o-all': 'gpt-4o' }}
    />
  )
  expect(screen.getByLabelText('Published as gpt-4o')).toHaveTextContent(
    'gpt-4o'
  )
  expect(screen.queryByLabelText(/Published as o3/)).not.toBeInTheDocument()
})

test('long model names remain fully labeled and selectable in a container-responsive list', async () => {
  const user = userEvent.setup()
  const model = 'gpt-4.1-mini-deployment-with-a-long-region-name-2025-04-14'
  const onChange = vi.fn()
  render(
    <UpstreamModelSelection
      models={[model]}
      selected={[]}
      existingModels={[]}
      showChanges={false}
      onChange={onChange}
    />
  )
  const checkbox = screen.getByRole('checkbox', { name: model })
  const category = checkbox.closest('[data-slot="collapsible"]')
  expect(category).toHaveClass('@container')
  const grid = checkbox.parentElement?.parentElement
  expect(grid).toHaveClass('@lg:grid-cols-2')
  expect(grid).not.toHaveClass('sm:grid-cols-2')
  expect(screen.getByText(model)).toBeVisible()
  await user.click(checkbox)
  expect(onChange).toHaveBeenCalledWith([model])
})

function SelectionHarness(props: { initial: string[] }) {
  const [selected, setSelected] = useState(props.initial)
  return (
    <UpstreamModelSelection
      models={['alpha', 'beta']}
      selected={selected}
      existingModels={[]}
      onChange={setSelected}
      showChanges={false}
    />
  )
}

test('the category select-all checkbox shows the indeterminate state', async () => {
  const user = userEvent.setup()
  render(<SelectionHarness initial={[]} />)

  await user.click(screen.getByRole('checkbox', { name: 'alpha' }))
  const selectAll = screen.getByRole('checkbox', {
    name: 'Select all models in Other',
  })
  expect(selectAll).toBePartiallyChecked()
  expect(selectAll).toHaveAttribute('data-indeterminate')
  expect(selectAll.querySelector('svg[data-icon="Minus"]')).not.toBeNull()
})

test('confirmed price absences are labelled next to the model name', () => {
  render(
    <UpstreamModelSelection
      models={['gpt-one', 'gpt-two']}
      selected={[]}
      existingModels={[]}
      showChanges={false}
      onChange={() => {}}
      priceAnomalies={{
        'gpt-one': [
          PRICE_ANOMALY_OFFICIAL_UNAVAILABLE,
          PRICE_ANOMALY_CHANNEL_UNAVAILABLE,
        ],
      }}
    />
  )

  expect(
    screen.getAllByLabelText('No official price (confirmed)')
  ).toHaveLength(1)
  expect(screen.getAllByLabelText('No channel price (confirmed)')).toHaveLength(
    1
  )
})

test('proven upstream substitutions are labelled and block selection', async () => {
  const user = userEvent.setup()
  function Harness() {
    const [selected, setSelected] = useState<string[]>([])
    return (
      <UpstreamModelSelection
        models={['gpt-one', 'gpt-two']}
        selected={selected}
        existingModels={[]}
        showChanges={false}
        onChange={setSelected}
        substitutedModels={{
          'gpt-one': 'gpt-one-upstream',
        }}
      />
    )
  }
  render(<Harness />)

  expect(screen.getByLabelText('Substituted (confirmed)')).toBeVisible()
  const substituted = screen.getByRole('checkbox', { name: 'gpt-one' })
  expect(substituted).toHaveAttribute('aria-disabled', 'true')
  await user.click(substituted)
  expect(substituted).not.toBeChecked()
  // 未被替换的同组模型仍可正常勾选。
  const healthy = screen.getByRole('checkbox', { name: 'gpt-two' })
  await user.click(healthy)
  expect(healthy).toBeChecked()
})

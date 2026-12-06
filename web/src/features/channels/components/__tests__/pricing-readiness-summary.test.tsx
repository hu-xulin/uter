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

import type { SelectedPricingReadiness } from '../../lib/pricing-readiness'
import { PricingReadinessSummary } from '../pricing-readiness-summary'

const ready: SelectedPricingReadiness = {
  selected: 2,
  configured: 2,
  officialFetched: 2,
  channelQuoteFetched: 2,
  blocking: [],
  missing: [],
  pending: [],
}

const pending: SelectedPricingReadiness = {
  selected: 2,
  configured: 1,
  officialFetched: 2,
  channelQuoteFetched: 1,
  blocking: ['review-a (needs_review)'],
  missing: ['no-row (missing)'],
  pending: ['review-a (needs_review)', 'no-row (missing)'],
}

const readinessLine =
  'Selected: 2 models; official reference synced: 2; channel quote synced: 1; awaiting price: 2'

test('shows a readiness summary only when models are selected', () => {
  const { container } = render(
    <PricingReadinessSummary
      readiness={{ ...ready, selected: 0, configured: 0 }}
    />
  )
  expect(container).toBeEmptyDOMElement()
})

test('reports a billable-ready channel without blocking publish', () => {
  render(<PricingReadinessSummary readiness={ready} />)

  expect(screen.getByText('Billing readiness')).toBeTruthy()
  expect(
    screen.getByText(
      'Selected: 2 models; official reference synced: 2; channel quote synced: 2; awaiting price: 0'
    )
  ).toBeTruthy()
  expect(
    screen.getByText(
      'Synced means the reference data arrived; it does not guarantee a displayable official price. Check the official-price column for verified absolute prices.'
    )
  ).toBeTruthy()
  expect(screen.queryByText('Publish blocked by pricing')).toBeNull()
})

test('reports counts without dumping the blocking model names', () => {
  render(<PricingReadinessSummary readiness={pending} />)

  expect(screen.getByText('Billing readiness')).toBeTruthy()
  expect(screen.getByText(readinessLine)).toBeTruthy()
  expect(screen.queryByText(/review-a \(needs_review\)/)).toBeNull()
  expect(screen.queryByText(/no-row \(missing\)/)).toBeNull()
})

test('an inline pre-submit check keeps the blocker title without a model list', () => {
  render(<PricingReadinessSummary readiness={pending} blocked />)

  expect(screen.getByText('Publish blocked by pricing')).toBeTruthy()
  expect(screen.getByText(readinessLine)).toBeTruthy()
  expect(screen.queryByText(/review-a \(needs_review\)/)).toBeNull()
})

test('a fixed price clears the stale blocker title', () => {
  render(<PricingReadinessSummary readiness={ready} blocked />)

  expect(screen.getByText('Billing readiness')).toBeTruthy()
  expect(screen.queryByText('Publish blocked by pricing')).toBeNull()
})

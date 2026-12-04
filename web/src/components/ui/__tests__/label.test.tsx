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
import userEvent from '@testing-library/user-event'
import { useForm } from 'react-hook-form'
import { describe, expect, it } from 'vitest'

import { FieldLabel } from '../field'
import { Form, FormControl, FormField, FormItem, FormLabel } from '../form'
import { Input } from '../input'
import { Label } from '../label'

function FormLabelFixture() {
  const form = useForm({ defaultValues: { name: '' } })
  return (
    <Form {...form}>
      <FormField
        control={form.control}
        name='name'
        render={({ field }) => (
          <FormItem required>
            <FormLabel>Name</FormLabel>
            <FormControl>
              <Input {...field} />
            </FormControl>
          </FormItem>
        )}
      />
    </Form>
  )
}

describe('required field labels', () => {
  it.each([Label, FieldLabel])(
    'updates the required marker while preserving the associated control',
    async (LabelComponent) => {
      const view = render(
        <>
          <LabelComponent htmlFor='model' required>
            Model
          </LabelComponent>
          <Input id='model' />
        </>
      )
      const user = userEvent.setup()
      const input = screen.getByRole('textbox', { name: 'Model' })
      await user.click(screen.getByText('*'))
      expect(input).toHaveFocus()

      view.rerender(
        <>
          <LabelComponent htmlFor='model' required={false}>
            Model
          </LabelComponent>
          <Input id='model' />
        </>
      )
      expect(screen.queryByText('*')).not.toBeInTheDocument()
      expect(screen.getByRole('textbox', { name: 'Model' })).toBe(input)
    }
  )

  it('keeps the required form label associated with its React Hook Form control', async () => {
    render(<FormLabelFixture />)
    const user = userEvent.setup()
    const input = screen.getByRole('textbox', { name: 'Name' })
    await user.click(screen.getByText('*'))
    expect(input).toHaveFocus()
    await user.type(input, 'Example')
    expect(input).toHaveValue('Example')
  })

  it('puts aria-required on the control when FormLabel declares required', () => {
    render(<FormLabelFixture />)
    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveAttribute(
      'aria-required',
      'true'
    )
  })

  it('hides the asterisk from the accessible name while keeping it visible', () => {
    render(<FormLabelFixture />)
    const marker = screen.getByText('*')
    expect(marker).toHaveAttribute('aria-hidden', 'true')
    expect(marker).toBeVisible()
    expect(screen.queryByRole('textbox', { name: 'Name *' })).toBeNull()
  })
})

function FormItemRequiredFixture() {
  const form = useForm({ defaultValues: { name: '' } })
  return (
    <Form {...form}>
      <FormField
        control={form.control}
        name='name'
        render={({ field }) => (
          <FormItem required>
            <FormLabel>Name</FormLabel>
            <FormControl>
              <Input {...field} />
            </FormControl>
          </FormItem>
        )}
      />
    </Form>
  )
}

describe('FormItem required marker', () => {
  it('renders the star and aria-required from FormItem required', () => {
    render(<FormItemRequiredFixture />)
    const input = screen.getByRole('textbox', { name: 'Name' })
    expect(screen.getByText('*')).toBeInTheDocument()
    expect(input).toHaveAttribute('aria-required', 'true')
  })

  it('does not leak the required prop onto the form item div', () => {
    render(<FormItemRequiredFixture />)
    const formItem = document.querySelector('[data-slot="form-item"]')
    expect(formItem).not.toHaveAttribute('required')
  })
})

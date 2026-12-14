import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import Input from './Input'

describe('Input', () => {
  it('renders with an associated label', () => {
    render(<Input label="نام غذا" />)

    expect(screen.getByRole('textbox', { name: 'نام غذا' })).toBeInTheDocument()
  })

  it('generates unique ids for inputs with the same label', () => {
    render(
      <>
        <Input label="نام غذا" />
        <Input label="نام غذا" />
      </>,
    )

    const inputs = screen.getAllByRole('textbox', { name: 'نام غذا' })

    expect(inputs[0]).toHaveAttribute('id')
    expect(inputs[1]).toHaveAttribute('id')
    expect(inputs[0].id).not.toBe(inputs[1].id)
  })

  it('renders hint text', () => {
    render(<Input label="نام غذا" hint="نامی که مشتری می‌بیند" />)

    expect(screen.getByText('نامی که مشتری می‌بیند')).toBeInTheDocument()
  })

  it('renders an error message and marks the input invalid', () => {
    render(<Input label="نام غذا" error="این فیلد الزامی است" />)

    expect(screen.getByRole('textbox', { name: 'نام غذا' })).toHaveAttribute('aria-invalid', 'true')

    expect(screen.getByText('این فیلد الزامی است')).toBeInTheDocument()
  })

  it('supports different input types', () => {
    render(<Input label="ایمیل" type="email" />)

    expect(screen.getByRole('textbox', { name: 'ایمیل' })).toHaveAttribute('type', 'email')
  })

  it('supports disabled state', () => {
    render(<Input label="نام غذا" disabled />)

    expect(screen.getByRole('textbox', { name: 'نام غذا' })).toBeDisabled()
  })

  it('supports required state', () => {
    render(<Input label="نام غذا" required />)

    expect(screen.getByRole('textbox', { name: 'نام غذا' })).toBeRequired()
  })

  it('can receive keyboard focus', async () => {
    const user = userEvent.setup()
    render(<Input label="نام غذا" />)

    await user.tab()

    expect(screen.getByRole('textbox', { name: 'نام غذا' })).toHaveFocus()
  })

  it('has a minimum 44px touch target and visible focus styles', () => {
    render(<Input label="نام غذا" />)

    const input = screen.getByRole('textbox', { name: 'نام غذا' })

    expect(input).toHaveClass('min-h-11')
    expect(input).toHaveClass('focus-visible:outline-2')
  })
})

import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import i18n from '../../i18n/config'
import Toast from './Toast'

describe('Toast', () => {
  afterEach(async () => {
    await act(async () => {
      await i18n.changeLanguage('fa')
    })
  })

  it('uses the Persian close label by default', () => {
    render(<Toast message="ذخیره شد" onClose={vi.fn()} />)

    expect(screen.getByRole('button', { name: 'بستن پیام' })).toBeInTheDocument()
  })

  it('uses the English close label by default', async () => {
    await act(async () => {
      await i18n.changeLanguage('en')
    })

    render(<Toast message="Saved" onClose={vi.fn()} />)

    expect(screen.getByRole('button', { name: 'Close message' })).toBeInTheDocument()
  })

  it('renders its message', () => {
    render(<Toast message="تغییرات ذخیره شد" />)

    expect(screen.getByText('تغییرات ذخیره شد')).toBeInTheDocument()
  })

  it('uses status role for success messages', () => {
    render(<Toast message="ذخیره شد" variant="success" />)

    expect(screen.getByRole('status')).toBeInTheDocument()
  })

  it('uses alert role for error messages', () => {
    render(<Toast message="خطا رخ داد" variant="error" />)

    expect(screen.getByRole('alert')).toBeInTheDocument()
  })

  it('uses status role for info and warning messages', () => {
    const { rerender } = render(<Toast message="اطلاع" variant="info" />)

    expect(screen.getByRole('status')).toBeInTheDocument()

    rerender(<Toast message="هشدار" variant="warning" />)

    expect(screen.getByRole('status')).toBeInTheDocument()
  })

  it('calls onClose when the close button is clicked', async () => {
    const user = userEvent.setup()
    const onClose = vi.fn()

    render(<Toast message="ذخیره شد" onClose={onClose} />)

    await user.click(screen.getByRole('button', { name: 'بستن پیام' }))

    expect(onClose).toHaveBeenCalledOnce()
  })

  it('supports keyboard focus on the close button', async () => {
    const user = userEvent.setup()

    render(<Toast message="ذخیره شد" onClose={vi.fn()} />)

    await user.tab()

    expect(screen.getByRole('button', { name: 'بستن پیام' })).toHaveFocus()
  })

  it('has a minimum 44px touch target and visible focus styles', () => {
    render(<Toast message="ذخیره شد" onClose={vi.fn()} />)

    const button = screen.getByRole('button', { name: 'بستن پیام' })

    expect(button).toHaveClass('min-h-11')
    expect(button).toHaveClass('min-w-11')
    expect(button).toHaveClass('focus-visible:outline-2')
    expect(button).toHaveClass('focus-visible:outline-offset-2')
    expect(button).toHaveClass('focus-visible:outline-espresso')
  })

  it('supports a custom className', () => {
    render(<Toast message="ذخیره شد" className="custom-toast" />)

    expect(screen.getByText('ذخیره شد').parentElement).toHaveClass('custom-toast')
  })
})

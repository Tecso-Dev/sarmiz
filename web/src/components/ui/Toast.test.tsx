import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import Toast from './Toast.tsx'

describe('Toast', () => {
  it('renders its message', () => {
    render(<Toast message="تغییرات ذخیره شد" />)

    expect(screen.getByText('تغییرات ذخیره شد')).toBeInTheDocument()
  })

  it('uses status role for success messages', () => {
    render(<Toast message="ذخیره شد" variant="success" />)

    expect(screen.getByRole('status')).toBeInTheDocument()
  })

  it('uses alert role for error messages', () => {
    render(<Toast message="ذخیره ناموفق بود" variant="error" />)

    expect(screen.getByRole('alert')).toBeInTheDocument()
  })

  it('uses status role for info and warning messages', () => {
    const { rerender } = render(<Toast message="اطلاع‌رسانی" variant="info" />)

    expect(screen.getByRole('status')).toBeInTheDocument()

    rerender(<Toast message="هشدار" variant="warning" />)

    expect(screen.getByRole('status')).toBeInTheDocument()
  })

  it('calls onClose when the close button is clicked', async () => {
    const user = userEvent.setup()
    const handleClose = vi.fn()

    render(<Toast message="ذخیره شد" onClose={handleClose} />)

    await user.click(screen.getByRole('button', { name: 'بستن پیام' }))

    expect(handleClose).toHaveBeenCalledOnce()
  })

  it('supports keyboard focus on the close button', async () => {
    const user = userEvent.setup()

    render(<Toast message="ذخیره شد" onClose={vi.fn()} />)

    await user.tab()

    expect(screen.getByRole('button', { name: 'بستن پیام' })).toHaveFocus()
  })

  it('has a minimum 44px touch target and visible focus styles', () => {
    render(<Toast message="ذخیره شد" onClose={vi.fn()} />)

    const closeButton = screen.getByRole('button', { name: 'بستن پیام' })

    expect(closeButton).toHaveClass('min-h-11')
    expect(closeButton).toHaveClass('min-w-11')
    expect(closeButton).toHaveClass('focus-visible:outline-2')
  })

  it('supports a custom className', () => {
    render(<Toast message="ذخیره شد" className="custom-class" />)

    expect(screen.getByRole('status')).toHaveClass('custom-class')
  })
})

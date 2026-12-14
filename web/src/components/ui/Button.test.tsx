import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import Button from './Button'

describe('Button', () => {
  it('renders its children', () => {
    render(<Button>ذخیره</Button>)

    expect(screen.getByRole('button', { name: 'ذخیره' })).toBeInTheDocument()
  })

  it('calls onClick when clicked', async () => {
    const user = userEvent.setup()
    const handleClick = vi.fn()

    render(<Button onClick={handleClick}>ذخیره</Button>)

    await user.click(screen.getByRole('button', { name: 'ذخیره' }))

    expect(handleClick).toHaveBeenCalledOnce()
  })

  it('does not call onClick when disabled', async () => {
    const user = userEvent.setup()
    const handleClick = vi.fn()

    render(
      <Button disabled onClick={handleClick}>
        ذخیره
      </Button>,
    )

    const button = screen.getByRole('button', { name: 'ذخیره' })

    expect(button).toBeDisabled()

    await user.click(button)

    expect(handleClick).not.toHaveBeenCalled()
  })

  it('supports the native button type', () => {
    render(<Button type="submit">ارسال</Button>)

    expect(screen.getByRole('button', { name: 'ارسال' })).toHaveAttribute('type', 'submit')
  })

  it('can receive keyboard focus', async () => {
    const user = userEvent.setup()

    render(<Button>ذخیره</Button>)

    await user.tab()

    expect(screen.getByRole('button', { name: 'ذخیره' })).toHaveFocus()
  })
  it('has a minimum 44px touch target and visible focus styles', () => {
    render(<Button>ذخیره</Button>)

    const button = screen.getByRole('button', { name: 'ذخیره' })

    expect(button).toHaveClass('min-h-11')
    expect(button).toHaveClass('focus-visible:outline-2')
    expect(button).toHaveClass('focus-visible:outline-espresso')
  })

  it('supports different variants and sizes', () => {
    render(
      <>
        <Button variant="primary" size="sm">
          کوچک
        </Button>
        <Button variant="secondary" size="lg">
          بزرگ
        </Button>
      </>,
    )

    expect(screen.getByRole('button', { name: 'کوچک' })).toHaveClass('bg-saffron', 'px-3')

    expect(screen.getByRole('button', { name: 'بزرگ' })).toHaveClass('bg-surface', 'px-6')
  })
})

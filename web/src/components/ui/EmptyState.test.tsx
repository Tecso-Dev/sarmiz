import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import EmptyState from './EmptyState.tsx'

describe('EmptyState', () => {
  it('renders its title', () => {
    render(<EmptyState title="هنوز سفارشی ثبت نشده است" />)

    expect(
      screen.getByRole('heading', {
        name: 'هنوز سفارشی ثبت نشده است',
      }),
    ).toBeInTheDocument()
  })

  it('renders an optional description', () => {
    render(
      <EmptyState
        title="سبد خرید خالی است"
        description="برای شروع، یک محصول به سبد خرید اضافه کنید."
      />,
    )

    expect(screen.getByText('برای شروع، یک محصول به سبد خرید اضافه کنید.')).toBeInTheDocument()
  })

  it('works without a description', () => {
    render(<EmptyState title="محتوایی وجود ندارد" />)

    expect(screen.getByRole('heading', { name: 'محتوایی وجود ندارد' })).toBeInTheDocument()
  })

  it('renders an optional action', () => {
    const handleClick = vi.fn()

    render(
      <EmptyState
        title="هنوز دسته‌بندی ندارید"
        action={<button onClick={handleClick}>افزودن دسته‌بندی</button>}
      />,
    )

    screen.getByRole('button', { name: 'افزودن دسته‌بندی' }).click()

    expect(handleClick).toHaveBeenCalledOnce()
  })

  it('supports a custom className', () => {
    const { container } = render(<EmptyState title="محتوایی وجود ندارد" className="custom-class" />)

    expect(container.firstChild).toHaveClass('custom-class')
  })

  it('uses a semantic section element', () => {
    const { container } = render(<EmptyState title="محتوایی وجود ندارد" />)

    expect(container.firstChild?.nodeName).toBe('SECTION')
  })
})

import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Skeleton from './Skeleton'

describe('Skeleton', () => {
  it('renders a skeleton element', () => {
    const { container } = render(<Skeleton />)

    expect(container.firstChild).toBeInTheDocument()
  })

  it('is hidden from screen readers', () => {
    const { container } = render(<Skeleton />)

    expect(container.firstChild).toHaveAttribute('aria-hidden', 'true')
  })

  it('uses the pulse animation by default', () => {
    const { container } = render(<Skeleton />)

    expect(container.firstChild).toHaveClass('animate-pulse')
  })

  it('supports custom width and height', () => {
    const { container } = render(<Skeleton width="200px" height="24px" />)

    expect(container.firstChild).toHaveStyle({
      width: '200px',
      height: '24px',
    })
  })

  it('supports circular shape', () => {
    const { container } = render(<Skeleton shape="circle" />)

    expect(container.firstChild).toHaveClass('rounded-full')
  })

  it('supports rectangular shape by default', () => {
    const { container } = render(<Skeleton />)

    expect(container.firstChild).toHaveClass('rounded-md')
  })

  it('supports a custom className', () => {
    const { container } = render(<Skeleton className="custom-class" />)

    expect(container.firstChild).toHaveClass('custom-class')
  })
})

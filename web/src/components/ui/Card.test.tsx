import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Card from './Card'

describe('Card', () => {
  it('renders its children', () => {
    render(
      <Card>
        <h2>پاستا آلفردو</h2>
        <p>قیمت: ۱۸۰٬۰۰۰ تومان</p>
      </Card>,
    )

    expect(screen.getByRole('heading', { name: 'پاستا آلفردو' })).toBeInTheDocument()
    expect(screen.getByText('قیمت: ۱۸۰٬۰۰۰ تومان')).toBeInTheDocument()
  })

  it('renders as a semantic section when requested', () => {
    render(<Card as="section">محتوای کارت</Card>)

    expect(screen.getByText('محتوای کارت').closest('section')).toBeInTheDocument()
  })

  it('supports a custom className', () => {
    const { container } = render(<Card className="custom-class">محتوای کارت</Card>)

    expect(container.firstChild).toHaveClass('custom-class')
  })

  it('uses the default card styles', () => {
    const { container } = render(<Card>محتوای کارت</Card>)
    const card = container.firstChild

    expect(card).toHaveClass('rounded-lg')
    expect(card).toHaveClass('border')
    expect(card).toHaveClass('bg-surface')
    expect(card).toHaveClass('p-4')
  })
})

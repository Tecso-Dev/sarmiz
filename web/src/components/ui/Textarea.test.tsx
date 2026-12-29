import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Textarea from './Textarea'

describe('Textarea', () => {
  it('renders a label, hint, error and invalid state', () => {
    render(<Textarea label="توضیحات" hint="اختیاری" error="خطای نمونه" />)

    const textarea = screen.getByRole('textbox', { name: 'توضیحات' })

    expect(textarea).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByText('خطای نمونه')).toBeInTheDocument()
    expect(textarea).toHaveClass('min-h-24')
    expect(textarea).toHaveClass('focus-visible:outline-2')
  })
})

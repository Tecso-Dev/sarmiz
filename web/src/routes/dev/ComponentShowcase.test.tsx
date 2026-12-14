import { act, cleanup, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import i18n from '../../i18n/config'
import ComponentShowcase from './ComponentShowcase'

describe('ComponentShowcase', () => {
  beforeEach(async () => {
    await act(async () => {
      await i18n.changeLanguage('fa')
    })
  })

  afterEach(() => {
    cleanup()
  })

  it('renders Persian and English showcases at the same time', () => {
    render(<ComponentShowcase />)

    const persian = screen.getByText('نمایش اجزای رابط کاربری').closest('[lang="fa"]')

    const english = screen.getByText('Component Showcase').closest('[lang="en"]')

    expect(persian).toBeInTheDocument()
    expect(english).toBeInTheDocument()

    expect(persian).toHaveAttribute('dir', 'rtl')
    expect(english).toHaveAttribute('dir', 'ltr')

    expect(within(persian as HTMLElement).getByText('دکمه')).toBeInTheDocument()
    expect(within(english as HTMLElement).getByText('Button')).toBeInTheDocument()
  })

  it('keeps both showcase languages fixed when the app language changes', async () => {
    render(<ComponentShowcase />)

    await act(async () => {
      await i18n.changeLanguage('en')
    })

    expect(screen.getByText('نمایش اجزای رابط کاربری')).toBeInTheDocument()
    expect(screen.getByText('Component Showcase')).toBeInTheDocument()
  })

  it('does not render a language switch button', () => {
    render(<ComponentShowcase />)

    expect(screen.queryByRole('button', { name: /english|فارسی/i })).not.toBeInTheDocument()
  })
})

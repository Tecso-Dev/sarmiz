import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import PhonePage from './PhonePage'

describe('PhonePage', () => {
  it.each(['09123456789', '۰۹۱۲۳۴۵۶۷۸۹', '٠٩١٢٣٤٥٦٧٨٩', '+989123456789', '+98 912 345 6789'])(
    'normalizes the mobile number %s',
    (phone) => {
      const onContinue = vi.fn()
      render(<PhonePage onContinue={onContinue} />)

      fireEvent.change(screen.getByRole('textbox'), {
        target: { value: phone },
      })
      fireEvent.click(screen.getByRole('button'))

      expect(onContinue).toHaveBeenCalledWith('+989123456789')
    },
  )

  it('shows an error for an invalid mobile number', () => {
    const onContinue = vi.fn()
    render(<PhonePage onContinue={onContinue} />)

    fireEvent.change(screen.getByRole('textbox'), {
      target: { value: '123' },
    })
    fireEvent.click(screen.getByRole('button'))

    expect(screen.getByRole('alert')).toBeInTheDocument()
    expect(onContinue).not.toHaveBeenCalled()
  })
})

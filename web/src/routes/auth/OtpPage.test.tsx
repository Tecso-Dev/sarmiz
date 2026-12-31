import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import OtpPage from './OtpPage'

describe('OtpPage', () => {
  afterEach(() => {
    vi.useRealTimers()
  })

  it('normalizes Persian OTP digits', () => {
    const onVerify = vi.fn()

    render(<OtpPage onVerify={onVerify} onResend={vi.fn()} onChangePhone={vi.fn()} />)

    fireEvent.change(screen.getByRole('textbox'), {
      target: { value: '۱۲۳۴۵۶' },
    })
    fireEvent.submit(screen.getByRole('textbox').closest('form')!)

    expect(onVerify).toHaveBeenCalledWith('123456')
  })

  it('shows an error for an invalid OTP', () => {
    const onVerify = vi.fn()

    render(<OtpPage onVerify={onVerify} onResend={vi.fn()} onChangePhone={vi.fn()} />)

    fireEvent.change(screen.getByRole('textbox'), {
      target: { value: '123' },
    })
    fireEvent.submit(screen.getByRole('textbox').closest('form')!)

    expect(screen.getByRole('alert')).toBeInTheDocument()
    expect(onVerify).not.toHaveBeenCalled()
  })

  it('allows resending after 60 seconds', () => {
    vi.useFakeTimers()
    const onResend = vi.fn()

    render(<OtpPage onVerify={vi.fn()} onResend={onResend} onChangePhone={vi.fn()} />)

    const resendButton = screen.getAllByRole('button')[1]
    expect(resendButton).toBeDisabled()

    for (let i = 0; i < 60; i++) {
      act(() => {
        vi.advanceTimersByTime(1000)
      })
    }

    expect(resendButton).toBeEnabled()
    fireEvent.click(resendButton)

    expect(onResend).toHaveBeenCalledOnce()
    expect(resendButton).toBeDisabled()
  })
})

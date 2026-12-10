import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, it, vi } from 'vitest'
import Modal from './Modal'

describe('Modal', () => {
  it('renders its title and children when open', () => {
    render(
      <Modal open onClose={() => {}} title="تأیید سفارش">
        محتوای آزمایشی
      </Modal>,
    )

    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(
      screen.getByText('تأیید سفارش', {
        selector: 'h2[aria-hidden="true"]',
      }),
    ).toBeInTheDocument()
    expect(screen.getByText('محتوای آزمایشی')).toBeInTheDocument()
  })

  it('does not show the dialog when closed', () => {
    render(
      <Modal open={false} onClose={() => {}} title="تأیید سفارش">
        محتوا
      </Modal>,
    )

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('calls onClose when Escape is pressed', () => {
    const handleClose = vi.fn()

    render(
      <Modal open onClose={handleClose} title="تأیید سفارش">
        محتوا
      </Modal>,
    )

    const dialog = screen.getByRole('dialog')

    fireEvent(
      dialog,
      new Event('cancel', {
        bubbles: false,
        cancelable: true,
      }),
    )

    expect(handleClose).toHaveBeenCalledOnce()
  })

  it('calls onClose when the close button is clicked', async () => {
    const user = userEvent.setup()
    const handleClose = vi.fn()

    render(
      <Modal open onClose={handleClose} title="تأیید سفارش">
        محتوا
      </Modal>,
    )

    const closeButton = screen.getByRole('button', { name: 'بستن' })

    await user.click(closeButton)

    expect(handleClose).toHaveBeenCalledOnce()
  })

  it('keeps focus inside when Tab is pressed on the last element', () => {
    render(
      <Modal open onClose={() => {}} title="تأیید سفارش">
        <button type="button">آخرین دکمه</button>
      </Modal>,
    )

    const dialog = screen.getByRole('dialog')
    const lastButton = screen.getByRole('button', { name: 'آخرین دکمه' })

    lastButton.focus()
    fireEvent.keyDown(dialog, { key: 'Tab' })

    expect(dialog.contains(document.activeElement)).toBe(true)
  })

  it('keeps focus inside when Shift+Tab is pressed on the first element', () => {
    render(
      <Modal open onClose={() => {}} title="تأیید سفارش">
        <button type="button">اولین دکمه</button>
      </Modal>,
    )

    const dialog = screen.getByRole('dialog')
    const firstButton = screen.getByRole('button', { name: 'اولین دکمه' })

    firstButton.focus()
    fireEvent.keyDown(dialog, { key: 'Tab', shiftKey: true })

    expect(dialog.contains(document.activeElement)).toBe(true)
  })

  it('restores focus to the opener when closed', async () => {
    const user = userEvent.setup()

    function TestComponent() {
      const [open, setOpen] = useState(false)

      return (
        <>
          <button type="button" onClick={() => setOpen(true)}>
            باز کردن
          </button>

          <Modal open={open} onClose={() => setOpen(false)} title="تأیید سفارش">
            <button type="button" aria-label="بستن پنجره آزمایشی" onClick={() => setOpen(false)}>
              بستن
            </button>
          </Modal>
        </>
      )
    }

    render(<TestComponent />)

    const opener = screen.getByRole('button', { name: 'باز کردن' })

    await user.click(opener)

    await user.click(screen.getByRole('button', { name: 'بستن پنجره آزمایشی' }))

    expect(opener).toHaveFocus()
  })

  it('supports a custom className', () => {
    render(
      <Modal open onClose={() => {}} title="تأیید سفارش" className="custom-class">
        محتوا
      </Modal>,
    )

    expect(screen.getByRole('dialog')).toHaveClass('custom-class')
  })
})

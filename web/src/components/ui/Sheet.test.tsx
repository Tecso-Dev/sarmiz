import { act, fireEvent, render, screen } from '@testing-library/react'
import React from 'react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import i18n from '../../i18n/config'
import Sheet from './Sheet'

describe('Sheet', () => {
  afterEach(async () => {
    await act(async () => {
      await i18n.changeLanguage('fa')
    })
  })

  it('uses the Persian close label by default', () => {
    render(
      <Sheet open onClose={() => {}} title="جزئیات غذا">
        محتوای پنل
      </Sheet>,
    )

    expect(screen.getByRole('button', { name: 'بستن' })).toBeInTheDocument()
  })

  it('uses the English close label by default', async () => {
    await act(async () => {
      await i18n.changeLanguage('en')
    })

    render(
      <Sheet open onClose={() => {}} title="Food details">
        Panel content
      </Sheet>,
    )

    expect(screen.getByRole('button', { name: 'Close' })).toBeInTheDocument()
  })

  it('restores focus to the opener when the sheet closes', async () => {
    const user = userEvent.setup()

    function TestComponent() {
      const [open, setOpen] = React.useState(false)

      return (
        <>
          <button type="button" onClick={() => setOpen(true)}>
            باز کردن پنل
          </button>

          <Sheet open={open} onClose={() => setOpen(false)} title="جزئیات غذا">
            محتوای پنل
          </Sheet>
        </>
      )
    }

    render(<TestComponent />)

    const opener = screen.getByRole('button', { name: 'باز کردن پنل' })

    await user.click(opener)

    expect(screen.getByRole('dialog')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'بستن' }))

    expect(opener).toHaveFocus()
  })

  it('renders its title and children when open', () => {
    render(
      <Sheet open onClose={() => {}} title="جزئیات غذا">
        محتوای پنل
      </Sheet>,
    )

    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'جزئیات غذا', hidden: true })).toBeInTheDocument()
    expect(screen.getByText('محتوای پنل')).toBeInTheDocument()
  })

  it('keeps focus inside the sheet when Tab is pressed on the last element', () => {
    render(
      <Sheet open onClose={() => {}} title="جزئیات غذا">
        <button type="button">آخرین دکمه</button>
      </Sheet>,
    )

    const closeButton = screen.getByRole('button', { name: 'بستن' })
    const lastButton = screen.getByRole('button', { name: 'آخرین دکمه' })

    lastButton.focus()

    fireEvent.keyDown(lastButton, { key: 'Tab' })

    expect(closeButton).toHaveFocus()
  })

  it('keeps focus inside the sheet when Shift+Tab is pressed on the first element', () => {
    render(
      <Sheet open onClose={() => {}} title="جزئیات غذا">
        <button type="button">آخرین دکمه</button>
      </Sheet>,
    )

    const closeButton = screen.getByRole('button', { name: 'بستن' })
    const lastButton = screen.getByRole('button', { name: 'آخرین دکمه' })

    closeButton.focus()

    fireEvent.keyDown(closeButton, {
      key: 'Tab',
      shiftKey: true,
    })

    expect(lastButton).toHaveFocus()
  })

  it('does not render the dialog when closed', () => {
    render(
      <Sheet open={false} onClose={() => {}} title="جزئیات غذا">
        محتوای پنل
      </Sheet>,
    )

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('calls onClose when the close button is clicked', async () => {
    const user = userEvent.setup()
    const handleClose = vi.fn()

    render(
      <Sheet open onClose={handleClose} title="جزئیات غذا">
        محتوای پنل
      </Sheet>,
    )

    await user.click(screen.getByRole('button', { name: 'بستن' }))

    expect(handleClose).toHaveBeenCalledOnce()
  })

  it('calls onClose when Escape is pressed', () => {
    const handleClose = vi.fn()

    render(
      <Sheet open onClose={handleClose} title="جزئیات غذا">
        محتوای پنل
      </Sheet>,
    )

    const dialog = screen.getByRole('dialog')
    const cancelEvent = new Event('cancel', {
      bubbles: false,
      cancelable: true,
    })

    fireEvent(dialog, cancelEvent)

    expect(cancelEvent.defaultPrevented).toBe(true)
    expect(handleClose).toHaveBeenCalledOnce()
  })
})

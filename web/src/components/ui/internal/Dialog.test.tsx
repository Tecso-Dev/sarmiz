
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, it, vi } from 'vitest'
import Dialog from './Dialog'

describe('Dialog', () => {
  it('renders its title and children when open', () => {
    render(
      <Dialog open onClose={() => {}} title="عنوان آزمایشی">
        محتوای آزمایشی
      </Dialog>,
    )

    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'عنوان آزمایشی' })).toBeInTheDocument()
    expect(screen.getByText('محتوای آزمایشی')).toBeInTheDocument()
  })

  it('does not show the dialog when closed', () => {
    render(
      <Dialog open={false} onClose={() => {}} title="عنوان آزمایشی">
        محتوا
      </Dialog>,
    )

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('calls onClose when Escape is pressed', () => {
    const handleClose = vi.fn()

    render(
      <Dialog open onClose={handleClose} title="عنوان آزمایشی">
        محتوا
      </Dialog>,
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

  it('moves focus to the first element when Tab is pressed on the last element', () => {
    render(
      <Dialog open onClose={() => {}} title="عنوان آزمایشی">
        <button type="button">اولین دکمه</button>
        <button type="button">آخرین دکمه</button>
      </Dialog>,
    )

    const dialog = screen.getByRole('dialog')
    const firstButton = screen.getByRole('button', { name: 'اولین دکمه' })
    const lastButton = screen.getByRole('button', { name: 'آخرین دکمه' })

    lastButton.focus()
    fireEvent.keyDown(dialog, { key: 'Tab' })

    expect(firstButton).toHaveFocus()
  })

  it('moves focus to the last element when Shift+Tab is pressed on the first element', () => {
    render(
      <Dialog open onClose={() => {}} title="عنوان آزمایشی">
        <button type="button">اولین دکمه</button>
        <button type="button">آخرین دکمه</button>
      </Dialog>,
    )

    const dialog = screen.getByRole('dialog')
    const firstButton = screen.getByRole('button', { name: 'اولین دکمه' })
    const lastButton = screen.getByRole('button', { name: 'آخرین دکمه' })

    firstButton.focus()
    fireEvent.keyDown(dialog, { key: 'Tab', shiftKey: true })

    expect(lastButton).toHaveFocus()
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

          <Dialog open={open} onClose={() => setOpen(false)} title="عنوان آزمایشی">
            <button type="button" onClick={() => setOpen(false)}>
              بستن
            </button>
          </Dialog>
        </>
      )
    }

    render(<TestComponent />)

    const opener = screen.getByRole('button', { name: 'باز کردن' })

    await user.click(opener)
    await user.click(screen.getByRole('button', { name: 'بستن' }))

    expect(opener).toHaveFocus()
  })

  it('supports a custom className', () => {
    render(
      <Dialog open onClose={() => {}} title="عنوان آزمایشی" className="custom-class">
        محتوا
      </Dialog>,
    )

    expect(screen.getByRole('dialog')).toHaveClass('custom-class')
  })

  it('uses a unique title id for each dialog', () => {
    render(
      <>
        <Dialog open={false} onClose={() => {}} title="عنوان اول">
          محتوای اول
        </Dialog>

        <Dialog open={false} onClose={() => {}} title="عنوان دوم">
          محتوای دوم
        </Dialog>
      </>,
    )

    const titleIds = [
      document.querySelectorAll('dialog h2')[0]?.id,
      document.querySelectorAll('dialog h2')[1]?.id,
    ]

    expect(titleIds[0]).toBeTruthy()
    expect(titleIds[1]).toBeTruthy()
    expect(titleIds[0]).not.toBe(titleIds[1])
  })
})

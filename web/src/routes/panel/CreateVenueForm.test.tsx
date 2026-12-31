import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import CreateVenueForm from './CreateVenueForm'

describe('CreateVenueForm', () => {
  afterEach(() => {
    cleanup()
  })

  it('shows an error when the business name is empty', () => {
    const onCreated = vi.fn()
    render(<CreateVenueForm onCreated={onCreated} />)

    fireEvent.change(screen.getByRole('textbox'), {
      target: { value: '   ' },
    })
    fireEvent.click(screen.getByRole('button'))

    expect(screen.getByRole('alert')).toBeInTheDocument()
    expect(onCreated).not.toHaveBeenCalled()
  })

  it('passes the trimmed business name to the caller', () => {
    const onCreated = vi.fn()
    render(<CreateVenueForm onCreated={onCreated} />)

    fireEvent.change(screen.getByRole('textbox'), {
      target: { value: '  Test Cafe  ' },
    })
    fireEvent.click(screen.getByRole('button'))

    expect(onCreated).toHaveBeenCalledWith('Test Cafe')
  })
})

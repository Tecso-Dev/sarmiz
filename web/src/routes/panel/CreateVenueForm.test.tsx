import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import CreateVenueForm from './CreateVenueForm'

describe('CreateVenueForm', () => {
  afterEach(() => {
    cleanup()
  })

  it('renders the business name field and submit button', () => {
    render(<CreateVenueForm />)

    expect(screen.getByRole('textbox')).toBeInTheDocument()
    expect(screen.getByRole('button')).toBeInTheDocument()
  })

  it('shows a success message after creating a business', () => {
    render(<CreateVenueForm />)

    fireEvent.change(screen.getByRole('textbox'), {
      target: { value: 'Test Cafe' },
    })

    fireEvent.click(screen.getByRole('button'))

    expect(screen.getByRole('status')).toBeInTheDocument()
  })
})

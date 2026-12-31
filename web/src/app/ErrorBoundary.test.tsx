import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import i18n from '../i18n/config'
import { reloadPage } from '../lib/reloadPage'
import ErrorBoundary from './ErrorBoundary'

vi.mock('../lib/reloadPage', () => ({
  reloadPage: vi.fn(),
}))

function ThrowError(): never {
  throw new Error('boom')
}

describe('ErrorBoundary', () => {
  beforeEach(async () => {
    await waitFor(() => {
      expect(i18n.isInitialized).toBe(true)
    })
    await i18n.changeLanguage('en')
  })

  afterEach(async () => {
    vi.restoreAllMocks()
    await i18n.changeLanguage('fa')
  })

  it('renders the fallback and reports the error', async () => {
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})

    render(
      <ErrorBoundary>
        <ThrowError />
      </ErrorBoundary>,
    )

    expect(await screen.findByRole('alert')).toHaveTextContent('Something went wrong')
    expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument()
    expect(consoleError).toHaveBeenCalled()
  })

  it('reloads the page when retry is clicked', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const reload = vi.mocked(reloadPage)
    reload.mockClear()

    render(
      <ErrorBoundary>
        <ThrowError />
      </ErrorBoundary>,
    )

    await screen.findByRole('alert')
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))

    expect(reload).toHaveBeenCalledOnce()
  })

  it('resets the error only after resetKey changes', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const { rerender } = render(
      <ErrorBoundary resetKey="/panel/a">
        <ThrowError />
      </ErrorBoundary>,
    )

    await screen.findByRole('alert')

    rerender(
      <ErrorBoundary resetKey="/panel/a">
        <p>Recovered</p>
      </ErrorBoundary>,
    )

    expect(screen.getByRole('alert')).toBeInTheDocument()

    rerender(
      <ErrorBoundary resetKey="/panel/b">
        <p>Recovered</p>
      </ErrorBoundary>,
    )

    expect(screen.getByText('Recovered')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})

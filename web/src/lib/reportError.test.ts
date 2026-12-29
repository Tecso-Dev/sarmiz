import { afterEach, describe, expect, it, vi } from 'vitest'
import { reportError } from './reportError'

describe('reportError', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('logs the error and context in development', () => {
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})
    const error = new Error('boom')

    reportError(error, { componentStack: 'at Example' })

    expect(consoleError).toHaveBeenCalledWith(
      '[sarmiz] Unexpected error',
      { componentStack: 'at Example' },
      error,
    )
  })

  it('logs the error without context', () => {
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})
    const error = new Error('boom')

    reportError(error)

    expect(consoleError).toHaveBeenCalledWith('[sarmiz] Unexpected error', error)
  })
})

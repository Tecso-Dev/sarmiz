import { describe, expect, it } from 'vitest'
import { ApiError } from './ApiError'
import { queryClient } from './queryClient'

describe('queryClient', () => {
  const retry = queryClient.getDefaultOptions().queries?.retry

  it('does not retry 4xx ApiError', () => {
    expect(typeof retry).toBe('function')

    if (typeof retry !== 'function') {
      throw new Error('Expected retry to be a function')
    }

    const error = new ApiError(
      {
        error: {
          code: 'not_found',
          message: 'Resource not found',
        },
      },
      404,
    )

    expect(retry(0, error)).toBe(false)
  })

  it('retries 5xx ApiError up to two times', () => {
    expect(typeof retry).toBe('function')

    if (typeof retry !== 'function') {
      throw new Error('Expected retry to be a function')
    }

    const error = new ApiError(
      {
        error: {
          code: 'internal',
          message: 'Internal server error',
        },
      },
      500,
    )

    expect(retry(0, error)).toBe(true)
    expect(retry(1, error)).toBe(true)
    expect(retry(2, error)).toBe(false)
  })

  it('does not retry unusual HTTP status codes', () => {
    expect(typeof retry).toBe('function')

    if (typeof retry !== 'function') {
      throw new Error('Expected retry to be a function')
    }

    const error = new ApiError(
      {
        error: {
          code: 'unknown',
          message: 'Unexpected HTTP status',
        },
      },
      302,
    )

    expect(retry(0, error)).toBe(false)
  })
  it('retries regular errors up to two times', () => {
    expect(typeof retry).toBe('function')

    if (typeof retry !== 'function') {
      throw new Error('Expected retry to be a function')
    }

    const error = new Error('Network error')

    expect(retry(0, error)).toBe(true)
    expect(retry(1, error)).toBe(true)
    expect(retry(2, error)).toBe(false)
  })
})

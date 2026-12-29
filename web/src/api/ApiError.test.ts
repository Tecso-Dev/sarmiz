import { describe, expect, it } from 'vitest'
import { ApiError, normalizeApiErrorCode } from './ApiError'

describe('ApiError', () => {
  it('stores the error code, message, and HTTP status', () => {
    const error = new ApiError(
      {
        error: {
          code: 'not_found',
          message: 'Resource not found',
        },
      },
      404,
    )

    expect(error).toBeInstanceOf(Error)
    expect(error).toBeInstanceOf(ApiError)
    expect(error.name).toBe('ApiError')
    expect(error.code).toBe('not_found')
    expect(error.message).toBe('Resource not found')
    expect(error.status).toBe(404)
  })

  it('stores field errors, request ID, and retry delay', () => {
    const error = new ApiError(
      {
        error: {
          code: 'validation_failed',
          message: 'Validation failed',
          fields: {
            name: 'Name is required',
          },
          request_id: 'request-123',
        },
      },
      422,
      15,
    )

    expect(error.fields).toEqual({
      name: 'Name is required',
    })
    expect(error.requestId).toBe('request-123')
    expect(error.retryAfterSeconds).toBe(15)
    expect(error.status).toBe(422)
  })

  it('supports missing optional fields', () => {
    const error = new ApiError(
      {
        error: {
          code: 'internal',
          message: 'Internal server error',
        },
      },
      500,
    )

    expect(error.fields).toBeUndefined()
    expect(error.requestId).toBeUndefined()
    expect(error.retryAfterSeconds).toBeUndefined()
    expect(error.status).toBe(500)
  })

  it('normalizes codes outside the API contract', () => {
    expect(normalizeApiErrorCode('not_found')).toBe('not_found')
    expect(normalizeApiErrorCode('something_new')).toBe('unknown')
  })
})

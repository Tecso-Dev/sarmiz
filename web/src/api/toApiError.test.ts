import { describe, expect, it, vi } from 'vitest'
import en from '../i18n/en.json'
import fa from '../i18n/fa.json'
import { API_ERROR_CODES, ApiError } from './ApiError'
import { apiErrorMessageKey, fieldError, toApiError } from './toApiError'

describe('toApiError', () => {
  it('parses the standard error contract and Retry-After', async () => {
    const response = new Response(
      JSON.stringify({
        error: {
          code: 'rate_limited',
          message: 'Too many requests',
          fields: { phone: 'must be a valid mobile number', ignored: 123 },
          request_id: 'request-123',
        },
      }),
      {
        status: 429,
        headers: { 'Retry-After': '15' },
      },
    )

    const error = await toApiError(response)

    expect(error).toBeInstanceOf(ApiError)
    expect(error.code).toBe('rate_limited')
    expect(error.status).toBe(429)
    expect(error.message).toBe('Too many requests')
    expect(error.fields).toEqual({ phone: 'must be a valid mobile number' })
    expect(error.requestId).toBe('request-123')
    expect(error.retryAfterSeconds).toBe(15)
  })

  it('ignores empty or malformed fields', async () => {
    const response = new Response(
      JSON.stringify({
        error: {
          code: 'validation_failed',
          message: 'Validation failed',
          fields: { name: 123, price_rial: null },
        },
      }),
      { status: 400 },
    )

    const error = await toApiError(response)

    expect(error.fields).toBeUndefined()
  })

  it('parses Retry-After as an HTTP date', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-01-01T00:00:00Z'))

    try {
      const response = new Response(
        JSON.stringify({ error: { code: 'rate_limited', message: 'Slow down' } }),
        {
          status: 429,
          headers: { 'Retry-After': 'Thu, 01 Jan 2026 00:00:15 GMT' },
        },
      )

      const error = await toApiError(response)

      expect(error.retryAfterSeconds).toBe(15)
    } finally {
      vi.useRealTimers()
    }
  })

  it('falls back to a status code when the response is not JSON', async () => {
    const response = new Response('not-json', { status: 404, statusText: 'Not Found' })

    const error = await toApiError(response)

    expect(error.code).toBe('not_found')
    expect(error.status).toBe(404)
    expect(error.message).toBe('Not Found')
  })

  it('normalizes unknown error codes', async () => {
    const response = new Response(
      JSON.stringify({
        error: { code: 'brand_new_code', message: 'Unexpected' },
      }),
      { status: 418 },
    )

    const error = await toApiError(response)

    expect(error.code).toBe('unknown')
    expect(error.status).toBe(418)
  })

  it('returns the error for a specific form field only', async () => {
    const response = new Response(
      JSON.stringify({
        error: {
          code: 'validation_failed',
          message: 'Validation failed',
          fields: { name: 'Name is required' },
        },
      }),
      { status: 400 },
    )
    const error = await toApiError(response)

    expect(fieldError(error, 'name')).toBe('Name is required')
    expect(fieldError(error, 'phone')).toBeUndefined()
    expect(fieldError(new Error('not an ApiError'), 'name')).toBeUndefined()
  })

  it('maps every error code to a translation key in both languages', () => {
    const codes = [...API_ERROR_CODES, 'unknown'] as const

    for (const code of codes) {
      expect(apiErrorMessageKey(new ApiError({ error: { code, message: 'x' } }, 400))).toBe(
        `apiErrors.${code}`,
      )
      expect((fa.apiErrors as Record<string, string>)[code]).toBeTruthy()
      expect((en.apiErrors as Record<string, string>)[code]).toBeTruthy()
    }

    expect(apiErrorMessageKey(new Error('unexpected'))).toBe('apiErrors.unknown')
  })
})

export const API_ERROR_CODES = [
  'validation_failed',
  'unauthenticated',
  'permission_denied',
  'not_found',
  'conflict',
  'failed_precondition',
  'rate_limited',
  'not_implemented',
  'unavailable',
  'internal',
] as const

export type ApiErrorCode = (typeof API_ERROR_CODES)[number] | 'unknown'

export function normalizeApiErrorCode(code: string): ApiErrorCode {
  return (API_ERROR_CODES as readonly string[]).includes(code) ? (code as ApiErrorCode) : 'unknown'
}

export interface ApiErrorResponse {
  error: {
    code: string
    message: string
    fields?: Record<string, string>
    request_id?: string
  }
}

export class ApiError extends Error {
  readonly code: ApiErrorCode
  readonly status: number
  readonly fields?: Record<string, string>
  readonly requestId?: string
  readonly retryAfterSeconds?: number

  constructor(response: ApiErrorResponse, status: number, retryAfterSeconds?: number) {
    super(response.error.message)

    this.name = 'ApiError'
    this.code = normalizeApiErrorCode(response.error.code)
    this.status = status
    this.fields = response.error.fields
    this.requestId = response.error.request_id
    this.retryAfterSeconds = retryAfterSeconds
  }
}

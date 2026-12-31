import { ApiError } from './ApiError'
import type { ApiErrorCode, ApiErrorResponse } from './ApiError'

// Status fallbacks match the error codes in SPEC section 6.1.
const STATUS_FALLBACK_CODES: Record<number, ApiErrorCode> = {
  400: 'validation_failed',
  401: 'unauthenticated',
  403: 'permission_denied',
  404: 'not_found',
  409: 'conflict',
  422: 'failed_precondition',
  429: 'rate_limited',
  501: 'not_implemented',
  503: 'unavailable',
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function fallbackCodeForStatus(status: number): ApiErrorCode {
  return STATUS_FALLBACK_CODES[status] ?? 'internal'
}

function readErrorBody(body: unknown): ApiErrorResponse['error'] | null {
  if (!isRecord(body) || !isRecord(body.error)) {
    return null
  }

  const { code, message, fields, request_id } = body.error

  if (typeof code !== 'string') {
    return null
  }

  const stringFields = isRecord(fields)
    ? Object.fromEntries(
        Object.entries(fields).filter(
          (entry): entry is [string, string] => typeof entry[1] === 'string',
        ),
      )
    : undefined

  return {
    code,
    message: typeof message === 'string' && message.trim() ? message : 'Request failed',
    fields: stringFields && Object.keys(stringFields).length > 0 ? stringFields : undefined,
    request_id: typeof request_id === 'string' ? request_id : undefined,
  }
}

function parseRetryAfter(value: string | null): number | undefined {
  if (!value?.trim()) {
    return undefined
  }

  const seconds = Number(value)

  if (Number.isFinite(seconds) && seconds >= 0) {
    return Math.ceil(seconds)
  }

  const date = Date.parse(value)

  if (Number.isNaN(date)) {
    return undefined
  }

  return Math.max(0, Math.ceil((date - Date.now()) / 1000))
}

export async function toApiError(response: Response): Promise<ApiError> {
  const body: unknown = await response.json().catch(() => null)
  const parsed = readErrorBody(body)
  const error: ApiErrorResponse['error'] = parsed ?? {
    code: fallbackCodeForStatus(response.status),
    message: response.statusText || 'Request failed',
  }

  return new ApiError(
    { error },
    response.status,
    parseRetryAfter(response.headers.get('Retry-After')),
  )
}

export function apiErrorMessageKey(error: unknown): `apiErrors.${ApiErrorCode}` {
  return `apiErrors.${error instanceof ApiError ? error.code : 'unknown'}`
}

export function fieldError(error: unknown, field: string): string | undefined {
  return error instanceof ApiError ? error.fields?.[field] : undefined
}

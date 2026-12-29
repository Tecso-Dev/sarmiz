import { ApiError } from '../../api/ApiError'

export function getServerFieldErrors(error: unknown): Record<string, string> {
  if (error instanceof ApiError && error.code === 'validation_failed' && error.fields) {
    return error.fields
  }

  return {}
}

export function pickFieldError(
  fields: Record<string, string>,
  keys: readonly string[],
): string | undefined {
  for (const key of keys) {
    if (fields[key]) {
      return fields[key]
    }
  }

  return undefined
}

export function apiErrorTranslationKey(error: unknown): string {
  if (error instanceof ApiError) {
    return `apiErrors.${error.code}`
  }

  return 'apiErrors.unknown'
}

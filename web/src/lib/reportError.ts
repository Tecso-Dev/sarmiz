export type ErrorContext = Record<string, string | number | boolean | undefined>

/**
 * Reports unexpected client errors.
 *
 * GlitchTip/Sentry integration is wired in W2-PA-3. Until then, only local
 * development logs the error. Never pass tokens, OTP codes, phone numbers,
 * order tokens, or URLs containing qr_token in the context.
 */
export function reportError(error: unknown, context?: ErrorContext): void {
  if (!import.meta.env.DEV) {
    return
  }

  if (context) {
    console.error('[sarmiz] Unexpected error', context, error)
  } else {
    console.error('[sarmiz] Unexpected error', error)
  }
}

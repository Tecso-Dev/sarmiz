import { toLatinDigits } from '../lib/digits'

export { toLatinDigits }

export function normalizeIranianMobile(value: string): string | null {
  const digits = toLatinDigits(value).replace(/[\s-]/g, '')

  if (/^09\d{9}$/.test(digits)) {
    return `+98${digits.slice(1)}`
  }

  if (/^\+989\d{9}$/.test(digits)) {
    return digits
  }

  if (/^989\d{9}$/.test(digits)) {
    return `+${digits}`
  }

  return null
}

export function normalizeOtpCode(value: string): string {
  return toLatinDigits(value).replace(/\s/g, '')
}

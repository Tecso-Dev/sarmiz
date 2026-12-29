import { describe, expect, it } from 'vitest'
import { normalizeIranianMobile, normalizeOtpCode, toLatinDigits } from './phone'

describe('normalizeIranianMobile', () => {
  it.each([
    ['09123456789', '+989123456789'],
    ['۰۹۱۲۳۴۵۶۷۸۹', '+989123456789'],
    ['٠٩١٢٣٤٥٦٧٨٩', '+989123456789'],
    ['+989123456789', '+989123456789'],
    ['+98 912 345 6789', '+989123456789'],
    ['989123456789', '+989123456789'],
  ])('normalizes %s to %s', (input, expected) => {
    expect(normalizeIranianMobile(input)).toBe(expected)
  })

  it.each(['', '123', '0912345678', '091234567890', 'abc'])(
    'rejects the invalid mobile number %s',
    (input) => {
      expect(normalizeIranianMobile(input)).toBeNull()
    },
  )
})

describe('normalizeOtpCode', () => {
  it('converts Persian and Arabic digits and removes spaces', () => {
    expect(normalizeOtpCode('۱۲ ۳۴۵٦')).toBe('123456')
  })
})

describe('toLatinDigits', () => {
  it('keeps Latin digits unchanged', () => {
    expect(toLatinDigits('0123456789')).toBe('0123456789')
  })
})

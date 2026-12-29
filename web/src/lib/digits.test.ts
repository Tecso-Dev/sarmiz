import { describe, expect, it } from 'vitest'
import { toLatinDigits } from './digits'

describe('toLatinDigits', () => {
  it.each([
    ['۰۱۲۳۴۵۶۷۸۹', '0123456789'],
    ['٠١٢٣٤٥٦٧٨٩', '0123456789'],
    ['۱۲ ۳۴۵٦', '12 3456'],
    ['0123456789', '0123456789'],
    ['abc-۱۲', 'abc-12'],
  ])('converts %s to %s', (input, expected) => {
    expect(toLatinDigits(input)).toBe(expected)
  })
})

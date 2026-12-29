import { describe, expect, it } from 'vitest'
import { formatToman, parseTomanInput, tomanToRial } from './money'

describe('parseTomanInput', () => {
  it.each([
    ['280000', 280000],
    ['۲۸۰٬۰۰۰', 280000],
    ['٢٨٠،٠٠٠', 280000],
    ['1,200,000', 1200000],
    ['0', 0],
  ])('parses %s as %i Toman', (input, expected) => {
    expect(parseTomanInput(input)).toBe(expected)
  })

  it.each(['', ' ', '-10', '12.5', 'abc', '99999999999999999999'])(
    'rejects invalid input %s',
    (input) => {
      expect(parseTomanInput(input)).toBeNull()
    },
  )
})

describe('tomanToRial', () => {
  it.each([
    [0, 0],
    [1, 10],
    [280000, 2800000],
    [120000, 1200000],
  ])('converts %i Toman to %i Rial', (toman, rial) => {
    expect(tomanToRial(toman)).toBe(rial)
  })

  it.each([-1, 1.5, Number.MAX_SAFE_INTEGER])('rejects invalid Toman value %s', (toman) => {
    expect(() => tomanToRial(toman)).toThrow(RangeError)
  })
})

describe('formatToman', () => {
  it('formats Rial as Toman with the English locale', () => {
    expect(formatToman(2800000, 'en', 'Toman')).toBe('280,000 Toman')
  })

  it('formats Rial as Toman with Persian digits and unit', () => {
    const formatted = formatToman(2800000, 'fa', 'تومان')

    expect(formatted).toContain('تومان')
    expect(formatted).toMatch(/[۰-۹]/)
  })
})

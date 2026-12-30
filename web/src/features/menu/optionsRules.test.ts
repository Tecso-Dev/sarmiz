import { describe, expect, it } from 'vitest'
import {
  describeSelectionRule,
  formatRuleCount,
  parseSelectionLimit,
  validateOptionGroupLimits,
} from './optionsRules'

describe('parseSelectionLimit', () => {
  it.each([
    ['0', 0],
    ['3', 3],
    ['۳', 3],
    [' 12 ', 12],
  ])('parses %s as %i', (input, expected) => {
    expect(parseSelectionLimit(input)).toBe(expected)
  })

  it.each(['', ' ', '-1', '1.5', 'abc', '1,000', '99999999999999999999'])(
    'rejects invalid input %s',
    (input) => {
      expect(parseSelectionLimit(input)).toBeNull()
    },
  )
})

describe('validateOptionGroupLimits', () => {
  it.each([
    [
      { minSelect: '0', maxSelect: '1' },
      { minSelect: 0, maxSelect: 1 },
    ],
    [
      { minSelect: '1', maxSelect: '1' },
      { minSelect: 1, maxSelect: 1 },
    ],
    [
      { minSelect: '1', maxSelect: '3' },
      { minSelect: 1, maxSelect: 3 },
    ],
    [
      { minSelect: '۱', maxSelect: '۳' },
      { minSelect: 1, maxSelect: 3 },
    ],
  ])('accepts valid limits %o', (input, expected) => {
    expect(validateOptionGroupLimits(input)).toEqual({ ok: true, value: expected })
  })

  it('rejects when min_select is greater than max_select', () => {
    expect(validateOptionGroupLimits({ minSelect: '3', maxSelect: '2' })).toEqual({
      ok: false,
      errors: { minSelect: 'minGreaterThanMax' },
    })
  })

  it('rejects max_select less than 1', () => {
    expect(validateOptionGroupLimits({ minSelect: '0', maxSelect: '0' })).toEqual({
      ok: false,
      errors: { maxSelect: 'maxTooSmall' },
    })
  })

  it('rejects empty or non-integer limits', () => {
    expect(validateOptionGroupLimits({ minSelect: '-1', maxSelect: '2' })).toEqual({
      ok: false,
      errors: { minSelect: 'minInvalid' },
    })
    expect(validateOptionGroupLimits({ minSelect: '1', maxSelect: '1.5' })).toEqual({
      ok: false,
      errors: { maxSelect: 'maxInvalid' },
    })
    expect(validateOptionGroupLimits({ minSelect: '', maxSelect: '' })).toEqual({
      ok: false,
      errors: { minSelect: 'minInvalid', maxSelect: 'maxInvalid' },
    })
  })
})

describe('describeSelectionRule', () => {
  it('describes choosing exactly one option', () => {
    expect(describeSelectionRule(1, 1, 'fa')).toEqual({ kind: 'exactlyOne' })
    expect(describeSelectionRule(1, 1, 'en')).toEqual({ kind: 'exactlyOne' })
  })

  it('describes choosing an optional single option', () => {
    expect(describeSelectionRule(0, 1, 'en')).toEqual({ kind: 'upToOne' })
  })

  it('describes an optional multi-select group with localized digits', () => {
    expect(describeSelectionRule(0, 3, 'fa')).toEqual({ kind: 'upTo', count: '۳' })
    expect(describeSelectionRule(0, 3, 'en')).toEqual({ kind: 'upTo', count: '3' })
  })

  it('describes fixed and ranged multi-select groups', () => {
    expect(describeSelectionRule(2, 2, 'fa')).toEqual({ kind: 'exactlyCount', count: '۲' })
    expect(describeSelectionRule(1, 3, 'fa')).toEqual({
      kind: 'between',
      min: '۱',
      max: '۳',
    })
    expect(describeSelectionRule(2, 4, 'en')).toEqual({
      kind: 'between',
      min: '2',
      max: '4',
    })
  })

  it.each([
    [2, 1],
    [0, 0],
    [-1, 2],
    [1.5, 2],
  ])('returns null for invalid limits %i and %i', (minSelect, maxSelect) => {
    expect(describeSelectionRule(minSelect, maxSelect, 'en')).toBeNull()
  })

  it('formats counts with Intl.NumberFormat', () => {
    expect(formatRuleCount(3, 'en')).toBe('3')
    expect(formatRuleCount(3, 'fa')).toMatch(/[۰-۹]/)
  })
})

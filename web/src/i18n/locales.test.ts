import { describe, expect, it } from 'vitest'
import {
  CONTENT_LOCALES,
  editorLocales,
  isContentLocale,
  localeDirection,
  resolveLocalizedText,
} from './locales'

describe('content locales', () => {
  it('supports the five content locales', () => {
    expect(CONTENT_LOCALES).toEqual(['fa', 'en', 'ar', 'ckb', 'azb'])
  })

  it.each([
    ['fa', 'rtl'],
    ['en', 'ltr'],
    ['ar', 'rtl'],
    ['ckb', 'rtl'],
    ['azb', 'rtl'],
  ] as const)('sets direction %s to %s', (locale, direction) => {
    expect(localeDirection(locale)).toBe(direction)
  })

  it('recognizes only content locales', () => {
    expect(isContentLocale('fa')).toBe(true)
    expect(isContentLocale('de')).toBe(false)
  })
})

describe('editorLocales', () => {
  it('always includes Persian first and follows the canonical locale order', () => {
    expect(editorLocales(['azb', 'en'])).toEqual(['fa', 'en', 'azb'])
    expect(editorLocales([])).toEqual(['fa'])
  })
})

describe('resolveLocalizedText', () => {
  it('uses the preferred locale before falling back to Persian', () => {
    expect(resolveLocalizedText({ fa: 'قهوه', en: 'Coffee' }, 'en')).toBe('Coffee')
    expect(resolveLocalizedText({ fa: 'قهوه' }, 'en')).toBe('قهوه')
    expect(resolveLocalizedText({ en: 'Coffee' }, 'ar')).toBe('Coffee')
    expect(resolveLocalizedText({}, 'fa')).toBe('')
  })
})

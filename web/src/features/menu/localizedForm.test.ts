import { describe, expect, it } from 'vitest'
import { compactLocalizedText, createLocaleValues } from './localizedForm'

describe('localized form helpers', () => {
  it('creates empty values for all content locales and keeps initial text', () => {
    expect(createLocaleValues({ fa: 'قهوه', en: 'Coffee' })).toEqual({
      fa: 'قهوه',
      en: 'Coffee',
      ar: '',
      ckb: '',
      azb: '',
    })
  })

  it('trims values and drops empty locales', () => {
    const values = createLocaleValues({ fa: '  قهوه  ', en: '   ' })

    expect(compactLocalizedText(values, ['fa', 'en'])).toEqual({ fa: 'قهوه' })
  })
})

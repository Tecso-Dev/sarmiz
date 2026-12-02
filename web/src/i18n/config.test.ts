import { waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import i18n from './config'
import fa from './fa.json'
import en from './en.json'

describe('i18n configuration', () => {
  it('has matching translation keys in Persian and English', () => {
    expect(Object.keys(fa).sort()).toEqual(Object.keys(en).sort())
  })

  it('updates the document language and direction', async () => {
    await waitFor(() => {
      expect(i18n.isInitialized).toBe(true)
    })

    // Initial language: Persian
    expect(document.documentElement.lang).toBe('fa')
    expect(document.documentElement.dir).toBe('rtl')

    // Switch to English
    await i18n.changeLanguage('en')

    expect(document.documentElement.lang).toBe('en')
    expect(document.documentElement.dir).toBe('ltr')

    // Switch back to Persian
    await i18n.changeLanguage('fa')

    expect(document.documentElement.lang).toBe('fa')
    expect(document.documentElement.dir).toBe('rtl')
  })
})

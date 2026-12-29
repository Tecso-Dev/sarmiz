import { CONTENT_LOCALES, type ContentLocale } from '../../i18n/locales'
import type { LocalizedText } from './types'

export function createLocaleValues(initial?: LocalizedText): Record<ContentLocale, string> {
  const entries = CONTENT_LOCALES.map((locale) => [locale, initial?.[locale] ?? ''] as const)

  return Object.fromEntries(entries) as Record<ContentLocale, string>
}

export function compactLocalizedText(
  values: Record<ContentLocale, string>,
  locales: readonly ContentLocale[],
): LocalizedText {
  const result: LocalizedText = {}

  for (const locale of locales) {
    const value = values[locale].trim()
    if (value) {
      result[locale] = value
    }
  }

  return result
}

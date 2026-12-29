export const CONTENT_LOCALES = ['fa', 'en', 'ar', 'ckb', 'azb'] as const

export type ContentLocale = (typeof CONTENT_LOCALES)[number]

const RTL_LOCALES: ReadonlySet<ContentLocale> = new Set(['fa', 'ar', 'ckb', 'azb'])

export function isContentLocale(value: string): value is ContentLocale {
  return (CONTENT_LOCALES as readonly string[]).includes(value)
}

export function localeDirection(locale: ContentLocale): 'rtl' | 'ltr' {
  return RTL_LOCALES.has(locale) ? 'rtl' : 'ltr'
}

export function editorLocales(enabledLocales: readonly ContentLocale[]): ContentLocale[] {
  const enabled = new Set(enabledLocales)

  return CONTENT_LOCALES.filter((locale) => locale === 'fa' || enabled.has(locale))
}

export function resolveLocalizedText(
  text: Partial<Record<ContentLocale, string>>,
  preferredLocale: string,
): string {
  const preferred = isContentLocale(preferredLocale) ? text[preferredLocale] : undefined

  return (
    preferred?.trim() ||
    text.fa?.trim() ||
    text.en?.trim() ||
    Object.values(text)
      .map((value) => value?.trim())
      .find(Boolean) ||
    ''
  )
}

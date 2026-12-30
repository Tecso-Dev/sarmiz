import { toLatinDigits } from '../../lib/digits'

const INTEGER_PATTERN = /^\d+$/

export function parseSelectionLimit(value: string): number | null {
  const normalized = toLatinDigits(value).trim()

  if (!INTEGER_PATTERN.test(normalized)) {
    return null
  }

  const parsed = Number(normalized)

  if (!Number.isSafeInteger(parsed)) {
    return null
  }

  return parsed
}

export type OptionGroupLimitField = 'minSelect' | 'maxSelect'

export type OptionGroupLimitErrorCode =
  'minInvalid' | 'maxInvalid' | 'maxTooSmall' | 'minGreaterThanMax'

export type OptionGroupLimitErrors = Partial<
  Record<OptionGroupLimitField, OptionGroupLimitErrorCode>
>

export type OptionGroupLimitValidation =
  | { ok: true; value: { minSelect: number; maxSelect: number } }
  | { ok: false; errors: OptionGroupLimitErrors }

export function validateOptionGroupLimits(input: {
  minSelect: string
  maxSelect: string
}): OptionGroupLimitValidation {
  const minSelect = parseSelectionLimit(input.minSelect)
  const maxSelect = parseSelectionLimit(input.maxSelect)
  const errors: OptionGroupLimitErrors = {}

  if (minSelect === null) {
    errors.minSelect = 'minInvalid'
  }

  if (maxSelect === null) {
    errors.maxSelect = 'maxInvalid'
  } else if (maxSelect < 1) {
    errors.maxSelect = 'maxTooSmall'
  }

  if (minSelect !== null && maxSelect !== null && maxSelect >= 1 && minSelect > maxSelect) {
    errors.minSelect = 'minGreaterThanMax'
  }

  if (Object.keys(errors).length > 0 || minSelect === null || maxSelect === null) {
    return { ok: false, errors }
  }

  return { ok: true, value: { minSelect, maxSelect } }
}

export type SelectionRuleDescriptor =
  | { kind: 'exactlyOne' }
  | { kind: 'exactlyCount'; count: string }
  | { kind: 'upToOne' }
  | { kind: 'upTo'; count: string }
  | { kind: 'between'; min: string; max: string }

export function formatRuleCount(value: number, locale: string): string {
  const intlLocale = locale === 'fa' ? 'fa-IR' : locale

  return new Intl.NumberFormat(intlLocale, { maximumFractionDigits: 0 }).format(value)
}

export function describeSelectionRule(
  minSelect: number,
  maxSelect: number,
  locale: string,
): SelectionRuleDescriptor | null {
  if (
    !Number.isInteger(minSelect) ||
    !Number.isInteger(maxSelect) ||
    minSelect < 0 ||
    maxSelect < 1 ||
    minSelect > maxSelect
  ) {
    return null
  }

  if (minSelect === maxSelect) {
    return minSelect === 1
      ? { kind: 'exactlyOne' }
      : { kind: 'exactlyCount', count: formatRuleCount(maxSelect, locale) }
  }

  if (minSelect === 0) {
    return maxSelect === 1
      ? { kind: 'upToOne' }
      : { kind: 'upTo', count: formatRuleCount(maxSelect, locale) }
  }

  return {
    kind: 'between',
    min: formatRuleCount(minSelect, locale),
    max: formatRuleCount(maxSelect, locale),
  }
}

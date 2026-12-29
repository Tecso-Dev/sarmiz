import { toLatinDigits } from './digits'

const MAX_TOMAN = Math.floor(Number.MAX_SAFE_INTEGER / 10)
const GROUP_SEPARATORS = /[,\u060c\u066c\s]/g

export function parseTomanInput(value: string): number | null {
  const normalized = toLatinDigits(value).replace(GROUP_SEPARATORS, '')

  if (!/^\d+$/.test(normalized)) {
    return null
  }

  const toman = Number(normalized)

  if (!Number.isSafeInteger(toman) || toman > MAX_TOMAN) {
    return null
  }

  return toman
}

export function tomanToRial(toman: number): number {
  if (!Number.isSafeInteger(toman) || toman < 0 || toman > MAX_TOMAN) {
    throw new RangeError('Toman must be a non-negative safe integer that fits in Rial')
  }

  return toman * 10
}

export function formatToman(rial: number, locale: string, unit: string): string {
  const toman = rial / 10
  const formatter = new Intl.NumberFormat(locale === 'fa' ? 'fa-IR' : locale, {
    maximumFractionDigits: 0,
  })

  return `${formatter.format(toman)} ${unit}`
}

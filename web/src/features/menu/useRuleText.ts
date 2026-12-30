import { useTranslation } from 'react-i18next'
import type { SelectionRuleDescriptor } from './optionsRules'

export function useRuleText() {
  const { t } = useTranslation()

  return (descriptor: SelectionRuleDescriptor | null): string => {
    if (!descriptor) {
      return ''
    }

    switch (descriptor.kind) {
      case 'exactlyOne':
        return t('optionEditor.rules.exactlyOne')
      case 'exactlyCount':
        return t('optionEditor.rules.exactlyCount', { count: descriptor.count })
      case 'upToOne':
        return t('optionEditor.rules.upToOne')
      case 'upTo':
        return t('optionEditor.rules.upTo', { count: descriptor.count })
      case 'between':
        return t('optionEditor.rules.between', {
          min: descriptor.min,
          max: descriptor.max,
        })
    }
  }
}

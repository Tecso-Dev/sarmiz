import { useTranslation } from 'react-i18next'
import OptionPriceLabel from '../../../features/menu/OptionPriceLabel'
import { describeSelectionRule } from '../../../features/menu/optionsRules'
import { useRuleText } from '../../../features/menu/useRuleText'
import type { MenuItem, OptionGroup } from '../../../features/menu/types'
import { resolveLocalizedText } from '../../../i18n/locales'
import { formatToman } from '../../../lib/money'

type OptionGroupPreviewProps = {
  item: MenuItem
  group?: OptionGroup
}

function OptionGroupPreview({ item, group }: OptionGroupPreviewProps) {
  const { t, i18n } = useTranslation()
  const ruleText = useRuleText()

  if (!group) {
    return (
      <aside
        aria-labelledby="option-preview-heading"
        className="flex flex-col gap-2 rounded-xl border border-dashed border-grey-300 bg-surface p-4"
      >
        <h2 id="option-preview-heading" className="font-sans text-lg font-bold text-heading">
          {t('optionEditor.previewTitle')}
        </h2>
        <p className="font-sans text-sm text-grey-600">{t('optionEditor.previewEmpty')}</p>
      </aside>
    )
  }

  const itemName = resolveLocalizedText(item.name, i18n.language)
  const groupName = resolveLocalizedText(group.name, i18n.language)
  const sortedOptions = [...group.options].sort((a, b) => a.sortOrder - b.sortOrder)
  const rule = describeSelectionRule(group.minSelect, group.maxSelect, i18n.language)
  const singleChoice = group.maxSelect === 1

  return (
    <aside aria-labelledby="option-preview-heading" className="flex flex-col gap-3">
      <div className="flex flex-col gap-1">
        <h2 id="option-preview-heading" className="font-sans text-lg font-bold text-heading">
          {t('optionEditor.previewTitle')}
        </h2>
        <p className="font-sans text-xs text-grey-600">{t('optionEditor.previewHint')}</p>
      </div>

      <div className="rounded-2xl border border-border bg-surface p-4 shadow-sm">
        <p dir="auto" className="font-sans text-lg font-bold text-heading">
          {itemName}
        </p>
        <p className="mt-1 font-sans text-sm text-text">
          {t('optionEditor.previewBasePrice', {
            price: formatToman(item.priceRial, i18n.language, t('common.toman')),
          })}
        </p>

        <hr className="my-3 border-border" />

        <div className="flex flex-col gap-2">
          <p dir="auto" className="font-sans text-sm font-bold text-text">
            {groupName}
            {group.minSelect > 0 && <span aria-hidden="true"> *</span>}
          </p>
          <p className="font-sans text-xs text-grey-600">{ruleText(rule)}</p>

          {sortedOptions.length === 0 ? (
            <p className="font-sans text-xs text-grey-600">{t('optionEditor.emptyOptions')}</p>
          ) : (
            <ul className="flex flex-col gap-1.5">
              {sortedOptions.map((option) => {
                const optionName = resolveLocalizedText(option.name, i18n.language)

                return (
                  <li
                    key={option.id}
                    className={`flex items-center justify-between gap-2 rounded-lg border border-border px-2 py-2 ${
                      option.isAvailable ? 'bg-surface' : 'bg-grey-100 opacity-70'
                    }`}
                  >
                    <span className="flex items-center gap-2">
                      <span
                        aria-hidden="true"
                        className={`inline-block h-4 w-4 border border-grey-500 bg-surface ${
                          singleChoice ? 'rounded-full' : 'rounded'
                        }`}
                      />
                      <span dir="auto" className="font-sans text-sm text-text">
                        {optionName}
                      </span>
                    </span>

                    <span className="flex flex-wrap items-center justify-end gap-1 font-sans text-xs text-grey-600">
                      {!option.isAvailable && (
                        <span className="rounded-full bg-grey-200 px-2 py-0.5 font-bold text-grey-700">
                          {t('menuEditor.unavailable')}
                        </span>
                      )}
                      <OptionPriceLabel priceDeltaRial={option.priceDeltaRial} />
                    </span>
                  </li>
                )
              })}
            </ul>
          )}
        </div>
      </div>
    </aside>
  )
}

export default OptionGroupPreview

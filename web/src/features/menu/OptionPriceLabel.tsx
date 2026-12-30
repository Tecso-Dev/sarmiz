import { useTranslation } from 'react-i18next'
import { formatToman } from '../../lib/money'

type OptionPriceLabelProps = {
  priceDeltaRial: number
}

function OptionPriceLabel({ priceDeltaRial }: OptionPriceLabelProps) {
  const { t, i18n } = useTranslation()

  if (priceDeltaRial === 0) {
    return <>{t('optionEditor.noExtraCost')}</>
  }

  return (
    <>
      {t('optionEditor.extraPrice', {
        price: formatToman(priceDeltaRial, i18n.language, t('common.toman')),
      })}
    </>
  )
}

export default OptionPriceLabel

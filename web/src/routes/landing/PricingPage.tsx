import { useTranslation } from 'react-i18next'

function PricingPage() {
  const { t } = useTranslation()

  return <main>{t('pricingTitle')}</main>
}

export default PricingPage

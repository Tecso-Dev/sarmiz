import { useTranslation } from 'react-i18next'

function OrderPage() {
  const { t } = useTranslation()

  return <main>{t('orderTitle')}</main>
}

export default OrderPage

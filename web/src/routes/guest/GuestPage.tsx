import { useTranslation } from 'react-i18next'

function GuestPage() {
  const { t } = useTranslation()

  return <main>{t('guestTitle')}</main>
}

export default GuestPage

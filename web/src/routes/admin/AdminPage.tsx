import { useTranslation } from 'react-i18next'

function AdminPage() {
  const { t } = useTranslation()

  return <main>{t('adminTitle')}</main>
}

export default AdminPage

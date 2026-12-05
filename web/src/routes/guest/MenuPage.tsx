import { useTranslation } from 'react-i18next'

function MenuPage() {
  const { t } = useTranslation()

  return <main>{t('menuTitle')}</main>
}

export default MenuPage

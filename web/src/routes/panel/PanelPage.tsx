import { useTranslation } from 'react-i18next'

function PanelPage() {
  const { t } = useTranslation()

  return <main>{t('panelTitle')}</main>
}

export default PanelPage

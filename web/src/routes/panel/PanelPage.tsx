import { useTranslation } from 'react-i18next'
import CreateVenueForm from './CreateVenueForm'

function PanelPage() {
  const { t } = useTranslation()

  return (
    <main>
      <h1>{t('createVenue.title')}</h1>
      <CreateVenueForm />
    </main>
  )
}

export default PanelPage

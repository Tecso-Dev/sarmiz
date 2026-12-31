import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../components/ui/Button'
import { useAuth } from '../../auth/useAuth'
import CreateVenueForm from './CreateVenueForm'

function PanelPage() {
  const { t } = useTranslation()
  const { logout } = useAuth()
  const [venueName, setVenueName] = useState<string | null>(null)

  return (
    <main className="mx-auto max-w-md p-4">
      <div className="flex items-start justify-between gap-4">
        <h1 className="text-2xl font-bold">
          {venueName ? t('panel.venueTitle', { name: venueName }) : t('createVenue.title')}
        </h1>

        <Button variant="secondary" size="sm" onClick={logout}>
          {t('auth.logout')}
        </Button>
      </div>

      {venueName ? (
        <p className="mt-4" role="status">
          {t('createVenue.success')}
        </p>
      ) : (
        <div className="mt-6">
          <CreateVenueForm onCreated={setVenueName} />
        </div>
      )}
    </main>
  )
}

export default PanelPage

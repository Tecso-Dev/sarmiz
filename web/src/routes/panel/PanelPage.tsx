import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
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
        <div className="mt-4 flex flex-col gap-3">
          <p role="status">{t('createVenue.success')}</p>
          <Link
            to="/panel/menu"
            className="inline-flex min-h-11 items-center justify-center self-start rounded-lg bg-saffron px-4 py-2 font-sans font-bold text-espresso transition-colors hover:bg-saffron/90 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
          >
            {t('panel.openMenuEditor')}
          </Link>
        </div>
      ) : (
        <div className="mt-6">
          <CreateVenueForm onCreated={setVenueName} />
        </div>
      )}
    </main>
  )
}

export default PanelPage

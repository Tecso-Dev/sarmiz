
import { useTranslation } from 'react-i18next'
import LanguageSwitcher from '../../app/LanguageSwitcher'

function HomePage() {
  const { t } = useTranslation()

  return (
    <main>
      <LanguageSwitcher />
      <h1>{t('welcome')}</h1>
      <p>{t('menu')}</p>
    </main>
  )
}

export default HomePage

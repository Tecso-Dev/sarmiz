
import { useTranslation } from 'react-i18next'

function LanguageSwitcher() {
  const { i18n } = useTranslation()

  const isPersian = i18n.language === 'fa'

  function toggleLanguage() {
    void i18n.changeLanguage(isPersian ? 'en' : 'fa')
  }

  return (
    <button type="button" onClick={toggleLanguage}>
      {isPersian ? 'English' : 'فارسی'}
    </button>
  )
}

export default LanguageSwitcher
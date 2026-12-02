import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import fa from './fa.json'
import en from './en.json'
const resources = {
  fa: {
    translation: fa,
  },
  en: {
    translation: en,
  },
}

function updateDocumentLanguage(language: string) {
  document.documentElement.lang = language
  document.documentElement.dir = i18n.dir(language)
}

i18n
  .use(initReactI18next)
  .init({
    resources,
    lng: 'fa',
    fallbackLng: 'fa',
    interpolation: {
      escapeValue: false,
    },
  })
  .then(() => {
    updateDocumentLanguage(i18n.language)
  })

i18n.on('languageChanged', (language) => {
  updateDocumentLanguage(language)
})

export default i18n

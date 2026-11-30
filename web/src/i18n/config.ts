import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'

const resources = {
  fa: {
    translation: {
      welcome: 'به سرمیز خوش آمدید',
      menu: 'منوی رستوران',
      order: 'ثبت سفارش',
      trackOrder: 'پیگیری سفارش',

      adminTitle: 'پنل مدیریت سرمیز',
      guestTitle: 'منوی مشتری سرمیز',
      menuTitle: 'منوی رستوران',
      orderTitle: 'پیگیری سفارش',
      pricingTitle: 'قیمت‌های سرمیز',
      panelTitle: 'پنل رستوران سرمیز',
    },
  },
  en: {
    translation: {
      welcome: 'Welcome to Sarmiz',
      menu: 'Restaurant Menu',
      order: 'Place Order',
      trackOrder: 'Track Order',

      adminTitle: 'Sarmiz Admin Panel',
      guestTitle: 'Sarmiz Guest Menu',
      menuTitle: 'Restaurant Menu',
      orderTitle: 'Order Tracking',
      pricingTitle: 'Sarmiz Pricing',
      panelTitle: 'Restaurant Panel',
    },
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

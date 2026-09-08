import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'

void i18n.use(initReactI18next).init({
  lng: 'es',
  fallbackLng: 'en',
  resources: {
    es: {
      translation: { appName: 'Comledge', scaffold: 'Base del proyecto' },
    },
    en: {
      translation: { appName: 'Comledge', scaffold: 'Project scaffold' },
    },
  },
})

export { i18n }

import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import { z } from 'zod'
import { en as zodEn, es as zodEs } from 'zod/locales'
import authEn from '@/i18n/messages/en/auth.json'
import commonEn from '@/i18n/messages/en/common.json'
import authEs from '@/i18n/messages/es/auth.json'
import commonEs from '@/i18n/messages/es/common.json'
import { Namespace } from '@/i18n/namespace'

const STORAGE_KEY = 'comledge.web.language'

export function getAppLanguage() {
  return i18n.resolvedLanguage ?? i18n.language ?? 'es'
}

function applyZodLocale(language: string) {
  z.config(language.startsWith('es') ? zodEs() : zodEn())
}

void i18n.use(initReactI18next).init({
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
  lng: window.localStorage.getItem(STORAGE_KEY) ?? 'es',
  resources: {
    en: { [Namespace.Auth]: authEn, [Namespace.Common]: commonEn },
    es: { [Namespace.Auth]: authEs, [Namespace.Common]: commonEs },
  },
})

export async function setAppLanguage(language: string) {
  window.localStorage.setItem(STORAGE_KEY, language)
  document.documentElement.lang = language
  applyZodLocale(language)
  await i18n.changeLanguage(language)
}

applyZodLocale(getAppLanguage())
document.documentElement.lang = getAppLanguage()

export { i18n }

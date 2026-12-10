import {createI18n} from 'vue-i18n'
import en from './locales/en.json'
import tr from './locales/tr.json'

// One file per language in locales/; English is the default and fills in missing texts
export const i18n = createI18n({legacy: false, locale: 'en', fallbackLocale: 'en', messages: {en, tr}})

type Locale = typeof i18n.global.locale.value

// The saved language: "" means English
export function setLanguage(lang: string) {
  i18n.global.locale.value = (lang || 'en') as Locale
  document.documentElement.lang = i18n.global.locale.value
}

// Go rejects with JSON text, e.g. {"code":"steamUnexpectedStatus","params":{"status":503}}; anything else is unknown
export function errorText(e: unknown) {
  const {t, te} = i18n.global
  try {
    const {code, params} = JSON.parse(e instanceof Error ? e.message : String(e))
    if (te(`errors.${code}`, 'en')) return t(`errors.${code}`, params ?? {})
  } catch {
    // not JSON
  }
  return t('errors.unknown')
}

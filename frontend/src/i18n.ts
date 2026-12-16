import {createI18n} from 'vue-i18n'
import en from './locales/en.json'
import tr from './locales/tr.json'
import de from './locales/de.json'
import fr from './locales/fr.json'
import es from './locales/es.json'
import ru from './locales/ru.json'
import it from './locales/it.json'
import uk from './locales/uk.json'

// Russian and Ukrainian have four forms: zero | ends in 1 (not 11) | ends in 2-4 (not 12-14) | the rest
const slavicPlural = (n: number) => {
  if (n === 0) return 0
  const teen = n % 100 > 10 && n % 100 < 20
  if (!teen && n % 10 === 1) return 1
  return !teen && n % 10 >= 2 && n % 10 <= 4 ? 2 : 3
}

// One file per language in locales/; English is the default and fills in missing texts
export const i18n = createI18n({legacy: false, locale: 'en', fallbackLocale: 'en', messages: {en, tr, de, fr, es, ru, it, uk}, pluralRules: {ru: slavicPlural, uk: slavicPlural}})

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

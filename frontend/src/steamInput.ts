// Input rules for the API key and profile fields; the same checks run again in Go (steam.go)
import {i18n} from './i18n'

const {t} = i18n.global

const STEAMID_PREFIX = '7656119'

// cleanKey drops everything that can't be in an API key and stops at 32 characters
export const cleanKey = (v: string) => v.replace(/[^0-9A-Fa-f]/g, '').slice(0, 32)

export const isKey = (v: string) => /^[0-9A-Fa-f]{32}$/.test(v)

const isSteamID = (v: string) => /^7656119\d{10}$/.test(v)

// profileProblem explains why the input isn't a SteamID64 or profile link, or returns '' if it is
export function profileProblem(input: string): string {
  const v = input.trim()
  if (/^\d+$/.test(v)) {
    if (!v.startsWith(STEAMID_PREFIX.slice(0, v.length)) || v.length > 17) {
      return t('steamInput.idPrefix', {prefix: STEAMID_PREFIX})
    }
    return v.length < 17 ? t('steamInput.idLength') : ''
  }
  const m = v.match(/^(?:https?:\/\/)?(?:www\.)?steamcommunity\.com\/(id|profiles)\/([^/?#]+)\/?(?:[?#].*)?$/)
  if (!m) {
    return t('steamInput.format')
  }
  if (m[1] === 'profiles' && !isSteamID(m[2])) {
    return t('errors.profileLinkBadId')
  }
  if (m[1] === 'id' && !/^[A-Za-z0-9_-]{2,32}$/.test(m[2])) {
    return t('errors.profileLinkInvalid')
  }
  return ''
}

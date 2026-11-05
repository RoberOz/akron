// Input rules for the API key and profile fields; the same checks run again in Go (steam.go)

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
      return `A SteamID64 has 17 digits and starts with ${STEAMID_PREFIX}.`
    }
    return v.length < 17 ? 'A SteamID64 has 17 digits.' : ''
  }
  const m = v.match(/^(?:https?:\/\/)?(?:www\.)?steamcommunity\.com\/(id|profiles)\/([^/?#]+)\/?(?:[?#].*)?$/)
  if (!m) {
    return 'Enter a SteamID64 or a steamcommunity.com/profiles/… or /id/… link.'
  }
  if (m[1] === 'profiles' && !isSteamID(m[2])) {
    return "This profile link doesn't contain a valid SteamID64."
  }
  if (m[1] === 'id' && !/^[A-Za-z0-9_-]{2,32}$/.test(m[2])) {
    return "This profile link isn't valid."
  }
  return ''
}

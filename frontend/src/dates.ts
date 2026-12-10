import {reactive} from 'vue'
import {main} from '../wailsjs/go/models'

// How dates and numbers are shown, loaded once by App and changed in Settings. Empty fields follow the system:
// its time zone, and the date/time/number style of its locale (which Go reads, since the webview only knows the UI language).
export const dateSettings = reactive<main.DateSettings>({
  timeZone: '', dateFormat: '', timeFormat: '', numberFormat: '', percentFormat: '', locale: ''
})

// A time zone or locale Intl doesn't know falls back to the system's
function valid(options: Intl.DateTimeFormatOptions, locale?: string) {
  try {
    new Intl.DateTimeFormat(locale, options)
    return true
  } catch {
    return false
  }
}

export function setDateSettings(s: main.DateSettings) {
  Object.assign(dateSettings, s)
  if (s.timeZone && !valid({timeZone: s.timeZone})) dateSettings.timeZone = ''
  if (s.locale && !valid({}, s.locale)) dateSettings.locale = ''
}

const systemTimeZone = Intl.DateTimeFormat().resolvedOptions().timeZone
export const timeZones: string[] = Intl.supportedValuesOf?.('timeZone') ?? [systemTimeZone]

const timeZone = () => dateSettings.timeZone || systemTimeZone
const locale = () => dateSettings.locale || undefined

export function formatDate(unix: number) {
  const d = new Date(unix * 1000)
  const options: Intl.DateTimeFormatOptions = {timeZone: timeZone(), day: '2-digit', month: '2-digit', year: 'numeric'}
  if (!dateSettings.dateFormat) return d.toLocaleDateString(locale(), options)
  const p = Object.fromEntries(new Intl.DateTimeFormat('en-US', options).formatToParts(d).map(x => [x.type, x.value]))
  return {dmy: `${p.day}.${p.month}.${p.year}`, mdy: `${p.month}/${p.day}/${p.year}`, ymd: `${p.year}-${p.month}-${p.day}`}[
      dateSettings.dateFormat as 'dmy' | 'mdy' | 'ymd']
}

function formatTime(unix: number) {
  // en-GB / en-US give a plain 23:04 / 11:04 PM; the system locale decides when the format isn't set
  const loc = {'24': 'en-GB', '12': 'en-US'}[dateSettings.timeFormat] ?? locale()
  return new Date(unix * 1000).toLocaleTimeString(loc, {timeZone: timeZone(), hour: '2-digit', minute: '2-digit'})
}

export const formatDateTime = (unix: number) => `${formatDate(unix)} ${formatTime(unix)}`

// en-US / de-DE / fr-FR give 1,234.5 / 1.234,5 / 1 234,5; the system locale decides when the format isn't set
export const formatNumber = (n: number) =>
    n.toLocaleString({comma: 'en-US', dot: 'de-DE', space: 'fr-FR'}[dateSettings.numberFormat] ?? locale())

// 41% / %41 / 41 % with the number in the number format; the system locale places the sign when the format isn't set
export function formatPercent(n: number) {
  const num = formatNumber(n)
  return {after: `${num}%`, before: `%${num}`, space: `${num} %`}[dateSettings.percentFormat] ??
      new Intl.NumberFormat(locale(), {style: 'percent'}).formatToParts(0).map(p => p.type === 'integer' ? num : p.value).join('')
}

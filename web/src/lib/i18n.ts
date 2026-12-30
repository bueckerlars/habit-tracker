import { useLocalStorage } from '@vueuse/core'
import { watchEffect } from 'vue'
import { de } from '@/locales/de'
import type { Messages } from '@/locales/en'
import { en } from '@/locales/en'

type Args<K extends keyof Messages> = Messages[K] extends (...args: infer A) => string ? A : []

export const locale = useLocalStorage<'en' | 'de'>('locale', navigator.language.startsWith('de') ? 'de' : 'en')
watchEffect(() => {
  document.documentElement.lang = locale.value
})

export function t<K extends keyof Messages>(key: K, ...args: Args<K>): string {
  const message = (locale.value === 'de' ? de : en)[key] as string | ((...args: unknown[]) => string)
  return typeof message === 'function' ? message(...args) : message
}

export function errorText(code: string) {
  return t((code in en ? code : 'server_error') as 'server_error')
}

/** “2,000 ml” or, without a unit, “2,000”. */
export const amountText = (n: number, unit?: string) => n.toLocaleString(locale.value) + (unit ? ` ${unit}` : '')

/** Formats a YYYY-MM-DD day; UTC avoids shifts at timezone borders. */
export function formatDay(day: string, options: Intl.DateTimeFormatOptions) {
  return new Date(`${day}T00:00:00Z`).toLocaleDateString(locale.value, { ...options, timeZone: 'UTC' })
}

/** Without minutes, because the server only knows the last use of a device or token to the hour. */
export const hourText = (seconds: number) =>
  new Date(seconds * 1000).toLocaleString(locale.value, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: 'numeric',
  })

/** 0 = Monday; 2024-01-01 was one. */
export const weekdayName = (i: number) => formatDay(`2024-01-0${i + 1}`, { weekday: 'short' })

/** “Yesterday” or “3 days ago” within a week, then the date. */
export function relativeDay(day: string, today: string) {
  const ago = (Date.parse(today) - Date.parse(day)) / 86_400_000
  if (ago > 6) return formatDay(day, { day: 'numeric', month: 'short', year: 'numeric' })
  const text = new Intl.RelativeTimeFormat(locale.value, { numeric: 'auto' }).format(-ago, 'day')
  return text.charAt(0).toUpperCase() + text.slice(1)
}

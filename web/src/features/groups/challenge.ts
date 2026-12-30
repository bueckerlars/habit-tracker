import { isCounted } from '@/features/habits/format'
import { amountText, t } from '@/lib/i18n'
import type { Habit } from '@/lib/types'

/** “2,000 steps”, or “3 times” for a simple checkmark. */
export const goalText = (h: Habit, n: number) => amountText(n, isCounted(h) ? h.unit : t('times', n))

/** From one day to another, both included. NaN if one is empty. */
export const daysIn = (from: string, until: string) => (Date.parse(until) - Date.parse(from)) / 86_400_000 + 1

/** The day `n` days later, or nothing if the day is empty. */
export function addDays(day: string, n: number) {
  const time = Date.parse(day)
  return Number.isNaN(time) ? undefined : new Date(time + n * 86_400_000).toISOString().slice(0, 10)
}

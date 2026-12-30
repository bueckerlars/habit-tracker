import { amountText, t, weekdayName } from '@/lib/i18n'
import type { Break, Habit, Rule } from '@/lib/types'

export function scheduleText(rule: Rule) {
  if (rule.kind === 'daily') return t('daily')
  if (rule.kind === 'weekly') return t('perWeek', rule.times)
  return [0, 1, 2, 3, 4, 5, 6]
    .filter((i) => (rule.weekdays >> i) & 1)
    .map(weekdayName)
    .join(', ')
}

export const isRunning = (b: Break, today: string) => b.from <= today && (!b.until || b.until >= today)

export const streakText = (rule: Rule, n: number) => (rule.kind === 'weekly' ? t('weeks', n) : t('days', n))

/** The highest count of a day, like MaxCount on the server. */
export const MAX_COUNT = 100_000

/** Everything else is a simple checkmark. */
export const isCounted = (h: Habit) => h.rule.target > 1 || !!h.unit

/** Copies kept on the device before 0.7 have no step. */
const stepOf = (h: Habit) => (isCounted(h) && h.step) || 1

/** The count after one tap on plus (1) or minus (-1). */
export const stepped = (h: Habit, count: number, direction: 1 | -1) =>
  Math.min(MAX_COUNT, Math.max(0, count + direction * stepOf(h)))

export function stepLabel(h: Habit, direction: 1 | -1) {
  const step = stepOf(h)
  if (step === 1 && !h.unit) return t(direction > 0 ? 'increase' : 'decrease')
  return t(direction > 0 ? 'addAmount' : 'removeAmount', amountText(step, h.unit))
}

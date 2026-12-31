import { amountText, locale, t, weekdayName } from '@/lib/i18n'
import type { Break, DayRange, Days, Habit, OwnValues, Place, Progress, Rule, Share, Statistics } from '@/lib/types'

export function scheduleText(rule: Rule) {
  if (rule.kind === 'daily') return t('daily')
  if (rule.kind === 'weekly') return t('perWeek', rule.times)
  if (rule.kind === 'quit') return t('quit')
  return [0, 1, 2, 3, 4, 5, 6]
    .filter((i) => (rule.weekdays >> i) & 1)
    .map(weekdayName)
    .join(', ')
}

export const isRunning = (b: Break, today: string) => b.from <= today && (!b.until || b.until >= today)

export const streakText = (rule: Rule, n: number) => (rule.kind === 'weekly' ? t('weeks', n) : t('days', n))

/** Like MaxAmounts on the server. */
export const MAX_AMOUNTS = 3

/** The highest count of a day, like MaxCount on the server. */
export const MAX_COUNT = 100_000

/** What applies to me, or to the participant whose progress it is. */
export const valuesOf = ({ own, rule, step, amounts }: Habit): OwnValues => ({
  target: own?.target || rule.target,
  ...(own?.step ? { step: own.step, amounts: own.amounts } : { step, amounts }),
})

/** Everything else is a simple checkmark. An own target of 1 does not make it one, because a tap would remove a higher count. */
export const isCounted = (h: Habit) => Math.max(h.rule.target, valuesOf(h).target) > 1 || !!h.unit

const stepOf = (h: Habit) => (isCounted(h) ? valuesOf(h).step : 1)

/** The count after one tap on plus (1) or minus (-1). */
export const stepped = (h: Habit, count: number, direction: 1 | -1) =>
  Math.min(MAX_COUNT, Math.max(0, count + direction * stepOf(h)))

export function stepLabel(h: Habit, direction: 1 | -1) {
  const step = stepOf(h)
  if (step === 1 && !h.unit) return t(direction > 0 ? 'increase' : 'decrease')
  return t(direction > 0 ? 'addAmount' : 'removeAmount', amountText(step, h.unit))
}

/** In the order of the Today page. */
export const timesOfDay = ['', 'morning', 'midday', 'evening'] as const
export const timeText = (time: Place['time_of_day']) => t(time || 'anyTime')

export const placeOf = (h?: Habit): Place => ({ time_of_day: h?.time_of_day ?? '', category: h?.category ?? '' })

/** Categories that differ only in upper and lower case are the same one. */
export const categoryKey = (category: string) => category.toLowerCase()

/** Each category once, spelled as in the first habit that has it. */
export function categoriesOf(habits: Habit[]) {
  const found = new Map<string, string>()
  for (const { category } of habits)
    if (category && !found.has(categoryKey(category))) found.set(categoryKey(category), category)
  return [...found.values()].sort((a, b) => a.localeCompare(b, locale.value))
}

export const pausedOn = (breaks: DayRange[], day: string) => breaks.some((b) => b.from <= day && day <= b.until)

/** Whether a habit to quit had a day without a relapse. Today is not over yet. */
export const cleanOn = (h: Pick<Progress, 'since' | 'days' | 'breaks'>, day: string, today: string) =>
  !!h.since && day >= h.since && day < today && !h.days[day] && !pausedOn(h.breaks, day)

const level = ({ done, of }: Share) => (done === of ? 4 : Math.ceil((3 * done) / of))

/** The days over all habits, as YearGrid needs them. */
export const shareDays = (days: Statistics['days']): Days =>
  Object.fromEntries(Object.entries(days).map(([day, s]) => [day, { count: s.done, level: level(s) }]))
export const shareText = (share?: Share) => (share ? t('doneOf', share.done, share.of) : t('nothing'))

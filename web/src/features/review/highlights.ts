import { formatDay, t } from '@/lib/i18n'
import type { Review } from '@/lib/types'

export interface Highlight {
  label: string
  value: string
  /** The habit it is about, which can be private. */
  habit?: string
}

const named = (h: { emoji: string; name: string }) => `${h.emoji} ${h.name}`

/** The best of the year, without habits to quit. What does not stand out is left out. */
export function highlights({ streak, regular, best_weekday, best_month }: Review) {
  const out: Highlight[] = []
  if (streak)
    out.push({
      label: t('longestStreak'),
      value: t(streak.weekly ? 'weeks' : 'days', streak.length),
      habit: named(streak),
    })
  if (regular) out.push({ label: t('mostRegular'), value: `${regular.rate} %`, habit: named(regular) })
  if (best_weekday >= 0)
    out.push({ label: t('bestWeekday'), value: formatDay(`2024-01-0${best_weekday + 1}`, { weekday: 'long' }) })
  if (best_month >= 0)
    out.push({
      label: t('bestMonth'),
      value: formatDay(`2024-${String(best_month + 1).padStart(2, '0')}-01`, { month: 'long' }),
    })
  return out
}

export const cleanDays = (review: Review): Highlight[] =>
  review.clean.map((c) => ({ label: t('cleanTotal'), value: String(c.days), habit: named(c) }))

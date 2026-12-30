import { t, weekdayName } from '@/lib/i18n'
import type { Break, Rule } from '@/lib/types'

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

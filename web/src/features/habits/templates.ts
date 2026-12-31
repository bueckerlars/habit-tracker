import { computed } from 'vue'
import { t } from '@/lib/i18n'
import type { Habit, Rule } from '@/lib/types'

export type Template = Pick<Habit, 'name' | 'emoji' | 'color' | 'rule'> &
  Partial<Pick<Habit, 'unit' | 'step' | 'amounts'>>

const daily = (target = 1): Rule => ({ kind: 'daily', weekdays: 0, times: 0, target })
const weekly = (times: number): Rule => ({ kind: 'weekly', weekdays: 0, times, target: 1 })
/** Bit 0 is Monday. */
const on = (weekdays: number): Rule => ({ kind: 'weekdays', weekdays, times: 0, target: 1 })

/** Ready habits, named in the chosen language. */
export const templates = computed<Template[]>(() => [
  { name: t('templateWater'), emoji: '💧', color: 'blue', rule: daily(2000), unit: 'ml', step: 250 },
  { name: t('templateRead'), emoji: '📚', color: 'orange', rule: daily() },
  { name: t('templateExercise'), emoji: '💪', color: 'red', rule: weekly(3) },
  { name: t('templateWalk'), emoji: '🚶', color: 'green', rule: daily() },
  { name: t('templateMeditate'), emoji: '🧘', color: 'teal', rule: daily() },
  { name: t('templateSleep'), emoji: '😴', color: 'purple', rule: on(0b1001111) }, // Sunday to Thursday
  { name: t('templateStretch'), emoji: '🤸', color: 'pink', rule: on(0b0010101) },
  { name: t('templateVegetables'), emoji: '🥗', color: 'green', rule: daily(3) },
  { name: t('templateLanguage'), emoji: '🌍', color: 'yellow', rule: on(0b0011111) },
  { name: t('templateJournal'), emoji: '✍️', color: 'purple', rule: weekly(4) },
  { name: t('templateSmoke'), emoji: '🚭', color: 'teal', rule: { ...daily(), kind: 'quit' } },
])

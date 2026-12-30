import { until, useDocumentVisibility } from '@vueuse/core'
import { toast } from 'vue-sonner'
import { localDay } from './clock'
import { t } from './i18n'
import { session } from './session'
import type { Progress } from './types'

const visibility = useDocumentVisibility()
const shown = new Map<string, string>() // for browsers without storage

/** Whether the message was not shown on this device that day yet. From then on it was. */
function claim(key: string, day: string) {
  let last = shown.get(key)
  shown.set(key, day)
  try {
    last = localStorage.getItem(key) ?? last
    localStorage.setItem(key, day)
  } catch {
    // see above
  }
  return last !== day
}

let texts: string[] = []
const clear = () => (texts = [])

/** Adds to a message that is still there: several on top of each other cannot be read. */
function say(text: string) {
  texts.push(text)
  // Another duration also starts the time again.
  const duration = 4000 + 1000 * texts.length
  toast.success(texts.join('\n'), {
    id: 'milestones',
    class: 'whitespace-pre-line',
    duration,
    onAutoClose: clear,
    onDismiss: clear,
  })
}

/** Shows a message if the habit, as it was on the given day, had reached a milestone that day. */
export async function celebrate(habit: Progress, day: string) {
  const user = session.user?.id
  const n = habit.milestone_today
  if (!user || !n) return
  await until(visibility).toBe('visible') // a tab in the background must not take the message from the one in use
  if (session.user?.id !== user || localDay(new Date()) !== day) return

  const key = `milestone:${user}:${habit.id}` // stays after logging out: only once per device
  const kind = habit.rule.kind
  const text = kind === 'quit' ? 'milestoneClean' : kind === 'weekly' ? 'milestoneWeeks' : 'milestoneDays'
  const show = () => {
    const first = claim(key, day)
    if (first) say(t(text, n, habit.name))
    return first
  }
  // shortcut: over plain HTTP there are no locks, so two visible tabs can both show it; fine unless someone minds
  if (!navigator.locks) return show()
  // Two tabs can get the answer at the same moment, before one sees what the other stored. The lock is held until it does.
  await navigator.locks.request(key, { ifAvailable: true }, async (lock) => {
    if (lock && show()) await new Promise((resolve) => setTimeout(resolve, 2000))
  })
}

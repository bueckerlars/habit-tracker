import { computed, ref } from 'vue'
import { session } from './session'

/** The hour at which a day ends, as on the server. */
const DAY_ENDS = 4

/** The date in the calendar. */
export function localDay(d: Date) {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** The day that counts at that time: after midnight still the one before, unless I ended it. */
export function dayAt(d: Date) {
  const date = localDay(d)
  if (d.getHours() >= DAY_ENDS) return date
  const before = localDay(new Date(d.getFullYear(), d.getMonth(), d.getDate() - 1, 12))
  return session.user?.ended_day === before ? date : before
}

const now = ref(new Date())
/** The day that counts now, kept current while the app stays open. */
export const today = computed(() => dayAt(now.value))
/** Whether it is past midnight, but the day still goes on. */
export const overtime = computed(() => today.value !== localDay(now.value))
function refreshNow() {
  now.value = new Date()
}
setInterval(refreshNow, 60_000)
document.addEventListener('visibilitychange', refreshNow)

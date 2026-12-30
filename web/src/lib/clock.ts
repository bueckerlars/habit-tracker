import { ref } from 'vue'

export function localDay(d: Date) {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** The device's date, kept current while the app stays open. */
export const today = ref(localDay(new Date()))
function refreshToday() {
  today.value = localDay(new Date())
}
setInterval(refreshToday, 60_000)
document.addEventListener('visibilitychange', refreshToday)

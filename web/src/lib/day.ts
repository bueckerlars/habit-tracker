import { useDocumentVisibility } from '@vueuse/core'
import { watch } from 'vue'
import { session } from './session'

// The server holds this request until I end or reopen a day on another device, for up to 50 seconds.
// Hidden tabs do not ask: browsers allow only few connections, and lib/changes.ts catches up on return.
async function follow(stop: AbortSignal) {
  while (!stop.aborted) {
    try {
      const response = await fetch(`/api/me/day?ended=${session.user?.ended_day ?? ''}`, {
        signal: AbortSignal.any([stop, AbortSignal.timeout(60_000)]),
      })
      if (!response.ok) throw new Error(`status ${response.status}`)
      const { ended_day } = await response.json()
      if (!stop.aborted && session.user) session.user.ended_day = ended_day // the pages then load the other day
    } catch {
      await new Promise((resolve) => setTimeout(resolve, 20_000)) // only a shortcut, so nobody has to know
    }
  }
}

/** Follows a day that ends on another device while the app is visible. */
export function followDay() {
  watch(
    [() => session.user?.id, useDocumentVisibility()],
    ([user, visibility], _, onCleanup) => {
      if (!user || visibility === 'hidden') return
      const stop = new AbortController()
      onCleanup(() => stop.abort())
      void follow(stop.signal)
    },
    { immediate: true },
  )
}

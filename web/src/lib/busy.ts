import { ref } from 'vue'

/** Wraps an action so that a double click cannot start it twice. */
export function useBusy<Args extends unknown[]>(action: (...args: Args) => Promise<unknown>) {
  const busy = ref(false)
  async function run(...args: Args) {
    if (busy.value) return
    busy.value = true
    try {
      await action(...args)
    } finally {
      busy.value = false
    }
  }
  return [busy, run] as const
}

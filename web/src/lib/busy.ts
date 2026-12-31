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

/**
 * Tells whether loading a page failed, so that it can offer another try. The error is still reported as usual.
 * Runs one after the other, so that a late answer from yesterday cannot replace a newer one.
 */
export function useLoad(action: () => Promise<unknown>) {
  const failed = ref(false)
  let again = false
  let running: Promise<void> | undefined
  async function run() {
    failed.value = false
    do {
      again = false
      try {
        await action()
      } catch (error) {
        if (again) continue
        failed.value = true
        throw error
      }
    } while (again)
  }
  function load() {
    again = true
    return (running ??= run().finally(() => (running = undefined)))
  }
  return [failed, load] as const
}

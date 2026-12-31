import { useLocalStorage } from '@vueuse/core'
import { ref, watch } from 'vue'
import { session } from './session'
import type { Progress } from './types'

// The last answers of the server, kept on this device so that the app opens without a
// connection. They belong to whoever is signed in and are removed when the session ends.
interface Copy<T> {
  user: number
  at: number
  data: T
}

let work: Promise<unknown> = Promise.resolve()

/** Runs one action after the other. Without storage, for example over plain HTTP, there are no copies. */
function inOrder<T>(action: (cache: Cache) => Promise<T>) {
  const result = work.then(async () => action(await caches.open('copies'))).catch(() => undefined)
  work = result
  return result
}

const read = async <T>(cache: Cache, path: string): Promise<Copy<T> | undefined> => (await cache.match(path))?.json()

export function saveCopy(path: string, data: unknown) {
  const copy = { user: session.user?.id, at: Date.now(), data }
  return inOrder(async (cache) => {
    if (copy.user && copy.user === session.user?.id) await cache.put(path, new Response(JSON.stringify(copy)))
  })
}

export const loadCopy = <T>(path: string) => inOrder((cache) => read<T>(cache, path))

/** The chosen category of the Today page, see categoryKey(). Empty = all. */
export const chosenCategory = useLocalStorage('category', '')

/** The list of the Today page. It stays while other pages are open, so that it is there at once when coming back. */
export const ownHabits = ref<Progress[]>()

export function removeCopies() {
  chosenCategory.value = ''
  ownHabits.value = undefined
  return inOrder(() => caches.delete('copies'))
}

/** Brings one habit in the list and its copy up to date. */
export function updateCopy(habit: Progress) {
  const update = (habits: Progress[]) => habits.map((h) => (h.id === habit.id ? habit : h)).filter((h) => !h.archived)
  if (ownHabits.value) ownHabits.value = update(ownHabits.value)
  return inOrder(async (cache) => {
    const copy = await read<Progress[]>(cache, '/habits')
    if (!copy || copy.user !== session.user?.id) return
    copy.data = update(copy.data)
    await cache.put('/habits', new Response(JSON.stringify(copy)))
  })
}

watch(session, () => (session.user ? saveCopy('/status', { ...session }) : removeCopies()))

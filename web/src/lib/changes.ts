import { until } from '@vueuse/core'
import { computed, ref, shallowReactive, shallowRef, watch } from 'vue'
import { toast } from 'vue-sonner'
import { api, ApiError, loadSession, offline } from './api'
import { dayAt } from './clock'
import { removeCopies, updateCopy } from './copies'
import { errorText, formatDay, t } from './i18n'
import { celebrate } from './milestones'
import { session } from './session'
import type { Habit, Progress } from './types'

/** What was logged for a habit and day and is not known to be on the server yet. */
export interface Change {
  user: number
  habit: string
  name: string
  day: string
  count: number
  discard: boolean
  at: number
  /** CheckControl is sending it, so nobody else has to. Only known in its own tab. */
  live?: boolean
}

// Kept in localStorage under one key each, so that tabs do not overwrite each other's
// changes. Two tabs may send the same one: the server ignores what is not newer.
const PREFIX = 'change:'
const key = (c: Pick<Change, 'user' | 'habit' | 'day'>) => `${PREFIX}${c.user}:${c.habit}:${c.day}`
const changes = shallowReactive(new Map<string, Change>())

function read(key: string, value: string | null) {
  try {
    if (value) changes.set(key, JSON.parse(value))
    else changes.delete(key)
  } catch {
    // not from this app
  }
}
try {
  for (const k of Object.keys(localStorage)) if (k.startsWith(PREFIX)) read(k, localStorage.getItem(k))
} catch {
  // Without storage, changes wait only as long as the page is open.
}

function store(change: Change) {
  changes.set(key(change), change)
  try {
    localStorage.setItem(key(change), JSON.stringify({ ...change, live: undefined }))
  } catch {
    // see above
  }
}

/** Forgets a change, unless a newer one took its place. */
export function drop(change: Change) {
  if (changes.get(key(change)) !== change) return
  changes.delete(key(change))
  try {
    localStorage.removeItem(key(change))
  } catch {
    // see above
  }
}

/** Keeps a change on the device while the caller sends it. */
export function keep(habit: Habit, day: string, count: number, discard: boolean) {
  const change = { user: session.user!.id, habit: habit.id, name: habit.name, day, count, discard, at: Date.now() }
  store({ ...change, live: true })
  return changes.get(key(change))!
}

/** Leaves a change to be sent later. */
export function postpone(change: Change) {
  if (changes.get(key(change)) === change) store({ ...change, live: false })
}

export const changeOf = (habit: string, day: string) => changes.get(key({ user: session.user?.id ?? 0, habit, day }))

const own = () => [...changes.values()].filter((c) => c.user === session.user?.id)
export const waiting = computed(() => own().filter((c) => !c.live))

/** The answer to a change that was sent late. */
export const sent = shallowRef<Progress>()
/** Rises when shown data may be outdated. */
export const outdated = ref(0)

let stale = false
let syncing: Promise<void> | undefined

/** Checks the connection and sends what is waiting. */
export function sync() {
  return (syncing ??= run().finally(() => (syncing = undefined)))
}

async function run() {
  try {
    await loadSession(5000) // someone else can be signed in by now
  } catch {
    return
  }
  const user = session.user?.id
  for (const change of waiting.value) {
    if (change.day > dayAt(new Date())) continue // after a flight to the west or taking back the end of a day
    if (session.user?.id !== user) return
    try {
      const ago = Math.max(0, (Date.now() - change.at) / 1000)
      const path = `/habits/${change.habit}/days/${change.day}`
      const { count, discard } = change
      sent.value = await api<Progress>('PUT', path, { count, discard, ago }, 10_000)
      drop(change)
      void updateCopy(sent.value)
      void celebrate(sent.value, change.day)
    } catch (error) {
      const code = error instanceof ApiError ? error.message : 'server_error'
      if (['offline', 'login_required', 'wrong_clock'].includes(code)) break
      if (['server_error', 'server_busy'].includes(code)) continue // the next try may work
      drop(change)
      stale = true
      const reason = ['not_found', 'forbidden'].includes(code) ? t('habitGone') : errorText(code)
      const day = formatDay(change.day, { day: 'numeric', month: 'long' })
      toast.error(t('changeRefused', change.name, day, reason), { duration: 15_000 })
    }
  }
  if (stale && !offline.value) {
    stale = false
    outdated.value++
  }
}

function check() {
  if (session.user && (offline.value || waiting.value.length || stale)) void sync()
}
watch(() => session.user?.id, check, { immediate: true })
watch(
  offline,
  (now) => {
    if (now) stale = true
    else if (session.user) void sync()
  },
  { flush: 'sync' }, // so that a running sync is still there
)
window.addEventListener('online', () => {
  void syncing?.then(check) // one that started without the connection is about to fail
  check()
})
// What is shown can be from yesterday, or from before I used another device.
document.addEventListener('visibilitychange', () => {
  if (document.hidden) return
  stale = true
  void syncing?.then(check) // one from before the device slept may fail
  check()
})
setInterval(() => !document.hidden && check(), 20_000)
window.addEventListener('storage', (event) => {
  if (!event.key?.startsWith(PREFIX)) return
  read(event.key, event.newValue)
  if (!event.newValue) outdated.value++ // another tab sent it
})

/** Asks before changes get lost, see App.vue. */
export const askingToLogOut = ref(false)

export async function logout() {
  await until(() => own().some((c) => c.live)).toBe(false) // taps are still being sent
  if (!session.user) return
  if (waiting.value.length) {
    await sync()
    if (offline.value) throw new ApiError('offline') // logging out needs the server too
    if (!session.user) return
    if (waiting.value.length) {
      askingToLogOut.value = true
      return
    }
  }
  await endSession()
}

export async function endSession() {
  await api('POST', '/logout', undefined, 10_000)
  await forgetUser()
  await loadSession() // without a user, App.vue opens the login page
}

/** Removes everything that was kept for the signed-in user. */
export async function forgetUser() {
  own().forEach(drop)
  session.user = null
  await removeCopies()
}

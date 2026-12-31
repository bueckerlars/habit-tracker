import { ref } from 'vue'
import { dayAt } from './clock'
import { loadCopy, removeCopies, saveCopy } from './copies'
import { session } from './session'

/** The code is translated by the global error handler in main.ts. */
export class ApiError extends Error {}

/** Whether the last request got no answer from the server. */
export const offline = ref(false)

function unreachable() {
  offline.value = true
  return new ApiError('offline')
}

async function send(method: string, path: string, body?: unknown, timeout?: number) {
  const response = await fetch(`/api${path}`, {
    method,
    headers: {
      'Content-Type': 'application/json',
      'X-Today': dayAt(new Date()),
      'X-Time-Zone': Intl.DateTimeFormat().resolvedOptions().timeZone, // for reminders
    },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal: timeout ? AbortSignal.timeout(timeout) : undefined,
  }).catch(() => {
    throw unreachable()
  })
  if (!response.ok) {
    const data = await response.json().catch(() => null)
    // From a proxy in front of the server. While that restarts some answer 404; only 413 is about the request.
    if (!data?.error && response.status !== 413) throw unreachable()
    offline.value = false
    if (data?.error === 'login_required') session.user = null // App.vue then opens the login page
    throw new ApiError(data?.error ?? 'server_error')
  }
  return response
}

/**
 * Gives up after `timeout` milliseconds, if there is one: a bad connection can stay silent for minutes, and
 * one from before the device slept forever.
 */
export async function api<T = null>(
  method: string,
  path: string,
  body?: unknown,
  timeout = method === 'GET' ? 20_000 : undefined,
): Promise<T> {
  const response = await send(method, path, body, timeout)
  const data = await response.json().catch(() => {
    throw unreachable() // cut off, or the login page of a public network
  })
  offline.value = false
  return data
}

/** Saves an answer as a file. Unlike a link it can report errors, but the file must fit into memory. */
export async function download(path: string, name: string) {
  const response = await send('GET', path)
  if (response.headers.get('Content-Type')?.startsWith('text/html')) throw unreachable() // see api()
  const blob = await response.blob().catch(() => {
    throw new ApiError('offline')
  })
  saveFile(blob, name)
}

export function saveFile(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob)
  Object.assign(document.createElement('a'), { href: url, download: name }).click()
  setTimeout(() => URL.revokeObjectURL(url), 60_000) // some browsers start reading late
}

export const isOffline = (error: unknown) => error instanceof ApiError && error.message === 'offline'

export async function loadSession(timeout?: number) {
  const before = session.user
  const status = await api<typeof session>('GET', '/status', undefined, timeout)
  // The start was left although the server could not save that, see WelcomePage.vue.
  if (status.user && status.user.id === before?.id && before.welcomed) status.user.welcomed = true
  Object.assign(session, status)
  if (!session.user) await removeCopies()
}

/** Like loadSession, but without a connection whoever used the app last stays signed in. */
export async function openSession() {
  const copy = await loadCopy<typeof session>('/status')
  try {
    await loadSession(copy && 5000)
  } catch (error) {
    if (!copy || !isOffline(error)) throw error
    Object.assign(session, copy.data)
  }
}

/** Loads something, or without a connection what was loaded last, and tells when that was. */
export async function loadOrCopy<T>(path: string): Promise<{ data: T; at: number }> {
  const user = session.user?.id
  const copy = await loadCopy<T>(path)
  const usable = copy?.user === user ? copy : undefined
  if (usable && offline.value) return usable // lib/changes.ts notices when the connection is back
  try {
    const data = await api<T>('GET', path, undefined, usable && 5000)
    void saveCopy(path, data)
    return { data, at: Date.now() }
  } catch (error) {
    if (!usable || !isOffline(error)) throw error
    return usable
  }
}

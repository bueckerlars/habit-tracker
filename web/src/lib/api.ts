import { localDay } from './clock'
import { session } from './session'

/** The code is translated by the global error handler in main.ts. */
export class ApiError extends Error {}

async function send(method: string, path: string, body?: unknown) {
  const response = await fetch(`/api${path}`, {
    method,
    headers: {
      'Content-Type': 'application/json',
      'X-Today': localDay(new Date()),
      'X-Time-Zone': Intl.DateTimeFormat().resolvedOptions().timeZone, // for reminders
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(() => {
    throw new ApiError('offline')
  })
  if (!response.ok) {
    const data = await response.json().catch(() => null)
    if (data?.error === 'login_required') session.user = null // App.vue then opens the login page
    throw new ApiError(data?.error ?? 'server_error')
  }
  return response
}

export async function api<T = null>(method: string, path: string, body?: unknown): Promise<T> {
  const response = await send(method, path, body)
  return response.json().catch(() => null)
}

/** Saves an answer as a file. Unlike a link it can report errors, but the file must fit into memory. */
export async function download(path: string, name: string) {
  const response = await send('GET', path)
  const blob = await response.blob().catch(() => {
    throw new ApiError('offline')
  })
  const url = URL.createObjectURL(blob)
  Object.assign(document.createElement('a'), { href: url, download: name }).click()
  setTimeout(() => URL.revokeObjectURL(url), 60_000) // some browsers start reading late
}

export async function loadSession() {
  Object.assign(session, await api<typeof session>('GET', '/status'))
}

export async function logout() {
  await api('POST', '/logout')
  await loadSession() // without a user, App.vue opens the login page
}

import { localDay } from './clock'
import { session } from './session'

/** The code is translated by the global error handler in main.ts. */
export class ApiError extends Error {}

export async function api<T = null>(method: string, path: string, body?: unknown): Promise<T> {
  const response = await fetch(`/api${path}`, {
    method,
    headers: { 'Content-Type': 'application/json', 'X-Today': localDay(new Date()) },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(() => {
    throw new ApiError('offline')
  })
  const data = await response.json().catch(() => null)
  if (!response.ok) {
    if (data?.error === 'login_required') session.user = null // App.vue then opens the login page
    throw new ApiError(data?.error ?? 'server_error')
  }
  return data
}

export async function loadSession() {
  Object.assign(session, await api<typeof session>('GET', '/status'))
}

export async function logout() {
  await api('POST', '/logout')
  await loadSession() // without a user, App.vue opens the login page
}

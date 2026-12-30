/// <reference lib="webworker" />
declare const self: ServiceWorkerGlobalScope

/** All files of this build and a hash of their contents, filled in by Vite. */
declare const FILES: string[]
declare const BUILD: string

// Pages come from the server whenever it answers, so a new release is used at once, even if
// this service worker is outdated or its cache is broken. Data is not its business, see src/lib/copies.ts.
const PREFIX = 'app-'
const CACHE = PREFIX + BUILD

self.addEventListener('install', (event) =>
  event.waitUntil(
    caches
      .open(CACHE)
      .then((cache) => cache.addAll(FILES))
      .then(() => self.skipWaiting()),
  ),
)

// Claiming open tabs also lets a tap on a notification lead them somewhere else.
self.addEventListener('activate', (event) => event.waitUntil(Promise.all([self.clients.claim(), removeOldCaches()])))

/** An open tab can still load parts of the version it was opened with, so this waits until there is none. */
async function removeOldCaches(opening?: string) {
  const open = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
  if (open.some((client) => client.id !== opening)) return
  const old = (await caches.keys()).filter((name) => name.startsWith(PREFIX) && name !== CACHE)
  await Promise.all(old.map((name) => caches.delete(name)))
}

self.addEventListener('fetch', (event) => {
  const { request } = event
  const url = new URL(request.url)
  if (request.method !== 'GET' || url.origin !== location.origin || url.pathname.startsWith('/api/')) return
  if (request.mode === 'navigate') {
    event.respondWith(page(request))
    event.waitUntil(removeOldCaches(event.resultingClientId).catch(() => {}))
  } else if (url.pathname.startsWith('/assets/') || FILES.includes(url.pathname)) {
    event.respondWith(file(request))
  }
})

/** The cached page steps in when the server is silent for 3 seconds or a proxy reports that it is down. */
async function page(request: Request) {
  const network = fetch(request)
  const cached = await kept('/index.html')
  if (!cached) return network
  const silence = new Promise<undefined>((resolve) => setTimeout(resolve, 3000))
  const response = await Promise.race([network.catch(() => undefined), silence])
  return response && response.status < 500 ? response : cached
}

const file = async (request: Request) => (await kept(request)) ?? fetch(request)

/** Looks in this version first, then in older ones that are still open. */
async function kept(request: Request | string) {
  try {
    return (await (await caches.open(CACHE)).match(request)) ?? (await caches.match(request))
  } catch {
    return undefined // storage can be blocked or broken
  }
}

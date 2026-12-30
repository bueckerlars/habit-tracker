/// <reference lib="webworker" />
import { localPath } from '@/lib/next'
import { de } from '@/locales/de'
import { en } from '@/locales/en'

declare const self: ServiceWorkerGlobalScope

/** Mirrors app.Message and what deliver adds to it. */
interface Message {
  kind: string
  names: string[] | null
  more: number
  path: string
  locale: string
}

function words({ kind, names, more, locale }: Message) {
  const t = locale === 'de' ? de : en
  const list = names ?? []
  if (kind === 'nudge') return { title: t.pushNudge(list.join(', ')), body: t.pushNudgeText }
  if (kind === 'test') return { title: t.pushTestTitle, body: t.pushTestText }
  const format = new Intl.ListFormat(locale === 'de' ? 'de' : 'en')
  return { title: t.pushReminder, body: more ? t.pushMore(list.join(', '), more) : format.format(list) }
}

// A tap can only lead an open window somewhere else if this worker controls it.
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  let title = 'Habit Tracker' // browsers take the permission away if a push shows nothing
  let body = ''
  let path = '/'
  try {
    const message: Message = event.data!.json()
    ;({ title, body } = words(message))
    path = message.path
  } catch (error) {
    console.error(error)
  }
  event.waitUntil(self.registration.showNotification(title, { body, icon: '/icon-192.png', data: path }))
})

async function open(path: string) {
  const [client] = await self.clients.matchAll({ type: 'window' }) // the one used last comes first
  if (!client) return self.clients.openWindow(path)
  await client.focus()
  const { pathname, search } = new URL(client.url)
  if (pathname + search !== path) await client.navigate(path) // otherwise keep what is typed there
}

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  event.waitUntil(open(localPath(event.notification.data)))
})

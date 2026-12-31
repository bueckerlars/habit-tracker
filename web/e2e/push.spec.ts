import type { Page } from '@playwright/test'
import { api, expect, habit, menu, openSettings, register, secondPage, test } from './fixtures'

test.use({ channel: 'chromium' }) // the smaller browser of the other tests blocks all notifications

/** Browsers for tests have no push service. The endpoint leads nowhere, the keys are from RFC 8291. */
async function fakePushService(page: Page) {
  await page.context().grantPermissions(['notifications'])
  await page.addInitScript(() => {
    const subscription = {
      unsubscribe: async () => localStorage.removeItem('subscribed'),
      toJSON: () => ({
        endpoint: 'https://push.invalid/1',
        keys: {
          p256dh: 'BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4',
          auth: 'BTBZMqHH6r4Tts7J_aSIgg',
        },
      }),
    }
    Object.assign(PushManager.prototype, {
      getSubscription: async () => (localStorage.getItem('subscribed') ? subscription : null),
      subscribe: async () => {
        localStorage.setItem('subscribed', '1')
        return subscription
      },
    })
  })
}

test('switch notifications on when setting a reminder', async ({ page }) => {
  await fakePushService(page)
  await register(page, 'lars')
  await page.getByRole('button', { name: 'New habit' }).first().click()
  await page.getByLabel('Name', { exact: true }).fill('Read')
  await expect(page.getByRole('button', { name: 'Turn on' })).toHaveCount(0)
  await page.getByLabel('Reminder (optional)').fill('20:30')
  const saved = page.waitForResponse((r) => r.url().endsWith('/api/me/push') && r.request().method() === 'PUT')
  await page.getByRole('button', { name: 'Turn on' }).click()
  expect((await saved).ok()).toBe(true)
  await expect(page.getByRole('button', { name: 'Turn on' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Create' }).click()
  await expect(page.getByRole('link', { name: /Read/ })).toBeVisible()
  expect(await api(page, 'GET', '/habits')).toMatchObject([{ name: 'Read', reminder: '20:30' }])

  await menu(page, 'Read', 'Edit')
  await expect(page.getByLabel('Reminder (optional)')).toHaveValue('20:30')
  await page.getByRole('button', { name: 'Remove reminder' }).click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  expect(await api(page, 'GET', '/habits')).toMatchObject([{ reminder: '' }])

  await openSettings(page, 'Notifications')
  const here = page.getByRole('switch', { name: 'On this device' })
  await expect(here).toBeChecked()
  await page.getByRole('button', { name: 'Send a test notification' }).click()
  await expect(page.getByText('The notification could not be sent.')).toBeVisible() // push.invalid does not exist

  // Another language goes to the server, and so does the subscription after a new login.
  const german = page.waitForRequest((r) => r.method() === 'PUT' && r.url().endsWith('/api/me/push'))
  await page.evaluate(() => localStorage.setItem('locale', 'de'))
  await page.reload()
  expect((await german).postDataJSON()).toMatchObject({ locale: 'de' })

  await page.getByRole('switch', { name: 'Auf diesem Gerät' }).click()
  await expect(page.getByRole('switch', { name: 'Auf diesem Gerät' })).not.toBeChecked()
  await expect.poll(() => page.evaluate(() => localStorage.getItem('subscribed'))).toBeNull()
})

test('members of a group habit set their own reminder', async ({ page, browser, baseURL }) => {
  await register(page, 'owner')
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const run = await api(page, 'POST', `/groups/${group.id}/habits`, habit('Run'))
  await api(page, 'PUT', `/habits/${run.id}/reminder`, { time: '07:00' })
  const { join_token: token } = await api(page, 'GET', `/groups/${group.id}`)

  const member = await secondPage(browser, baseURL)
  await register(member, 'member')
  await api(member, 'POST', `/join/${token}`)
  await api(member, 'POST', `/habits/${run.id}/membership`)
  await member.goto('/')
  await menu(member, 'Run', 'Reminder…')
  await expect(member.getByLabel('Reminder (optional)')).toHaveValue('')
  await member.getByLabel('Reminder (optional)').fill('21:15')
  await member.getByRole('button', { name: 'Save' }).click()
  await expect(member.getByRole('dialog')).toHaveCount(0)
  expect(await api(member, 'GET', '/habits')).toMatchObject([{ reminder: '21:15' }])
  expect(await api(page, 'GET', '/habits')).toMatchObject([{ reminder: '07:00' }])
})

/** What the test uses inside the service worker. */
interface Scope {
  registration: ServiceWorkerRegistration
  WindowClient: { prototype: object }
  NotificationEvent: new (type: string, init: object) => Event
  shown: Notification[]
}

test('the service worker shows a push message and opens its page', async ({ page, baseURL }) => {
  await page.context().grantPermissions(['notifications'])
  await register(page, 'lars')
  await expect.poll(() => page.evaluate(() => navigator.serviceWorker.controller?.state)).toBe('activated')
  const cdp = await page.context().newCDPSession(page)
  const registered = new Promise<string>((resolve) =>
    cdp.on('ServiceWorker.workerRegistrationUpdated', ({ registrations }) => {
      if (registrations[0]) resolve(registrations[0].registrationId)
    }),
  )
  await cdp.send('ServiceWorker.enable')
  const registrationId = await registered
  // The test browser removes notifications on its own after a while, so the worker collects them as they appear.
  const [worker] = page.context().serviceWorkers()
  await worker!.evaluate(() => {
    const scope = globalThis as unknown as Scope
    const { registration } = scope
    const show = registration.showNotification.bind(registration)
    scope.shown = []
    registration.showNotification = async (title, options) => {
      await show(title, options)
      scope.shown.push(...(await registration.getNotifications()))
    }
  })
  const shown = () => worker!.evaluate(() => (globalThis as unknown as Scope).shown.map((n) => `${n.title}: ${n.body}`))
  const deliver = (data: string) =>
    cdp.send('ServiceWorker.deliverPushMessage', { origin: baseURL!, registrationId, data })

  const message = { kind: 'reminder', names: ['Laufen', 'Lesen'], more: 0, path: '/archive', locale: 'de' }
  await deliver(JSON.stringify(message))
  await expect.poll(shown).toContain('Heute noch offen: Laufen und Lesen')
  await deliver('not JSON')
  await expect.poll(shown).toContain('Habit Tracker: ')

  // Only a real tap may focus a window, so that part is left out.
  await worker!.evaluate(() => {
    const scope = globalThis as unknown as Scope
    Object.assign(scope.WindowClient.prototype, { focus: async () => {} })
    const notification = scope.shown.find((n) => n.data === '/archive')
    dispatchEvent(new scope.NotificationEvent('notificationclick', { notification }))
  })
  await expect(page).toHaveURL('/archive')
})

import type { Page } from '@playwright/test'
import { api, day, expect, habit, menu, password, register, secondPage, test, userMenu } from './fixtures'

/** Waits until everything that is needed without a connection is on the device. */
async function ready(page: Page) {
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready
    const habits: unknown[] = await (await fetch('/api/habits')).json()
    const current = async () =>
      (await caches.match('/status')) && (await (await caches.match('/habits'))?.json())?.data.length === habits.length
    while (!navigator.serviceWorker.controller || !(await current()))
      await new Promise((resolve) => setTimeout(resolve, 50))
  })
}
const count = async (page: Page, id: string, ago = 0) =>
  (await api(page, 'GET', `/habits/${id}`)).days[day(ago)]?.count ?? 0

const run = (page: Page, action: string) => page.getByRole('button', { name: `Run: ${action}` })
const notice = (page: Page) => page.getByText('No connection.')
const waits = (page: Page) => page.getByText('Not sent yet')

test.beforeEach(async ({ page }) => register(page, 'lars'))

test('open and check off without a connection, send it later', async ({ page, context }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await run(page, 'Mark as done').click()
  await expect(page.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
  await run(page, 'Mark as not done').click()
  await expect(page.getByRole('link', { name: /Run.*0 days/ })).toBeVisible()
  await ready(page)

  await context.setOffline(true)
  await page.goto('/')
  await expect(notice(page)).toBeVisible()
  await run(page, 'Mark as done').click()
  await expect(waits(page)).toBeVisible()
  await page.reload()
  await expect(run(page, 'Mark as not done')).toBeVisible()
  await expect(page.getByText('1 change will be sent later.')).toBeVisible()

  await context.setOffline(false)
  await expect(page.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
  await expect(waits(page)).toBeHidden()
  await expect(notice(page)).toBeHidden()
  expect(await count(page, id)).toBe(1)

  // The copy knows what was sent, also from another page.
  await context.setOffline(true)
  await page.reload()
  await expect(page.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
})

test('a newer change from another device wins', async ({ page, context, browser, baseURL }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Water', { target: 8 }))
  await page.reload()
  const other = await secondPage(browser, baseURL)
  await other.request.post('/api/login', { data: { username: 'lars', password } })
  const add = page.getByRole('button', { name: /Water: Add one/ })
  await add.click()
  await expect(page.getByRole('img', { name: 'Year grid, days with entries: 1' })).toBeVisible()
  await ready(page)

  await context.setOffline(true)
  await add.click()
  await expect(add).toHaveAccessibleName(/\(2\/8\)$/)
  await expect(waits(page)).toBeVisible()
  await api(other, 'PUT', `/habits/${id}/days/${day()}`, { count: 5 })
  await context.setOffline(false)
  await expect(add).toHaveAccessibleName(/\(5\/8\)$/)
  expect(await count(page, id)).toBe(5)

  await context.setOffline(true)
  await add.click()
  await add.click()
  await expect(add).toHaveAccessibleName(/\(7\/8\)$/)
  await context.setOffline(false)
  await expect(waits(page)).toBeHidden()
  await expect.poll(() => count(page, id)).toBe(7)
})

test('changes that are refused are reported and do not block others', async ({ page, context, browser, baseURL }) => {
  const names = ['Read', 'Run', 'Walk']
  const ids: string[] = []
  for (const name of names) ids.push((await api(page, 'POST', '/habits', habit(name))).id)
  await page.reload()
  const other = await secondPage(browser, baseURL)
  await other.request.post('/api/login', { data: { username: 'lars', password } })
  await ready(page)
  await context.setOffline(true)
  for (const name of names) await page.getByRole('button', { name: `${name}: Mark as done` }).click()
  await expect(waits(page)).toHaveCount(3)
  await api(other, 'POST', `/habits/${ids[0]}/archive`)
  await context.setOffline(false)
  await expect(page.getByText(/“Read” on .* was not saved. The habit is archived/)).toBeVisible()
  await expect(page.getByRole('link', { name: /Read/ })).toBeHidden()
  await expect(waits(page)).toBeHidden()
  expect(await count(page, ids[1]!)).toBe(1)
  expect(await count(page, ids[2]!)).toBe(1)
})

test('a change keeps its day after midnight', async ({ page, context }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await ready(page)
  await context.setOffline(true)
  await run(page, 'Mark as done').click()
  await expect(waits(page)).toBeVisible()
  // As if it had been made yesterday.
  await page.evaluate(
    ([today, yesterday]) => {
      const key = Object.keys(localStorage).find((k) => k.startsWith('change:'))!
      const change = JSON.parse(localStorage.getItem(key)!)
      localStorage.removeItem(key)
      localStorage.setItem(key.replace(today!, yesterday!), JSON.stringify({ ...change, day: yesterday }))
    },
    [day(), day(1)],
  )
  await page.reload()
  await expect(run(page, 'Mark as done')).toBeVisible()
  await expect(page.getByText('1 change will be sent later.')).toBeVisible()
  await context.setOffline(false)
  await expect(page.getByText('1 change will be sent later.')).toBeHidden()
  expect(await count(page, id)).toBe(0)
  expect(await count(page, id, 1)).toBe(1)
})

test('changes wait for their owner when the session ended', async ({ page, context, browser, baseURL }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const anna = await secondPage(browser, baseURL)
  await register(anna, 'anna')
  await page.reload()
  await ready(page)
  await context.setOffline(true)
  await run(page, 'Mark as done').click()
  await expect(waits(page)).toBeVisible()

  const logIn = async (name: string) => {
    await page.getByLabel('Username').fill(name)
    await page.getByLabel('Password').fill(password)
    await page.getByRole('button', { name: 'Log in', exact: true }).click()
  }
  await context.clearCookies()
  await context.setOffline(false)
  await logIn('anna')
  await expect(page.getByRole('heading', { name: 'No habits yet' })).toBeVisible()
  await expect(page.getByText('will be sent later')).toBeHidden()
  await ready(page)
  await context.setOffline(true)
  await page.reload()
  await expect(notice(page)).toBeVisible()
  await expect(page.getByText('Run', { exact: true })).toBeHidden()

  await context.setOffline(false)
  await expect(notice(page)).toBeHidden()
  await userMenu(page, 'Log out')
  await logIn('lars')
  await expect(page.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
  await expect(waits(page)).toBeHidden()
  expect(await count(page, id)).toBe(1)
})

test('logging out removes everything and asks before a change gets lost', async ({ page, context }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  let failure: object = { status: 502, body: 'Bad Gateway' } // from a proxy
  await page.route('**/days/*', (route) => route.fulfill(failure))
  await run(page, 'Mark as done').click()
  await expect(waits(page)).toBeVisible()
  failure = { status: 500, json: { error: 'server_error' } }
  await ready(page)

  await userMenu(page, 'Log out')
  await expect(page.getByText('1 change could not be sent yet and will be lost.')).toBeVisible()
  await page.getByRole('button', { name: 'Cancel' }).click()
  await expect(run(page, 'Mark as not done')).toBeVisible()
  await userMenu(page, 'Log out')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Log out' }).click()
  await expect(page.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
  const left = () =>
    page.evaluate(async () => [
      ...(await (await caches.open('copies')).keys()).map((r) => r.url),
      ...Object.keys(localStorage).filter((k) => k.startsWith('change:')),
    ])
  await expect.poll(left).toEqual([])
  await context.setOffline(true)
  await page.goto('/')
  await expect(page.getByText('The server cannot be reached.')).toBeVisible()
})

test('a silent connection does not keep the app from opening', async ({ page, context }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await ready(page)
  await context.route('**/api/**', () => {}) // never answered
  await page.reload()
  await expect(notice(page)).toBeVisible({ timeout: 10_000 })
  await expect(run(page, 'Mark as done')).toBeVisible()
  await context.unrouteAll()
})

test('a proxy that knows no server yet loses nothing', async ({ page, context }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await ready(page)
  await context.route('**/*', (route) => route.fulfill({ status: 404, body: '404 page not found' }))
  await run(page, 'Mark as done').click()
  await expect(waits(page)).toBeVisible()
  await page.reload()
  await expect(run(page, 'Mark as not done')).toBeVisible()
  await page.goto('/groups')
  await expect(page.getByRole('heading', { name: 'Groups' })).toBeVisible()
  await context.unrouteAll()
  await page.evaluate(() => window.dispatchEvent(new Event('online')))
  await expect(page.getByText('No groups yet')).toBeVisible()
  await expect.poll(() => count(page, id)).toBe(1)
})

test('logging out waits for taps that are still being sent', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Water', { target: 8 }))
  await page.reload()
  await page.route('**/days/*', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 300))
    await route.continue()
  })
  for (let i = 1; i <= 3; i++) await page.getByRole('button', { name: /Water: Add one/ }).click()
  await userMenu(page, 'Log out')
  await expect(page.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
  await page.request.post('/api/login', { data: { username: 'lars', password } })
  expect(await count(page, id)).toBe(3)
})

test('a wrong answer during an update does not get into the cache', async ({ browser, baseURL }) => {
  const page = await secondPage(browser, baseURL)
  const wrong: string[] = []
  await page.context().route('**/assets/**', (route) => {
    if (!route.request().serviceWorker()) return route.continue()
    wrong.push(route.request().url())
    return route.fulfill({ contentType: 'text/html', body: 'Free WiFi' })
  })
  await page.goto('/')
  await expect.poll(() => wrong.length).toBeGreaterThan(0)
  await expect
    .poll(() => page.evaluate(async () => !(await navigator.serviceWorker.getRegistration())?.installing))
    .toBe(true)
  expect(await page.evaluate(async () => !!(await navigator.serviceWorker.getRegistration())?.active)).toBe(false)
})

test('an open tab keeps the files of its version after an update', async ({ page, context }) => {
  await ready(page)
  await page.evaluate(async () => {
    const old = await caches.open('app-old')
    await old.put('/assets/old.js', new Response('old', { headers: { 'Content-Type': 'text/javascript' } }))
  })
  const load = (p: Page) => p.evaluate(() => fetch('/assets/old.js').then((r) => r.status))
  await page.reload()
  expect(await load(page)).toBe(200)
  await page.close()
  const later = await context.newPage()
  await later.goto('/')
  await expect.poll(() => load(later)).toBe(404)
})

test('the app works without storage', async ({ browser, baseURL }) => {
  const page = await secondPage(browser, baseURL, { serviceWorkers: 'block' })
  await page.addInitScript(() => {
    const blocked = { get: () => { throw new DOMException('blocked', 'SecurityError') } } // prettier-ignore
    Object.defineProperty(window, 'caches', blocked)
    Storage.prototype.setItem = Storage.prototype.removeItem = blocked.get
  })
  await page.request.post('/api/login', { data: { username: 'lars', password } })
  await api(page, 'POST', '/habits', habit('Run'))
  await page.goto('/')
  await run(page, 'Mark as done').click()
  await expect(page.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
  await menu(page, 'Run', 'Archive')
  await expect(page.getByText('Habit archived')).toBeVisible()
})

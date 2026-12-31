import type { Browser, Page } from '@playwright/test'
import { api, expect, habit, menu, navigate, register, secondPage, test } from './fixtures'

/** A time zone where it is between 1:00 and 2:00 right now, so that server and browser agree about the night. */
function nightZone() {
  const ahead = (25 - new Date().getUTCHours()) % 24
  const offset = ahead > 12 ? ahead - 24 : ahead
  return `Etc/GMT${offset > 0 ? '-' : '+'}${Math.abs(offset)}` // these have the opposite sign
}

/** Another device of the same user, at night. */
async function device(browser: Browser, baseURL: string | undefined, page: Page) {
  const other = await secondPage(browser, baseURL, {
    timezoneId: nightZone(),
    storageState: await page.context().storageState(),
  })
  await other.goto('/')
  return other
}

const dates = (page: Page) =>
  page.evaluate(() => {
    const at = (ago: number) => {
      const d = new Date()
      d.setDate(d.getDate() - ago)
      return { day: d.toLocaleDateString('sv'), weekday: d.toLocaleDateString('en', { weekday: 'long' }) }
    }
    return { yesterday: at(1), calendar: at(0) }
  })

/** Sends the app to the background or back, as a phone does. */
const show = (page: Page, visible: boolean) =>
  page.evaluate((visible) => {
    Object.defineProperty(document, 'hidden', { configurable: true, value: !visible })
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: visible ? 'visible' : 'hidden' })
    document.dispatchEvent(new Event('visibilitychange', { bubbles: true }))
  }, visible)

const run = (page: Page, action: string) => page.getByRole('button', { name: `Run: ${action}` })
const notice = (page: Page) => page.getByText('It is past midnight.')
const endDay = (page: Page) => page.getByRole('button', { name: 'End day' })

test.beforeEach(async ({ page }) => register(page, 'lars'))

test('after midnight the day goes on until it is ended, on all devices', async ({ page, browser, baseURL }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  const phone = await device(browser, baseURL, page)
  const laptop = await device(browser, baseURL, page)
  const { yesterday, calendar } = await dates(phone)
  // From 13:00 UTC on, the night is on a date that the server only knows from the device.
  const headers = { 'X-Today': calendar.day }
  const count = async (day: string) =>
    (await (await phone.request.get(`/api/habits/${id}`, { headers })).json()).days[day]?.count ?? 0

  await expect(notice(phone)).toContainText(yesterday.weekday)
  await expect(notice(laptop)).toBeVisible()
  await run(phone, 'Mark as done').click()
  await expect(phone.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
  expect(await count(yesterday.day)).toBe(1)

  await endDay(phone).click()
  for (const other of [phone, laptop]) {
    await expect(notice(other)).toBeHidden()
    await expect(other.getByText(calendar.weekday, { exact: false }).first()).toBeVisible()
    await expect(run(other, 'Mark as done')).toBeVisible()
    await expect(other.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
  }
  await run(laptop, 'Mark as done').click()
  await expect(laptop.getByRole('link', { name: /Run.*2 days/ })).toBeVisible()
  expect(await count(calendar.day)).toBe(1)
  await laptop.reload()
  await expect(run(laptop, 'Mark as not done')).toBeVisible()
  await expect(notice(laptop)).toBeHidden()

  await phone.getByRole('button', { name: 'Undo' }).click()
  for (const other of [phone, laptop]) {
    await expect(notice(other)).toBeVisible()
    await expect(other.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
  }
  expect(await count(calendar.day)).toBe(1) // waits for its day
})

test('a day cannot be ended without a connection', async ({ page, browser, baseURL }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  const phone = await device(browser, baseURL, page)
  await expect(endDay(phone)).toBeEnabled()
  await phone.context().setOffline(true)
  await run(phone, 'Mark as done').click()
  await expect(endDay(phone)).toBeDisabled()
  await expect(phone.getByText('Ending the day needs a connection.')).toBeVisible()
  await phone.context().setOffline(false)
  await expect(endDay(phone)).toBeEnabled({ timeout: 30_000 })
})

test('a night in the background', async ({ page, browser, baseURL }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  const phone = await device(browser, baseURL, page)
  const { yesterday, calendar } = await dates(phone)
  await phone.clock.setFixedTime(await phone.evaluate((day) => Date.parse(`${day}T22:00`), yesterday.day))
  await phone.reload()
  await expect(notice(phone)).toBeHidden()
  await run(phone, 'Mark as done').click()
  await expect(run(phone, 'Mark as not done')).toBeVisible()

  await show(phone, false)
  await phone.context().setOffline(true) // a phone often has no connection yet when it wakes up
  await phone.clock.setFixedTime(await phone.evaluate((day) => Date.parse(`${day}T08:00`), calendar.day))
  await show(phone, true)
  await expect(run(phone, 'Mark as done')).toBeVisible()
  await phone.context().setOffline(false)
  await expect(phone.getByText('No connection.')).toBeHidden({ timeout: 30_000 })
  await expect(phone.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
  await expect(notice(phone)).toBeHidden()
})

test('a request that got stuck during the night', async ({ page, browser, baseURL }) => {
  test.setTimeout(60_000)
  await api(page, 'POST', '/habits', habit('Run'))
  const phone = await device(browser, baseURL, page)
  await phone.addInitScript(() => Reflect.deleteProperty(window, 'caches')) // as over plain HTTP, without copies
  const { yesterday, calendar } = await dates(phone)
  await phone.clock.setFixedTime(await phone.evaluate((day) => Date.parse(`${day}T22:00`), yesterday.day))
  await phone.reload()
  await run(phone, 'Mark as done').click()
  await expect(phone.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()

  await show(phone, false)
  await phone.route('**/api/habits', () => {}, { times: 1 }) // never answered
  await phone.clock.setFixedTime(await phone.evaluate((day) => Date.parse(`${day}T05:00`), calendar.day))
  const stuck = phone.waitForRequest('**/api/habits')
  await phone.evaluate(() => document.dispatchEvent(new Event('visibilitychange'))) // as the timer does
  await stuck
  await api(phone, 'POST', '/habits', habit('Read'))
  await show(phone, true)
  await expect(phone.getByRole('link', { name: /Read/ })).toBeVisible({ timeout: 30_000 })
})

test('coming back shows what changed on another device', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await expect(run(page, 'Mark as done')).toBeVisible()
  await menu(page, 'Run', 'Edit')
  await page.getByLabel('Name').fill('Half typed')
  await show(page, false)
  const today = await page.evaluate(() => {
    const d = new Date()
    if (d.getHours() < 4) d.setDate(d.getDate() - 1)
    return d.toLocaleDateString('sv')
  })
  await api(page, 'PUT', `/habits/${id}/days/${today}`, { count: 1 })
  const reloaded = page.waitForResponse('**/api/habits')
  await show(page, true)
  await reloaded
  await expect(page.getByLabel('Name')).toHaveValue('Half typed')
  await page.keyboard.press('Escape')
  await expect(run(page, 'Mark as not done')).toBeVisible()

  await navigate(page, 'Groups')
  await expect(page.getByText('No groups yet')).toBeVisible()
  await show(page, false)
  await api(page, 'POST', '/groups', { name: 'Family' })
  await show(page, true)
  await expect(page.getByRole('link', { name: 'Family' })).toBeVisible()
})

import type { Page } from '@playwright/test'
import { api, day, expect, navigate, register, test } from './fixtures'

/** Adds a habit that ran for some days up to yesterday. */
async function ranFor(page: Page, days: number, name: string, rule: object) {
  const joined_on = day(days)
  const entries =
    'target' in rule ? Object.fromEntries(Array.from({ length: days }, (_, i) => [day(i + 1), rule.target])) : {}
  const habit = { name, emoji: '📚', color: 'teal', joined_on, rules: [{ target: 1, ...rule }], entries }
  await api(page, 'POST', '/me/import', { format: 'habit-tracker', version: 2, habits: [habit] })
  await page.goto('/')
  await expect(page.getByRole('link', { name })).toBeVisible()
}
const reading = (page: Page, action: string) => page.getByRole('button', { name: `Reading: ${action}` })
const message = (page: Page) => page.getByText('30 days in a row: Reading')

test.beforeEach(async ({ page }) => register(page, 'lars'))

test('a check-off that reaches a milestone says so once', async ({ page }) => {
  await ranFor(page, 29, 'Reading', { kind: 'daily', target: 1 })
  await reading(page, 'Mark as done').click()
  await expect(message(page)).toBeVisible()
  await reading(page, 'Mark as not done').click()
  await expect(page.getByRole('link', { name: /Reading.*29 days/ })).toBeVisible()
  await reading(page, 'Mark as done').click()
  await expect(page.getByRole('link', { name: /Reading.*30 days/ })).toBeVisible()
  await expect(message(page)).toHaveCount(1)
  await page.reload()
  await expect(page.getByRole('link', { name: /Reading.*30 days/ })).toBeVisible()
  await expect(message(page)).toHaveCount(0)

  await page.getByRole('link', { name: /Reading/ }).click()
  await expect(page.getByRole('heading', { name: 'Milestones' })).toBeVisible()
  await expect(page.getByRole('listitem').filter({ hasText: '30 days' }).locator('time')).toHaveAttribute(
    'datetime',
    day(),
  )
  await expect(page.getByText('70 days to go')).toBeVisible()
  const upcoming = page.getByRole('listitem').filter({ hasNot: page.locator('time') })
  await expect(upcoming).toHaveText([/^\s*100 days/, /^\s*365 days/, /^\s*730 days/, /^\s*1,?095 days/])
})

test('an entry for a past day that completes the streak stays quiet', async ({ page }) => {
  await ranFor(page, 29, 'Reading', { kind: 'daily', target: 1 })
  const [{ id }] = await api(page, 'GET', '/habits')
  await api(page, 'PUT', `/habits/${id}/days/${day(3)}`, { count: 0 })
  await api(page, 'PUT', `/habits/${id}/days/${day()}`, { count: 1 })
  await page.reload()
  await page.locator(`[data-day="${day(3)}"]`).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('button', { name: 'Add one' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog).toBeHidden()
  await expect(page.getByRole('link', { name: /Reading.*30 days/ })).toBeVisible()
  await expect(message(page)).toHaveCount(0)
})

test('fast taps on a counter, then another page', async ({ page }) => {
  await ranFor(page, 29, 'Reading', { kind: 'daily', target: 2 })
  await page.route('**/days/*', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 300))
    await route.continue()
  })
  for (let i = 0; i < 3; i++) await page.getByRole('button', { name: /Reading: Add one/ }).click()
  await navigate(page, 'Groups')
  await expect(message(page)).toHaveCount(1)
})

test('without a connection it comes with the answer, in one of two tabs', async ({ page, context }) => {
  await ranFor(page, 29, 'Reading', { kind: 'daily', target: 1 })
  const other = await context.newPage()
  await other.goto('/')
  await expect(reading(other, 'Mark as done')).toBeVisible()
  await context.setOffline(true)
  await reading(page, 'Mark as done').click()
  await expect(other.getByText('Not sent yet')).toBeVisible()
  await expect(message(page)).toHaveCount(0)
  await navigate(page, 'Groups')
  await context.setOffline(false)
  await expect(page.getByText('No groups yet')).toBeVisible()
  await expect(other.getByRole('link', { name: /Reading.*30 days/ })).toBeVisible()
  await expect(other.getByText('Not sent yet')).toBeHidden()
  const shown = async () => (await message(page).count()) + (await message(other).count())
  await expect.poll(shown).toBe(1)
  await page.waitForTimeout(1000) // the other tab must not follow
  expect(await shown()).toBe(1)
})

test('a habit to quit says so when the Today page opens', async ({ page }) => {
  await ranFor(page, 30, 'Smoking', { kind: 'quit' })
  const clean = page.getByText('30 clean days: Smoking')
  await expect(clean).toBeVisible()
  await page.reload()
  await expect(page.getByRole('link', { name: /Smoking.*30 days/ })).toBeVisible()
  await expect(clean).toHaveCount(0)
})

test('several at once share one message', async ({ page }) => {
  const names = ['Reading', 'Running', 'Yoga']
  for (const name of names) await ranFor(page, 29, name, { kind: 'daily', target: 1 })
  for (const name of names) {
    await page.getByRole('button', { name: `${name}: Mark as done` }).click()
    await expect(page.getByText(`30 days in a row: ${name}`)).toBeVisible()
    await page.waitForTimeout(1500)
  }
  await expect(page.locator('[data-sonner-toast]')).toHaveCount(1)
  // Still there after the time of the first one is over.
  await page.waitForTimeout(3000)
  for (const name of names) await expect(page.getByText(`30 days in a row: ${name}`)).toBeVisible()
  await expect(page.locator('[data-sonner-toast]')).toHaveCount(0, { timeout: 10_000 })
})

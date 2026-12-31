import type { Page } from '@playwright/test'
import { api, day, expect, habit, navigate, register, test } from './fixtures'

test.beforeEach(async ({ page }) => register(page, 'lars'))

/** Four habits that started 5 weeks ago: one done daily, one never, one weekly and one to quit. */
const addHistory = (page: Page) => {
  const joined_on = day(35)
  const entries = Object.fromEntries(Array.from({ length: 35 }, (_, i) => [day(i + 1), 1]))
  const old = `${Number(day().slice(0, 4)) - 2}-06-01`
  const make = (name: string, rule: object, days: object) => ({
    name,
    emoji: '🏃',
    color: 'blue',
    joined_on,
    rules: [{ kind: 'daily', target: 1, ...rule }],
    entries: days,
  })
  return api(page, 'POST', '/me/import', {
    format: 'habit-tracker',
    version: 1,
    habits: [
      make('Run', {}, { ...entries, [old]: 1 }),
      make('Read', {}, {}),
      make('Gym', { kind: 'weekly', times: 2 }, { [day(7)]: 1, [day(35)]: 1 }),
      make('No smoking', { kind: 'quit' }, { [day(3)]: 1 }),
    ],
  })
}

test('the statistics cover all habits', async ({ page, isMobile }) => {
  await navigate(page, 'Statistics')
  await expect(page.getByRole('heading', { name: 'Nothing to show yet' })).toBeVisible()
  await addHistory(page)
  await page.reload()

  const cell = (d: string) => page.locator(`[data-day="${d}"]`)
  await expect(cell(day(7))).toHaveAttribute('fill-opacity', '0.52') // 2 of 3
  if (!isMobile) {
    await cell(day(7)).hover()
    await expect(page.getByText('2 of 3')).toBeVisible()
  }
  await expect(page.getByRole('heading', { name: 'By weekday' })).toBeVisible()
  await expect(page.getByRole('main').getByRole('link', { name: 'Gym' })).toHaveAttribute('href', /^\/habits\//)

  const year = Number(day().slice(0, 4)) - 2
  await page.getByRole('combobox', { name: 'Period' }).click()
  await page.getByRole('option', { name: String(year) }).click()
  await expect(cell(`${year}-06-01`)).toHaveAttribute('fill-opacity', '1')
  await expect(page.getByRole('img', { name: 'Year grid, days with entries: 1', exact: true })).toBeVisible()
})

test('a habit shows its weekdays', async ({ page }) => {
  await addHistory(page)
  const ids = Object.fromEntries(
    (await api(page, 'GET', '/habits')).map((h: { id: string; name: string }) => [h.name, h.id]),
  )
  const values = async (name: string) => {
    await page.goto(`/habits/${ids[name]}`)
    await expect(page.getByRole('heading', { name })).toBeVisible()
    await expect(page.getByRole('heading', { name: 'By weekday' })).toBeVisible()
    return (await page.locator('dl.grid-cols-7 dd').allInnerTexts()).filter((text) => !['0', '0 %'].includes(text))
  }
  expect(await values('Gym')).toEqual(['100 %'])
  expect(await values('No smoking')).toEqual(['1'])

  const { id } = await api(page, 'POST', '/habits', habit('New'))
  await page.goto(`/habits/${id}`)
  await expect(page.getByRole('heading', { name: 'New' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'By weekday' })).toHaveCount(0)
})

test('the statistics fit a narrow phone in German', async ({ page }) => {
  await addHistory(page)
  await page.evaluate(() => localStorage.setItem('locale', 'de'))
  await page.setViewportSize({ width: 360, height: 740 })
  await page.goto('/stats')
  await expect(page.getByRole('heading', { name: 'Nach Wochentag' })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(360)
  const cut = await page
    .locator('nav:visible span.truncate')
    .evaluateAll((labels) => labels.filter((l) => l.scrollWidth > l.clientWidth).map((l) => l.textContent))
  expect(cut).toEqual([])
})

test('without a connection the archive loads later', async ({ page, context }) => {
  await context.setOffline(true)
  await navigate(page, 'Archive')
  await expect(page.getByRole('status').filter({ hasText: 'Loading' })).toBeVisible()
  await context.setOffline(false)
  await expect(page.getByRole('heading', { name: 'The archive is empty' })).toBeVisible()
})

test('without a connection the statistics say so and load later', async ({ page, context }) => {
  await addHistory(page)
  await context.setOffline(true)
  await navigate(page, 'Statistics')
  await expect(page.getByText('The server cannot be reached.')).toBeVisible()
  await context.setOffline(false)
  await expect(page.getByRole('heading', { name: 'By weekday' })).toBeVisible()
})

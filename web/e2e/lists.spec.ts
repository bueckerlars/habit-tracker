import type { Page } from '@playwright/test'
import { api, expect, habit, menu, register, secondPage, test, userMenu } from './fixtures'

/** Adds a habit to the list and sorts it in. */
async function add(page: Page, name: string, time_of_day = '', category = '') {
  const { id } = await api(page, 'POST', '/habits', habit(name))
  await api(page, 'PUT', `/habits/${id}/place`, { time_of_day, category })
}
const order = async (page: Page) => (await api(page, 'GET', '/habits')).map((h: { name: string }) => h.name).join(' ')
const cards = (page: Page) => page.getByRole('button', { name: /: More actions$/ })
const chip = (page: Page, name: string) =>
  page.getByRole('group', { name: 'Filter by category' }).getByRole('button', { name, exact: true })

test.beforeEach(async ({ page }) => register(page, 'lars'))

test('group the habits by time of day and filter them by category', async ({ page }) => {
  await add(page, 'Read', 'evening', 'Quiet')
  await add(page, 'Water')
  await page.reload()
  await page.getByRole('button', { name: 'New habit' }).first().click()
  await page.getByLabel('Name').fill('Run')
  await page.getByLabel('Time of day').click()
  await page.getByRole('option', { name: 'Morning' }).click()
  await expect(page.locator('#categories option')).toHaveAttribute('value', 'Quiet')
  await page.getByLabel('Category (optional)').fill(' Sport ')
  await page.getByRole('button', { name: 'Create' }).click()
  await expect(page.getByRole('heading', { level: 2 })).toHaveText(['Any time', 'Morning', 'Evening'])
  await expect(cards(page)).toHaveCount(3)

  await chip(page, 'Sport').click()
  await expect(cards(page)).toHaveCount(1)
  await page.reload()
  await expect(chip(page, 'Sport')).toHaveAttribute('aria-pressed', 'true')
  await expect(cards(page)).toHaveCount(1)

  // The same category in another spelling, then none at all.
  await menu(page, 'Run', 'Edit')
  await expect(page.getByLabel('Category (optional)')).toHaveValue('Sport')
  await page.getByLabel('Category (optional)').fill('sPORT')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(chip(page, 'sPORT')).toHaveAttribute('aria-pressed', 'true')
  await menu(page, 'Run', 'Edit')
  await page.getByLabel('Category (optional)').fill('')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(chip(page, 'All')).toHaveAttribute('aria-pressed', 'true')
  await expect(cards(page)).toHaveCount(3)

  // Whoever uses the browser next does not see what was chosen.
  await chip(page, 'Quiet').click()
  await userMenu(page, 'Log out')
  await expect(page.getByRole('button', { name: 'Log in', exact: true })).toBeVisible()
  expect(await page.evaluate(() => localStorage.getItem('category'))).toBeFalsy()
})

test('moving stays within a section and keeps hidden habits in place', async ({ page }) => {
  await add(page, 'A', '', 'Sport')
  await add(page, 'B', 'evening', 'sport')
  await add(page, 'C', '', 'Quiet')
  await add(page, 'D', '', 'SPORT')
  await page.reload()
  await expect(page.getByRole('group', { name: 'Filter by category' }).getByRole('button')).toHaveText([
    'All',
    'Quiet',
    'Sport',
  ])
  await chip(page, 'Sport').click()
  await expect(cards(page)).toHaveCount(3)
  await menu(page, 'A', 'Move down')
  await expect(cards(page).first()).toHaveAccessibleName(/^D:/)
  expect(await order(page)).toBe('D B C A')
  await page.getByRole('button', { name: 'B: More actions' }).click()
  await expect(page.getByRole('menuitem', { name: 'Edit' })).toBeVisible()
  await expect(page.getByRole('menuitem', { name: /^Move/ })).toHaveCount(0)
})

test('members of a group habit sort it into their own list', async ({ page, browser, baseURL }) => {
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const run = await api(page, 'POST', `/groups/${group.id}/habits`, habit('Run'))
  await api(page, 'PUT', `/habits/${run.id}/place`, { time_of_day: 'morning', category: 'Sport' })
  const { join_token: token } = await api(page, 'GET', `/groups/${group.id}`)

  const member = await secondPage(browser, baseURL)
  await register(member, 'member')
  await api(member, 'POST', `/join/${token}`)
  await api(member, 'POST', `/habits/${run.id}/membership`)
  await member.goto('/')
  await menu(member, 'Run', 'Time and category…')
  await expect(member.getByLabel('Category (optional)')).toHaveValue('')
  await member.getByLabel('Category (optional)').fill('Duty')
  await member.getByLabel('Time of day').click()
  await member.getByRole('option', { name: 'Evening' }).click()
  await member.getByRole('button', { name: 'Save' }).click()
  await expect(member.getByRole('heading', { name: 'Evening' })).toBeVisible()
  await expect(chip(member, 'Duty')).toBeVisible()
  expect(await api(page, 'GET', '/habits')).toMatchObject([{ time_of_day: 'morning', category: 'Sport' }])
})

test('the filter works without a connection, also with a copy from an older version', async ({ page, context }) => {
  await add(page, 'Read', 'evening', 'Quiet')
  await add(page, 'Run')
  await page.reload()
  await expect(cards(page)).toHaveCount(2)
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready
    while (!navigator.serviceWorker.controller || !(await caches.match('/habits')))
      await new Promise((resolve) => setTimeout(resolve, 50))
  })
  await context.setOffline(true)
  await page.reload()
  await chip(page, 'Quiet').click()
  await expect(cards(page)).toHaveCount(1)
  await page.getByRole('button', { name: 'Read: Mark as done' }).click()
  await expect(page.getByText('Not sent yet')).toBeVisible()

  await page.evaluate(async () => {
    const cache = await caches.open('copies')
    const copy = await (await cache.match('/habits'))!.json()
    for (const h of copy.data) {
      delete h.time_of_day
      delete h.category
    }
    await cache.put('/habits', new Response(JSON.stringify(copy)))
  })
  await page.reload()
  await expect(cards(page)).toHaveCount(2)
})

test('closing the dialog while it saves keeps everything that was entered', async ({ page }) => {
  await page.goto('/')
  const dialog = page.getByRole('dialog')
  const start = async (name: string, category: string) => {
    await page.getByRole('button', { name: 'New habit' }).first().click()
    await dialog.getByLabel('Name').fill(name)
    await dialog.getByLabel('Category').fill(category)
  }
  await page.route('**/api/habits', async (route) => {
    if (route.request().method() === 'POST') await new Promise((resolve) => setTimeout(resolve, 1000))
    await route.continue()
  })
  await start('Run', 'Sport')
  await dialog.getByRole('button', { name: 'Create' }).click()
  await page.keyboard.press('Escape')
  await expect(dialog).toBeHidden()
  await start('Read', 'Books')
  await expect(page.getByText('Run', { exact: true })).toBeAttached() // behind the dialog
  await expect(dialog.getByLabel('Name')).toHaveValue('Read')
  expect(await api(page, 'GET', '/habits')).toMatchObject([{ name: 'Run', category: 'Sport' }])

  // A field that is hidden now does not have to be filled in.
  await dialog.getByLabel('Per tap').fill('')
  await dialog.getByLabel('Schedule').click()
  await page.getByRole('option', { name: 'Quit something' }).click()
  await dialog.getByRole('button', { name: 'Create' }).click()
  await expect(page.getByRole('link', { name: /Read/ })).toBeVisible()
})

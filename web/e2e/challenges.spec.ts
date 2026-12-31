import type { Browser, Page } from '@playwright/test'
import { api, day, expect, habit, register, secondPage, test } from './fixtures'

/** lars owns a group with anna in it. */
async function group(page: Page, browser: Browser, baseURL: string | undefined, anna = 'anna') {
  await register(page, 'lars')
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const { id } = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { join_token } = await api(page, 'GET', `/groups/${id}`)
  const other = await secondPage(browser, baseURL)
  await register(other, anna)
  await api(other, 'POST', `/join/${join_token}`)
  return { id, other }
}

test('reach a goal together and a challenge each', async ({ page, browser, baseURL }) => {
  const { id, other: anna } = await group(page, browser, baseURL)
  const steps = { ...habit('Walk', { target: 1000 }), unit: 'steps', step: 500 }
  const walk = await api(page, 'POST', `/groups/${id}/habits`, steps)
  await api(page, 'PUT', `/habits/${walk.id}/days/${day(0)}`, { count: 1500 })

  await page.goto(`/groups/${id}`)
  await page.getByRole('button', { name: 'New goal' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Name').fill('Around the lake')
  await dialog.getByLabel('Target (steps)').fill('4000')
  await dialog.getByRole('button', { name: 'Create' }).click()
  await expect(dialog).toBeHidden()
  await expect(page.getByRole('progressbar', { name: 'Around the lake' })).toHaveAttribute('aria-valuenow', '1500')
  await expect(page.getByText('1,500 of 4,000 steps')).toBeVisible()
  await expect(page.getByText('30 days left')).toBeVisible()

  await page.getByRole('button', { name: 'New goal' }).click()
  await expect(dialog.getByLabel('Name')).toHaveValue('')
  await dialog.getByRole('button', { name: 'Everyone' }).click()
  await dialog.getByLabel('Last day').fill(day(-1))
  await dialog.getByLabel('Days per person').fill('1')
  await dialog.getByRole('button', { name: 'Create' }).click()
  await expect(page.getByText('Target: 1 of 2 days each')).toBeVisible()

  // Anna joins from there, and what she logs counts for both.
  await anna.goto(`/groups/${id}`)
  await expect(anna.getByRole('button', { name: 'New goal' })).toHaveCount(0)
  await expect(anna.getByRole('button', { name: /Around the lake.*More actions/ })).toHaveCount(0)
  await anna.getByText('Join the habit to be part of it.').first().waitFor()
  await anna.getByRole('button', { name: 'Join' }).first().click()
  await expect(anna.getByLabel('Target per day (steps)')).toHaveValue('1000')
  await anna.getByRole('dialog').getByRole('button', { name: 'Join' }).click()
  await expect(anna.getByRole('button', { name: 'Join' })).toHaveCount(0)
  await expect(anna.getByRole('listitem').filter({ hasText: 'anna (you)' })).toContainText('0 of 1')
  await api(anna, 'PUT', `/habits/${walk.id}/days/${day(0)}`, { count: 2500 })
  await anna.reload()
  await expect(anna.getByText('Reached together')).toBeVisible()
  await expect(anna.getByText('Your part: 2,500 steps · 2 people contributed')).toBeVisible()
  const people = anna.getByRole('listitem').filter({ hasText: '1 of 1' })
  await expect(people).toHaveText([/lars/, /anna/])
  await expect(people.getByRole('img', { name: 'Made it' })).toHaveCount(2)

  // Once it has started, the habit and the kind stay.
  await page.reload()
  await page.getByRole('button', { name: /Around the lake.*More actions/ }).click()
  await page.getByRole('menuitem', { name: 'Edit' }).click()
  await expect(dialog.getByLabel('Group habit')).toHaveCount(0)
  await expect(dialog.getByText('Walk: Shared goal')).toBeVisible()
  await dialog.getByLabel('Target (steps)').fill('8000')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('4,000 of 8,000 steps')).toBeVisible()

  await page.getByRole('button', { name: /Around the lake.*More actions/ }).click()
  await page.getByRole('menuitem', { name: 'Delete' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('Around the lake')).toHaveCount(0)

  // The server only takes the date of today, so the end is moved in the answer.
  await page.route(`**/api/groups/${id}`, async (route) => {
    const response = await route.fetch()
    const json = await response.json()
    Object.assign(json.challenges[0], { from: day(2), until: day(1) })
    json.challenges[0].people[1].days = 0
    await route.fulfill({ response, json })
  })
  await page.reload()
  await expect(page.getByText('1 of 2 made it')).toBeHidden()
  await page.getByText('Ended (1)').click()
  await expect(page.getByText('1 of 2 made it')).toBeVisible()
})

test('a goal that was deleted on another device goes away', async ({ page, browser, baseURL }) => {
  const { id } = await group(page, browser, baseURL)
  const walk = await api(page, 'POST', `/groups/${id}/habits`, habit('Walk'))
  const goal = { habit_id: walk.id, kind: 'everyone', from: day(), until: day(), target: 1 }
  for (const name of ['First', 'Second']) await api(page, 'POST', `/groups/${id}/challenges`, { ...goal, name })
  await page.goto(`/groups/${id}`)
  await expect(page.getByText('Target: 1 of 1 day each')).toHaveCount(2)
  const { challenges } = await api(page, 'GET', `/groups/${id}`)
  for (const c of challenges) await api(page, 'DELETE', `/groups/${id}/challenges/${c.id}`)

  await page.getByRole('button', { name: /First.*More actions/ }).click()
  await page.getByRole('menuitem', { name: 'Delete' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByRole('heading', { name: 'First' })).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Second' })).toHaveCount(0)
})

test('long names and numbers fit on a small phone in German', async ({ page, browser, baseURL }) => {
  const long = 'Donaudampfschifffahrtsgesellschaft_30'.slice(0, 30)
  const { id, other } = await group(page, browser, baseURL, long)
  const name = 'Spaziergangsschrittzählergemeinschaftsgewohnheitsherausforder'.slice(0, 60)
  const walk = await api(page, 'POST', `/groups/${id}/habits`, {
    ...habit(name, { target: 100_000 }),
    unit: 'Übungssätze!',
  })
  const quit = await api(page, 'POST', `/groups/${id}/habits`, {
    ...habit('Nicht rauchen', { kind: 'quit' }),
    emoji: '🚭',
    color: 'teal',
  })
  for (const h of [walk, quit]) await api(other, 'POST', `/habits/${h.id}/membership`)
  for (const p of [page, other]) await api(p, 'PUT', `/habits/${walk.id}/days/${day(0)}`, { count: 100_000 })
  const add = (data: object) => api(page, 'POST', `/groups/${id}/challenges`, { name: '', ...data })
  const running = { from: day(20), until: day(-344) }
  await add({ habit_id: walk.id, kind: 'together', ...running, target: 1_000_000_000 })
  await add({ habit_id: walk.id, kind: 'everyone', ...running, target: 200, name: name.toUpperCase().slice(0, 60) })
  await add({ habit_id: quit.id, kind: 'everyone', from: day(-300), until: day(-400), target: 90 })

  await page.evaluate(() => localStorage.setItem('locale', 'de'))
  await page.setViewportSize({ width: 360, height: 740 })
  await page.goto(`/groups/${id}`)
  await expect(page.getByText('200.000 von 1.000.000.000 Übungssätze!')).toBeVisible()
  await expect(page.getByText('Ziel: je 90 von 101 Tagen ohne Rückfall')).toBeVisible()
  const fits = () => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)
  expect(await fits()).toBe(true)

  await page.getByRole('button', { name: 'Neues Ziel' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByLabel('Ziel (Übungssätze!)')).toBeVisible()
  expect(await dialog.evaluate((e) => e.scrollWidth <= e.clientWidth)).toBe(true)
  await dialog.getByLabel('Gemeinsame Gewohnheit').click()
  await page.getByRole('option', { name: 'Nicht rauchen' }).click()
  await expect(dialog.getByRole('button', { name: 'Gemeinsam', exact: true })).toBeDisabled()
  await expect(dialog.getByRole('button', { name: 'Jede Person', pressed: true })).toBeVisible()
  await expect(dialog.getByLabel('Tage pro Person')).toBeVisible()
})

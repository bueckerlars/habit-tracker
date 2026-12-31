import { api, day, expect, habit, menu, register, test } from './fixtures'

test.beforeEach(async ({ page }) => register(page, 'lars'))

test('pause one habit, then end the break', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'POST', '/habits', habit('Read'))
  await api(page, 'PUT', `/habits/${id}/days/${day(3)}`, { count: 1 })
  await page.reload()
  await menu(page, 'Run', 'Break…')
  await page.getByLabel('First day').fill(day(2))
  await page.getByRole('button', { name: 'Add break' }).click()
  await expect(page.getByRole('dialog')).toBeHidden()
  await expect(page.getByRole('heading', { name: 'Not due today' })).toBeVisible()
  await expect(page.getByRole('link', { name: /Run.*1 day.*Paused/ })).toBeVisible()
  await expect(page.getByRole('link', { name: /Read.*Every day/ })).toBeVisible()
  await expect(page.getByText('All habits are paused.')).toHaveCount(0)

  // Logging still works and counts.
  await page.getByRole('button', { name: 'Run: Mark as done' }).click()
  await expect(page.getByRole('link', { name: /Run.*2 days.*Paused/ })).toBeVisible()

  await page.getByRole('link', { name: /Run/ }).click()
  await expect(page.getByRole('heading', { name: 'Run' })).toBeVisible()
  await expect(page.getByText('Paused')).toHaveCount(2) // the status and the legend of the grid
  await menu(page, 'Run', 'Break…')
  await page.getByRole('button', { name: /^End break/ }).click()
  await expect(page.getByRole('dialog')).toBeHidden()
  await expect(page.getByText('Paused')).toHaveCount(1)
  await menu(page, 'Run', 'Break…')
  await page.getByRole('button', { name: /^Delete break/ }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('Paused')).toHaveCount(0)
  expect(await api(page, 'GET', '/breaks')).toEqual([])
})

test('pause everything and resume with one tap', async ({ page }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'POST', '/habits', habit('Read'))
  await page.reload()
  await page.getByRole('button', { name: 'Break for all habits' }).click()
  await page.getByLabel('First day').fill(day(1))
  await page.getByLabel('Last day').fill(day(-7))
  await page.getByRole('button', { name: 'Add break' }).click()
  await expect(page.getByText('All habits are paused.')).toBeVisible()
  await page.getByRole('button', { name: 'End break' }).click()
  await expect(page.getByText('All habits are paused.')).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Not due today' })).toHaveCount(0)
  expect(await api(page, 'GET', '/breaks')).toMatchObject([{ habit_id: '', from: day(1), until: day(1) }])
})

test('the group sees who is on a break', async ({ page }) => {
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { id } = await api(page, 'POST', `/groups/${group.id}/habits`, habit('Run'))
  await api(page, 'POST', '/breaks', { habit_id: id, from: day(0), until: '' })
  await page.goto(`/groups/${group.id}`)
  await expect(page.getByRole('link', { name: /lars.*Paused/ })).toBeVisible()
})

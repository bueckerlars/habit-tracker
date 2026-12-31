import { api, expect, habit, navigate, register, test } from './fixtures'

test('the list is there at once when coming back', async ({ page }) => {
  await register(page, 'lars')
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'POST', '/habits', habit('Read'))
  await page.reload()
  await page.getByRole('link', { name: /Run/ }).click()
  await page.getByRole('button', { name: 'Run: Mark as done' }).click()
  await expect(page.getByRole('button', { name: 'Run: Mark as not done' })).toBeVisible()

  let answer = () => {}
  const held = new Promise<void>((resolve) => (answer = resolve))
  await page.route('**/api/habits', async (route) => {
    await held
    await route.continue()
  })
  await navigate(page, 'Today')
  await expect(page.getByRole('link', { name: /Read/ })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Run: Mark as not done' })).toBeVisible()
  await api(page, 'PUT', `/habits/${id}`, { ...habit('Jog') })
  answer()
  await expect(page.getByRole('link', { name: /Jog/ })).toBeVisible()
})

test('a dialog closes when leaving the page', async ({ page }) => {
  await register(page, 'lars')
  await navigate(page, 'Statistics')
  await navigate(page, 'Today')
  await page.getByRole('button', { name: 'New habit' }).first().click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('heading', { name: 'Statistics' })).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

test('the next person does not see the list of the one before', async ({ page }) => {
  await register(page, 'lars')
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await expect(page.getByRole('link', { name: /Run/ })).toBeVisible()
  await page.getByRole('button', { name: /: User menu$/ }).click()
  await page.getByRole('menuitem', { name: 'Log out' }).click()
  await expect(page.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
  await page.getByRole('link', { name: /account|register/i }).click()
  await page.getByLabel('Username').fill('anna')
  await page.getByLabel('Password').fill('password1')
  await page.route('**/api/habits', () => {}) // never answers
  await page.getByRole('button', { name: 'Create account' }).click()
  await page.getByRole('button', { name: 'Skip setup' }).click()
  await expect(page.getByRole('heading', { name: 'Today' })).toBeVisible()
  await expect(page.getByRole('link', { name: /Run/ })).toHaveCount(0)
})

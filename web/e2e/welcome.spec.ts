import type { Page } from '@playwright/test'
import { api, expect, navigate, password, register, secondPage, signUp, test } from './fixtures'

const button = (page: Page, name: string) => page.getByRole('button', { name, exact: true })
const heading = (page: Page, name: string) => page.getByRole('heading', { name, exact: true })

async function expectNoOverflow(page: Page) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth) // prettier-ignore
  expect(overflow).toBe(0)
}

/** Opens registration and returns a group link. */
async function groupLink(admin: Page, name: string) {
  await api(admin, 'PUT', '/admin/mode', { mode: 'open' })
  const { id } = await api(admin, 'POST', '/groups', { name })
  return `/join/${(await api(admin, 'GET', `/groups/${id}`)).join_token}`
}

test('the first admin sets up a profile, habits and a group', async ({ page }) => {
  await signUp(page, 'lars', '/feed')
  await expect(page.getByRole('navigation')).toHaveCount(0)
  await page.getByLabel('Description').fill('Runs before breakfast')
  await expectNoOverflow(page)
  await button(page, 'Next').click()

  await expect(heading(page, 'Your first habits')).toBeFocused()
  await expectNoOverflow(page)
  await page.getByRole('button', { name: 'Drink water' }).click()
  await expect(page.getByLabel('Target per day')).toHaveValue('8')
  await page.getByLabel('Name').fill('Drink a large pot of green tea every single afternoon')
  await button(page, 'Create').click()
  await expect(page.getByRole('listitem').filter({ hasText: 'Drink a large pot' })).toBeVisible()
  await button(page, 'Create your own').click()
  await expect(page.getByLabel('Name')).toHaveValue('')
  await page.getByLabel('Name').fill('Guitar')
  await button(page, 'Create').click()
  await expect(page.getByRole('listitem')).toHaveCount(2)
  await button(page, 'Next').click()

  await button(page, 'New group').click()
  await page.getByLabel('Name').fill('Crew')
  await button(page, 'Create').click()
  await expect(page.getByRole('textbox', { name: 'Copy' })).toHaveValue(/\/join\/\w+$/)
  await expectNoOverflow(page)
  await button(page, 'Back').click()
  await expect(page.getByRole('listitem')).toHaveCount(2)
  await button(page, 'Next').click()
  await expect(page.getByRole('textbox', { name: 'Copy' })).toBeVisible()
  await button(page, 'Go to registration').click()
  await expect(page.getByRole('combobox', { name: 'Registration' })).toHaveText('Closed')

  const user = (await api(page, 'GET', '/status')).user
  expect(user).toMatchObject({ welcomed: true, description: 'Runs before breakfast' })
  await page.goto('/welcome')
  await expect(page).toHaveURL(/\/$/)
})

test('a group link survives registration and a reload, and joining asks first', async ({ page, browser, baseURL }) => {
  await register(page, 'lars')
  const link = await groupLink(page, 'Morning crew')
  const anna = await secondPage(browser, baseURL)
  await signUp(anna, 'anna', `/register?next=${link}`)
  await button(anna, 'Skip').click()
  await button(anna, 'Skip').click()
  await anna.reload()
  await expect(heading(anna, 'Join “Morning crew”?')).toBeVisible()
  await expect(anna.getByText('Everything else stays private.')).toBeVisible()
  await expect(button(anna, 'Go to registration')).toHaveCount(0)
  expect(await api(anna, 'GET', '/groups')).toEqual([])
  await button(anna, 'Join').click()
  await expect(heading(anna, 'Morning crew')).toBeVisible()

  // Whoever skips the question is not asked again.
  const bob = await secondPage(browser, baseURL)
  await signUp(bob, 'bob', `/register?next=${link}`)
  await button(bob, 'Skip').click()
  await button(bob, 'Skip').click()
  await expect(heading(bob, 'Join “Morning crew”?')).toBeVisible()
  await button(bob, 'Skip').click()
  await expect(heading(bob, 'Today')).toBeVisible()
  expect(await api(bob, 'GET', '/groups')).toEqual([])
})

test('the start comes back until it is skipped, then on no device', async ({ page, browser, baseURL }) => {
  await signUp(page, 'lars')
  await button(page, 'Skip').click()
  await page.reload()
  await expect(heading(page, 'Your first habits')).toBeVisible()
  await page.goto('/groups')
  await expect(heading(page, 'Welcome, lars')).toBeVisible()
  await button(page, 'Skip setup').click()
  await expect(heading(page, 'Groups')).toBeVisible()
  await page.reload()
  await expect(heading(page, 'Groups')).toBeVisible()

  const phone = await secondPage(browser, baseURL)
  await phone.goto('/')
  await phone.getByLabel('Username').fill('lars')
  await phone.getByLabel('Password').fill(password)
  await phone.getByRole('button', { name: 'Log in', exact: true }).click()
  await expect(heading(phone, 'Today')).toBeVisible()
})

test('a failing server traps nobody in the start', async ({ page }) => {
  await signUp(page, 'lars')
  await page.route('**/api/me/**', (route) => route.abort())
  await page.getByLabel('Description').fill('Runs')
  await button(page, 'Next').click()
  await expect(page.getByText('The server cannot be reached.')).toBeVisible()
  await page.getByText('The server cannot be reached.').hover({ force: true }) // the message must not hold up the button
  await button(page, 'Skip setup').click({ timeout: 2000 })
  await expect(heading(page, 'Today')).toBeVisible()
  await navigate(page, 'Groups')
  await expect(heading(page, 'Groups')).toBeVisible()
})

test('the requested address cannot lead out of the app', async ({ page, baseURL }) => {
  await signUp(page, 'lars', '/register?next=//example.com')
  await button(page, 'Skip setup').click()
  await expect(heading(page, 'Today')).toBeVisible()
  for (const next of ['//example.com', '/\\example.com', '/\t/example.com', 'https://example.com']) {
    await page.context().clearCookies()
    await page.goto(`/login?next=${encodeURIComponent(next)}`)
    await page.getByLabel('Username').fill('lars')
    await page.getByLabel('Password').fill(password)
    await page.getByRole('button', { name: 'Log in', exact: true }).click()
    await expect(heading(page, 'Today')).toBeVisible()
    expect(page.url()).toBe(`${baseURL}/`)
  }
})

test('a template fills the form of a new habit', async ({ page }) => {
  await register(page, 'lars')
  await button(page, 'New habit').first().click()
  await page.getByLabel('Description').fill('Without the lift')
  await button(page, 'Start from a template').click()
  await page.getByRole('menuitem', { name: 'Exercise' }).click()
  await expect(page.getByLabel('Name')).toHaveValue('Exercise')
  await expect(page.getByLabel('How many times per week?')).toHaveValue('3')
  await expect(page.getByLabel('Description')).toHaveValue('Without the lift')
  await button(page, 'Create').click()
  await expect(page.getByRole('link', { name: /Exercise/ })).toBeVisible()
})

import type { Page } from '@playwright/test'
import { api, day, expect, habit, menu, register, secondPage, test } from './fixtures'

const grid = (page: Page, clean: number, relapses: number) =>
  page.getByRole('img', { name: `Year grid, clean days: ${clean}, relapses: ${relapses}` })
const relapse = (page: Page, action: string) => page.getByRole('button', { name: `No smoking: ${action}` })

/** Adds a habit to quit that started some days ago. */
const quitSince = (page: Page, ago: number) =>
  api(page, 'POST', '/me/import', {
    format: 'habit-tracker',
    version: 1,
    habits: [
      { name: 'No smoking', emoji: '🚭', color: 'teal', joined_on: day(ago), rules: [{ kind: 'quit', target: 1 }] },
    ],
  })

test('start quitting and log the last relapse from before', async ({ page }) => {
  await register(page, 'lars')
  await page.getByRole('button', { name: 'New habit' }).first().click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Reminder').fill('20:00') // must not come along
  await dialog.getByRole('button', { name: 'Start from a template' }).click()
  await page.getByRole('menuitem', { name: 'No smoking' }).click()
  await expect(dialog.getByText('Did you stop earlier?')).toBeVisible()
  await expect(dialog.getByLabel('Reminder')).toHaveCount(0)
  await expect(dialog.getByLabel('Target per day')).toHaveCount(0)
  await dialog.getByRole('button', { name: 'Create' }).click()

  await expect(page.getByRole('heading', { name: 'Quitting' })).toBeVisible()
  await expect(page.getByRole('link', { name: /No smoking.*0 days/ })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Break' })).toHaveCount(0) // there is nothing to pause

  await page.locator(`[data-day="${day(5)}"]`).click()
  await dialog.getByRole('switch', { name: 'Relapse on this day' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog).toBeHidden()
  await expect(page.getByRole('link', { name: /No smoking.*4 days/ })).toBeVisible()
  await expect(grid(page, 4, 1)).toBeVisible()

  await menu(page, 'No smoking', 'Edit')
  await expect(dialog.getByLabel('Name')).toHaveValue('No smoking')
  await expect(dialog.getByLabel('Schedule')).toHaveCount(0)
})

test('a relapse can be logged and taken back, also without a connection', async ({ page, context }) => {
  await register(page, 'lars')
  await api(page, 'POST', '/habits', habit('Run'))
  await quitSince(page, 12)
  await page.reload()
  await expect(grid(page, 12, 0)).toBeVisible()
  await relapse(page, 'Log relapse').click()
  await expect(page.getByRole('link', { name: /No smoking.*0 days/ })).toBeVisible()
  await expect(grid(page, 12, 1)).toBeVisible()
  await relapse(page, 'Take back relapse').click()
  await expect(page.getByRole('link', { name: /No smoking.*12 days/ })).toBeVisible()

  await context.setOffline(true)
  await relapse(page, 'Log relapse').click()
  await expect(page.getByText('Not sent yet')).toBeVisible()
  await expect(relapse(page, 'Take back relapse')).toBeVisible()
  await context.setOffline(false)
  await expect(grid(page, 12, 1)).toBeVisible()

  // A break for all habits leaves it alone.
  await api(page, 'POST', '/breaks', { habit_id: '', from: day(3), until: '' })
  await page.reload()
  await expect(page.getByText('All habits are paused.')).toBeVisible()
  await expect(grid(page, 12, 1)).toBeVisible()
})

test('a group quits together', async ({ page, browser, baseURL }) => {
  await register(page, 'lars')
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const { id } = await api(page, 'POST', '/groups', { name: 'Crew' })
  const { join_token } = await api(page, 'GET', `/groups/${id}`)
  await api(page, 'POST', `/groups/${id}/habits`, { ...habit('No smoking', { kind: 'quit' }), emoji: '🚭' })
  const anna = await secondPage(browser, baseURL)
  await register(anna, 'anna')
  await api(anna, 'POST', `/join/${join_token}`)
  await quitSince(anna, 12)
  await api(anna, 'POST', '/habits', habit('No smoking')) // the same name, but not something to quit

  await anna.goto(`/groups/${id}`)
  await anna.getByRole('button', { name: 'Join' }).click()
  const previous = anna.getByRole('dialog').getByRole('button', { name: /No smoking/ })
  await expect(previous).toHaveCount(1)
  await expect(previous).toContainText('0 relapses')
  await previous.click()
  await expect(anna.getByRole('link', { name: /anna \(you\).*12 clean days/ })).toBeVisible()

  await page.goto(`/groups/${id}`)
  await page.getByRole('link', { name: /anna.*12 clean days/ }).click()
  await expect(page.getByText('Clean days')).toBeVisible()
  await expect(grid(page, 12, 0)).toBeVisible()
})

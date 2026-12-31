import { api, expect, habit, navigate, register, test } from './fixtures'

test('the tab is named after the page', async ({ page }) => {
  await register(page, 'lars')
  await expect(page).toHaveTitle('Today · Habit Tracker')
  await api(page, 'POST', '/habits', habit('Run'))
  await navigate(page, 'Statistics')
  await expect(page).toHaveTitle('Statistics · Habit Tracker')
  await navigate(page, 'Today')
  await page.getByRole('link', { name: /Run/ }).click()
  await expect(page).toHaveTitle('Run · Habit Tracker')
  await navigate(page, 'Groups')
  await expect(page).toHaveTitle('Groups · Habit Tracker')
})

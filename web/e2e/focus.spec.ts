import { api, expect, habit, navigate, openSettings, register, test } from './fixtures'

test('the heading of a new page takes the focus', async ({ page }) => {
  await register(page, 'lars')
  await api(page, 'POST', '/habits', habit('Run'))
  await navigate(page, 'Statistics')
  await expect(page.getByRole('heading', { name: 'Statistics' })).toBeFocused()
  await navigate(page, 'Today')
  await page.getByRole('link', { name: /Run/ }).click()
  await expect(page.getByRole('heading', { name: 'Run' })).toBeFocused() // only there once the habit is loaded
})

test('another section of the settings leaves the focus where it is', async ({ page, isMobile }) => {
  test.skip(isMobile, 'phones show one section at a time')
  await register(page, 'lars')
  await openSettings(page, 'Notifications')
  await expect(
    page.getByRole('navigation', { name: 'Settings' }).getByRole('link', { name: 'Notifications' }),
  ).toBeFocused()
})

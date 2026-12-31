import { api, day, expect, habit, register, test } from './fixtures'

const failure = { status: 500, json: { error: 'server_error' } }

test('every page shows that it loads and offers another try when that fails', async ({ page }) => {
  await register(page, 'lars')
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { join_token: token } = await api(page, 'GET', `/groups/${group.id}`)
  const year = day().slice(0, 4)
  const pages = [
    ['/', '**/api/habits', page.getByRole('link', { name: /Run/ })],
    [`/habits/${id}?day=${day()}`, '**/api/habits/*', page.getByRole('dialog')], // the day still opens
    ['/archive', '**/api/habits?archived=1', page.getByText('The archive is empty')],
    ['/stats', '**/api/stats', page.getByRole('combobox', { name: 'Period' })],
    [`/review/${year}`, '**/api/review/*', page.getByText(`Nothing in ${year}`)],
    ['/feed', '**/api/feed?*', page.getByText('No photos yet')],
    ['/notifications', '**/api/news/read', page.getByText('Nothing new yet')],
    ['/groups', '**/api/groups', page.getByRole('link', { name: /Runners/ })],
    [`/groups/${group.id}`, '**/api/groups/*', page.getByRole('heading', { name: 'Runners' })],
    [`/join/${token}`, '**/api/join/*', page.getByRole('button', { name: 'Join' })],
    ['/settings/users', '**/api/admin', page.getByRole('button', { name: 'lars: More actions' })],
    ['/settings/security', '**/api/me/sessions', page.getByText('This device')],
  ] as const
  for (const [path, request, content] of pages) {
    await test.step(path, async () => {
      let answer = () => {}
      const waiting = new Promise<void>((resolve) => (answer = resolve))
      await page.route(request, async (route) => {
        await waiting
        await route.fulfill(failure)
      })
      await page.goto(path)
      await expect(page.getByRole('status').filter({ hasText: 'Loading' })).toBeVisible()
      answer()
      const retry = page.getByRole('button', { name: 'Try again' })
      await expect(retry).toBeVisible()
      await page.unroute(request)
      await retry.click()
      await expect(content).toBeVisible()
      await expect(retry).toHaveCount(0)
    })
  }
})

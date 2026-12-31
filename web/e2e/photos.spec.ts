import type { Page } from '@playwright/test'
import { api, day, expect, habit, menu, navigate, register, secondPage, test } from './fixtures'

async function choose(page: Page, button: string, name: string, buffer: Buffer) {
  const chooser = page.waitForEvent('filechooser')
  await page.getByRole('button', { name: button }).click()
  await (await chooser).setFiles({ name, mimeType: 'image/png', buffer })
}

test('add, share, replace and remove a photo', async ({ page, browser, baseURL }) => {
  await register(page, 'lars')
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { join_token } = await api(page, 'GET', `/groups/${group.id}`)
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await expect(page.getByRole('button', { name: 'Add photo' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Run: Mark as done' }).click()
  await choose(page, 'Add photo', 'broken.png', Buffer.from('no picture'))
  await expect(page.getByText('This picture cannot be used.')).toBeVisible()
  // 2400 × 1200 pixels must be shrunk before the upload
  const large = await page.evaluate(() => {
    const canvas = document.createElement('canvas')
    canvas.width = 2400
    canvas.height = 1200
    const context = canvas.getContext('2d')!
    context.fillStyle = 'teal'
    context.fillRect(0, 0, 2400, 1200)
    return canvas.toDataURL('image/png').split(',')[1]!
  })
  await choose(page, 'Add photo', 'large.png', Buffer.from(large, 'base64'))
  const thumbnail = page.getByRole('img', { name: 'Run: Photo' })
  await expect.poll(() => thumbnail.evaluate((img: HTMLImageElement) => [img.naturalWidth, img.naturalHeight])).toEqual([1600, 800]) // prettier-ignore

  await menu(page, 'Run', 'Share')
  await expect(page.getByText('including all photos and comments')).toBeVisible()
  await page.getByRole('switch', { name: 'Runners' }).click()
  await page.getByRole('button', { name: 'Save' }).click()

  const anna = await secondPage(browser, baseURL)
  await register(anna, 'anna')
  await api(anna, 'POST', `/join/${join_token}`)
  await anna.goto(`/groups/${group.id}`)
  await anna.getByRole('button', { name: 'lars: Photo' }).click()
  await expect(anna.getByRole('dialog').getByRole('img', { name: 'Photo' })).toBeVisible()
  await expect(anna.getByRole('button', { name: /photo/ })).toHaveCount(0) // nothing to change

  await anna.keyboard.press('Escape')
  await navigate(anna, 'Feed')
  await expect(anna.getByRole('img', { name: 'lars, Run: Photo' })).toBeVisible()
  await anna.getByRole('button', { name: 'React' }).click()
  await anna.getByRole('menuitem', { name: '💪' }).click()
  await expect(anna.getByRole('button', { name: '💪 anna' })).toBeVisible()
  await expect(anna.getByLabel('Write a comment')).toHaveCount(0)
  await anna.getByRole('button', { name: 'lars: Comments (0)' }).click()
  await expect(anna.getByLabel('Write a comment')).toBeFocused()
  await anna.getByLabel('Write a comment').fill('Fast!')
  await anna.getByRole('button', { name: 'Send' }).click()
  await expect(anna.getByRole('button', { name: 'lars: Comments (1)' })).toBeVisible()
  await expect(anna.getByText('Fast!')).toBeVisible()
  await anna.getByRole('link', { name: 'Run' }).click()
  await expect(anna).toHaveURL(`/groups/${group.id}/habits/${id}/1`)
  await expect(anna.getByRole('heading', { name: 'Run', level: 1 })).toBeVisible()

  // the owner gets a hint until they looked
  await page.goto('/')
  const hint = page.getByRole('navigation').getByRole('img', { name: 'New' })
  await expect(hint.filter({ visible: true })).toBeVisible()
  await page
    .getByRole('link', { name: /Notifications/ })
    .filter({ visible: true })
    .click()
  const news = page.getByRole('main').getByRole('list').first()
  await expect(news.getByRole('listitem')).toHaveText([/anna\s+commented: Fast!/, /anna\s+reacted with 💪/])
  await expect(news.getByRole('img', { name: 'New' })).toHaveCount(2)
  await expect(hint).toHaveCount(0)
  // it leads to the post in the feed
  await news.getByRole('link', { name: /Fast!/ }).click()
  await expect(page.getByRole('img', { name: 'lars, Run: Photo' })).toBeInViewport()
  await expect(page.getByText('Fast!')).toBeVisible()
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Run: Photo' })).toBeVisible()
  await expect(hint).toHaveCount(0)

  await page.getByRole('button', { name: 'Run: Photo' }).click()
  const photo = page.getByRole('dialog').getByRole('img', { name: 'Photo' })
  const before = await photo.getAttribute('src')
  await choose(page, 'Replace photo', 'other.png', await page.screenshot())
  await page.getByRole('alertdialog').getByRole('button', { name: 'Replace photo' }).click()
  await expect(photo).not.toHaveAttribute('src', before!)
  await page.getByRole('button', { name: 'Remove photo' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Remove' }).click()
  await expect(photo).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('button', { name: 'Add photo' })).toBeVisible()
  expect((await api(page, 'GET', `/habits/${id}/entries/1/${day(0)}`)).count).toBe(1)
})

test('a notification leads to its post, however far down or outside of the feed', async ({
  page,
  browser,
  baseURL,
}) => {
  await register(page, 'lars')
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { join_token } = await api(page, 'GET', `/groups/${group.id}`)
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'PUT', `/habits/${id}/shares`, { group_ids: [group.id] })
  const image = (await page.screenshot({ type: 'jpeg', clip: { x: 0, y: 0, width: 200, height: 200 } })).toString(
    'base64',
  )
  // the newest upload comes first, so the post of day 1 ends up on the second page
  for (let ago = 1; ago <= 22; ago++) {
    await api(page, 'PUT', `/habits/${id}/days/${day(ago)}`, { count: 1 })
    await api(page, 'PUT', `/habits/${id}/entries/1/${day(ago)}/photo`, { image })
  }
  await api(page, 'PUT', `/habits/${id}/days/${day(0)}`, { count: 1 })
  const anna = await secondPage(browser, baseURL)
  await register(anna, 'anna')
  await api(anna, 'POST', `/join/${join_token}`)
  await api(anna, 'POST', `/habits/${id}/entries/1/${day(1)}/comments`, { text: 'Far down' })
  await api(anna, 'POST', `/habits/${id}/entries/1/${day(0)}/comments`, { text: 'No photo' })

  for (const text of ['Far down', 'No photo']) {
    await navigate(page, 'Notifications')
    await page.getByRole('link', { name: text }).click()
    await expect(page).toHaveURL(/\/feed\?post=/)
    const post = page.locator('[data-wanted]')
    await expect(post.getByText(text)).toBeVisible()
    await expect(post.getByRole('heading', { name: 'Run' })).toBeInViewport()
  }
})

test('reply to a comment and like it', async ({ page, browser, baseURL }) => {
  await register(page, 'lars')
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { join_token } = await api(page, 'GET', `/groups/${group.id}`)
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'PUT', `/habits/${id}/shares`, { group_ids: [group.id] })
  await api(page, 'PUT', `/habits/${id}/days/${day(0)}`, { count: 1 })
  const image = (await page.screenshot({ type: 'jpeg', clip: { x: 0, y: 0, width: 200, height: 200 } })).toString(
    'base64',
  )
  await api(page, 'PUT', `/habits/${id}/entries/1/${day(0)}/photo`, { image })
  const anna = await secondPage(browser, baseURL)
  await register(anna, 'anna')
  await api(anna, 'POST', `/join/${join_token}`)
  await api(anna, 'POST', `/habits/${id}/entries/1/${day(0)}/comments`, { text: 'Fast!' })

  await navigate(page, 'Feed')
  await page.getByRole('button', { name: 'anna: Like (0)' }).click()
  await expect(page.getByRole('button', { name: 'anna: Like (1)', pressed: true })).toBeVisible()
  await page.getByRole('button', { name: 'anna: Reply' }).click()
  await expect(page.getByLabel('Write a comment')).toBeFocused()
  await page.getByLabel('Write a comment').click({ trial: true, timeout: 2000 }) // not behind the bottom bar
  await page.getByRole('button', { name: 'Cancel reply' }).click()
  await expect(page.getByLabel('Write a comment')).toHaveCount(0)
  await page.getByRole('button', { name: 'anna: Reply' }).click()
  await expect(page.getByText('Reply to anna')).toBeVisible()
  await page.getByLabel('Write a comment').fill('Thanks')
  await page.getByLabel('Write a comment').press('Enter')
  await expect(page.getByText('@anna Thanks')).toBeVisible()
  await expect(page.getByLabel('Write a comment')).toHaveCount(0)

  // both reach the author of the comment, and lead to the post of someone else
  await navigate(anna, 'Notifications')
  await expect(anna.getByRole('main').getByRole('listitem')).toHaveText([/lars\s+replied to you: Thanks.*Run \(lars\)/, /lars\s+likes your comment: Fast!/]) // prettier-ignore
  await anna.getByRole('link', { name: /Thanks/ }).click()
  await expect(anna.locator('[data-wanted]').getByText('@anna Thanks')).toBeVisible()

  await page.getByRole('button', { name: 'anna: Like (1)' }).click()
  await expect(page.getByRole('button', { name: 'anna: Like (0)' })).toBeVisible()
  await page.getByRole('button', { name: 'anna: Delete comment' }).click()
  await expect(page.getByText('Its replies will be deleted too.')).toBeVisible()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('@anna Thanks')).toHaveCount(0)
})

test('a double tap on a photo in the feed likes it, but never takes the like back', async ({ page }) => {
  await register(page, 'lars')
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'PUT', `/habits/${id}/shares`, { group_ids: [group.id] })
  await api(page, 'PUT', `/habits/${id}/days/${day(0)}`, { count: 1 })
  const image = (await page.screenshot({ type: 'jpeg', clip: { x: 0, y: 0, width: 200, height: 200 } })).toString(
    'base64',
  )
  await api(page, 'PUT', `/habits/${id}/entries/1/${day(0)}/photo`, { image })
  await navigate(page, 'Feed')
  const photo = page.getByRole('img', { name: 'lars, Run: Photo' })
  const like = page.getByRole('button', { name: '❤️ lars' })
  await photo.click()
  await expect(like).toHaveCount(0)
  await photo.dblclick()
  await expect(like).toHaveAttribute('aria-pressed', 'true')
  await photo.dblclick()
  await expect(like).toHaveAttribute('aria-pressed', 'true')
  await like.click()
  await expect(like).toHaveCount(0)
})

test('the feed loads older photos on request', async ({ page }) => {
  await register(page, 'lars')
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await navigate(page, 'Feed')
  await expect(page.getByText('No photos yet')).toBeVisible()
  await api(page, 'PUT', `/habits/${id}/shares`, { group_ids: [group.id] })
  const image = (await page.screenshot({ type: 'jpeg', clip: { x: 0, y: 0, width: 40, height: 40 } })).toString(
    'base64',
  )
  for (let ago = 0; ago < 21; ago++) {
    await api(page, 'PUT', `/habits/${id}/days/${day(ago)}`, { count: 1 })
    await api(page, 'PUT', `/habits/${id}/entries/1/${day(ago)}/photo`, { image })
  }
  await page.reload()
  const photos = page.getByRole('img', { name: 'lars, Run: Photo' })
  await expect(photos).toHaveCount(20)
  await page.getByRole('button', { name: 'Load more' }).click()
  await expect(photos).toHaveCount(21)
  await expect(page.getByRole('button', { name: 'Load more' })).toHaveCount(0)
})

test('a photo from another device is not replaced without asking', async ({ page }) => {
  await register(page, 'lars')
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'PUT', `/habits/${id}/days/${day()}`, { count: 1 })
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Add photo' })).toBeVisible()
  const buffer = await page.screenshot({ type: 'jpeg', clip: { x: 0, y: 0, width: 40, height: 40 } })
  await api(page, 'PUT', `/habits/${id}/entries/1/${day()}/photo`, { image: buffer.toString('base64') })
  const photo = async () => (await api(page, 'GET', `/habits/${id}/entries/1/${day()}`)).photo
  const before = await photo()
  await page.getByLabel('Photo', { exact: true }).setInputFiles({ name: 'a.jpg', mimeType: 'image/jpeg', buffer })
  await expect(page.getByRole('alertdialog')).toBeVisible()
  expect(await photo()).toBe(before)
  await page.getByRole('alertdialog').getByRole('button', { name: 'Replace photo' }).click()
  await expect(page.getByRole('button', { name: 'Run: Photo' })).toBeVisible()
  expect(await photo()).not.toBe(before)
})

test('closing the day during an upload still updates the card', async ({ page }) => {
  await register(page, 'lars')
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'PUT', `/habits/${id}/days/${day()}`, { count: 1 })
  await page.goto('/')
  await page.locator(`[data-day="${day()}"]`).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('button', { name: 'Add photo' })).toBeVisible()
  const buffer = await page.screenshot({ type: 'jpeg', clip: { x: 0, y: 0, width: 40, height: 40 } })
  let finish = () => {}
  const closed = new Promise<void>((resolve) => (finish = resolve))
  await page.route('**/photo', async (route) => {
    await closed
    await route.continue()
  })
  const sent = page.waitForRequest('**/photo')
  await dialog.getByLabel('Photo', { exact: true }).setInputFiles({ name: 'a.jpg', mimeType: 'image/jpeg', buffer })
  await sent
  await page.keyboard.press('Escape')
  await expect(dialog).toHaveCount(0)
  finish()
  await expect(page.getByRole('button', { name: 'Run: Photo' })).toBeVisible()
})

test('a habit that cannot be loaded says so', async ({ page }) => {
  await register(page, 'lars')
  await page.goto('/habits/99')
  await expect(page.getByRole('heading', { name: 'Habit not found' })).toBeVisible()
})

test('a group that does not exist says so', async ({ page }) => {
  await register(page, 'lars')
  await page.goto('/groups/99')
  await expect(page.getByRole('heading', { name: 'Group not found' })).toBeVisible()
  await expect(page.getByRole('status')).toHaveCount(0)
})

test('the group page shows entries that are older than its year', async ({ page }) => {
  await register(page, 'lars')
  const group = await api(page, 'POST', '/groups', { name: 'Runners' })
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'PUT', `/habits/${id}/days/${day()}`, { count: 1 })
  await api(page, 'PUT', `/habits/${id}/days/2024-02-29`, { count: 3 })
  await api(page, 'PUT', `/habits/${id}/shares`, { group_ids: [group.id] })
  await page.goto(`/groups/${group.id}`)
  await page.getByRole('button', { name: 'lars: Comments (0)' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Date').fill('2024-02-29')
  await dialog.getByLabel('Date').blur()
  await expect(dialog.getByText('Count: 3')).toBeVisible()
})

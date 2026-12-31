import { api, day, expect, habit, menu, navigate, register, secondPage, test } from './fixtures'

test.beforeEach(async ({ page }) => register(page, 'lars'))

test('create a habit, check it off and undo', async ({ page }) => {
  await page.getByRole('button', { name: 'New habit' }).first().click()
  await page.getByLabel('Name').fill('Read')
  await page.getByText('📚').click()
  await page.getByRole('button', { name: 'Create' }).click()

  await page.getByRole('button', { name: 'Read: Mark as done' }).click()
  await expect(page.getByRole('link', { name: /Read.*1 day/ })).toBeVisible()
  await page.getByRole('button', { name: 'Read: Mark as not done' }).click()
  await expect(page.getByRole('link', { name: /Read.*0 days/ })).toBeVisible()
})

test('a double click creates only one habit', async ({ page }) => {
  await page.route('**/api/habits', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 200))
    await route.continue()
  })
  await page.getByRole('button', { name: 'New habit' }).first().click()
  await page.getByLabel('Name').fill('Read')
  await page.getByRole('button', { name: 'Create' }).dblclick()
  await expect(page.getByRole('link', { name: /Read/ })).toBeVisible()
  expect(await api(page, 'GET', '/habits')).toHaveLength(1)
})

test('fast taps are all counted, even on a slow connection', async ({ page }) => {
  await api(page, 'POST', '/habits', habit('Water', { target: 8 }))
  await page.reload()
  let delay = 400
  await page.route('**/days/*', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, (delay /= 2))) // earlier requests take longer
    await route.continue()
  })
  const add = page.getByRole('button', { name: /Water: Add one/ })
  for (let i = 0; i < 5; i++) await add.click()
  await expect(add).toHaveAccessibleName(/\(5\/8\)$/)
  // The numbers open today, once all taps have arrived.
  const numbers = page.getByRole('button', { name: /Water: Edit today/ })
  await expect(numbers).toHaveText('5/ 8')
  await numbers.click()
  await expect(page.getByLabel('Count')).toHaveValue('5')
  await page.getByRole('dialog').getByRole('button', { name: 'Remove one' }).click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(add).toHaveAccessibleName(/\(4\/8\)$/)
  await expect.poll(async () => (await api(page, 'GET', '/habits'))[0].days[day()]?.count).toBe(4)
  await page.reload()
  await expect(add).toHaveAccessibleName(/\(4\/8\)$/)
})

test('amounts with a unit are chosen or typed', async ({ page }) => {
  await page.getByRole('button', { name: 'New habit' }).first().click()
  await page.getByLabel('Name').fill('Water')
  await page.getByLabel('Target per day').fill('2000')
  await page.getByLabel('Unit').fill('ml')
  await page.getByLabel('Amount 1').fill('750')
  await page.getByLabel('Amount 3').fill('330')
  await page.getByRole('button', { name: 'Create' }).click()

  const add = page.getByRole('button', { name: /Water: Add an amount/ })
  await expect(add).toHaveAccessibleName(/\(0\/2,000 ml\)$/)
  const choose = async (name: string) => {
    await add.click()
    await page.getByRole('menuitem', { name }).click()
  }
  await choose('750 ml')
  await choose('330 ml')
  await expect(add).toHaveAccessibleName(/\(1,080\/2,000 ml\)$/)
  await choose('Other amount…')
  await page.getByLabel('Add an amount (ml)').fill('1170')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  await expect(add).toHaveAccessibleName(/\(2,250\/2,000 ml\)$/)
  await expect(page.locator(`[data-day="${day(0)}"]`)).toHaveAttribute('fill-opacity', '1')

  await expect(page.getByRole('button', { name: /Water: Edit today/ })).toHaveText(/^2,250\/ 2,000 ml$/)

  // Any amount can be typed, and minus in the dialog stops at 0.
  await page.locator(`[data-day="${day(0)}"]`).click()
  await page.getByLabel('Count (ml)').fill('800')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(add).toHaveAccessibleName(/\(800\/2,000 ml\)$/)
  await expect(page.locator(`[data-day="${day(0)}"]`)).toHaveAttribute('fill-opacity', '0.52')
  await page.getByRole('button', { name: /Water: Edit today/ }).click()
  const remove = page.getByRole('button', { name: 'Remove 750 ml' })
  await remove.click()
  await remove.click()
  await expect(remove).toBeDisabled()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(add).toHaveAccessibleName(/\(0\/2,000 ml\)$/)
  await expect.poll(async () => (await api(page, 'GET', '/habits'))[0].days).toEqual({})
})

test('long amounts leave room for the name on a narrow phone', async ({ page }) => {
  const long = { ...habit('Donaudampfschifffahrt', { target: 100_000 }), unit: 'WWWWWWWWWWWW', step: 10_000 }
  const { id } = await api(page, 'POST', '/habits', long)
  await api(page, 'PUT', `/habits/${id}/days/${day(0)}`, { count: 100_000 })
  await page.setViewportSize({ width: 360, height: 740 })
  for (const path of ['/', `/habits/${id}`]) {
    await page.goto(path)
    for (const name of [/Add an amount/, /Edit today/, /More actions/])
      await expect(page.getByRole('button', { name })).toBeInViewport({ ratio: 1 })
    const name = page.getByText('Donaudampfschifffahrt', { exact: true }).first()
    expect((await name.boundingBox())!.width).toBeGreaterThan(60)
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(360)
  }
})

// Without any answer the taps would be kept instead, see offline.spec.ts.
const failure = { status: 500, json: { error: 'server_error' } }

test('a failed save is undone and reported', async ({ page }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await page.route('**/days/*', (route) => route.fulfill(failure))
  await page.getByRole('button', { name: 'Run: Mark as done' }).click()
  await expect(page.getByText('Something went wrong. Please try again.')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Run: Mark as done' })).toBeVisible()
})

test('a failure after successful taps falls back to what was saved', async ({ page }) => {
  await api(page, 'POST', '/habits', habit('Water', { target: 8 }))
  await page.reload()
  let requests = 0
  await page.route('**/days/*', async (route) => {
    if (++requests === 3) return route.fulfill(failure)
    await new Promise((resolve) => setTimeout(resolve, 200)) // all taps happen before the first answer
    await route.continue()
  })
  const add = page.getByRole('button', { name: /Water: Add one/ })
  for (let i = 0; i < 3; i++) await add.click()
  await expect(page.getByText('Something went wrong. Please try again.')).toBeVisible()
  await expect(add).toHaveAccessibleName(/\(2\/8\)$/)
  await page.reload()
  await expect(add).toHaveAccessibleName(/\(2\/8\)$/)
})

test('the day dialog accepts no input before it knows the count', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Water', { target: 8 }))
  await api(page, 'PUT', `/habits/${id}/days/${day(0)}`, { count: 3 })
  await page.reload()
  let answer = () => {}
  const wait = new Promise<void>((resolve) => (answer = resolve))
  await page.route(`**/api/habits/${id}`, async (route) => {
    await wait
    await route.continue()
  })
  await page.locator(`[data-day="${day(0)}"]`).click()
  await expect(page.getByLabel('Count')).toBeDisabled()
  answer()
  await expect(page.getByLabel('Count')).toBeEnabled()
  await expect(page.getByLabel('Count')).toHaveValue('3')
})

test('an unreachable server is not mistaken for being signed out', async ({ page }) => {
  await page.evaluate(() => caches.delete('copies')) // with them the app would open
  await page.route('**/api/status', (route) => route.abort())
  await page.goto('/settings')
  await expect(page.getByText('The server cannot be reached.')).toBeVisible()
  await page.unroute('**/api/status')
  await page.getByRole('button', { name: 'Try again' }).click()
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
})

test('fill in past days, across years and on a leap day', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'PUT', `/habits/${id}/days/2024-02-29`, { count: 1 })
  await page.goto(`/habits/${id}`)

  await page.locator(`[data-day="${day(1)}"]`).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Add one' }).click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('dialog')).toBeHidden()
  await expect(page.locator(`[data-day="${day(1)}"]`)).toHaveAttribute('fill-opacity', '1')

  await page.getByRole('combobox', { name: 'Period' }).click()
  await page.getByRole('option', { name: '2024' }).click()
  await expect(page.locator('[data-day]')).toHaveCount(366)
  await expect(page.locator('[data-day="2024-02-29"]')).toHaveAttribute('fill-opacity', '1')
  await expect(page.locator('[data-day="2024-02-28"]')).toHaveAttribute('fill-opacity', '0')
})

test('editing an old day shows its real count', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Water', { target: 8 }))
  await api(page, 'PUT', `/habits/${id}/days/2020-05-01`, { count: 6 })
  await page.reload() // the list only knows the last year
  await page.locator(`[data-day="${day(0)}"]`).click()
  await page.getByLabel('Date').fill('2020-05-01')
  await page.getByLabel('Date').blur()
  await expect(page.getByLabel('Count')).toHaveValue('6')
})

test('notes are saved with the count, but need no entry', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  for (let i = 1; i <= 10; i++)
    await api(page, 'PUT', `/habits/${id}/days/${day(i)}/note`, { text: `Note from ${i} days ago` })
  await page.reload()
  const dialog = page.getByRole('dialog')

  // only a note
  await page.locator(`[data-day="${day(0)}"]`).click()
  await dialog.getByLabel('Note').fill('Knee hurts')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog).toBeHidden()
  expect((await api(page, 'GET', `/habits/${id}`)).days).toEqual({})

  // both, then without the entry
  await page.goto(`/habits/${id}`)
  for (const [button, opacity] of [
    ['Add one', '1'],
    ['Remove one', '0'],
  ] as const) {
    // prettier-ignore
    await page.getByRole('button', { name: 'Today Knee hurts' }).click()
    await expect(dialog.getByLabel('Note')).toHaveValue('Knee hurts')
    await dialog.getByRole('button', { name: button }).click()
    await dialog.getByRole('button', { name: 'Save' }).click()
    await expect(dialog).toBeHidden()
    await expect(page.locator(`[data-day="${day(0)}"]`)).toHaveAttribute('fill-opacity', opacity)
  }

  await expect(page.getByText('Note from 9 days ago')).toBeVisible()
  await expect(page.getByText('Note from 10 days ago')).toHaveCount(0)
  await page.getByRole('button', { name: 'Show all 11 notes' }).click()
  await expect(page.getByText('Note from 10 days ago')).toBeVisible()

  await api(page, 'POST', `/habits/${id}/archive`)
  await page.reload()
  await page.getByRole('button', { name: 'Today Knee hurts' }).click()
  await expect(dialog.getByText('Knee hurts')).toBeVisible()
  await expect(dialog.getByRole('button', { name: 'Save' })).toHaveCount(0)
})

test('the days on the page of a habit are large enough for a finger', async ({ page, isMobile }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  const square = page.locator(`[data-day="${day()}"]`)
  await expect(square).toHaveAttribute('width', '12') // the cards on the Today page stay small
  await page.getByRole('link', { name: /Run/ }).click()
  await expect(page.getByRole('heading', { name: 'Milestones' })).toBeVisible()
  await expect(square).toHaveAttribute('width', isMobile ? '24' : '12')
})

test('the grid starts at today', async ({ page }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await expect(page.locator(`[data-day="${day(0)}"]`)).toBeInViewport()
})

test('archiving can be undone', async ({ page }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await menu(page, 'Run', 'Archive')
  await expect(page.getByText('No habits yet')).toBeVisible()
  await page.getByRole('button', { name: 'Undo' }).click()
  await expect(page.getByRole('link', { name: /Run/ })).toBeVisible()
})

test('back returns to where I came from, or to the page above', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await api(page, 'POST', `/habits/${id}/archive`)
  await navigate(page, 'Archive')
  await page.getByRole('link', { name: /Run/ }).click()
  await page.getByRole('button', { name: 'Back' }).click()
  await expect(page).toHaveURL(/\/archive$/)
  // Opened directly there is no page to go back to.
  const direct = await page.context().newPage()
  await direct.goto(`/habits/${id}`)
  await direct.getByRole('button', { name: 'Back' }).click()
  await expect(direct).toHaveURL(/\/archive$/)
})

test('archive, restore and delete', async ({ page }) => {
  await api(page, 'POST', '/habits', habit('Run'))
  await page.reload()
  await menu(page, 'Run', 'Archive')
  await expect(page.getByText('No habits yet')).toBeVisible()
  await navigate(page, 'Archive')
  await expect(page.getByRole('button', { name: /Mark as/ })).toHaveCount(0)
  await menu(page, 'Run', 'Restore')
  await expect(page.getByText('The archive is empty')).toBeVisible()

  await navigate(page, 'Today')
  await menu(page, 'Run', 'Archive')
  await navigate(page, 'Archive')
  await menu(page, 'Run', 'Delete')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Cancel' }).click()
  await expect(page.getByRole('link', { name: /Run/ })).toBeVisible()
  await menu(page, 'Run', 'Delete')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('The archive is empty')).toBeVisible()
})

// The device decides what "today" is, even where the server's date is a different one.
for (const timezoneId of ['Pacific/Kiritimati', 'Pacific/Pago_Pago']) {
  test(`today follows the device in ${timezoneId}`, async ({ page, browser, baseURL }) => {
    const traveller = await secondPage(browser, baseURL, {
      timezoneId,
      storageState: await page.context().storageState(),
    })
    await traveller.goto('/')
    await traveller.getByRole('button', { name: 'New habit' }).first().click()
    await traveller.getByLabel('Name').fill('Run')
    await traveller.getByRole('button', { name: 'Create' }).click()
    await traveller.getByRole('button', { name: 'Run: Mark as done' }).click()
    await expect(traveller.getByRole('link', { name: /Run.*1 day/ })).toBeVisible()
    // Until 4:00 it is still the day before.
    const localToday = await traveller.evaluate(() => {
      const d = new Date()
      if (d.getHours() < 4) d.setDate(d.getDate() - 1)
      return d.toLocaleDateString('sv')
    })
    await expect(traveller.locator(`[data-day="${localToday}"]`)).toHaveAttribute('fill-opacity', '1')
  })
}

test('late answers do not touch another day', async ({ page }) => {
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  for (const ago of [1, 2]) {
    await api(page, 'PUT', `/habits/${id}/days/${day(ago)}`, { count: 1 })
    await api(page, 'POST', `/habits/${id}/entries/1/${day(ago)}/comments`, { text: 'Keep me' })
  }
  await page.goto(`/habits/${id}`)
  const dialog = page.getByRole('dialog')
  const open = async (ago: number) => {
    await page.locator(`[data-day="${day(ago)}"]`).click()
    await expect(dialog.getByLabel('Date')).toHaveValue(day(ago))
  }
  let answer = () => {}
  const held = new Promise<void>((resolve) => (answer = resolve))
  await page.route(`**/days/${day(1)}`, async (route) => {
    await held
    await route.continue()
  })

  // The server will ask whether to delete the entry with its comment, but by then another day is open.
  await open(1)
  await dialog.getByLabel('Count').fill('0')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await dialog.getByRole('button', { name: 'Close' }).click()
  await open(2)
  await dialog.getByLabel('Note').fill('Typed')
  const refused = page.waitForResponse(`**/days/${day(1)}`)
  answer()
  await refused
  await expect(dialog.getByRole('button', { name: 'Save' })).toBeEnabled()
  await expect(page.getByRole('alertdialog')).toHaveCount(0)
  await expect(dialog.getByLabel('Note')).toHaveValue('Typed')

  // Another date keeps the text.
  await dialog.getByLabel('Date').fill(day(3))
  await expect(dialog.getByLabel('Note')).toHaveValue('Typed')
})

test('long names stay inside the card', async ({ page }) => {
  await api(page, 'POST', '/habits', habit('Every evening twenty minutes of guitar and stretching'))
  await page.goto('/')
  await expect(page.getByRole('button', { name: /Mark as done/ })).toBeInViewport({ ratio: 1 })
})

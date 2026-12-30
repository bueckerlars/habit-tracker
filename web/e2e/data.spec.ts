import { readFile } from 'node:fs/promises'
import { api, day, expect, habit, openSettings, register, test } from './fixtures'

test('export everything and import a part of it', async ({ page }) => {
  await register(page, 'lars')
  const run = await api(page, 'POST', '/habits', habit('Run'))
  const read = await api(page, 'POST', '/habits', habit('Read'))
  await api(page, 'PUT', `/habits/${run.id}/days/${day(1)}`, { count: 1 })
  await api(page, 'PUT', `/habits/${read.id}/days/${day(1)}`, { count: 1 })
  await api(page, 'PUT', `/habits/${read.id}/days/${day(1)}/note`, { text: 'Chapter 3' })
  await openSettings(page, 'Your data')

  const save = async (name: string) => {
    const download = page.waitForEvent('download')
    await page.getByRole('button', { name: `Download: ${name}` }).click()
    return download
  }
  expect((await save('Table')).suggestedFilename()).toMatch(/^habit-tracker-.*\.csv$/)
  expect((await save('Photos')).suggestedFilename()).toMatch(/^habit-tracker-.*-photos\.zip$/)
  const file = await readFile(await (await save('All habits')).path())

  const choose = async (buffer: Buffer) => {
    const chooser = page.waitForEvent('filechooser')
    await page.getByRole('button', { name: 'Choose file' }).click()
    await (await chooser).setFiles({ name: 'export.json', mimeType: 'application/json', buffer })
  }
  await choose(Buffer.from('{"habits": []}'))
  await expect(page.getByText('This file is damaged or was not exported from this app.')).toBeVisible()
  await choose(Buffer.from('{"format": "habit-tracker", "version": 3}'))
  await expect(page.getByText('This file comes from a newer version of the app.')).toBeVisible()

  // One of them is gone in the meantime, so only the other one is there already.
  await api(page, 'POST', `/habits/${read.id}/archive`)
  await api(page, 'DELETE', `/habits/${read.id}`)
  await choose(file)
  await expect(page.getByRole('switch', { name: /Run.*1 day logged.*Already exists/ })).not.toBeChecked()
  await expect(page.getByRole('switch', { name: /Read.*1 day logged/ })).toBeChecked()
  await page.getByRole('button', { name: 'Import 1 habit' }).click()
  await expect(page.getByText('1 habit imported')).toBeVisible()
  await expect(page.getByRole('switch')).toHaveCount(0)

  const habits = await api(page, 'GET', '/habits')
  expect(habits).toMatchObject([{ name: 'Run' }, { name: 'Read', current: 1 }])
  expect(await api(page, 'GET', `/habits/${habits[1].id}`)).toMatchObject({ notes: { [day(1)]: 'Chapter 3' } })
})

const file = JSON.stringify({
  format: 'habit-tracker',
  version: 1,
  habits: ['Run', 'Read'].map((name) => ({ name, emoji: '🏃', color: 'green', rules: [{ kind: 'daily', target: 1 }] })),
})
const upload = { name: 'habits.json', mimeType: 'application/json', buffer: Buffer.from(file) }

test('an import whose answer got lost is not made twice', async ({ page }) => {
  await register(page, 'lars')
  await openSettings(page, 'Your data')
  await page.route('**/api/me/import', async (route) => {
    await route.fetch()
    await route.abort()
  })
  const picker = page.locator('input[type=file]')
  await picker.setInputFiles(upload)
  await page.getByRole('button', { name: 'Select none' }).click()
  await expect(page.getByRole('button', { name: 'Import 0 habits' })).toBeDisabled()
  await page.getByRole('button', { name: 'Select all' }).click()
  await page.getByRole('button', { name: 'Import 2 habits' }).click()
  await expect(page.getByText('The server cannot be reached.')).toBeVisible()
  await expect(page.getByRole('switch')).toHaveCount(0)
  await picker.setInputFiles(upload)
  await expect(page.getByText('Already exists')).toHaveCount(2)
  await expect(page.getByRole('button', { name: 'Import 0 habits' })).toBeDisabled()
})

test('a running import is not forgotten and failed downloads are reported', async ({ page }) => {
  await register(page, 'lars')
  await openSettings(page, 'Your data')
  let finish = () => {}
  const held = new Promise<void>((resolve) => (finish = resolve))
  await page.route('**/api/me/import', async (route) => {
    await held
    await route.continue()
  })
  await page.locator('input[type=file]').setInputFiles(upload)
  await page.getByRole('button', { name: 'Import 2 habits' }).click()
  await openSettings(page, 'Profile and account')
  await openSettings(page, 'Your data')
  const choose = page.getByRole('button', { name: 'Choose file' })
  await expect(choose).toBeDisabled()
  finish()
  await expect(page.getByText('2 habits imported')).toBeVisible()
  await expect(choose).toBeEnabled()

  await page.route('**/api/me/export/json', (route) => route.fulfill({ status: 503, json: { error: 'server_busy' } }))
  await page.getByRole('button', { name: 'Download: All habits' }).click()
  await expect(page.getByText('The server is busy.')).toBeVisible()
})

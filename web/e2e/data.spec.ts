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
    await page.getByRole('link', { name: `Download: ${name}` }).click()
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
  await choose(Buffer.from('{"format": "habit-tracker", "version": 2}'))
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

import { readFile } from 'node:fs/promises'
import type { Page } from '@playwright/test'
import { api, expect, navigate, register, test } from './fixtures'

const year = new Date().getFullYear() - 1

/** Entries of last year, on `n` days in a row. */
const entries = (first: string, n: number) =>
  Object.fromEntries(
    Array.from({ length: n }, (_, i) => [
      new Date(Date.parse(`${year}-${first}`) + i * 86_400_000).toISOString().slice(0, 10),
      1,
    ]),
  )

const add = (page: Page, name: string, kind: string, days: Record<string, number>) =>
  api(page, 'POST', '/me/import', {
    format: 'habit-tracker',
    version: 1,
    habits: [
      { name, emoji: '🏃', color: 'green', joined_on: `${year}-01-01`, rules: [{ kind, target: 1 }], entries: days },
    ],
  })

const picture = (page: Page) =>
  page.getByRole('img', { name: 'Preview of the image' }).evaluate((c: HTMLCanvasElement) => c.toDataURL())

test('look back on a year and save the picture', async ({ page }) => {
  await page.addInitScript(() => Object.assign(navigator, { canShare: undefined }))
  await register(page, 'lars')
  await add(page, 'Reading', 'daily', entries('03-01', 40))
  await add(page, 'No smoking', 'quit', entries('07-01', 1))

  await navigate(page, 'Statistics')
  await page.getByRole('link', { name: 'Year in review' }).click()
  await expect(page.getByRole('heading', { name: `Your ${year + 1} so far` })).toBeVisible()
  await page.getByRole('combobox', { name: 'Year' }).click()
  await page.getByRole('option', { name: String(year) }).click()
  await expect(page.getByRole('heading', { name: `Your ${year}`, exact: true })).toBeVisible()
  await expect(page.getByRole('definition').filter({ hasText: /^40$/ })).toHaveCount(2) // days and things done
  await expect(page.getByText('40 days')).toBeVisible()
  await expect(page.getByText('March')).toBeVisible()
  await expect(page.getByText('No smoking')).toBeVisible()

  const names = page.getByRole('switch', { name: 'Show names of habits' })
  await expect(names).not.toBeChecked()
  const without = await picture(page)
  await names.click()
  await expect.poll(() => picture(page)).not.toBe(without)
  await names.click()
  await expect.poll(() => picture(page)).toBe(without)

  const download = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Save image' }).click()
  const file = await download
  expect(file.suggestedFilename()).toBe(`habit-tracker-${year}.png`)
  const png = await readFile(await file.path())
  expect(png.toString('base64')).toBe(without.split(',')[1]) // what was shown
  expect(png.subarray(0, 8).toString('hex')).toBe('89504e470d0a1a0a')
  expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([1080, 1350])
  const decoded = await page.evaluate(async (src) => {
    const image = Object.assign(new Image(), { src })
    await image.decode()
    return [image.naturalWidth, image.naturalHeight]
  }, without)
  expect(decoded).toEqual([1080, 1350])
})

test('share the picture through the device', async ({ page }) => {
  await page.addInitScript(() => {
    const shared: string[] = []
    Object.assign(window, { shared })
    Object.assign(navigator, {
      canShare: () => true,
      share: async ({ files }: { files: File[] }) => {
        shared.push(...files.map((f) => `${f.name} ${f.type} ${f.size > 1000}`))
        throw new DOMException('closed', 'AbortError')
      },
    })
  })
  await register(page, 'lars')
  await page.goto(`/review/${year}`)
  await expect(page.getByRole('heading', { name: `Nothing in ${year}` })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Share' })).toHaveCount(0)

  await add(page, 'Reading', 'daily', entries('05-05', 1))
  await page.reload()
  await page.getByRole('button', { name: 'Share' }).click()
  await expect
    .poll(() => page.evaluate(() => (window as unknown as { shared: string[] }).shared))
    .toEqual([`habit-tracker-${year}.png image/png true`])
  await expect(page.getByRole('button', { name: 'Share' })).toBeEnabled()
  await expect(page.locator('[data-sonner-toast]')).toHaveCount(0)
})

test('a font that comes late does not bring back names that were switched off', async ({ page }) => {
  await page.addInitScript(() => {
    const load = document.fonts.load.bind(document.fonts)
    document.fonts.load = async (font, text) => {
      if (text?.includes('λ')) await new Promise((resolve) => setTimeout(resolve, 1000))
      return load(font, text)
    }
  })
  await register(page, 'lars')
  await add(page, '10 → 20 λ', 'daily', entries('03-01', 40))
  await page.goto(`/review/${year}`)
  const save = page.getByRole('button', { name: /Save image|Share/ })
  await expect(save).toBeEnabled()
  const without = await picture(page)
  const names = page.getByRole('switch', { name: 'Show names of habits' })
  await names.click()
  await expect(save).toBeDisabled()
  await names.click()
  await expect(save).toBeEnabled()
  await page.waitForTimeout(1500)
  expect(await picture(page)).toBe(without)
})

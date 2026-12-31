import { spawn } from 'node:child_process'
import { mkdtemp, readdir, rm } from 'node:fs/promises'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Browser, BrowserContextOptions, Page } from '@playwright/test'
import { test as base, expect } from '@playwright/test'

export { expect }

const binary = fileURLToPath(new URL('../../habit-tracker', import.meta.url))

async function freePort() {
  const server = createServer()
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  const { port } = server.address() as { port: number }
  await new Promise((resolve) => server.close(resolve))
  return port
}

/** Runs the real binary with an empty database for each test. */
export const test = base.extend({
  // eslint-disable-next-line no-empty-pattern -- Playwright requires the destructuring
  baseURL: async ({}, use) => {
    const dir = await mkdtemp(join(tmpdir(), 'habit-tracker-'))
    const address = `127.0.0.1:${await freePort()}`
    const server = spawn(binary, {
      env: { HABIT_TRACKER_LISTEN_ADDR: address, HABIT_TRACKER_DATABASE_PATH: join(dir, 'test.db') },
      stdio: 'inherit',
    })
    const url = `http://${address}`
    await expect.poll(() => fetch(`${url}/api/status`).then((r) => r.ok, () => false)).toBe(true) // prettier-ignore
    await use(url)
    const exited = new Promise((resolve) => server.once('exit', resolve))
    server.kill()
    expect(await exited, 'exit code after SIGTERM').toBe(0)
    expect(await readdir(dir), 'files after a clean shutdown').toEqual(['test.db'])
    await rm(dir, { recursive: true })
  },
})

export const password = 'password1'

/** Creates an account and stays in the guided start. */
export async function signUp(page: Page, username: string, path = '/register') {
  await page.goto(path)
  await page.getByLabel('Username').fill(username)
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Create account' }).click()
  await expect(page.getByRole('heading', { name: `Welcome, ${username}` })).toBeVisible()
}

export async function register(page: Page, username: string, path?: string) {
  await signUp(page, username, path)
  await page.getByRole('button', { name: 'Skip setup' }).click()
  // The list has loaded. Otherwise this page could still see a habit that the test adds next, and show its message.
  await expect(page.getByRole('heading', { name: 'No habits yet' })).toBeVisible()
}

/** Opens a second person's browser. */
export async function secondPage(browser: Browser, baseURL: string | undefined, options: BrowserContextOptions = {}) {
  return (await browser.newContext({ baseURL, ...options })).newPage()
}

/** Calls the API as the signed-in user, to set up data that is not under test. */
export async function api(page: Page, method: string, path: string, data?: unknown) {
  const response = await page.request.fetch(`/api${path}`, { method, data })
  expect(response.ok(), `${method} ${path}: ${await response.text()}`).toBe(true)
  return response.json()
}

export const habit = (name: string, rule = {}) => ({
  name,
  emoji: '🏃',
  color: 'green',
  rule: { kind: 'daily', target: 1, ...rule },
})

/** A local date as YYYY-MM-DD, `ago` days before today, which lasts until 4:00. */
export function day(ago = 0) {
  const d = new Date()
  d.setDate(d.getDate() - ago - (d.getHours() < 4 ? 1 : 0))
  return d.toLocaleDateString('sv')
}

export async function userMenu(page: Page, item: string) {
  await page.getByRole('button', { name: /: User menu$/ }).click()
  await page.getByRole('menuitem', { name: item }).click()
}

/** Uses the sidebar or the bottom bar, whichever is visible. The archive is on the today page. */
export async function navigate(page: Page, name: string) {
  if (name === 'Settings') return userMenu(page, name)
  if (name === 'Archive') await navigate(page, 'Today')
  await page.getByRole('link', { name, exact: true }).filter({ visible: true }).click()
}

export async function openSettings(page: Page, section: string) {
  await navigate(page, 'Settings')
  await page.getByRole('navigation', { name: 'Settings' }).getByRole('link', { name: section }).click()
}

export async function menu(page: Page, name: string, item: string) {
  await page.getByRole('button', { name: `${name}: More actions` }).click()
  await page.getByRole('menuitem', { name: item }).click()
}

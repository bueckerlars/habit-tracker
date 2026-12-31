import { api, expect, habit, navigate, openSettings, password, register, secondPage, test, userMenu } from './fixtures'

test('the first account becomes admin and closes registration', async ({ page, browser, baseURL }) => {
  await page.goto('/groups')
  await expect(page.getByText('The first account becomes the administrator.')).toBeVisible()
  await register(page, 'lars')
  await openSettings(page, 'Registration')
  await expect(page.getByRole('combobox', { name: 'Registration' })).toHaveText('Closed')

  const visitor = await secondPage(browser, baseURL)
  await visitor.goto('/')
  await expect(visitor.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
  await expect(visitor.getByRole('link', { name: 'Create account' })).toBeHidden()
})

test('an invite link works exactly once', async ({ page, browser, baseURL }) => {
  await register(page, 'lars')
  await openSettings(page, 'Registration')
  await page.getByRole('combobox', { name: 'Registration' }).click()
  await page.getByRole('option', { name: 'With invite' }).click()
  await page.getByRole('button', { name: 'New invite' }).click()
  const link = await page.getByRole('dialog').getByRole('textbox').inputValue()

  const anna = await secondPage(browser, baseURL)
  await register(anna, 'anna', link)
  await navigate(anna, 'Settings')
  await expect(anna.getByRole('link', { name: 'Login and security' })).toBeVisible()
  await expect(anna.getByRole('link', { name: 'Registration' })).toHaveCount(0)
  await anna.goto('/settings/users')
  await expect(anna).toHaveURL(/\/settings$/)

  const late = await secondPage(browser, baseURL)
  await late.goto(link)
  await late.getByLabel('Username').fill('late')
  await late.getByLabel('Password').fill(password)
  await late.getByRole('button', { name: 'Create account' }).click()
  await expect(late.getByText('This link is invalid or has expired.')).toBeVisible()

  await api(page, 'POST', '/admin/invites')
  await page.reload()
  await page.getByRole('button', { name: 'Revoke' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke' }).click()
  await expect(page.getByText('No open invites.')).toBeVisible()
})

test('login returns to the requested page and changing the password signs out other devices', async ({
  page,
  browser,
  baseURL,
}) => {
  await register(page, 'lars')
  const phone = await secondPage(browser, baseURL)
  await phone.goto('/settings')
  await phone.getByLabel('Username').fill('LARS')
  await phone.getByLabel('Password').fill('wrong')
  await phone.getByRole('button', { name: 'Log in' }).click()
  await expect(phone.getByText('Wrong username or password.')).toBeVisible()
  await phone.getByLabel('Password').fill(password)
  await phone.getByRole('button', { name: 'Log in' }).click()
  await expect(phone.getByRole('heading', { name: 'Settings' })).toBeVisible()

  await phone.getByRole('link', { name: 'Login and security' }).click()
  await phone.getByRole('button', { name: 'Change password' }).click()
  await phone.getByLabel('Current password').fill(password)
  await phone.getByLabel('New password').fill('password2')
  await phone.getByRole('button', { name: 'Save' }).click()
  await expect(phone.getByText('Password changed.')).toBeVisible()

  await navigate(page, 'Groups')
  await expect(page.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
  await navigate(phone, 'Groups')
  await expect(phone.getByRole('heading', { name: 'Groups', exact: true })).toBeVisible()
})

test('devices are listed and can be logged out', async ({ page, browser, baseURL }) => {
  await register(page, 'lars')
  const signIn = async (userAgent: string) => {
    const other = await secondPage(browser, baseURL, { userAgent })
    await other.goto('/')
    await other.getByLabel('Username').fill('lars')
    await other.getByLabel('Password').fill(password)
    await other.getByRole('button', { name: 'Log in' }).click()
    await expect(other.getByRole('button', { name: 'New habit' }).first()).toBeVisible()
    return other
  }
  const firefox = await signIn('Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:146.0) Gecko/20100101 Firefox/146.0')
  const script = await signIn('script')

  await openSettings(page, 'Login and security')
  const devices = page.getByRole('main').getByRole('listitem')
  await expect(devices).toHaveCount(3)
  await expect(devices.first()).toContainText('This device')
  await page.getByRole('button', { name: 'Firefox on Windows: Log out' }).click()
  const confirm = page.getByRole('alertdialog').getByRole('button', { name: 'Log out' })
  await confirm.click()
  await expect(devices).toHaveCount(2)
  await navigate(firefox, 'Groups')
  await expect(firefox.getByRole('heading', { name: 'Welcome back' })).toBeVisible()

  await expect(devices.last()).toContainText('Unknown device')
  await page.getByRole('button', { name: 'Log out all others' }).click()
  await page.route('**/api/me/sessions', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 300)) // longer than the dialog takes to close
    await route.continue()
  })
  await confirm.click()
  await expect(devices).toHaveCount(1)
  await expect(page.getByText('All other devices were logged out')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Log out all others' })).toBeFocused()
  await navigate(script, 'Groups')
  await expect(script.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
  await navigate(page, 'Groups')
  await expect(page.getByRole('heading', { name: 'Groups', exact: true })).toBeVisible()
})

test('a reset link sets a new password and its token is never sent in an address', async ({
  page,
  browser,
  baseURL,
}) => {
  await register(page, 'lars')
  await openSettings(page, 'Users')
  await page.getByRole('button', { name: 'lars: More actions' }).click()
  await page.getByRole('menuitem', { name: /reset/i }).click()
  const link = await page.getByRole('dialog').getByRole('textbox').inputValue()
  const token = new URL(link).hash.split('=')[1]!

  const phone = await secondPage(browser, baseURL)
  const addresses: string[] = []
  phone.on('request', (request) => addresses.push(request.url()))
  await phone.goto(link)
  await phone.getByLabel('Password').fill('password2')
  await phone.getByRole('button', { name: 'Save' }).click()
  await expect(phone.getByRole('button', { name: 'New habit' }).first()).toBeVisible()
  // Playwright reports the fragment as well, but browsers do not send it.
  expect(addresses.filter((address) => address.split('#')[0]!.includes(token))).toEqual([])
})

test('a passkey logs in without username and password', async ({ page, baseURL }) => {
  // browsers offer no passkeys for IP addresses
  const url = baseURL!.replace('127.0.0.1', 'localhost')
  const devtools = await page.context().newCDPSession(page)
  await devtools.send('WebAuthn.enable')
  const { authenticatorId } = await devtools.send('WebAuthn.addVirtualAuthenticator', {
    options: { protocol: 'ctap2', transport: 'internal', hasResidentKey: true, hasUserVerification: true, isUserVerified: true }, // prettier-ignore
  })
  await register(page, 'lars', `${url}/register`)

  await openSettings(page, 'Login and security')
  const add = async (name: string) => {
    await page.getByRole('button', { name: 'Add', exact: true }).click()
    const dialog = page.getByRole('dialog', { name: 'Add a passkey' })
    await dialog.getByLabel('Name').fill(name)
    await dialog.getByLabel('Current password').fill(password)
    await dialog.getByRole('button', { name: 'Add' }).click()
  }
  await add('My phone')
  await expect(page.getByText('My phone')).toBeVisible()
  await expect(page.getByRole('dialog')).toBeHidden()
  await add('Again')
  await expect(page.getByText('This device already has a passkey for your account.')).toBeVisible()
  await page.keyboard.press('Escape')

  await userMenu(page, 'Log out')
  await page.goto(`${url}/groups`)
  const login = page.getByRole('button', { name: 'Log in with a passkey' })
  await devtools.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: false })
  await login.click()
  await expect(login).toBeEnabled()
  await expect(page.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
  await devtools.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: true })
  await login.click()
  await expect(page.getByRole('heading', { name: 'Groups', exact: true })).toBeVisible()

  await openSettings(page, 'Login and security')
  await page.getByRole('button', { name: 'My phone: Delete' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('My phone')).toHaveCount(0)
  await userMenu(page, 'Log out')
  await login.click()
  await expect(page.getByText('The passkey could not be verified.')).toBeVisible()
})

test('passkeys are not offered where browsers refuse them', async ({ page }) => {
  await register(page, 'lars')
  await openSettings(page, 'Login and security')
  await expect(page.getByText('Passkeys need a current browser')).toBeVisible()
  await userMenu(page, 'Log out')
  await expect(page.getByRole('button', { name: 'Log in', exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Log in with a passkey' })).toBeHidden()
})

test('an API token logs until it is revoked', async ({ page, playwright, baseURL }) => {
  await register(page, 'lars')
  const { id } = await api(page, 'POST', '/habits', habit('Run'))
  await openSettings(page, 'Login and security')
  await page.getByRole('button', { name: 'Create token' }).click()
  const dialog = page.getByRole('dialog', { name: 'Create token' })
  await dialog.getByLabel('Name').fill('Home Assistant')
  await dialog.getByLabel('Permission').click()
  await page.getByRole('option', { name: 'Read and log' }).click()
  await dialog.getByLabel('Current password').fill('wrong')
  await dialog.getByRole('button', { name: 'Create token' }).click()
  await expect(page.getByText('Wrong password.')).toBeVisible()
  await dialog.getByLabel('Current password').fill(password)
  await dialog.getByRole('button', { name: 'Create token' }).click()
  const created = page.getByRole('dialog', { name: 'Token created' })
  const token = await created.getByRole('textbox').inputValue()
  await expect(dialog).toHaveCount(0) // it has a button with the same name
  await created.getByRole('button', { name: 'Close' }).click()
  await expect(page.getByRole('button', { name: 'Create token' })).toBeFocused()

  // another program, without the cookie of the browser
  const program = await playwright.request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${token}` } }) // prettier-ignore
  const logged = await program.post(`/api/v1/habits/${id}/log`)
  expect(await logged.json()).toMatchObject({ name: 'Run', count_today: 1 })
  expect((await program.get('/api/habits')).status()).toBe(401)

  await page.reload()
  const entry = page.getByRole('listitem').filter({ hasText: 'Home Assistant' })
  await expect(entry).toContainText('Read and log')
  await expect(entry).toContainText('Last used')
  await page.getByRole('button', { name: 'Home Assistant: Revoke' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke' }).click()
  await expect(entry).toHaveCount(0)
  expect((await program.get('/api/v1/habits')).status()).toBe(401)
  await program.dispose()
})

test('a token shows up even if the answer to creating it was lost', async ({ page }) => {
  await register(page, 'lars')
  await openSettings(page, 'Login and security')
  await page.route('**/api/me/tokens', async (route) => {
    if (route.request().method() !== 'POST') return route.continue()
    await route.fetch()
    await route.abort()
  })
  await page.getByRole('button', { name: 'Create token' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Name').fill('Lost')
  await dialog.getByLabel('Current password').fill(password)
  await dialog.getByRole('button', { name: 'Create token' }).click()
  await expect(page.getByText('The server cannot be reached.')).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect(page.getByRole('button', { name: 'Lost: Revoke' })).toBeVisible()
})

test('an admin deletes a user', async ({ page, browser, baseURL }) => {
  await register(page, 'lars')
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  await register(await secondPage(browser, baseURL), 'anna')
  await openSettings(page, 'Users')
  await page.getByRole('button', { name: 'anna: More actions' }).click()
  await page.getByRole('menuitem', { name: 'Delete user' }).click()
  await page.getByRole('alertdialog', { name: 'Delete user: anna' }).getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('anna')).toHaveCount(0)
})

test('language and theme are remembered', async ({ page }) => {
  await register(page, 'lars')
  await openSettings(page, 'Appearance and language')
  await page.getByLabel('Theme').click()
  await page.getByRole('option', { name: 'Dark' }).click()
  await page.getByLabel('Language', { exact: true }).click()
  await page.getByRole('option', { name: 'Deutsch' }).click()
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Darstellung und Sprache' })).toBeVisible()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expect(page.locator('html')).toHaveAttribute('lang', 'de')
})

test('no page is wider than the screen', async ({ page }) => {
  await page.route('**/api/me/day*', (route) => route.abort()) // it stays open, so the network would never be idle
  // The longest username must stay inside the sidebar.
  await register(page, 'abcdefghijklmnopqrstuvwxyz1234')
  const long = 'Donaudampfschifffahrtsgesellschaftskapitänsmützenpflege'
  const { id } = await api(page, 'POST', '/habits', { name: long, emoji: '🧢', color: 'blue', rule: { kind: 'daily', target: 1000 } }) // prettier-ignore
  const group = await api(page, 'POST', '/groups', { name: long })
  await api(page, 'PUT', `/habits/${id}/shares`, { group_ids: [group.id] })
  await page.evaluate(() => localStorage.setItem('locale', 'de'))
  for (const path of [
    '/',
    `/habits/${id}`,
    '/groups',
    `/groups/${group.id}`,
    '/feed',
    '/notifications',
    '/archive',
    '/settings',
    '/settings/profile',
    '/settings/security',
    '/settings/data',
    '/settings/registration',
    '/settings/users',
  ]) {
    await page.goto(path)
    await expect(page.getByRole('main').getByRole('heading').filter({ visible: true }).first()).toBeVisible()
    await page.waitForLoadState('networkidle')
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth) // prettier-ignore
    expect(overflow, path).toBe(0)
    const aside = page.locator('aside')
    if (await aside.isVisible()) {
      expect(await aside.evaluate((el) => el.scrollWidth - el.clientWidth), path).toBe(0)
    }
  }
})

test('the user menu switches the theme and goes back to following the device', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'light' })
  await register(page, 'lars')
  await page.getByRole('button', { name: 'lars: User menu' }).click()
  const toggle = page.getByRole('menuitemcheckbox', { name: 'Dark mode' })
  await toggle.click()
  await expect(toggle).toBeChecked()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await page.reload()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await page.getByRole('button', { name: 'lars: User menu' }).click()
  await toggle.click()
  await expect(page.locator('html')).not.toHaveClass(/dark/)
  await page.emulateMedia({ colorScheme: 'dark' })
  await expect(page.locator('html')).toHaveClass(/dark/)
})

test('the user menu opens the settings and logs out', async ({ page }) => {
  await register(page, 'lars')
  const box = (await page.getByRole('button', { name: 'lars: User menu' }).boundingBox())!
  expect(box.y + box.height, 'at the bottom of the screen').toBeGreaterThan(page.viewportSize()!.height - 60)
  await page.getByRole('button', { name: 'lars: User menu' }).click()
  await page.getByRole('menuitem', { name: 'Settings' }).click()
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
  await page.getByRole('button', { name: 'lars: User menu' }).click()
  await page.getByRole('menuitem', { name: 'Log out' }).click()
  await expect(page.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
})

test('a profile has a name, a picture and a description', async ({ page, browser, baseURL }) => {
  await register(page, 'lars')
  await openSettings(page, 'Profile and account')
  await page.getByLabel('Username').fill('lars.b')
  await page.getByLabel('Description').fill('Runs before breakfast')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Saved')).toBeVisible()

  const picture = page.locator('main section img')
  const choose = async (name: string, buffer: Buffer) => {
    const chooser = page.waitForEvent('filechooser')
    await page.getByRole('button', { name: 'Choose picture' }).click()
    await (await chooser).setFiles({ name, mimeType: 'image/png', buffer })
  }
  await choose('broken.png', Buffer.from('no picture'))
  await expect(page.getByText('This picture cannot be used.')).toBeVisible()
  await expect(picture).toHaveCount(0)
  await choose('large.png', await page.screenshot()) // not square and much larger than allowed
  await expect(picture).toBeVisible()
  await expect.poll(() => picture.evaluate((img: HTMLImageElement) => [img.naturalWidth, img.naturalHeight])).toEqual([256, 256]) // prettier-ignore

  // others see it in a common group
  await api(page, 'PUT', '/admin/mode', { mode: 'open' })
  const { id } = await api(page, 'POST', '/groups', { name: 'Crew' })
  const { join_token } = await api(page, 'GET', `/groups/${id}`)
  const anna = await secondPage(browser, baseURL)
  await register(anna, 'anna')
  await api(anna, 'POST', `/join/${join_token}`)
  await anna.goto(`/groups/${id}`)
  await anna.getByRole('tab', { name: 'Members' }).click()
  await expect(anna.getByText('lars.b')).toBeVisible()
  await expect(anna.getByText('Runs before breakfast')).toBeVisible()
  await expect.poll(() => anna.locator('main img').evaluate((img: HTMLImageElement) => img.naturalWidth)).toBe(256)

  await page.getByRole('button', { name: 'Remove picture' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Remove' }).click()
  await expect(picture).toHaveCount(0)
})

test('the version is shown with a hint about updates', async ({ page }) => {
  await register(page, 'lars')
  await openSettings(page, 'About')
  const about = page.getByRole('region', { name: 'About' })
  await expect(about.getByText('dev', { exact: true })).toBeVisible()
  const update = about.getByRole('link', { name: 'v9.0.0 available' })
  await expect(update).toHaveCount(0)
  // The real check would need a release that is newer than this code.
  await page.route('**/api/version', (route) => route.fulfill({ json: { version: 'v1.0.0', update: 'v9.0.0' } }))
  await page.reload()
  await expect(update).toHaveAttribute('href', /releases\/latest$/)
})

import { dashboard, expect, linkedProvider, logOut, newUser, opened, registered, registeredWithProvider, test, withProvider } from './helpers'

// Logging in with an account somewhere else: the apps are set up with one
// provider, the server the suite runs itself, which they call Google, and
// whose page says who logged in there. social.go does the flow.

test('an account is made by logging in with a provider, and logs in with it after', async ({ page }) => {
  const user = await registeredWithProvider(page)
  await expect(page.getByText(`Welcome, ${user.name}!`)).toBeVisible()
  // Verified, as the provider says the email is, and with no password:
  // the account it's linked to is its way in.
  await opened(page, '/settings/security')
  await expect(page.getByLabel('Current password')).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Set a password' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Accounts elsewhere' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Unlink Google' })).toBeVisible()

  await logOut(page)
  await page.goto('/login')
  await page.getByRole('link', { name: 'Continue with Google' }).click()
  await withProvider(page, user)
  await expect(dashboard(page, user)).toBeVisible()
})

test('an account links a provider on its security page, and unlinks it', async ({ page, browser }, info) => {
  const user = await registered(page, info)
  await linkedProvider(page, user)
  await expect(page.getByRole('button', { name: 'Unlink Google' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Link Google' })).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Notifications, 1 unread' })).toBeVisible()

  // It logs the account in from then on, in a browser of its own.
  const other = await browser.newContext()
  const theirs = await other.newPage()
  await theirs.goto('/login')
  await theirs.getByRole('link', { name: 'Continue with Google' }).click()
  await withProvider(theirs, user)
  await expect(dashboard(theirs, user)).toBeVisible()
  await other.close()

  // Unlinked, it doesn't: the password is the account's way in again.
  await opened(page, '/settings/security')
  await page.getByRole('button', { name: 'Unlink Google' }).click()
  await expect(page.getByText('Google unlinked.')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Link Google' })).toBeVisible()
})

test("a provider's word about an email that has an account logs nobody in", async ({ page }, info) => {
  const user = await registered(page, info)
  await logOut(page)
  await page.goto('/login')
  await page.getByRole('link', { name: 'Continue with Google' }).click()
  await withProvider(page, user)
  await expect(page.getByText('That email has an account already')).toBeVisible()
  await expect(page).toHaveURL(/\/login$/)

  // Nor does one it won't say has been verified.
  await page.goto('/register')
  await page.getByRole('link', { name: 'Continue with Google' }).click()
  await withProvider(page, newUser(), false)
  await expect(page.getByText("Google hasn't verified that email")).toBeVisible()
  await expect(page).toHaveURL(/\/register$/)
})

import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { authenticator, expect, linkedProvider, logIn, logOut, madeToken, mailedLink, newUser, opened, register, registered, test, totp } from './helpers'

// WCAG 2.2's A and AA, as axe-core checks them: WCAG 2.1's AA, which the
// laws that require accessibility point at, and 2.2's few criteria more.
const wcag = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa']

// accessible checks the page as it is now against them, and says what
// fails, by the rule, what it asks, and where, as axe has it, without
// stopping the test, so that one run lists every page's. It waits for the
// page to settle first: axe reads the colors as they are, and a dialog's
// or a toast's half way through fading in are colors the page never stays
// at. An animation that never ends, as a spinner's, is left to run.
async function accessible(page: Page, what: string) {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== 'running' || a.effect?.getComputedTiming().iterations === Infinity),
  )
  const { violations } = await new AxeBuilder({ page }).withTags(wcag).analyze()
  const found = violations.map(
    (v) =>
      `${v.id}: ${v.help}\n` +
      v.nodes.map((n) => `    ${n.target.join(' ')}: ${(n.failureSummary ?? '').replace(/\s+/g, ' ')}`).join('\n'),
  )
  expect.soft(found, `${what}: what WCAG 2.2's A and AA find`).toEqual([])
}

// heading waits for the page's own heading, the sign it's the one asked for.
async function shown(page: Page, path: string, heading: string | RegExp) {
  await page.goto(path)
  await expect(page.getByRole('heading', { name: heading, level: 1 })).toBeVisible()
}

// Each page in light and in dark, as the starters follow the browser's
// scheme until the appearance page picks one: a contrast that passes on
// white can fail on the dark background.
for (const colorScheme of ['light', 'dark'] as const) {
  test.describe(`in ${colorScheme}`, () => {
    test.use({ colorScheme })

    test("a guest's pages keep WCAG 2.2's A and AA", async ({ page }) => {
      await shown(page, '/', /./)
      await accessible(page, 'the welcome page')
      await shown(page, '/login', 'Log in')
      await accessible(page, 'the login page')
      await shown(page, '/register', /./)
      await accessible(page, 'the register page')
      await page.getByRole('button', { name: 'Use a passkey instead' }).click()
      await expect(page.getByRole('button', { name: 'Mail me a link' })).toBeVisible()
      await accessible(page, 'the register page, with a passkey')
      await shown(page, '/forgot-password', 'Forgotten your password, or lost your passkey?')
      await accessible(page, 'the forgotten password page')
      await page.goto('/no-such-page')
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
      await accessible(page, 'the error page')
    })

    test("a form's errors keep them", async ({ page }) => {
      await logIn(page, newUser())
      await expect(page.getByText("the email and password don't match an account")).toBeVisible()
      await accessible(page, 'the login page, with its error')
      // A password too short for the app, which the browser's own checks
      // of a field let through, as they have no length to hold it to.
      await page.goto('/register')
      await page.getByLabel('Name').fill('Ann Lee')
      await page.getByLabel('Email').fill(newUser().email)
      await page.getByLabel('Password', { exact: true }).fill('short')
      await page.getByLabel('Password again').fill('short')
      await page.getByRole('button', { name: 'Register' }).click()
      await expect(page.getByText('password must be at least 8 characters')).toBeVisible()
      await accessible(page, 'the register page, with its errors')
    })

    test("a user's pages keep them", async ({ page }, info) => {
      const user = newUser()
      await register(page, user)
      await accessible(page, 'the page that asks to verify the email')
      await page.goto(await mailedLink(info, user.email, '/verify-email/'))
      await opened(page, '/dashboard')
      await accessible(page, 'the dashboard')
      for (const [path, what] of [
        ['/settings/profile', 'the profile settings'],
        ['/settings/security', 'the security settings'],
        ['/settings/appearance', 'the appearance settings'],
        ['/settings/tokens', 'the tokens settings'],
        ['/confirm-password', 'the page that asks for the password again'],
      ]) {
        await opened(page, path)
        await accessible(page, what)
      }
      // The security page with an account linked somewhere else, which
      // logs in with no password.
      await linkedProvider(page, user)
      await accessible(page, 'the security settings, with an account linked')
      // A token made is shown once, and is a notification, which the bell
      // and its list have.
      await madeToken(page, 'My script')
      await accessible(page, 'the tokens settings, with a new token')
      await opened(page, '/notifications')
      await accessible(page, 'the notifications')
    })

    test('a dialog, the menu and a toast keep them', async ({ page }, info) => {
      await registered(page, info)
      await opened(page, '/settings/profile')
      await page.getByRole('button', { name: 'Your account' }).click()
      await expect(page.getByRole('menuitem', { name: 'Log out' })).toBeVisible()
      await accessible(page, "the user's menu, open")
      await page.keyboard.press('Escape')

      await page.getByLabel('Name').fill('Ann Smith')
      await page.getByRole('button', { name: 'Save' }).click()
      await expect(page.getByText('Profile saved.')).toBeVisible()
      await accessible(page, 'a toast')

      await page.getByRole('button', { name: 'Delete my account' }).click()
      await expect(page.getByRole('dialog', { name: 'Delete your account?' })).toBeVisible()
      await accessible(page, 'the dialog that deletes the account')
      await page.keyboard.press('Escape')

      await opened(page, '/settings/security')
      await page.getByRole('button', { name: 'Add a passkey' }).click()
      await expect(page.getByRole('dialog', { name: 'Add a passkey' })).toBeVisible()
      await accessible(page, 'the dialog that adds a passkey')
    })

    test('the second factor, and the links mailed, keep them', async ({ page }, info) => {
      const user = await registered(page, info)
      await opened(page, '/settings/security')
      await page.getByRole('button', { name: 'Turn two-factor logins on' }).click()
      const key = await page.getByText(/^[A-Z2-7]{4}( [A-Z2-7]{1,4})+$/).innerText()
      await accessible(page, 'the security settings, turning two-factor logins on')
      await page.getByLabel('The code from the app').fill(totp(key))
      await page.getByRole('button', { name: 'Turn on' }).click()
      await expect(page.getByText('Two-factor logins are on.')).toBeVisible()
      await accessible(page, 'the security settings, with the recovery codes')

      await logOut(page)
      await logIn(page, user)
      await expect(page).toHaveURL(/\/two-factor-challenge$/)
      await accessible(page, 'the page that asks for the second factor')

      // A forgotten password's link.
      await page.goto('/forgot-password')
      await page.getByLabel('Email').fill(user.email)
      await page.getByRole('button', { name: 'Mail me a link' }).click()
      await expect(page.getByText('If that email has an account, a link to reset its password is on its way.')).toBeVisible()
      await page.goto(await mailedLink(info, user.email, '/reset-password/'))
      await expect(page.getByLabel('Email')).toHaveValue(user.email)
      await accessible(page, 'the page that sets a forgotten password')

      // A registration with a passkey's link.
      const other = newUser()
      await authenticator(page)
      await page.goto('/register')
      await page.getByRole('button', { name: 'Use a passkey instead' }).click()
      await page.getByLabel('Name').fill(other.name)
      await page.getByLabel('Email').fill(other.email)
      await page.getByRole('button', { name: 'Mail me a link' }).click()
      await expect(page.getByText(`We've mailed a link to ${other.email}`)).toBeVisible()
      await accessible(page, 'the register page, its link mailed')
      await page.goto(await mailedLink(info, other.email, '/register/passkey/'))
      await expect(page.getByRole('button', { name: 'Make your passkey' })).toBeVisible()
      await accessible(page, 'the page that makes a passkey to register with')
    })
  })
}

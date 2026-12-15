import { mkdir } from 'node:fs/promises'
import { join, resolve } from 'node:path'
import { expect, type Page, test } from '@playwright/test'

const screenshotDirectory = resolve(
  process.cwd(),
  '../../tmp/profile-screenshots',
)

const currentUser = {
  id: '01995ac1-bbe4-7ef2-a3c1-f718f3682a01',
  email: 'ada@example.com',
  first_name: 'Ada',
  second_name: '',
  first_last_name: 'Lovelace',
  second_last_name: '',
  display_name: 'Ada Lovelace',
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}

async function mockProfileApi(page: Page, state: { passwordChanged: boolean }) {
  await page.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url())
    if (url.pathname === '/api/v1/auth/change-password') {
      state.passwordChanged = true
      await route.fulfill({ status: 204 })
      return
    }
    if (url.pathname === '/api/v1/users/me/capabilities') {
      await route.fulfill({ json: { data: { capabilities: [] } } })
      return
    }
    if (url.pathname === '/api/v1/users/me') {
      if (state.passwordChanged) {
        await route.fulfill({
          json: {
            error: { code: 'invalid_access_token', message: 'invalid' },
          },
          status: 401,
        })
        return
      }
      await route.fulfill({ json: { data: { user: currentUser } } })
      return
    }
    await route.fulfill({ json: { data: {} } })
  })
}

async function openProfile(
  page: Page,
  options: { height: number; width: number },
) {
  const state = { passwordChanged: false }
  await mockProfileApi(page, state)
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.setViewportSize({
    height: options.height,
    width: options.width,
  })
  await page.goto('/profile')
  await expect(page.getByRole('heading', { name: 'Perfil' })).toBeVisible()
  return state
}

async function capture(page: Page, name: string) {
  await mkdir(screenshotDirectory, { recursive: true })
  await page.screenshot({
    animations: 'disabled',
    fullPage: true,
    path: join(screenshotDirectory, name),
  })
}

test('profile shows read-only identity and changes the password on desktop', async ({
  page,
}) => {
  const state = await openProfile(page, { height: 900, width: 1440 })

  await expect(page.getByText('Ada Lovelace')).toBeVisible()
  await expect(page.getByText('ada@example.com')).toBeVisible()
  await expect(page.locator('input[type="email"]')).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Perfil' })).toBeVisible()

  await page.locator('#current-password').fill('old-password')
  await page.locator('#new-password').fill('new-password-123')
  await page.locator('#confirm-password').fill('new-password-123')
  await capture(page, 'profile-desktop.png')

  await page.getByRole('button', { name: 'Cambiar contraseña' }).click()

  await expect(page).toHaveURL(/\/sign-in/)
  await expect(
    page.getByText(
      'Tu contraseña se actualizó. Inicia sesión de nuevo con la nueva.',
    ),
  ).toBeVisible()
  expect(state.passwordChanged).toBe(true)
})

test('profile fits the mobile viewport', async ({ page }) => {
  const state = { passwordChanged: false }
  await mockProfileApi(page, state)
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.setViewportSize({ height: 812, width: 375 })
  await page.goto('/profile')
  await expect(page.getByRole('heading', { name: 'Perfil' })).toBeVisible()
  await expect(page.locator('#current-password')).toBeInViewport()
  await capture(page, 'profile-mobile.png')
})

import { mkdir } from 'node:fs/promises'
import { join, resolve } from 'node:path'
import { expect, type Page, test } from '@playwright/test'

const screenshotDirectory = resolve(
  process.cwd(),
  '../../tmp/review-screenshots',
)
const credentials = {
  email: process.env.COMLEDGE_E2E_EMAIL ?? 'admin@example.com',
  password: process.env.COMLEDGE_E2E_PASSWORD ?? 'change-me',
}

type Theme = 'light' | 'dark'

test.describe.configure({ mode: 'serial' })

test.beforeAll(async () => {
  await mkdir(screenshotDirectory, { recursive: true })
})

async function setPreferences(page: Page, theme: Theme) {
  await page.addInitScript(
    ({ selectedTheme }) => {
      window.localStorage.setItem('comledge.web.language', 'es')
      window.localStorage.setItem('comledge.web.theme', selectedTheme)
      window.localStorage.setItem('comledge.web.theme-source', 'user')
    },
    { selectedTheme: theme },
  )
}

async function settle(page: Page, delay = 800) {
  await page.waitForLoadState('networkidle')
  if (delay > 0) {
    await page.waitForTimeout(delay)
  }
}

async function openSignIn(
  page: Page,
  options: {
    height: number
    reducedMotion?: boolean
    theme: Theme
    width: number
  },
) {
  await page.setViewportSize({
    height: options.height,
    width: options.width,
  })
  await page.emulateMedia({
    reducedMotion: options.reducedMotion ? 'reduce' : 'no-preference',
  })
  await setPreferences(page, options.theme)
  await page.goto('/sign-in')
  await expect(page).toHaveURL(/\/sign-in$/)
  await expect(page.locator('html')).toHaveAttribute(
    'data-theme',
    options.theme,
  )
  await settle(page, options.reducedMotion ? 0 : 800)
}

async function signIn(page: Page, theme: Theme, width: number, height: number) {
  await openSignIn(page, {
    height,
    theme,
    width,
  })
  await page.locator('#email').fill(credentials.email)
  await page.locator('#password').fill(credentials.password)
  await page.getByRole('button', { name: 'Iniciar sesión' }).click()
  await expect(page).toHaveURL('/')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await settle(page)
}

async function capture(page: Page, name: string) {
  await page.screenshot({
    animations: 'disabled',
    fullPage: false,
    path: join(screenshotDirectory, name),
  })
}

test('01 sign-in desktop light', async ({ page }) => {
  await openSignIn(page, {
    height: 800,
    theme: 'light',
    width: 1280,
  })
  await capture(page, '01-sign-in-desktop-light.png')
})

test('02 sign-in desktop dark', async ({ page }) => {
  await openSignIn(page, {
    height: 800,
    theme: 'dark',
    width: 1280,
  })
  await capture(page, '02-sign-in-desktop-dark.png')
})

test('03 sign-in desktop validation error', async ({ page }) => {
  await openSignIn(page, {
    height: 800,
    theme: 'light',
    width: 1280,
  })
  await page.getByRole('button', { name: 'Iniciar sesión' }).click()
  await expect(page.getByRole('alert')).toBeVisible()
  await capture(page, '03-sign-in-desktop-light-error.png')
})

test('04 sign-in mobile light', async ({ page }) => {
  await openSignIn(page, {
    height: 812,
    theme: 'light',
    width: 375,
  })
  await expect(page.locator('#email')).toBeInViewport()
  await capture(page, '04-sign-in-mobile-light.png')
})

test('05 home desktop light', async ({ page }) => {
  await signIn(page, 'light', 1280, 800)
  await capture(page, '05-home-desktop-light.png')

  const signOut = page.getByRole('button', { name: 'Cerrar sesión' })
  const beforeScroll = await signOut.boundingBox()
  const scrollTop = await page.evaluate(() => {
    const scrollable = [...document.querySelectorAll<HTMLElement>('div')].find(
      (element) =>
        getComputedStyle(element).overflowY === 'auto' &&
        element.scrollHeight > element.clientHeight,
    )
    if (!scrollable) return 0
    scrollable.scrollTop = scrollable.scrollHeight
    return scrollable.scrollTop
  })
  const afterScroll = await signOut.boundingBox()

  expect(scrollTop).toBeGreaterThan(0)
  expect(afterScroll?.y).toBeCloseTo(beforeScroll?.y ?? 0, 0)
})

test('06 home desktop light with collapsed sidebar', async ({ page }) => {
  await signIn(page, 'light', 1280, 800)
  await page.getByRole('button', { name: 'Colapsar barra lateral' }).click()
  await expect(
    page.getByRole('button', { name: 'Expandir barra lateral' }),
  ).toBeVisible()
  await page.waitForTimeout(400)
  await capture(page, '06-home-desktop-light-collapsed.png')
})

test('07 home desktop dark', async ({ page }) => {
  await signIn(page, 'dark', 1280, 800)
  await capture(page, '07-home-desktop-dark.png')
})

test('08 home mobile light', async ({ page }) => {
  await signIn(page, 'light', 375, 812)
  await capture(page, '08-home-mobile-light.png')
})

test('09 home mobile light with drawer', async ({ page }) => {
  await signIn(page, 'light', 375, 812)
  await page.getByRole('button', { name: 'Abrir menú' }).click()
  await expect(
    page
      .getByRole('complementary')
      .getByRole('button', { name: 'Cerrar menú' }),
  ).toBeVisible()
  await page.waitForTimeout(400)
  await capture(page, '09-home-mobile-light-drawer.png')
})

test('10 sign-in desktop with reduced motion', async ({ page }) => {
  await openSignIn(page, {
    height: 800,
    reducedMotion: true,
    theme: 'light',
    width: 1280,
  })
  await capture(page, '10-sign-in-desktop-light-reduced-motion.png')
})

import { expect, type Page, test } from '@playwright/test'

const admin = {
  id: '01995ac1-bbe4-7ef2-a3c1-f718f3682a01',
  email: 'admin@example.com',
  first_name: 'Admin',
  second_name: '',
  first_last_name: 'User',
  second_last_name: '',
  display_name: 'Admin User',
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}

const managedUser = {
  ...admin,
  id: '01995ac1-bbe4-7ef2-a3c1-f718f3682a02',
  email: 'ada@example.com',
  first_name: 'Ada',
  first_last_name: 'Lovelace',
  display_name: 'Ada Lovelace',
}

async function mockUserApi(page: Page) {
  await page.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url())
    if (url.pathname === '/api/v1/users/me') {
      await route.fulfill({ json: { data: { user: admin } } })
      return
    }
    if (url.pathname === '/api/v1/users/me/capabilities') {
      await route.fulfill({
        json: {
          data: {
            capabilities: [
              'user.manage',
              'role.manage',
              'section.manage',
              'article_type.manage',
              'article_level.manage',
            ],
          },
        },
      })
      return
    }
    if (url.pathname === '/api/v1/users') {
      await route.fulfill({
        json: {
          data: { users: [admin, managedUser] },
          meta: { page_size: 20 },
        },
      })
      return
    }
    if (url.pathname === '/api/v1/roles') {
      await route.fulfill({ json: { data: { roles: [] } } })
      return
    }
    if (url.pathname === '/api/v1/permissions') {
      await route.fulfill({ json: { data: { permissions: [] } } })
      return
    }
    await route.fulfill({ json: { data: {} } })
  })
}

test('user administration list and create view are responsive', async ({ page }) => {
  await mockUserApi(page)
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.goto('/users')

  await expect(page.getByRole('heading', { name: 'Usuarios' })).toBeVisible()
  await expect(page.getByText('Ada Lovelace')).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Activos', exact: true }),
  ).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByText('Mostrando usuarios activos')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Anterior' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Siguiente' })).toBeVisible()
  await page.getByRole('button', { name: /Abrir acciones/ }).first().click()
  await expect(page.getByRole('menu')).toBeVisible()
  await expect(page.getByRole('menu').getByRole('menuitem').first()).toBeVisible()
  await expect(page.locator('body')).toHaveCSS('overflow', 'visible')
  await page.keyboard.press('Escape')

  const pageSize = page.getByRole('spinbutton', { name: 'Por página' })
  await pageSize.fill('10')
  await pageSize.press('Enter')
  await expect(page).toHaveURL(/limit=10/)

  await page.setViewportSize({ height: 812, width: 375 })
  await page.getByRole('button', { name: 'Abrir filtros' }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await page
    .getByRole('dialog')
    .getByRole('button', { name: 'Inactivos', exact: true })
    .click()
  await expect(page).toHaveURL(/status=inactive/)
  await expect(page.getByText('Mostrando usuarios inactivos')).toBeVisible()

  await page.getByRole('button', { name: 'Crear usuario' }).click()
  await expect(page).toHaveURL(/\/users\/new$/)
  await expect(page.getByRole('heading', { name: 'Crear usuario' })).toBeVisible()

  await expect(page.locator('#create-user-email')).toBeInViewport()
  await expect(page.getByRole('button', { name: 'Crear usuario' }).last()).toBeVisible()
})

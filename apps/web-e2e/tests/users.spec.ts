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

const roleCatalog = Array.from({ length: 6 }, (_, index) => ({
  id: `01995ac1-bbe4-7ef2-a3c1-f718f3682a${String(index + 3).padStart(2, '0')}`,
  key: `role_${index + 1}`,
  name: `Rol ${index + 1}`,
  description: `Descripción del rol ${index + 1}`,
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}))

const permissionCatalog = Array.from({ length: 6 }, (_, index) => ({
  id: `01995ac1-bbe4-7ef2-a3c1-f718f3682a${String(index + 13).padStart(2, '0')}`,
  key: `permission_${index + 1}`,
  description: `Descripción del permiso ${index + 1}`,
  scopes: ['global_user'],
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}))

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
      const cursor = url.searchParams.get('cursor')
      await route.fulfill({
        json: {
          data: {
            roles: cursor ? roleCatalog.slice(5) : roleCatalog.slice(0, 5),
          },
          meta: cursor
            ? { prev_cursor: 'previous-page', page_size: 5 }
            : { next_cursor: 'next-page', page_size: 5 },
        },
      })
      return
    }
    if (url.pathname === '/api/v1/permissions') {
      const cursor = url.searchParams.get('cursor')
      await route.fulfill({
        json: {
          data: {
            permissions: cursor
              ? permissionCatalog.slice(5)
              : permissionCatalog.slice(0, 5),
          },
          meta: cursor
            ? { prev_cursor: 'previous-page', page_size: 5 }
            : { next_cursor: 'next-page', page_size: 5 },
        },
      })
      return
    }
    await route.fulfill({ json: { data: {} } })
  })
}

test('user administration list and create view are responsive', async ({
  page,
}) => {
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
  await page
    .getByRole('button', { name: /Abrir acciones/ })
    .first()
    .click()
  await expect(page.getByRole('menu')).toBeVisible()
  await expect(
    page.getByRole('menu').getByRole('menuitem').first(),
  ).toBeVisible()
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
  await expect(
    page.getByRole('heading', { name: 'Crear usuario' }),
  ).toBeVisible()

  await expect(page.locator('#create-user-email')).toBeInViewport()
  await expect(
    page.getByRole('button', { name: 'Crear usuario' }).last(),
  ).toBeVisible()
  await expect(page.getByText('Rol 5', { exact: true })).toBeVisible()
  await expect(page.getByText('Rol 6', { exact: true })).not.toBeVisible()
  await expect(
    page.getByText('Descripción del permiso 5', { exact: true }),
  ).toBeVisible()
  await expect(
    page.getByText('Descripción del permiso 6', { exact: true }),
  ).not.toBeVisible()
  await page
    .getByRole('navigation', { name: 'Paginación de roles' })
    .getByRole('button', { name: 'Siguiente', exact: true })
    .click()
  await expect(page.getByText('Rol 6', { exact: true })).toBeVisible()
})

test('a row action runs from the keyboard', async ({ page }) => {
  await mockUserApi(page)
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.goto('/users')

  const trigger = page.getByRole('button', { name: /Abrir acciones/ }).first()
  await trigger.focus()
  await page.keyboard.press('ArrowDown')
  const edit = page.getByRole('menu').getByRole('menuitem').first()
  await expect(edit).toBeFocused()
  await expect(edit).toContainText('Editar')

  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(new RegExp(`/users/${admin.id}$`))
})

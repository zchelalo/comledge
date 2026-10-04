import { expect, type Page, test } from '@playwright/test'

const typeID = '01995ac1-bbe4-7ef2-a3c1-f718f3682c01'
const levelID = '01995ac1-bbe4-7ef2-a3c1-f718f3682c02'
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
const articleType = {
  id: typeID,
  key: 'guide',
  name: 'Guide',
  description: 'Practical knowledge',
  owner_can_edit: true,
  owner_can_manage_permissions: true,
  requires_publication: true,
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}
const articleLevel = {
  id: levelID,
  key: 'internal',
  name: 'Internal',
  description: 'Internal knowledge',
  sort_order: 10,
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}
const articleTypePermission = {
  id: '00000000-0000-7000-8000-000000000011',
  key: 'article.view',
  description: 'View articles',
  scopes: ['article_type'],
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}
const globalPermissions = [
  'article_level.manage',
  'article_type.manage',
  'section.manage',
  'role.manage',
  'user.manage',
].map((key, index) => ({
  id: `00000000-0000-7000-8000-0000000000${String(index + 22).padStart(2, '0')}`,
  key,
  description: key,
  scopes: [],
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}))

async function mockApi(page: Page) {
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    if (url.pathname === '/api/v1/users/me') {
      await route.fulfill({ json: { data: { user: admin } } })
      return
    }
    if (url.pathname === '/api/v1/users/me/capabilities') {
      await route.fulfill({
        json: {
          data: {
            capabilities: ['article_type.manage', 'article_level.manage'],
          },
        },
      })
      return
    }
    if (url.pathname === '/api/v1/article-types') {
      await route.fulfill({
        json: { data: { article_types: [articleType] }, meta: {} },
      })
      return
    }
    if (url.pathname === '/api/v1/article-levels') {
      await route.fulfill({
        json: { data: { article_levels: [articleLevel] }, meta: {} },
      })
      return
    }
    if (url.pathname === '/api/v1/article-types/guide') {
      await route.fulfill({ json: { data: { article_type: articleType } } })
      return
    }
    if (url.pathname === `/api/v1/article-types/${typeID}/permissions`) {
      await route.fulfill({ json: { data: { roles: [], users: [] } } })
      return
    }
    if (url.pathname === '/api/v1/users') {
      await route.fulfill({ json: { data: { users: [admin] }, meta: {} } })
      return
    }
    if (url.pathname === '/api/v1/roles') {
      await route.fulfill({ json: { data: { roles: [] }, meta: {} } })
      return
    }
    if (url.pathname === '/api/v1/permissions') {
      const limit = url.searchParams.get('limit')
      await route.fulfill({
        json: {
          data: {
            permissions:
              limit === '100'
                ? [...globalPermissions, articleTypePermission]
                : globalPermissions,
          },
          meta: {},
        },
      })
      return
    }
    if (
      url.pathname === `/api/v1/article-types/${typeID}` &&
      request.method() === 'PATCH'
    ) {
      await route.fulfill({ status: 204 })
      return
    }
    await route.fulfill({ json: { data: {} } })
  })
}

test('article catalogs reuse the admin layout and type edit uses UUID', async ({
  page,
}) => {
  await mockApi(page)
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })

  await page.goto('/article-types')
  await expect(
    page.getByRole('heading', { name: 'Tipos de artículo' }),
  ).toBeVisible()
  await expect(page.getByText('Guide', { exact: true })).toBeVisible()

  await page.goto('/article-levels')
  await expect(
    page.getByRole('heading', { name: 'Niveles de artículo' }),
  ).toBeVisible()
  await expect(page.getByText('Internal', { exact: true })).toBeVisible()

  await page.goto('/article-types/guide')
  await expect(page.getByRole('heading', { name: 'Guide' })).toBeVisible()
  await expect(
    page.getByRole('heading', { name: 'Acceso contextual' }),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Admin User' }).click()
  // The UI is localized to Spanish; the server description is English, so this
  // also asserts the localized label wins over the fallback.
  await expect(page.getByText('Ver artículos', { exact: true })).toBeVisible()
  const request = page.waitForRequest(
    (item) =>
      item.method() === 'PATCH' &&
      new URL(item.url()).pathname === `/api/v1/article-types/${typeID}`,
  )
  await page.getByLabel('Nombre').fill('Guide updated')
  await page.getByRole('button', { name: 'Guardar cambios' }).click()
  await request

  await page.setViewportSize({ height: 844, width: 390 })
  await page.reload()
  await expect(
    page.getByRole('heading', { name: 'Acceso contextual' }),
  ).toBeVisible()
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBe(true)
})

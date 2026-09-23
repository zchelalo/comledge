import { expect, type Page, test } from '@playwright/test'

const roleID = '00000000-0000-7000-8000-000000000002'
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

function role(key: string) {
  return {
    id: roleID,
    key,
    name: 'Editor',
    description: 'Edita y consulta conocimiento',
    created_at: '2026-09-19T10:00:00Z',
    updated_at: '2026-09-19T10:00:00Z',
  }
}

async function mockRoleApi(page: Page) {
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    if (url.pathname === '/api/v1/users/me') {
      await route.fulfill({ json: { data: { user: admin } } })
      return
    }
    if (url.pathname === '/api/v1/users/me/capabilities') {
      await route.fulfill({
        json: { data: { capabilities: ['role.manage'] } },
      })
      return
    }
    if (
      request.method() === 'GET' &&
      url.pathname.startsWith('/api/v1/roles/') &&
      !url.pathname.endsWith('/permissions')
    ) {
      const key = decodeURIComponent(url.pathname.split('/').at(-1) ?? '')
      await route.fulfill({ json: { data: { role: role(key) } } })
      return
    }
    if (url.pathname === `/api/v1/roles/${roleID}/permissions`) {
      await route.fulfill({ json: { data: { permissions: [] } } })
      return
    }
    if (
      url.pathname === `/api/v1/roles/${roleID}` &&
      request.method() === 'PATCH'
    ) {
      await route.fulfill({ status: 204 })
      return
    }
    if (url.pathname === '/api/v1/permissions') {
      await route.fulfill({ json: { data: { permissions: [] }, meta: {} } })
      return
    }
    await route.fulfill({ json: { data: {} } })
  })
}

test('role editing uses the key in the URL and UUID for mutations', async ({
  page,
}) => {
  await mockRoleApi(page)
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.goto('/roles/editor')

  await expect(page.getByRole('heading', { name: 'Editor' })).toBeVisible()
  await expect(page).toHaveURL(/\/roles\/editor$/)

  const patch = page.waitForRequest(
    (request) =>
      request.method() === 'PATCH' &&
      new URL(request.url()).pathname === `/api/v1/roles/${roleID}`,
  )
  await page.locator('#edit-role-key').fill('content-editor')
  await page.getByRole('button', { name: 'Guardar cambios' }).click()

  await patch
  await expect(page).toHaveURL(/\/roles\/content-editor$/)
})

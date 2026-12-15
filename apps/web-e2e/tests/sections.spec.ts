import { expect, type Page, test } from '@playwright/test'

const rootID = '01995ac1-bbe4-7ef2-a3c1-f718f3682b01'
const childID = '01995ac1-bbe4-7ef2-a3c1-f718f3682b02'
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
const root = {
  id: rootID,
  parent_id: null,
  name: 'Engineering',
  slug: 'engineering',
  description: 'Engineering knowledge',
  sort_order: 10,
  has_children: true,
  created_by: admin.id,
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}
const child = {
  ...root,
  id: childID,
  parent_id: rootID,
  name: 'Architecture',
  slug: 'architecture',
  sort_order: 20,
  has_children: false,
}
const sibling = {
  ...child,
  id: '01995ac1-bbe4-7ef2-a3c1-f718f3682b03',
  name: 'Platform',
  slug: 'platform',
  sort_order: 30,
}

async function mockSectionApi(page: Page) {
  let childAttempts = 0
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    if (url.pathname === '/api/v1/users/me') {
      await route.fulfill({ json: { data: { user: admin } } })
      return
    }
    if (url.pathname === '/api/v1/users/me/capabilities') {
      await route.fulfill({
        json: { data: { capabilities: ['section.manage'] } },
      })
      return
    }
    if (url.pathname === '/api/v1/sections' && request.method() === 'GET') {
      const parentID = url.searchParams.get('parent_id')
      const all = url.searchParams.get('scope') === 'all'
      if (parentID === rootID && childAttempts++ === 0) {
        await route.fulfill({
          status: 500,
          json: { error: 'temporary failure' },
        })
        return
      }
      const pageSize = Number(url.searchParams.get('limit') ?? 20)
      if (parentID === rootID) {
        const cursor = url.searchParams.get('cursor')
        await route.fulfill({
          json:
            cursor === 'children-2'
              ? { data: { sections: [sibling] }, meta: { page_size: pageSize } }
              : {
                  data: { sections: [child] },
                  meta: { next_cursor: 'children-2', page_size: pageSize },
                },
        })
        return
      }
      await route.fulfill({
        json: {
          data: { sections: all ? [root, child] : [root] },
          meta: { page_size: pageSize },
        },
      })
      return
    }
    if (url.pathname === '/api/v1/sections/engineering') {
      await route.fulfill({ json: { data: { section: root } } })
      return
    }
    if (
      url.pathname === `/api/v1/sections/${rootID}` &&
      request.method() === 'PATCH'
    ) {
      await route.fulfill({ status: 204 })
      return
    }
    await route.fulfill({ json: { data: {} } })
  })
}

test('sections show their hierarchy and mutate by UUID', async ({ page }) => {
  await mockSectionApi(page)
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.goto('/sections')

  await page.getByRole('button', { name: 'Expandir Engineering' }).click()
  await expect(
    page.getByText('No se pudo cargar la sección.', { exact: true }),
  ).toBeVisible()
  await expect(
    page.getByText('Engineering knowledge', { exact: true }),
  ).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Contraer Engineering' }),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Reintentar' }).click()
  await expect(page.getByText('Architecture', { exact: true })).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Expandir Architecture' }),
  ).toHaveCount(0)

  await page.setViewportSize({ height: 844, width: 390 })
  await expect(page.getByRole('heading', { name: 'Secciones' })).toBeVisible()
  await expect(page.getByText('Architecture', { exact: true })).toBeVisible()

  await page.goto('/sections/engineering')
  await expect(page.getByRole('heading', { name: 'Engineering' })).toBeVisible()

  const patch = page.waitForRequest(
    (request) =>
      request.method() === 'PATCH' &&
      new URL(request.url()).pathname === `/api/v1/sections/${rootID}`,
  )
  await page.locator('#edit-section-slug').fill('platform-engineering')
  await page.getByRole('button', { name: 'Guardar cambios' }).click()

  await patch
  await expect(page).toHaveURL(/\/sections\/platform-engineering$/)
})

test('sections load additional children pages', async ({ page }) => {
  await mockSectionApi(page)
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.goto('/sections')

  await page.getByRole('button', { name: 'Expandir Engineering' }).click()
  await page.getByRole('button', { name: 'Reintentar' }).click()
  await expect(page.getByText('Architecture', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'Mostrar más' }).click()
  await expect(page.getByText('Platform', { exact: true })).toBeVisible()
})

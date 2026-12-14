import { expect, type Page, test } from '@playwright/test'

const now = '2026-09-19T10:00:00Z'
const admin = {
  id: '01995ac1-bbe4-7ef2-a3c1-f718f3682a01',
  email: 'admin@example.com',
  first_name: 'Admin',
  second_name: '',
  first_last_name: 'User',
  second_last_name: '',
  display_name: 'Admin User',
  created_at: now,
  updated_at: now,
}

function typeItem(index: number) {
  const number = index + 1
  return {
    id: `type-${number}`,
    key: `type-${number}`,
    name:
      number === 25 ? 'Zeta Type' : `Type ${String(number).padStart(2, '0')}`,
    description: '',
    owner_can_edit: true,
    owner_can_manage_permissions: true,
    requires_publication: true,
    created_at: now,
    updated_at: now,
  }
}

function sectionItem(index: number) {
  const number = index + 1
  return {
    id: `section-${number}`,
    parent_id: null,
    name:
      number === 25
        ? 'Zeta Section'
        : `Section ${String(number).padStart(2, '0')}`,
    slug: `section-${number}`,
    description: '',
    sort_order: number,
    has_children: false,
    created_by: admin.id,
    created_at: now,
    updated_at: now,
  }
}

function levelItem(index: number) {
  const number = index + 1
  return {
    id: `level-${number}`,
    key: `level-${number}`,
    name: `Level ${String(number).padStart(2, '0')}`,
    description: '',
    sort_order: number,
    created_at: now,
    updated_at: now,
  }
}

async function mockShell(page: Page) {
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    if (url.pathname === '/api/v1/users/me') {
      await route.fulfill({ json: { data: { user: admin } } })
      return
    }
    if (url.pathname === '/api/v1/users/me/capabilities') {
      await route.fulfill({ json: { data: { capabilities: [] } } })
      return
    }
    await route.fallback()
  })
  await page.route('**/api/v1/article-options/types*', async (route) => {
    await route.fulfill({
      json: { data: { article_types: [] }, meta: { page_size: 20 } },
    })
  })
  await page.route('**/api/v1/article-options/levels*', async (route) => {
    await route.fulfill({
      json: { data: { article_levels: [] }, meta: { page_size: 20 } },
    })
  })
}

test('article type select searches on the server and loads the next page', async ({
  page,
}) => {
  const types = Array.from({ length: 25 }, (_, index) => typeItem(index))
  await mockShell(page)
  await page.route('**/api/v1/article-options/types*', async (route) => {
    const url = new URL(route.request().url())
    const search = url.searchParams.get('search')?.toLowerCase()
    const cursor = Number(url.searchParams.get('cursor') ?? 0)
    const matched = search
      ? types.filter((item) => item.name.toLowerCase().includes(search))
      : types
    const items = matched.slice(cursor, cursor + 20)
    const next = cursor + 20 < matched.length ? String(cursor + 20) : undefined
    await route.fulfill({
      json: {
        data: { article_types: items },
        meta: { page_size: 20, next_cursor: next },
      },
    })
  })
  await page.route('**/api/v1/article-options/levels*', async (route) => {
    await route.fulfill({ json: { data: { article_levels: [] }, meta: {} } })
  })
  await page.route('**/api/v1/article-options/sections*', async (route) => {
    await route.fulfill({ json: { data: { sections: [] }, meta: {} } })
  })

  await page.goto('/articles/new')
  await expect(
    page.getByRole('heading', { name: 'Crear artículo' }),
  ).toBeVisible()

  await page.getByRole('button', { name: 'Tipo', exact: true }).click()
  await expect(page.getByRole('option', { name: 'Type 20' })).toBeVisible()
  await expect(page.getByRole('option', { name: 'Zeta Type' })).toHaveCount(0)

  const nextPage = page.waitForRequest(
    (request) =>
      new URL(request.url()).pathname === '/api/v1/article-options/types' &&
      new URL(request.url()).searchParams.get('cursor') === '20',
  )
  await page.getByRole('listbox').evaluate((element) => {
    element.scrollTop = element.scrollHeight
  })
  await nextPage
  await expect(page.getByRole('option', { name: 'Zeta Type' })).toBeVisible()

  const searchRequest = page.waitForRequest(
    (request) =>
      new URL(request.url()).pathname === '/api/v1/article-options/types' &&
      new URL(request.url()).searchParams.get('search') === 'Zeta',
  )
  await page.getByLabel('Buscar tipo').fill('Zeta')
  await searchRequest
  await page.getByRole('option', { name: 'Zeta Type' }).click()
  await expect(page.getByRole('button', { name: 'Tipo', exact: true })).toContainText(
    'Zeta Type',
  )
})

test('section parent select searches the server and saves the chosen parent', async ({
  page,
}) => {
  const sections = Array.from({ length: 25 }, (_, index) => sectionItem(index))
  let posted: Record<string, unknown> | undefined
  await mockShell(page)
  await page.route('**/api/v1/sections*', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    if (request.method() === 'POST') {
      posted = request.postDataJSON() as Record<string, unknown>
      await route.fulfill({
        json: { data: { section: { ...sections[0], slug: 'new-section' } } },
      })
      return
    }
    const search = url.searchParams.get('search')?.toLowerCase()
    const cursor = Number(url.searchParams.get('cursor') ?? 0)
    const matched = search
      ? sections.filter((item) => item.name.toLowerCase().includes(search))
      : sections
    const items = matched.slice(cursor, cursor + 20)
    const next = cursor + 20 < matched.length ? String(cursor + 20) : undefined
    await route.fulfill({
      json: {
        data: { sections: items },
        meta: { page_size: 20, next_cursor: next },
      },
    })
  })
  await page.route('**/api/v1/users/me/capabilities', async (route) => {
    await route.fulfill({
      json: { data: { capabilities: ['section.manage'] } },
    })
  })

  await page.goto('/sections/new')
  await expect(
    page.getByRole('heading', { name: 'Crear sección' }),
  ).toBeVisible()

  await page.getByRole('button', { name: 'Sección superior' }).click()
  const emptyRequest = page.waitForRequest(
    (request) =>
      new URL(request.url()).pathname === '/api/v1/sections' &&
      new URL(request.url()).searchParams.get('search') === 'NoSuchSection',
  )
  await page.getByLabel('Buscar sección superior').fill('NoSuchSection')
  await emptyRequest
  await expect(page.getByText('Sin resultados')).toBeVisible()
  await expect(
    page.getByRole('option', { name: 'Sin sección superior' }),
  ).toBeVisible()

  const searchRequest = page.waitForRequest(
    (request) =>
      new URL(request.url()).pathname === '/api/v1/sections' &&
      new URL(request.url()).searchParams.get('search') === 'Zeta',
  )
  await page.getByLabel('Buscar sección superior').fill('Zeta')
  await searchRequest
  await page.getByRole('option', { name: 'Zeta Section' }).click()

  await page.locator('#create-section-name').fill('New Section')
  await page.locator('#create-section-slug').fill('new-section')
  await page.getByRole('button', { name: 'Crear sección' }).click()
  await expect.poll(() => posted?.parent_id).toBe('section-25')
})

test('section edit keeps the newly chosen parent after clearing the search', async ({
  page,
}) => {
  const sections = Array.from({ length: 25 }, (_, index) => sectionItem(index))
  const editing = {
    ...sectionItem(0),
    id: 'section-edit',
    name: 'Engineering',
    parent_id: 'section-1',
    slug: 'engineering',
  }
  await mockShell(page)
  await page.route('**/api/v1/sections**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    if (url.pathname === '/api/v1/sections/engineering') {
      await route.fulfill({ json: { data: { section: editing } } })
      return
    }
    if (url.pathname === '/api/v1/sections/section-1') {
      await route.fulfill({ json: { data: { section: sections[0] } } })
      return
    }
    if (request.method() !== 'GET') {
      await route.fulfill({ status: 204 })
      return
    }
    const search = url.searchParams.get('search')?.toLowerCase()
    const cursor = Number(url.searchParams.get('cursor') ?? 0)
    const matched = search
      ? sections.filter((item) => item.name.toLowerCase().includes(search))
      : sections
    const items = matched.slice(cursor, cursor + 20)
    const next = cursor + 20 < matched.length ? String(cursor + 20) : undefined
    await route.fulfill({
      json: {
        data: { sections: items },
        meta: { page_size: 20, next_cursor: next },
      },
    })
  })
  await page.route('**/api/v1/users/me/capabilities', async (route) => {
    await route.fulfill({
      json: { data: { capabilities: ['section.manage'] } },
    })
  })

  await page.goto('/sections/engineering')
  await expect(page.getByRole('heading', { name: 'Engineering' })).toBeVisible()
  await page.getByRole('button', { name: 'Sección superior' }).click()
  const searchRequest = page.waitForRequest(
    (request) =>
      new URL(request.url()).pathname === '/api/v1/sections' &&
      new URL(request.url()).searchParams.get('search') === 'Zeta',
  )
  await page.getByLabel('Buscar sección superior').fill('Zeta')
  await searchRequest
  await page.getByRole('option', { name: 'Zeta Section' }).click()
  await expect(
    page.getByRole('button', { name: 'Sección superior' }),
  ).toContainText('Zeta Section')
})

test('owner select keeps the current owner and searches the directory', async ({
  page,
}) => {
  const ownerId = 'user-hidden'
  const detail = {
    article: {
      id: 'article-1',
      slug: 'getting-started',
      article_type_id: 'type-1',
      article_level_id: 'level-1',
      section_id: null,
      created_by: ownerId,
      owner_id: ownerId,
      published_version_id: null,
      draft_version_id: 'draft-1',
      sort_order: 0,
      created_at: now,
      updated_at: now,
    },
    version: {
      id: 'draft-1',
      article_id: 'article-1',
      version_number: 1,
      revision: 1,
      title: 'Getting started',
      content_json: { type: 'doc', content: [] },
      content_text: '',
      status: 'draft',
      created_by: ownerId,
      last_updated_by: ownerId,
      created_at: now,
      updated_at: now,
    },
    article_type: {
      id: 'type-1',
      key: 'guide',
      name: 'Guide',
      description: '',
      owner_can_edit: true,
      owner_can_manage_permissions: true,
      requires_publication: true,
      created_at: now,
      updated_at: now,
    },
    article_level: {
      id: 'level-1',
      key: 'internal',
      name: 'Internal',
      description: '',
      sort_order: 10,
      created_at: now,
      updated_at: now,
    },
    section_path: [],
    capabilities: ['article.reassign_owner'],
    owner: { user_id: ownerId, display_name: 'Hidden Owner' },
    contributors: [],
  }
  let reassigned: Record<string, unknown> | undefined
  await mockShell(page)
  await page.route('**/api/v1/articles/getting-started', async (route) => {
    await route.fulfill({ json: { data: detail } })
  })
  await page.route(
    '**/api/v1/articles/article-1/directory/users*',
    async (route) => {
      const url = new URL(route.request().url())
      const search = url.searchParams.get('search')?.toLowerCase()
      const users = search
        ? [
            {
              id: 'user-zeta',
              email: 'zeta@example.com',
              display_name: 'Zeta User',
            },
          ]
        : Array.from({ length: 20 }, (_, index) => ({
            id: `user-${index + 1}`,
            email: `user${index + 1}@example.com`,
            display_name: `User ${index + 1}`,
          }))
      await route.fulfill({ json: { data: { users }, meta: {} } })
    },
  )
  await page.route('**/api/v1/articles/article-1/owner', async (route) => {
    reassigned = route.request().postDataJSON() as Record<string, unknown>
    await route.fulfill({ status: 204 })
  })

  await page.goto('/articles/getting-started')
  await page.getByRole('button', { name: 'Más acciones' }).click()
  await page.getByRole('button', { name: 'Cambiar propietario' }).click()

  const dialog = page.getByRole('dialog')
  await expect(
    dialog.getByRole('button', { name: 'Nuevo propietario' }),
  ).toContainText('Hidden Owner')

  await dialog.getByRole('button', { name: 'Nuevo propietario' }).click()
  const searchRequest = page.waitForRequest(
    (request) =>
      new URL(request.url()).pathname ===
        '/api/v1/articles/article-1/directory/users' &&
      new URL(request.url()).searchParams.get('search') === 'Zeta',
  )
  await page.getByLabel('Buscar propietario').fill('Zeta')
  await searchRequest
  await page
    .getByRole('option', { name: 'Zeta User · zeta@example.com' })
    .click()
  await dialog.getByRole('button', { name: 'Guardar propietario' }).click()
  await expect.poll(() => reassigned?.owner_id).toBe('user-zeta')
})

test('hides article creation when no type allows it', async ({ page }) => {
  await mockShell(page)
  await page.route('**/api/v1/article-options/sections*', async (route) => {
    await route.fulfill({ json: { data: { sections: [] }, meta: {} } })
  })
  await page.route(/\/api\/v1\/articles(\?.*)?$/, async (route) => {
    await route.fulfill({ json: { data: { articles: [] }, meta: {} } })
  })

  await page.goto('/articles')
  await expect(
    page.getByRole('button', { name: 'Crear artículo' }),
  ).toHaveCount(0)

  await page.goto('/articles/new')
  await expect(page).toHaveURL(/\/articles(\?.*)?$/)
})

test('redirect from a denied create page does not trap browser history', async ({
  page,
}) => {
  await mockShell(page)
  await page.route('**/api/v1/article-options/sections*', async (route) => {
    await route.fulfill({ json: { data: { sections: [] }, meta: {} } })
  })
  await page.route(/\/api\/v1\/articles(\?.*)?$/, async (route) => {
    await route.fulfill({ json: { data: { articles: [] }, meta: {} } })
  })

  await page.goto('/articles')
  await page.goto('/')
  await page.goto('/articles/new')
  await expect(page).toHaveURL(/\/articles(\?.*)?$/)

  await page.goBack()
  await expect(page).toHaveURL(/\/$/)
})

test('allows creating with the contextually permitted type', async ({
  page,
}) => {
  await mockShell(page)
  await page.route('**/api/v1/article-options/types*', async (route) => {
    await route.fulfill({
      json: { data: { article_types: [typeItem(0)] }, meta: { page_size: 20 } },
    })
  })
  await page.route('**/api/v1/article-options/levels*', async (route) => {
    await route.fulfill({
      json: {
        data: { article_levels: [levelItem(0)] },
        meta: { page_size: 20 },
      },
    })
  })
  await page.route('**/api/v1/article-options/sections*', async (route) => {
    await route.fulfill({ json: { data: { sections: [] }, meta: {} } })
  })

  await page.goto('/articles/new')
  const submit = page
    .locator('main')
    .getByRole('button', { name: 'Crear artículo' })
  await expect(submit).toBeDisabled()

  await page.getByRole('button', { name: 'Tipo', exact: true }).click()
  await page.getByRole('option', { name: 'Type 01' }).click()
  await page.getByRole('button', { name: 'Nivel', exact: true }).click()
  await page.getByRole('option', { name: 'Level 01' }).click()
  await expect(submit).toBeEnabled()
})

test('keeps submit disabled when the chosen type has no permitted level', async ({
  page,
}) => {
  await mockShell(page)
  await page.route('**/api/v1/article-options/types*', async (route) => {
    await route.fulfill({
      json: { data: { article_types: [typeItem(0)] }, meta: { page_size: 20 } },
    })
  })
  await page.route('**/api/v1/article-options/sections*', async (route) => {
    await route.fulfill({ json: { data: { sections: [] }, meta: {} } })
  })

  await page.goto('/articles/new')
  await page.getByRole('button', { name: 'Tipo', exact: true }).click()
  await page.getByRole('option', { name: 'Type 01' }).click()
  await expect(
    page.locator('main').getByRole('button', { name: 'Crear artículo' }),
  ).toBeDisabled()
})

test('keeps the draft and blocks creation when availability refresh fails', async ({
  page,
}) => {
  let failTypes = false
  const posted: string[] = []
  await mockShell(page)
  await page.route('**/api/v1/article-options/types*', async (route) => {
    if (failTypes) {
      await route.fulfill({ status: 500, json: { error: 'temporary failure' } })
      return
    }
    await route.fulfill({
      json: {
        data: { article_types: [typeItem(0)] },
        meta: { page_size: 20 },
      },
    })
  })
  await page.route('**/api/v1/article-options/levels*', async (route) => {
    await route.fulfill({
      json: {
        data: { article_levels: [levelItem(0)] },
        meta: { page_size: 20 },
      },
    })
  })
  await page.route('**/api/v1/article-options/sections*', async (route) => {
    await route.fulfill({ json: { data: { sections: [] }, meta: {} } })
  })
  await page.route(/\/api\/v1\/articles(\?.*)?$/, async (route) => {
    if (route.request().method() === 'POST') {
      posted.push(route.request().postData() ?? '')
      await route.fulfill({
        json: { data: { article: { slug: 'new-article' } } },
      })
      return
    }
    await route.fulfill({ json: { data: { articles: [] }, meta: {} } })
  })

  await page.clock.install()
  await page.goto('/articles/new')
  await expect(page.locator('#article-title')).toBeVisible()
  await page.locator('#article-title').fill('Draft title')

  failTypes = true
  await page.clock.fastForward(31_000)
  await page.evaluate(() => {
    window.dispatchEvent(new Event('offline'))
    window.dispatchEvent(new Event('online'))
  })

  await expect(
    page.getByText('No se pudo comprobar si puedes crear artículos'),
  ).toBeVisible()
  await expect(page.locator('#article-title')).toHaveValue('Draft title')
  await expect(
    page.locator('main').getByRole('button', { name: 'Crear artículo' }),
  ).toBeDisabled()

  await page.locator('#article-title').press('Enter')
  await page.waitForTimeout(200)
  expect(posted).toHaveLength(0)
})

test('keeps the draft and does not redirect when availability drops to none', async ({
  page,
}) => {
  let emptyTypes = false
  await mockShell(page)
  await page.route('**/api/v1/article-options/types*', async (route) => {
    await route.fulfill({
      json: {
        data: { article_types: emptyTypes ? [] : [typeItem(0)] },
        meta: { page_size: 20 },
      },
    })
  })
  await page.route('**/api/v1/article-options/sections*', async (route) => {
    await route.fulfill({ json: { data: { sections: [] }, meta: {} } })
  })
  await page.route(/\/api\/v1\/articles(\?.*)?$/, async (route) => {
    await route.fulfill({ json: { data: { articles: [] }, meta: {} } })
  })

  await page.clock.install()
  await page.goto('/articles/new')
  await expect(page.locator('#article-title')).toBeVisible()
  await page.locator('#article-title').fill('Draft title')

  emptyTypes = true
  await page.clock.fastForward(31_000)
  await page.evaluate(() => {
    window.dispatchEvent(new Event('offline'))
    window.dispatchEvent(new Event('online'))
  })

  await expect(page.getByText('Ya no tienes permiso para crear')).toBeVisible()
  await expect(page.locator('#article-title')).toHaveValue('Draft title')
  await expect(page).toHaveURL(/\/articles\/new$/)
})

test('an open select stays visible on ArrowUp and leaves Home and End to the search', async ({
  page,
}) => {
  const types = Array.from({ length: 3 }, (_, index) => typeItem(index))
  await mockShell(page)
  await page.route('**/api/v1/article-options/types*', async (route) => {
    await route.fulfill({
      json: { data: { article_types: types }, meta: { page_size: 20 } },
    })
  })

  await page.goto('/articles/new')
  const trigger = page.getByRole('button', { name: 'Tipo', exact: true })
  await trigger.click()
  await expect(page.getByRole('listbox')).toBeVisible()
  await expect(page.getByRole('option', { name: 'Type 01' })).toBeVisible()

  await trigger.focus()
  await page.keyboard.press('ArrowUp')
  await expect(page.getByRole('listbox')).toBeVisible()
  await expect(page.getByRole('option', { name: 'Type 03' })).toBeFocused()

  const search = page.getByLabel('Buscar tipo')
  await search.fill('Type')
  await search.press('Home')
  await expect(search).toBeFocused()
  await search.press('End')
  await expect(search).toBeFocused()
})

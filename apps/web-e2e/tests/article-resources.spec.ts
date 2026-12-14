import { expect, type Page, test } from '@playwright/test'

const now = '2026-09-19T10:00:00Z'
const slug = 'resource-article'
const articleId = 'article-resources'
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

async function mockArticle(
  page: Page,
  capabilities: string[],
  options: {
    canonicalSlug?: string
    confirmFailureOnce?: boolean
    files?: unknown[]
    routeSlug?: string
  } = {},
) {
  const files = [
    ...(options.files ?? [
      {
        id: 'file-1',
        article_id: articleId,
        original_name: 'manual.pdf',
        mime_type: 'application/pdf',
        size_bytes: 2048,
        status: 'available',
        uploaded_by: admin.id,
        uploaded_at: now,
        created_at: now,
      },
    ]),
  ]
  let confirmRequests = 0
  const uploadedName = 'informe-nuevo.pdf'
  const uploadId = 'upload-e2e-1'
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.route('**/storage/**', async (route) => {
    if (route.request().method() === 'PUT') {
      await route.fulfill({ status: 200 })
      return
    }
    await route.fallback()
  })
  await page.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url())
    if (url.pathname === '/api/v1/users/me') {
      await route.fulfill({ json: { data: { user: admin } } })
      return
    }
    if (url.pathname === '/api/v1/users/me/capabilities') {
      await route.fulfill({ json: { data: { capabilities: [] } } })
      return
    }
    const routeSlug = options.routeSlug ?? slug
    const canonicalSlug = options.canonicalSlug ?? slug
    if (
      url.pathname === `/api/v1/articles/${routeSlug}` ||
      url.pathname === `/api/v1/articles/${canonicalSlug}`
    ) {
      await route.fulfill({
        json: {
          data: {
            article: {
              id: articleId,
              slug: canonicalSlug,
              article_type_id: 'type-1',
              article_level_id: 'level-1',
              section_id: null,
              created_by: admin.id,
              owner_id: admin.id,
              published_version_id: null,
              draft_version_id: 'draft-1',
              sort_order: 0,
              created_at: now,
              updated_at: now,
            },
            version: {
              id: 'draft-1',
              article_id: articleId,
              version_number: 1,
              revision: 1,
              title: 'Recursos del artículo',
              content_json: {
                type: 'doc',
                content: [
                  {
                    type: 'paragraph',
                    content: [
                      { type: 'text', text: 'Contenido del artículo.' },
                    ],
                  },
                ],
              },
              content_text: 'Contenido del artículo.',
              status: 'draft',
              created_by: admin.id,
              last_updated_by: admin.id,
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
            capabilities,
            owner: { user_id: admin.id, display_name: admin.display_name },
            contributors: [],
          },
        },
      })
      return
    }
    if (url.pathname === `/api/v1/articles/${articleId}/files`) {
      if (route.request().method() === 'POST') {
        await route.fulfill({
          json: {
            data: {
              expires_at: '2026-09-19T11:00:00Z',
              id: uploadId,
              upload_url: `/storage/${uploadId}`,
            },
          },
        })
        return
      }
      await route.fulfill({ json: { data: files, meta: { page_size: 10 } } })
      return
    }
    if (
      url.pathname ===
        `/api/v1/articles/${articleId}/files/${uploadId}/confirm` &&
      route.request().method() === 'POST'
    ) {
      confirmRequests += 1
      if (options.confirmFailureOnce && confirmRequests === 1) {
        await route.fulfill({
          status: 503,
          json: {
            error: {
              code: 'storage_unavailable',
              message: 'storage unavailable',
            },
            request_id: 'req-confirm-failure',
          },
        })
        return
      }
      const uploadedFile = {
        article_id: articleId,
        created_at: now,
        id: 'file-uploaded',
        mime_type: 'application/pdf',
        original_name: uploadedName,
        size_bytes: 5,
        status: 'available',
        uploaded_at: now,
        uploaded_by: admin.id,
      }
      files.push(uploadedFile)
      await route.fulfill({ json: { data: uploadedFile } })
      return
    }
    if (url.pathname === `/api/v1/articles/${articleId}/external-links`) {
      await route.fulfill({
        json: {
          data: {
            external_links: [
              {
                id: 'link-1',
                article_id: articleId,
                label: 'Carpeta de Drive',
                url: 'https://drive.google.com/drive/folders/abc',
                created_by: admin.id,
                created_at: now,
              },
            ],
          },
          meta: { page_size: 10 },
        },
      })
      return
    }
    await route.fallback()
  })
}

test('a reader sees resources without modification controls', async ({
  page,
}) => {
  await mockArticle(page, ['article.view'])
  await page.goto(`/articles/${slug}`)

  await expect(
    page.getByRole('heading', { name: 'Archivos y enlaces' }),
  ).toBeVisible()
  await expect(page.getByText('manual.pdf')).toBeVisible()
  await expect(
    page.getByRole('link', {
      name: 'Abrir Carpeta de Drive en una pestaña nueva',
    }),
  ).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Descargar manual.pdf' }),
  ).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Adjuntar archivo' }),
  ).toHaveCount(0)
  await expect(
    page.getByRole('button', { name: 'Adjuntar enlace' }),
  ).toHaveCount(0)
  await expect(
    page.getByRole('button', { name: 'Eliminar manual.pdf' }),
  ).toHaveCount(0)
})

test('an article without attachments shows the empty state, not an error', async ({
  page,
}) => {
  await mockArticle(page, ['article.view'], { files: [] })
  await page.goto(`/articles/${slug}`)

  await expect(
    page.getByText('Este artículo todavía no tiene archivos adjuntos.'),
  ).toBeVisible()
  await expect(
    page.getByText('No se pudieron cargar los recursos.'),
  ).toHaveCount(0)
})

test('an old slug opens the canonical article URL', async ({ page }) => {
  await mockArticle(page, ['article.view'], {
    canonicalSlug: slug,
    routeSlug: 'old-slug',
  })
  await page.goto('/articles/old-slug')

  await expect(page).toHaveURL(new RegExp(`/articles/${slug}$`))
  await expect(
    page.getByRole('heading', { name: 'Archivos y enlaces' }),
  ).toBeVisible()
})

test('resource panels split evenly on desktop', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 })
  await mockArticle(page, ['article.view'])
  await page.goto(`/articles/${slug}`)

  const files = page.getByRole('region', { name: 'Archivos', exact: true })
  const links = page.getByRole('region', { name: 'Enlaces', exact: true })
  await expect(files).toBeVisible()
  await expect(links).toBeVisible()

  const [filesBox, linksBox] = await Promise.all([
    files.boundingBox(),
    links.boundingBox(),
  ])
  expect(filesBox).not.toBeNull()
  expect(linksBox).not.toBeNull()
  expect(
    Math.abs((filesBox?.width ?? 0) - (linksBox?.width ?? 0)),
  ).toBeLessThanOrEqual(1)

  const [filesList, linksList] = await Promise.all([
    files.locator('ul').boundingBox(),
    links.locator('ul').boundingBox(),
  ])
  expect(filesList).not.toBeNull()
  expect(linksList).not.toBeNull()
  expect(
    Math.abs((filesList?.y ?? 0) - (linksList?.y ?? 0)),
  ).toBeLessThanOrEqual(1)
})

test('the attachment picker accepts any file type', async ({ page }) => {
  await mockArticle(page, ['article.view', 'article.edit'])
  await page.goto(`/articles/${slug}`)

  const files = page.getByRole('region', { name: 'Archivos', exact: true })
  await expect(files.locator('input[type="file"]')).not.toHaveAttribute(
    'accept',
  )
})

test('an editor can manage resources on a narrow viewport', async ({
  page,
}) => {
  await page.setViewportSize({ width: 375, height: 800 })
  await mockArticle(page, ['article.view', 'article.edit'])
  await page.goto(`/articles/${slug}`)

  await expect(
    page.getByRole('button', { name: 'Adjuntar archivo' }),
  ).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Adjuntar enlace' }),
  ).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Eliminar manual.pdf' }),
  ).toBeVisible()

  const fileChooser = page.waitForEvent('filechooser')
  await page.getByRole('button', { name: 'Adjuntar archivo' }).click()
  await fileChooser

  await page.getByRole('button', { name: 'Más acciones' }).click()
  await page
    .getByRole('menu')
    .getByRole('menuitem', { name: 'Adjuntar enlace' })
    .click()
  await expect(
    page.getByRole('button', { name: 'Adjuntar enlace' }),
  ).toBeFocused()
  await expect(
    page.getByRole('button', { name: 'Adjuntar enlace' }),
  ).toBeInViewport()

  await page.getByRole('button', { name: 'Adjuntar enlace' }).click()
  await expect(
    page.getByRole('dialog', { name: 'Adjuntar enlace' }),
  ).toBeVisible()
  await expect(page.getByLabel('Nombre')).toBeFocused()
  await page.getByRole('button', { name: 'Cancelar' }).click()
  await expect(
    page.getByRole('dialog', { name: 'Adjuntar enlace' }),
  ).toHaveCount(0)

  await page.getByRole('button', { name: 'Más acciones' }).click()
  await page
    .getByRole('menu')
    .getByRole('menuitem', { name: 'Editar título y slug' })
    .click()
  const identityDialog = page.getByRole('dialog', {
    name: 'Editar título y slug',
  })
  await expect(identityDialog).toBeVisible()
  await expect(
    identityDialog.getByLabel('Título', { exact: true }),
  ).toHaveValue('Recursos del artículo')
  await expect(identityDialog.getByLabel('Slug', { exact: true })).toHaveValue(
    slug,
  )
  await identityDialog.getByRole('button', { name: 'Cancelar' }).click()
  const link = page.getByRole('link', {
    name: 'Abrir Carpeta de Drive en una pestaña nueva',
  })
  await expect(link).toHaveAttribute(
    'href',
    'https://drive.google.com/drive/folders/abc',
  )
  await expect(link).toHaveAttribute('target', '_blank')
  await expect(link).toHaveAttribute('rel', 'noopener noreferrer')
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - window.innerWidth,
  )
  expect(overflow).toBeLessThanOrEqual(1)
})

test('an editor retries a confirmation 503 without repeating the upload request or PUT', async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 900 })
  await mockArticle(page, ['article.view', 'article.edit'], {
    confirmFailureOnce: true,
    files: [],
  })
  const counts = {
    confirm: 0,
    list: 0,
    put: 0,
    request: 0,
  }
  page.on('request', (request) => {
    const path = new URL(request.url()).pathname
    if (
      request.method() === 'POST' &&
      path === `/api/v1/articles/${articleId}/files`
    ) {
      counts.request += 1
    } else if (request.method() === 'PUT' && path === '/storage/upload-e2e-1') {
      counts.put += 1
    } else if (
      request.method() === 'POST' &&
      path === `/api/v1/articles/${articleId}/files/upload-e2e-1/confirm`
    ) {
      counts.confirm += 1
    } else if (
      request.method() === 'GET' &&
      path === `/api/v1/articles/${articleId}/files`
    ) {
      counts.list += 1
    }
  })
  await page.goto(`/articles/${slug}`)

  const files = page.getByRole('region', { name: 'Archivos', exact: true })
  await files.locator('input[type="file"]').setInputFiles({
    buffer: Buffer.from('hello'),
    mimeType: 'application/pdf',
    name: 'informe-nuevo.pdf',
  })
  await expect(
    page.getByText('No se pudo completar la operación.'),
  ).toBeVisible()
  await expect(files.getByRole('button', { name: 'Reintentar' })).toBeEnabled()
  await files.getByRole('button', { name: 'Reintentar' }).click()

  await expect(files.getByText('informe-nuevo.pdf')).toBeVisible()
  await expect(files.getByText('Adjuntando archivo…')).toHaveCount(0)
  expect(counts.request).toBe(1)
  expect(counts.put).toBe(1)
  expect(counts.confirm).toBe(2)
  expect(counts.list).toBeGreaterThanOrEqual(2)
})

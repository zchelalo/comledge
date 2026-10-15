import { expect, type Locator, type Page, test } from '@playwright/test'

const now = '2026-09-19T10:00:00Z'
const slug = 'editor-usability'
const articleId = 'article-editor'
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

function paragraph(text: string) {
  return { type: 'paragraph', content: [{ type: 'text', text }] }
}

function contentJson(paragraphCount: number) {
  return {
    type: 'doc',
    content: [
      ...Array.from({ length: paragraphCount }, (_, index) =>
        paragraph(
          `Párrafo ${index + 1}. Texto de relleno para poder desplazar el artículo hasta la tabla y el pie de guardado.`,
        ),
      ),
      {
        type: 'paragraph',
        content: [
          {
            type: 'text',
            marks: [{ type: 'link', attrs: { href: 'https://example.com' } }],
            text: 'Enlace real',
          },
          { type: 'text', text: ' y texto normal sin marca.' },
        ],
      },
      {
        type: 'table',
        content: [
          {
            type: 'tableRow',
            content: [
              { type: 'tableHeader', content: [paragraph('Cabecera A')] },
              { type: 'tableHeader', content: [paragraph('Cabecera B')] },
            ],
          },
          ...Array.from({ length: 3 }, () => ({
            type: 'tableRow',
            content: [
              { type: 'tableCell', content: [paragraph('Celda')] },
              { type: 'tableCell', content: [paragraph('Celda')] },
            ],
          })),
        ],
      },
      {
        type: 'codeBlock',
        attrs: { language: 'cs' },
        content: [
          {
            type: 'text',
            text: 'public Venta ProcesarVenta(Venta venta) { return venta; }',
          },
        ],
      },
      paragraph('Cierre del artículo.'),
    ],
  }
}

async function mockArticle(page: Page, paragraphCount: number) {
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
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
    if (url.pathname === `/api/v1/articles/${slug}`) {
      await route.fulfill({
        json: {
          data: {
            article: {
              id: articleId,
              slug,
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
              title: 'Editor usability',
              content_json: contentJson(paragraphCount),
              content_text: '',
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
            capabilities: ['article.edit'],
            owner: { user_id: admin.id, display_name: admin.display_name },
            contributors: [],
          },
        },
      })
      return
    }
    await route.fallback()
  })
}

async function setTheme(page: Page, theme: 'dark' | 'light') {
  await page.addInitScript((selected) => {
    window.localStorage.setItem('comledge.web.theme', selected)
    window.localStorage.setItem('comledge.web.theme-source', 'user')
  }, theme)
}

async function topOf(locator: Locator) {
  const box = await locator.boundingBox()
  expect(box).not.toBeNull()
  return box!.y
}

async function bottomOf(locator: Locator) {
  const box = await locator.boundingBox()
  expect(box).not.toBeNull()
  return box!.y + box!.height
}

// Assumes the page already shows the article editor.
async function checkDockedSave(page: Page) {
  await expect(page.locator('.tiptap')).toBeVisible({ timeout: 15000 })

  const link = page.locator('.tiptap a').first()
  await expect(link).toBeVisible()
  const decoration = await link.evaluate(
    (element) => getComputedStyle(element).textDecorationLine,
  )
  expect(decoration).toContain('underline')
  await expect(
    page.locator('.tiptap pre code .hljs-keyword').first(),
  ).toBeVisible()

  const toolbar = page.getByRole('toolbar')
  const save = page.getByRole('button', { name: 'Guardar borrador' })

  // The dock is visible before scrolling anywhere: no scrollIntoViewIfNeeded.
  await expect(save).toBeVisible()
  await save.click({ trial: true })
  expect(await bottomOf(toolbar)).toBeLessThanOrEqual((await topOf(save)) + 1)

  // Scroll to the table and open the contextual controls.
  const table = page.locator('.tiptap table')
  await table.scrollIntoViewIfNeeded()
  const cells = table.locator('td, th')
  await cells.nth(0).click()
  const controls = page.getByRole('group', { name: 'Edición de tabla' })
  await expect(controls).toBeVisible()

  // Selecting more than one cell must not throw.
  await page.keyboard.down('Shift')
  await cells.nth(3).click()
  await page.keyboard.up('Shift')
  await expect(controls).toBeVisible()

  // Toolbar and contextual controls stay above the dock, which is still
  // reachable without scrolling it into view.
  await expect(save).toBeVisible()
  await save.click({ trial: true })
  const dockTop = await topOf(save)
  expect(await bottomOf(toolbar)).toBeLessThanOrEqual(dockTop + 1)
  expect(await bottomOf(controls)).toBeLessThanOrEqual(dockTop + 1)

  // At the very end the button still floats above the closing content.
  await save.scrollIntoViewIfNeeded()
  await expect(save).toBeVisible()
  expect(await bottomOf(toolbar)).toBeLessThanOrEqual((await topOf(save)) + 1)

  const overflow = await page.evaluate(
    () =>
      document.documentElement.scrollWidth -
      document.documentElement.clientWidth,
  )
  expect(overflow).toBeLessThanOrEqual(1)
}

const viewports = [
  { height: 900, name: 'desktop', width: 1440 },
  { height: 900, name: 'tablet', width: 768 },
  { height: 844, name: 'mobile', width: 390 },
]

for (const viewport of viewports) {
  test(`the save button stays docked (${viewport.name})`, async ({ page }) => {
    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(error.message))
    await mockArticle(page, 60)
    await page.setViewportSize({
      height: viewport.height,
      width: viewport.width,
    })
    await page.goto(`/articles/${slug}`)
    await checkDockedSave(page)
    expect(errors).toEqual([])
  })
}

test('the save button never covers the toolbar on a short article and low viewport', async ({
  page,
}) => {
  await mockArticle(page, 1)
  await page.setViewportSize({ height: 520, width: 1280 })
  await page.goto(`/articles/${slug}`)
  await expect(page.locator('.tiptap')).toBeVisible({ timeout: 15000 })

  const save = page.getByRole('button', { name: 'Guardar borrador' })
  await expect(save).toBeVisible()
  const table = page.locator('.tiptap table')
  await table.scrollIntoViewIfNeeded()
  await table.locator('td, th').nth(0).click()
  await expect(
    page.getByRole('group', { name: 'Edición de tabla' }),
  ).toBeVisible()

  const toolbar = page.getByRole('toolbar')
  expect(await bottomOf(toolbar)).toBeLessThanOrEqual((await topOf(save)) + 1)
})

test('links and C# highlighting keep working in dark mode', async ({
  page,
}) => {
  await mockArticle(page, 60)
  await setTheme(page, 'dark')
  await page.setViewportSize({ height: 900, width: 1440 })
  await page.goto(`/articles/${slug}`)
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')

  const link = page.locator('.tiptap a').first()
  await expect(link).toBeVisible()
  const decoration = await link.evaluate(
    (element) => getComputedStyle(element).textDecorationLine,
  )
  expect(decoration).toContain('underline')

  await expect(
    page.locator('.tiptap pre code .hljs-keyword').first(),
  ).toBeVisible()
})

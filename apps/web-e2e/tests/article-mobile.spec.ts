import { expect, type Page, test } from '@playwright/test'

test.use({
  hasTouch: true,
  isMobile: true,
  viewport: { height: 844, width: 390 },
})

const now = '2026-09-19T10:00:00Z'
const slug = 'editor-mobile'
const admin = {
  created_at: now,
  display_name: 'Admin User',
  email: 'admin@example.com',
  first_last_name: 'User',
  first_name: 'Admin',
  id: '01995ac1-bbe4-7ef2-a3c1-f718f3682a01',
  second_last_name: '',
  second_name: '',
  updated_at: now,
}

function paragraph(text: string) {
  return { type: 'paragraph', content: [{ type: 'text', text }] }
}

function contentJson() {
  return {
    type: 'doc',
    content: [
      ...Array.from({ length: 60 }, (_, index) =>
        paragraph(
          `Párrafo ${index + 1} de relleno para desplazar el artículo.`,
        ),
      ),
      {
        type: 'codeBlock',
        attrs: { language: 'sql' },
        content: [
          {
            type: 'text',
            text: 'SELECT id, name, email, created_at FROM users WHERE email ILIKE %acme% ORDER BY created_at DESC;',
          },
        ],
      },
    ],
  }
}

async function mockArticle(
  page: Page,
  options: { delayArticles?: number } = {},
) {
  await page.addInitScript(() => {
    window.localStorage.setItem('comledge.web.language', 'es')
  })
  await page.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url())
    if (url.pathname === '/api/v1/articles' && options.delayArticles) {
      await new Promise((resolve) => setTimeout(resolve, options.delayArticles))
      await route.fulfill({ json: { data: {} } })
      return
    }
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
              article_type_id: 'type-1',
              article_level_id: 'level-1',
              created_at: now,
              created_by: admin.id,
              draft_version_id: 'draft-1',
              id: 'article-mobile',
              owner_id: admin.id,
              published_version_id: null,
              section_id: null,
              slug,
              sort_order: 0,
              updated_at: now,
            },
            article_type: {
              created_at: now,
              description: '',
              id: 'type-1',
              key: 'guide',
              name: 'Guía',
              owner_can_edit: true,
              owner_can_manage_permissions: true,
              requires_publication: true,
              updated_at: now,
            },
            article_level: {
              created_at: now,
              description: '',
              id: 'level-1',
              key: 'internal',
              name: 'Interno',
              sort_order: 10,
              updated_at: now,
            },
            capabilities: [
              'article.create',
              'article.edit',
              'article.manage_permissions',
            ],
            contributors: [],
            owner: { display_name: admin.display_name, user_id: admin.id },
            section_path: [],
            version: {
              article_id: 'article-mobile',
              content_json: contentJson(),
              content_text: '',
              created_at: now,
              created_by: admin.id,
              id: 'draft-1',
              last_updated_by: admin.id,
              revision: 1,
              status: 'draft',
              title: 'Editor móvil',
              updated_at: now,
              version_number: 1,
            },
          },
        },
      })
      return
    }
    // Avoid proxying unhandled calls to a backend that is not running.
    await route.fulfill({ json: { data: {} } })
  })
}

// The shared dev server occasionally serves the first article navigation before
// the route is ready; retry the navigation instead of failing the run.
async function openEditor(page: Page) {
  await expect(async () => {
    await page.goto(`/articles/${slug}`)
    await expect(page.locator('.tiptap')).toBeVisible({ timeout: 5000 })
  }).toPass({ timeout: 30000 })
}

async function swipe(
  page: Page,
  from: { x: number; y: number },
  to: { x: number; y: number },
) {
  const client = await page.context().newCDPSession(page)
  await client.send('Input.dispatchTouchEvent', {
    touchPoints: [{ x: from.x, y: from.y }],
    type: 'touchStart',
  })
  const steps = 8
  for (let step = 1; step <= steps; step += 1) {
    await client.send('Input.dispatchTouchEvent', {
      touchPoints: [
        {
          x: from.x + ((to.x - from.x) * step) / steps,
          y: from.y + ((to.y - from.y) * step) / steps,
        },
      ],
      type: 'touchMove',
    })
  }
  await client.send('Input.dispatchTouchEvent', {
    touchPoints: [],
    type: 'touchEnd',
  })
  await client.detach()
}

async function touchSequence(
  page: Page,
  steps: {
    points: { id: number; x: number; y: number }[]
    type: 'touchCancel' | 'touchEnd' | 'touchMove' | 'touchStart'
  }[],
) {
  const client = await page.context().newCDPSession(page)
  for (const step of steps) {
    await client.send('Input.dispatchTouchEvent', {
      touchPoints: step.points.map((point) => ({
        id: point.id,
        x: point.x,
        y: point.y,
      })),
      type: step.type,
    })
  }
  await client.detach()
}

test('mobile drawers, docked save, toolbar and favicon', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  await mockArticle(page)

  const favicon = await page.request.get('/favicon.svg')
  expect(favicon.ok()).toBeTruthy()

  await openEditor(page)

  const save = page.getByRole('button', { name: 'Guardar borrador' })
  const dock = save.locator('..')
  const toolbar = page.getByRole('toolbar')

  // The dock stays visible before and after scrolling to the end.
  await expect(save).toBeVisible()
  const toolbarBox = await toolbar.boundingBox()
  expect(toolbarBox).not.toBeNull()
  expect(toolbarBox!.y).toBeGreaterThanOrEqual(60)

  await page.evaluate(() => window.scrollTo(0, 600))
  await expect(save).toBeVisible()
  const dockBox = await save.boundingBox()
  expect(dockBox).not.toBeNull()
  expect(dockBox!.y + dockBox!.height).toBeGreaterThan(700)
  // Mid-article the dock relies on native fixed positioning: no transform at
  // all, so the browser keeps it stable while its toolbars animate.
  expect(
    await dock.evaluate((element) => getComputedStyle(element).transform),
  ).toBe('none')

  // Toolbar stays visible below the shell header after scrolling.
  await expect(toolbar).toBeVisible()
  const scrolledToolbar = await toolbar.boundingBox()
  expect(scrolledToolbar).not.toBeNull()
  expect(scrolledToolbar!.y).toBeGreaterThanOrEqual(60)
  expect(scrolledToolbar!.y).toBeLessThan(160)

  // Selecting a code block keeps copy beside the language selector.
  const codeHeader = page.locator('.tiptap pre').first()
  await codeHeader.scrollIntoViewIfNeeded()
  const language = page.getByRole('button', { name: 'Lenguaje del código' })
  const copy = page.getByRole('button', { name: 'Copiar código' })
  if ((await language.count()) > 0) {
    await expect(language).toBeVisible()
    await expect(copy).toBeVisible()
    const languageBox = await language.boundingBox()
    const copyBox = await copy.boundingBox()
    expect(languageBox).not.toBeNull()
    expect(copyBox).not.toBeNull()
    expect(Math.abs(languageBox!.height - copyBox!.height)).toBeLessThanOrEqual(
      2,
    )
    expect(copyBox!.x).toBeGreaterThan(languageBox!.x)
    // Copy sits immediately after the selector, not at the far edge of the page.
    expect(copyBox!.x - (languageBox!.x + languageBox!.width)).toBeLessThan(40)
  }

  // Exactly one compact sections trigger lives in the header on mobile.
  const sections = page.getByRole('button', { name: 'Secciones' })
  await expect(sections).toHaveCount(1)
  await expect(sections).toBeVisible()
  const scrollBefore = await page.evaluate(() => window.scrollY)
  await sections.click()
  await expect(sections).toHaveAttribute('aria-expanded', 'true')
  await expect(
    page.getByRole('button', { name: 'Cerrar navegación' }).first(),
  ).toBeVisible()
  // Focus enters the drawer and Tab stays inside it.
  await expect(page.locator('[data-drawer-close="sections"]')).toBeFocused()
  await page.keyboard.press('Tab')
  expect(
    await page.evaluate(() => {
      const drawer = document.querySelector('[data-shell-drawer="sections"]')
      return drawer?.contains(document.activeElement) ?? false
    }),
  ).toBe(true)

  // The drawer layer covers the visible viewport and freezes the background.
  const drawer = page.locator('[data-shell-drawer="sections"]')
  const drawerBox = await drawer.boundingBox()
  const viewport = page.viewportSize()!
  expect(drawerBox).not.toBeNull()
  expect(drawerBox!.y).toBeLessThanOrEqual(1)
  expect(drawerBox!.height).toBeGreaterThanOrEqual(viewport.height - 2)
  expect(await page.evaluate(() => document.body.style.overflow)).toBe('hidden')

  await page.keyboard.press('Escape')
  await expect(sections).toHaveAttribute('aria-expanded', 'false')
  await expect(sections).toBeFocused()
  expect(await page.evaluate(() => document.body.style.overflow)).toBe('')
  expect(await page.evaluate(() => window.scrollY)).toBe(scrollBefore)

  // The app menu opens from the shell header while sections stays closed; the
  // scrim it renders keeps the other drawer from being opened underneath it.
  const menuTrigger = page.getByRole('button', { name: 'Abrir menú' })
  await menuTrigger.click()
  await expect(sections).toHaveAttribute('aria-expanded', 'false')
  await expect(page.locator('[data-drawer-close="app"]')).toBeFocused()
  await expect(
    page.getByRole('button', { name: 'Cerrar menú' }).first(),
  ).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(menuTrigger).toBeFocused()

  expect(errors).toEqual([])
})

test('edge gestures open and close both drawers without hijacking content', async ({
  page,
}) => {
  await mockArticle(page)
  await openEditor(page)

  const menu = page.getByRole('button', { name: 'Cerrar menú' })
  const sections = page.getByRole('button', { name: 'Secciones' })
  const appDrawer = page.locator('[data-shell-drawer="app"]')
  const sectionsDrawer = page.locator('[data-shell-drawer="sections"]')

  // Left edge opens the app menu; once its entrance settles, the inverse swipe
  // from inside the drawer closes it.
  await swipe(page, { x: 6, y: 400 }, { x: 240, y: 400 })
  await expect(menu.first()).toBeVisible()
  await expect
    .poll(async () => (await appDrawer.boundingBox())?.x ?? -9999)
    .toBeGreaterThanOrEqual(-1)
  const appBox = await appDrawer.boundingBox()
  expect(appBox).not.toBeNull()
  await swipe(
    page,
    { x: appBox!.x + appBox!.width - 30, y: appBox!.y + 120 },
    { x: appBox!.x + 20, y: appBox!.y + 120 },
  )
  await expect(menu).toHaveCount(0)

  // Right edge opens sections; the inverse swipe from inside closes it.
  await swipe(page, { x: 384, y: 400 }, { x: 150, y: 400 })
  await expect(sections).toHaveAttribute('aria-expanded', 'true')
  await expect
    .poll(async () => (await sectionsDrawer.boundingBox())?.x ?? 9999)
    .toBeLessThanOrEqual(60)
  const sectionsBox = await sectionsDrawer.boundingBox()
  expect(sectionsBox).not.toBeNull()
  await swipe(
    page,
    { x: sectionsBox!.x + 40, y: sectionsBox!.y + 220 },
    { x: sectionsBox!.x + 260, y: sectionsBox!.y + 220 },
  )
  await expect(sections).toHaveAttribute('aria-expanded', 'false')

  // A vertical drag from the edge scrolls instead of opening a drawer.
  await swipe(page, { x: 6, y: 300 }, { x: 6, y: 620 })
  await expect(menu).toHaveCount(0)

  // Horizontal dragging of overflowing code must not open the app menu.
  const code = page.locator('.tiptap pre').first()
  await code.scrollIntoViewIfNeeded()
  const codeBox = await code.boundingBox()
  expect(codeBox).not.toBeNull()
  const codeY = Math.min(Math.max(codeBox!.y + 8, 80), 760)
  await swipe(page, { x: 20, y: codeY }, { x: 220, y: codeY })
  await expect(menu).toHaveCount(0)

  // A drag that starts inside the editor never opens a drawer.
  const paragraph = page.locator('.tiptap p').first()
  await paragraph.scrollIntoViewIfNeeded()
  const paragraphBox = await paragraph.boundingBox()
  expect(paragraphBox).not.toBeNull()
  const paragraphY = Math.min(Math.max(paragraphBox!.y + 4, 80), 760)
  await swipe(page, { x: 20, y: paragraphY }, { x: 220, y: paragraphY })
  await expect(menu).toHaveCount(0)
})

test('a two-finger gesture never opens a drawer', async ({ page }) => {
  await mockArticle(page)
  await openEditor(page)

  const menu = page.getByRole('button', { name: 'Cerrar menú' })
  const sections = page.getByRole('button', { name: 'Secciones' })

  // Two fingers landing apart must not be read as a horizontal swipe.
  await touchSequence(page, [
    { points: [{ id: 1, x: 6, y: 400 }], type: 'touchStart' },
    {
      points: [
        { id: 1, x: 6, y: 400 },
        { id: 2, x: 150, y: 400 },
      ],
      type: 'touchStart',
    },
    { points: [{ id: 1, x: 6, y: 400 }], type: 'touchEnd' },
    { points: [], type: 'touchEnd' },
  ])
  await expect(menu).toHaveCount(0)
  await expect(sections).toHaveAttribute('aria-expanded', 'false')

  // A second finger that moves must cancel too.
  await touchSequence(page, [
    { points: [{ id: 1, x: 6, y: 400 }], type: 'touchStart' },
    {
      points: [
        { id: 1, x: 6, y: 400 },
        { id: 2, x: 150, y: 400 },
      ],
      type: 'touchStart',
    },
    {
      points: [
        { id: 1, x: 6, y: 400 },
        { id: 2, x: 260, y: 400 },
      ],
      type: 'touchMove',
    },
    { points: [], type: 'touchEnd' },
  ])
  await expect(menu).toHaveCount(0)
  await expect(sections).toHaveAttribute('aria-expanded', 'false')
})

test('the save dock stops with the editor instead of covering later sections', async ({
  page,
}) => {
  await mockArticle(page)
  await openEditor(page)

  const save = page.getByRole('button', { name: 'Guardar borrador' })
  const dock = save.locator('..')
  const article = page.locator('main article').first()
  const viewport = page.viewportSize()!

  await expect(save).toBeVisible()
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight))

  await expect
    .poll(async () => {
      const editorBox = await article.boundingBox()
      const dockBox = await dock.boundingBox()
      if (!editorBox || !dockBox) return 9999
      return Math.abs(
        dockBox.y + dockBox.height - (editorBox.y + editorBox.height),
      )
    })
    .toBeLessThanOrEqual(2)

  const dockBox = await dock.boundingBox()
  expect(dockBox).not.toBeNull()
  // It is clamped to the editor and no longer pinned to the viewport bottom.
  expect(dockBox!.y + dockBox!.height).toBeLessThan(viewport.height - 1)
})

test('the save dock tracks the visible edge while scrolling back up', async ({
  page,
}) => {
  await mockArticle(page)
  await openEditor(page)

  const save = page.getByRole('button', { name: 'Guardar borrador' })
  const dock = save.locator('..')
  const article = page.locator('main article').first()
  const viewport = page.viewportSize()!

  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight))
  for (const fraction of [0.75, 0.5, 0.25, 0.1]) {
    await page.evaluate((value) => {
      window.scrollTo(0, document.body.scrollHeight * value)
    }, fraction)
    await expect
      .poll(async () => {
        const dockBox = await dock.boundingBox()
        const editorBox = await article.boundingBox()
        if (!dockBox || !editorBox) return 9999
        const expected = Math.min(
          viewport.height,
          editorBox.y + editorBox.height,
        )
        return Math.abs(dockBox.y + dockBox.height - expected)
      })
      .toBeLessThanOrEqual(2)
  }
})

test('navigating from a drawer focuses the new route instead of the old trigger', async ({
  page,
}) => {
  await mockArticle(page)
  await openEditor(page)

  await page.getByRole('button', { name: 'Abrir menú' }).click()
  await page
    .locator('[data-shell-drawer="app"]')
    .getByRole('link', { name: 'Artículos' })
    .click()

  await expect(page).toHaveURL(/\/articles(\?|$)/)
  await expect(page.locator('[data-route-focus] h1').first()).toBeFocused()
  expect(await page.evaluate(() => window.scrollY)).toBe(0)

  // A later navigation must not consume a stale pending focus or reset scroll.
  await page.goBack()
  await expect(page).toHaveURL(/editor-mobile/)
  expect(
    await page.evaluate(() => document.activeElement?.tagName ?? ''),
  ).not.toBe('H1')
})

test('desktop sidebar navigation does not create a pending focus', async ({
  page,
}) => {
  await mockArticle(page)
  await page.setViewportSize({ width: 1440, height: 900 })
  await openEditor(page)

  const link = page
    .locator('aside')
    .getByRole('link', { name: 'Inicio' })
    .first()
  page.on('popup', (popup) => void popup.close())

  // A modified click opens another tab and must not move the current page.
  await link.click({ modifiers: ['Control'] })
  await page.waitForTimeout(200)
  await expect(page).toHaveURL(/editor-mobile/)

  await link.click()
  await page.waitForTimeout(200)

  expect(await page.evaluate(() => document.activeElement?.tagName)).not.toBe(
    'H1',
  )
})

test('a modified click keeps the mobile drawer and scroll', async ({
  page,
}) => {
  await mockArticle(page)
  await openEditor(page)
  await page.getByRole('button', { name: 'Abrir menú' }).click()
  const scrollBefore = await page.evaluate(() => window.scrollY)
  page.on('popup', (popup) => void popup.close())

  await page
    .locator('[data-shell-drawer="app"]')
    .getByRole('link', { name: 'Artículos' })
    .click({ modifiers: ['Control'] })
  await page.waitForTimeout(500)

  await expect(page).toHaveURL(/editor-mobile/)
  await expect(page.locator('[data-drawer-close="app"]')).toBeVisible()
  expect(await page.evaluate(() => window.scrollY)).toBe(scrollBefore)
})

test('a delayed destination never keeps the previous heading focused', async ({
  page,
}) => {
  await mockArticle(page, { delayArticles: 500 })
  await openEditor(page)

  await page.getByRole('button', { name: 'Abrir menú' }).click()
  await page
    .locator('[data-shell-drawer="app"]')
    .getByRole('link', { name: 'Artículos' })
    .click()

  await expect(page).toHaveURL(/\/articles(\?|$)/)
  await page.waitForTimeout(100)
  expect(
    await page.evaluate(() => document.activeElement?.textContent ?? ''),
  ).not.toContain('Editor móvil')
  await expect(page.locator('[data-route-focus] h1').first()).toBeFocused({
    timeout: 5000,
  })
})

test('sections does not reopen after crossing the two-column breakpoint', async ({
  page,
}) => {
  await mockArticle(page)
  await page.setViewportSize({ height: 800, width: 900 })
  await openEditor(page)

  const sections = page.getByRole('button', { name: 'Secciones' })
  await expect(sections).toBeVisible()
  await sections.click()
  await expect(sections).toHaveAttribute('aria-expanded', 'true')

  await page.setViewportSize({ height: 800, width: 1200 })
  // The trigger is hidden in the two-column layout, so the closed drawer is
  // asserted through the scrim it would otherwise render.
  await expect(
    page.getByRole('button', { name: 'Cerrar navegación' }),
  ).toHaveCount(0)
  await page.setViewportSize({ height: 800, width: 900 })
  await expect(page.getByRole('button', { name: 'Secciones' })).toHaveAttribute(
    'aria-expanded',
    'false',
  )
})

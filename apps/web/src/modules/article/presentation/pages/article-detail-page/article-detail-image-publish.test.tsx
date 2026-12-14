import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import { ArticleDetailPage } from '@/modules/article/presentation/pages/article-detail-page'

const queryState = vi.hoisted(() => ({
  detail: null as Record<string, unknown> | null,
}))

const mutationState = vi.hoisted(() => ({
  publish: vi.fn(),
  refetch: (() => Promise.resolve({ data: null as unknown })) as () => Promise<{
    data: unknown
  }>,
  save: vi.fn(),
}))

const uploadState = vi.hoisted(() => ({
  resolve: vi.fn(() => new Promise<string>(() => {})),
  upload: vi.fn(),
}))

const toastState = vi.hoisted(() => ({
  error: vi.fn(),
  success: vi.fn(),
}))

vi.mock('@/shared/utils/toast', () => ({
  toast: { error: toastState.error, success: toastState.success },
}))

const paragraphContent = {
  content: [{ content: [{ text: 'test', type: 'text' }], type: 'paragraph' }],
  type: 'doc',
}

function makeDetail() {
  return {
    article: {
      articleLevelId: 'level',
      articleTypeId: 'type',
      createdAt: '2026-09-28T17:00:00Z',
      createdBy: 'user',
      draftVersionId: 'draft',
      id: 'article',
      ownerId: 'user',
      publishedVersionId: 'published',
      sectionId: 'section',
      slug: 'getting-started',
      sortOrder: 0,
      updatedAt: '2026-09-28T18:36:07Z',
    },
    articleLevel: { id: 'level', key: 'internal', name: 'Internal' },
    articleType: {
      id: 'type',
      key: 'guide',
      name: 'Guide',
      ownerCanEdit: true,
      ownerCanManagePermissions: true,
      requiresPublication: true,
    },
    capabilities: ['article.edit', 'article.publish'],
    contributors: [],
    owner: { displayName: 'admin@example.com', userId: 'user' },
    sectionPath: [{ id: 'section', name: 'Engineering', slug: 'engineering' }],
    version: {
      article_id: 'article',
      contentJson: paragraphContent,
      contentText: 'test',
      createdAt: '2026-09-28T17:38:25Z',
      createdBy: 'user',
      id: 'draft',
      lastUpdatedBy: 'user',
      revision: 1,
      status: 'draft',
      title: 'Updated',
      updatedAt: '2026-09-28T18:36:07Z',
      versionNumber: 3,
    },
  }
}

const importState = vi.hoisted(() => ({
  impl: null as
    | null
    | ((file: File, parse: (markdown: string) => unknown) => Promise<unknown>),
}))

const navState = vi.hoisted(() => ({ slug: 'getting-started' }))

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: { children?: never }) => <span>{children}</span>,
  useNavigate: () => vi.fn(),
  useParams: () => ({ articleSlug: navState.slug }),
}))

vi.mock('@/modules/article/application/files', () => ({
  ArticleFileUploadError: class extends Error {},
  getArticleFile: vi.fn(),
  useDeleteArticleFileMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
  useUploadArticleFileMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
  resolveArticleFileUrl: uploadState.resolve,
  uploadArticleImage: uploadState.upload,
}))

vi.mock('@/modules/article/presentation/utils/download', () => ({
  downloadArticle: vi.fn(),
  downloadArticleAttachment: vi.fn(),
  downloadMarkdownArticle: vi.fn(),
}))

vi.mock('@/modules/article/application/articles', () => ({
  useArticleAttachmentsQuery: () => ({
    data: { pages: [] },
    fetchNextPage: vi.fn(),
    hasNextPage: false,
    isError: false,
    isFetchingNextPage: false,
    isLoading: false,
    refetch: vi.fn(),
  }),
  useArticleExternalLinksQuery: () => ({
    data: { pages: [] },
    fetchNextPage: vi.fn(),
    hasNextPage: false,
    isError: false,
    isFetchingNextPage: false,
    isLoading: false,
    refetch: vi.fn(),
  }),
  useCreateArticleExternalLinkMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
  useDeleteArticleExternalLinkMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
  useArchiveArticleMutation: () => ({ mutateAsync: vi.fn() }),
  useArticleQuery: () => ({
    data: queryState.detail,
    isError: false,
    isLoading: false,
    refetch: () => mutationState.refetch(),
  }),
  useDeleteArticleMutation: () => ({ mutateAsync: vi.fn() }),
  usePublishArticleMutation: () => ({ mutateAsync: mutationState.publish }),
  useRenameArticleMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
  useUpdateArticleMutation: () => ({
    mutateAsync: mutationState.save,
  }),
}))

vi.mock(
  '@/modules/article/presentation/utils/markdown-import',
  async (importOriginal) => {
    const actual =
      await importOriginal<
        typeof import('@/modules/article/presentation/utils/markdown-import')
      >()
    return {
      ...actual,
      prepareMarkdownImport: (
        file: File,
        parse: Parameters<typeof actual.prepareMarkdownImport>[1],
      ) => (importState.impl ?? actual.prepareMarkdownImport)(file, parse),
    }
  },
)

async function flush() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

async function insertImage(container: HTMLElement) {
  const fileInput = container.querySelector(
    'input[type="file"]',
  ) as HTMLInputElement
  Object.defineProperty(fileInput, 'files', {
    configurable: true,
    value: [new File(['x'], 'photo.png', { type: 'image/png' })],
  })
  await act(async () => {
    fileInput.dispatchEvent(new Event('change', { bubbles: true }))
  })
  const dialog = document.querySelector('[role="dialog"]')
  if (!dialog) throw new Error('image dialog did not open')
  const altInput = dialog.querySelector(
    'input:not([type="checkbox"])',
  ) as HTMLInputElement
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set
  await act(async () => {
    setter?.call(altInput, 'diagram')
    altInput.dispatchEvent(new Event('input', { bubbles: true }))
  })
  const confirm = Array.from(dialog.querySelectorAll('button')).find((button) =>
    button.textContent?.includes('Insertar imagen'),
  )
  if (!confirm) throw new Error('insert button not found')
  await act(async () => {
    confirm.click()
  })
  await flush()
}

function findButton(container: HTMLElement, text: string) {
  return Array.from(container.querySelectorAll('button')).find((button) =>
    button.textContent?.includes(text),
  )
}

describe('ArticleDetailPage image publish flow', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    navState.slug = 'getting-started'
    queryState.detail = makeDetail()
    mutationState.refetch = () => Promise.resolve({ data: queryState.detail })
    mutationState.publish.mockReset()
    mutationState.save.mockReset()
    uploadState.upload.mockReset()
    uploadState.resolve.mockReset()
    uploadState.resolve.mockImplementation(() => new Promise<string>(() => {}))
    uploadState.upload.mockResolvedValue({ fileId: 'file-1', url: '' })
    Object.defineProperty(URL, 'createObjectURL', {
      configurable: true,
      value: vi.fn(() => 'blob:preview'),
      writable: true,
    })
    Object.defineProperty(URL, 'revokeObjectURL', {
      configurable: true,
      value: vi.fn(),
      writable: true,
    })
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root?.unmount())
    container.remove()
    vi.restoreAllMocks()
  })

  it('saves a confirmed image reference and publishes without a reload', async () => {
    mutationState.save.mockImplementation(async (variables: unknown) => {
      const input = (variables as { input: Record<string, unknown> }).input
      const version = {
        article_id: 'article',
        contentJson: input.contentJson,
        contentText: input.contentText,
        id: 'draft',
        revision: 2,
        status: 'draft',
        title: input.title,
      }
      const detail = makeDetail()
      detail.version = {
        ...detail.version,
        ...version,
      } as typeof detail.version
      queryState.detail = detail
      return {
        article: { draftVersionId: 'draft' },
        version,
      }
    })

    mutationState.publish.mockImplementation(async (variables: unknown) => {
      const input = (variables as { input?: Record<string, unknown> })?.input
      const base = makeDetail()
      const detail = {
        ...base,
        article: { ...base.article, draftVersionId: null },
        version: {
          ...base.version,
          id: 'published',
          revision: 3,
          status: 'published',
          ...(input
            ? {
                contentJson: input.contentJson,
                contentText: input.contentText,
                title: input.title,
              }
            : {}),
        },
      }
      queryState.detail = detail
      return {
        article: { draftVersionId: null, publishedVersionId: 'published' },
        version: detail.version,
      }
    })

    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    await insertImage(container)
    expect(uploadState.upload).not.toHaveBeenCalled()

    const saveButton = findButton(container, 'Guardar')
    expect(saveButton).toBeTruthy()
    await act(async () => {
      saveButton?.click()
    })
    await flush()

    expect(uploadState.upload).toHaveBeenCalledTimes(1)
    expect(mutationState.save).toHaveBeenCalledTimes(1)
    const savedInput = mutationState.save.mock.calls[0]?.[0] as {
      input: {
        contentJson: {
          content: Array<{ attrs?: Record<string, unknown>; type: string }>
        }
      }
    }
    const savedImage = savedInput.input.contentJson.content.find(
      (node) => node.type === 'image',
    )
    expect(savedImage?.attrs?.file_id).toBe('file-1')
    expect(savedImage?.attrs?.temp_id).toBeNull()

    const menuTrigger = container.querySelector(
      'button[aria-haspopup="menu"]',
    ) as HTMLButtonElement
    expect(menuTrigger).toBeTruthy()
    await act(async () => {
      menuTrigger.click()
    })
    const menu = document.querySelector('[role="menu"]')
    const publishButton = menu
      ? Array.from(menu.querySelectorAll('button')).find((button) =>
          button.textContent?.includes('Publicar'),
        )
      : undefined
    expect(publishButton).toBeTruthy()
    await act(async () => {
      publishButton?.click()
    })
    await flush()

    expect(toastState.error).not.toHaveBeenCalled()
    expect(mutationState.publish).toHaveBeenCalledTimes(1)
  })

  it('appends imported markdown to an existing article without saving', async () => {
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    const menuTrigger = container.querySelector(
      'button[aria-haspopup="menu"]',
    ) as HTMLButtonElement
    await act(async () => {
      menuTrigger.click()
    })
    const importButton = Array.from(
      document.querySelectorAll('[role="menu"] button'),
    ).find((button) => button.textContent?.includes('Importar Markdown'))
    expect(importButton).toBeTruthy()
    await act(async () => {
      ;(importButton as HTMLButtonElement).click()
    })
    await flush()

    const input = container.querySelector(
      'input[type="file"][accept^=".md"]',
    ) as HTMLInputElement
    expect(input).toBeTruthy()
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [
        new File(['# Heading\n\nImported body'], 'guide.md', {
          type: 'text/markdown',
        }),
      ],
    })
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }))
    })
    await flush()
    await flush()

    expect(container.querySelector('.tiptap')?.textContent).toContain(
      'Imported body',
    )
    expect(mutationState.save).not.toHaveBeenCalled()
    expect(mutationState.publish).not.toHaveBeenCalled()
  })

  it('saves imported markdown together with the existing content', async () => {
    mutationState.save.mockImplementation(async (variables: unknown) => {
      const input = (variables as { input: Record<string, unknown> }).input
      const version = {
        article_id: 'article',
        contentJson: input.contentJson,
        contentText: input.contentText,
        id: 'draft',
        revision: 2,
        status: 'draft',
        title: input.title,
      }
      const detail = makeDetail()
      detail.version = {
        ...detail.version,
        ...version,
      } as typeof detail.version
      queryState.detail = detail
      return { article: { draftVersionId: 'draft' }, version }
    })

    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    const menuTrigger = container.querySelector(
      'button[aria-haspopup="menu"]',
    ) as HTMLButtonElement
    await act(async () => {
      menuTrigger.click()
    })
    const importButton = Array.from(
      document.querySelectorAll('[role="menu"] button'),
    ).find((button) => button.textContent?.includes('Importar Markdown'))
    await act(async () => {
      ;(importButton as HTMLButtonElement).click()
    })
    await flush()

    const input = container.querySelector(
      'input[type="file"][accept^=".md"]',
    ) as HTMLInputElement
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [
        new File(['# Heading\n\nImported body'], 'guide.md', {
          type: 'text/markdown',
        }),
      ],
    })
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }))
    })
    await flush()
    await flush()

    const save = findButton(container, 'Guardar')
    await act(async () => {
      save?.click()
    })
    await flush()

    expect(mutationState.save).toHaveBeenCalledTimes(1)
    const savedInput = mutationState.save.mock.calls[0]?.[0] as {
      input: { contentJson: unknown }
    }
    expect(JSON.stringify(savedInput.input.contentJson)).toContain(
      'Imported body',
    )
  })

  it('does not offer import without article.edit', async () => {
    const detail = makeDetail()
    detail.capabilities = ['article.view']
    queryState.detail = detail
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()
    const trigger = container.querySelector(
      'button[aria-haspopup="menu"]',
    ) as HTMLButtonElement | null
    if (trigger) {
      await act(async () => {
        trigger.click()
      })
    }
    expect(
      Array.from(document.querySelectorAll('[role="menu"] button')).some(
        (button) => button.textContent?.includes('Importar Markdown'),
      ),
    ).toBe(false)
  })

  it('discards an import that resolves after the dialog closes', async () => {
    let resolveImport: ((value: unknown) => void) | undefined
    importState.impl = () =>
      new Promise((resolve) => {
        resolveImport = resolve
      })
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    const menuTrigger = container.querySelector(
      'button[aria-haspopup="menu"]',
    ) as HTMLButtonElement
    await act(async () => {
      menuTrigger.click()
    })
    const importButton = Array.from(
      document.querySelectorAll('[role="menu"] button'),
    ).find((button) => button.textContent?.includes('Importar Markdown'))
    await act(async () => {
      ;(importButton as HTMLButtonElement).click()
    })
    await flush()

    const input = container.querySelector(
      'input[type="file"][accept^=".md"]',
    ) as HTMLInputElement
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [new File(['x'], 'x.md', { type: 'text/markdown' })],
    })
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }))
    })

    const cancel = Array.from(
      document.querySelectorAll('[role="dialog"] button'),
    ).find((button) => button.textContent === 'Cancelar')
    await act(async () => {
      ;(cancel as HTMLButtonElement).click()
    })
    await flush()

    await act(async () => {
      resolveImport?.({
        title: 'x',
        slug: 'x',
        document: {
          type: 'doc',
          content: [
            { type: 'paragraph', content: [{ type: 'text', text: 'LATE' }] },
          ],
        },
        documentWithoutTitle: { type: 'doc', content: [] },
      })
    })
    await flush()

    expect(container.querySelector('.tiptap')?.textContent).not.toContain(
      'LATE',
    )
    importState.impl = null
  })

  it('does not apply an import to another article after navigating', async () => {
    let resolveImport: ((value: unknown) => void) | undefined
    importState.impl = () =>
      new Promise((resolve) => {
        resolveImport = resolve
      })
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    const menuTrigger = container.querySelector(
      'button[aria-haspopup="menu"]',
    ) as HTMLButtonElement
    await act(async () => {
      menuTrigger.click()
    })
    const importButton = Array.from(
      document.querySelectorAll('[role="menu"] button'),
    ).find((button) => button.textContent?.includes('Importar Markdown'))
    await act(async () => {
      ;(importButton as HTMLButtonElement).click()
    })
    await flush()

    const input = container.querySelector(
      'input[type="file"][accept^=".md"]',
    ) as HTMLInputElement
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [new File(['x'], 'x.md', { type: 'text/markdown' })],
    })
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }))
    })

    // Navigate to a different, editable article while the read is pending.
    navState.slug = 'other'
    const detailB = makeDetail()
    detailB.article = { ...detailB.article, id: 'other' }
    queryState.detail = detailB
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    await act(async () => {
      resolveImport?.({
        title: 'x',
        slug: 'x',
        document: {
          type: 'doc',
          content: [
            { type: 'paragraph', content: [{ type: 'text', text: 'LATE' }] },
          ],
        },
        documentWithoutTitle: { type: 'doc', content: [] },
      })
    })
    await flush()

    expect(container.querySelector('.tiptap')?.textContent).not.toContain(
      'LATE',
    )
    expect(mutationState.save).not.toHaveBeenCalled()
    importState.impl = null
  })

  it('does not offer import while saving', async () => {
    mutationState.save.mockImplementation(() => new Promise(() => {}))
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    // Make the article dirty so Save actually starts a mutation.
    const titleInput = container.querySelector('input') as HTMLInputElement
    const setter = Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      'value',
    )?.set
    await act(async () => {
      setter?.call(titleInput, 'Changed title')
      titleInput.dispatchEvent(new Event('input', { bubbles: true }))
    })

    const save = findButton(container, 'Guardar')
    await act(async () => {
      save?.click()
    })
    await flush()

    expect((save as HTMLButtonElement | undefined)?.disabled).toBe(true)
    const menuTrigger = container.querySelector(
      'button[aria-haspopup="menu"]',
    ) as HTMLButtonElement
    await act(async () => {
      menuTrigger.click()
    })
    expect(
      Array.from(document.querySelectorAll('[role="menu"] button')).some(
        (button) => button.textContent?.includes('Importar Markdown'),
      ),
    ).toBe(false)
  })
})

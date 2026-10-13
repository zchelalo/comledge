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
      article_level_id: 'level',
      article_type_id: 'type',
      created_at: '2026-09-28T17:00:00Z',
      created_by: 'user',
      draft_version_id: 'draft',
      id: 'article',
      owner_id: 'user',
      published_version_id: 'published',
      section_id: 'section',
      slug: 'getting-started',
      sort_order: 0,
      updated_at: '2026-09-28T18:36:07Z',
    },
    article_level: { id: 'level', key: 'internal', name: 'Internal' },
    article_type: {
      id: 'type',
      key: 'guide',
      name: 'Guide',
      owner_can_edit: true,
      owner_can_manage_permissions: true,
      requires_publication: true,
    },
    capabilities: ['article.edit', 'article.publish'],
    contributors: [],
    owner: { display_name: 'admin@example.com', user_id: 'user' },
    section_path: [{ id: 'section', name: 'Engineering', slug: 'engineering' }],
    version: {
      article_id: 'article',
      content_json: paragraphContent,
      content_text: 'test',
      created_at: '2026-09-28T17:38:25Z',
      created_by: 'user',
      id: 'draft',
      last_updated_by: 'user',
      revision: 1,
      status: 'draft',
      title: 'Updated',
      updated_at: '2026-09-28T18:36:07Z',
      version_number: 3,
    },
  }
}

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: { children?: never }) => <span>{children}</span>,
  useNavigate: () => vi.fn(),
  useParams: () => ({ articleSlug: 'getting-started' }),
}))

vi.mock('@/modules/article/application/articles', () => ({
  downloadArticle: vi.fn(),
  downloadMarkdownArticle: vi.fn(),
  resolveArticleImageUrl: uploadState.resolve,
  uploadArticleImage: uploadState.upload,
  useArchiveArticleMutation: () => ({ mutateAsync: vi.fn() }),
  useArticleQuery: () => ({
    data: queryState.detail,
    isError: false,
    isLoading: false,
    refetch: () => mutationState.refetch(),
  }),
  useDeleteArticleMutation: () => ({ mutateAsync: vi.fn() }),
  usePublishArticleMutation: () => ({ mutateAsync: mutationState.publish }),
  useUpdateArticleMutation: () => ({
    mutateAsync: mutationState.save,
  }),
}))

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
        content_json: input.content_json,
        content_text: input.content_text,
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
        article: { draft_version_id: 'draft' },
        version,
      }
    })

    mutationState.publish.mockImplementation(async (variables: unknown) => {
      const input = (variables as { input?: Record<string, unknown> })?.input
      const base = makeDetail()
      const detail = {
        ...base,
        article: { ...base.article, draft_version_id: null },
        version: {
          ...base.version,
          id: 'published',
          revision: 3,
          status: 'published',
          ...(input
            ? {
                content_json: input.content_json,
                content_text: input.content_text,
                title: input.title,
              }
            : {}),
        },
      }
      queryState.detail = detail
      return {
        article: { draft_version_id: null, published_version_id: 'published' },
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
        content_json: {
          content: Array<{ attrs?: Record<string, unknown>; type: string }>
        }
      }
    }
    const savedImage = savedInput.input.content_json.content.find(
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
})

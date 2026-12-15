import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import { ArticleDetailPage } from '@/modules/article/presentation/pages/article-detail-page'

const queryState = vi.hoisted(() => ({
  detail: null as Record<string, unknown> | null,
}))

const mutationState = vi.hoisted(() => ({
  save: (() => Promise.resolve()) as (_variables: unknown) => Promise<unknown>,
  refetch: () => Promise.resolve({ data: null as unknown }),
}))

const navState = vi.hoisted(() => ({ articleSlug: 'getting-started' }))

function makeDetail(overrides: { revision?: number; title?: string } = {}) {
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
    capabilities: ['article.edit'],
    contributors: [],
    owner: { displayName: 'admin@example.com', userId: 'user' },
    sectionPath: [{ id: 'section', name: 'Engineering', slug: 'engineering' }],
    version: {
      article_id: 'article',
      contentJson: {
        content: [
          {
            content: [{ text: 'test', type: 'text' }],
            type: 'paragraph',
          },
        ],
        type: 'doc',
      },
      contentText: 'test',
      createdAt: '2026-09-28T17:38:25Z',
      createdBy: 'user',
      id: 'draft',
      lastUpdatedBy: 'user',
      revision: overrides.revision ?? 1,
      status: 'draft',
      title: overrides.title ?? 'Updated',
      updatedAt: '2026-09-28T18:36:07Z',
      versionNumber: 3,
    },
  }
}

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: { children?: never }) => <span>{children}</span>,
  useNavigate: () => vi.fn(),
  useParams: () => ({ articleSlug: navState.articleSlug }),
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
  resolveArticleFileUrl: vi.fn(),
  uploadArticleImage: vi.fn(),
}))

vi.mock('@/modules/article/presentation/utils/download', () => ({}))

vi.mock('@/modules/article/application/articles', () => ({
  downloadArticleAttachment: vi.fn(),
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
  downloadArticle: vi.fn(),
  downloadMarkdownArticle: vi.fn(),
  useArchiveArticleMutation: () => ({ mutateAsync: vi.fn() }),
  useArticleQuery: () => ({
    data: queryState.detail,
    isError: false,
    isLoading: false,
    refetch: () => mutationState.refetch(),
  }),
  useDeleteArticleMutation: () => ({ mutateAsync: vi.fn() }),
  usePublishArticleMutation: () => ({ mutateAsync: vi.fn() }),
  useRenameArticleMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
  useUpdateArticleMutation: () => ({
    mutateAsync: (variables: unknown) => mutationState.save(variables),
  }),
}))

async function flush() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

async function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set
  await act(async () => {
    setter?.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
}

describe('ArticleDetailPage', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    navState.articleSlug = 'getting-started'
    queryState.detail = makeDetail()
    mutationState.save = () => Promise.resolve(undefined)
    mutationState.refetch = () => Promise.resolve({ data: queryState.detail })
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  it('remounts article state when the slug changes', async () => {
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()
    const input = container.querySelector('input') as HTMLInputElement
    await setInputValue(input, 'Edited article A')

    navState.articleSlug = 'second-article'
    queryState.detail = makeDetail({ title: 'Second article' })
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    expect((container.querySelector('input') as HTMLInputElement).value).toBe(
      'Second article',
    )
  })

  it('renders the loaded draft content inside the editor', async () => {
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()
    const tiptap = container.querySelector('.tiptap')
    expect(tiptap?.textContent).toContain('test')
  })

  it('refreshes the title when the draft changed without a new revision timestamp', async () => {
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()
    const input = container.querySelector('input') as HTMLInputElement
    expect(input.value).toBe('Updated')

    queryState.detail = makeDetail({ revision: 2, title: 'Renamed' })
    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()
    expect((container.querySelector('input') as HTMLInputElement).value).toBe(
      'Renamed',
    )
  })

  it('advances the save base when the user keeps editing while saving', async () => {
    let resolveSave: (value: unknown) => void = () => {}
    const pending = new Promise((resolve) => {
      resolveSave = resolve
    })
    const save = vi.fn((_variables: unknown) => pending)
    mutationState.save = save

    await act(async () => {
      root.render(<ArticleDetailPage />)
    })
    await flush()

    const input = container.querySelector('input') as HTMLInputElement
    const saveButton = Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent?.includes('Guardar'),
    )
    expect(saveButton).toBeTruthy()

    await setInputValue(input, 'First edit')
    await act(async () => {
      saveButton?.click()
    })
    expect(save).toHaveBeenCalledTimes(1)
    expect(save.mock.calls[0]?.[0]).toMatchObject({
      base: { revision: 1, versionId: 'draft' },
    })

    await setInputValue(input, 'Second edit')

    queryState.detail = makeDetail({ revision: 2, title: 'First edit' })
    await act(async () => {
      resolveSave({
        article: { draftVersionId: 'draft' },
        version: {
          contentJson: makeDetail().version.contentJson,
          contentText: 'test',
          id: 'draft',
          revision: 2,
          status: 'draft',
          title: 'First edit',
        },
      })
      await pending
    })
    await flush()

    save.mockClear()
    await act(async () => {
      saveButton?.click()
    })
    await flush()

    expect(save).toHaveBeenCalledTimes(1)
    expect(save.mock.calls[0]?.[0]).toMatchObject({
      base: { revision: 2, versionId: 'draft' },
    })
  })
})

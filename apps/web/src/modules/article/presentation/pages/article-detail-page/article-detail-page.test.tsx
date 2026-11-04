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

function makeDetail(overrides: { revision?: number; title?: string } = {}) {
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
    capabilities: ['article.edit'],
    contributors: [],
    owner: { display_name: 'admin@example.com', user_id: 'user' },
    section_path: [{ id: 'section', name: 'Engineering', slug: 'engineering' }],
    version: {
      article_id: 'article',
      content_json: {
        content: [
          {
            content: [{ text: 'test', type: 'text' }],
            type: 'paragraph',
          },
        ],
        type: 'doc',
      },
      content_text: 'test',
      created_at: '2026-09-28T17:38:25Z',
      created_by: 'user',
      id: 'draft',
      last_updated_by: 'user',
      revision: overrides.revision ?? 1,
      status: 'draft',
      title: overrides.title ?? 'Updated',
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
        article: { draft_version_id: 'draft' },
        version: {
          content_json: makeDetail().version.content_json,
          content_text: 'test',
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

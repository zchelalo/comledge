import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { ArticleResources } from '@/modules/article/presentation/components/article-resources'

const state = vi.hoisted(() => ({
  files: [] as Record<string, unknown>[],
  links: [] as Record<string, unknown>[],
}))

function query(items: Record<string, unknown>[]) {
  return () => ({
    data: { pages: [{ items }] },
    fetchNextPage: vi.fn(),
    hasNextPage: false,
    isError: false,
    isFetchingNextPage: false,
    isLoading: false,
    refetch: vi.fn(),
  })
}

vi.mock('@/modules/article/application/articles', () => ({
  downloadArticleAttachment: vi.fn(),
  useArticleAttachmentsQuery: () => query(state.files)(),
  useArticleExternalLinksQuery: () => query(state.links)(),
  useCreateArticleExternalLinkMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
  useDeleteArticleExternalLinkMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
}))

async function render(canEdit: boolean) {
  const container = document.createElement('div')
  document.body.appendChild(container)
  const root = createRoot(container)
  await act(async () => {
    root.render(<ArticleResources articleId='article' canEdit={canEdit} />)
  })
  return { container, root }
}

describe('ArticleResources', () => {
  let roots: Root[] = []

  beforeEach(async () => {
    await i18n.changeLanguage('es')
    state.files = [
      {
        article_id: 'article',
        created_at: '2026-09-28T17:00:00Z',
        id: 'file-1',
        mime_type: 'application/pdf',
        original_name: 'manual.pdf',
        size_bytes: 2048,
        status: 'available',
        uploaded_by: 'user',
      },
    ]
    state.links = [
      {
        article_id: 'article',
        created_at: '2026-09-28T17:00:00Z',
        created_by: 'user',
        id: 'link-1',
        label: 'Carpeta de Drive',
        url: 'https://drive.google.com/drive/folders/abc',
      },
    ]
  })

  afterEach(() => {
    for (const root of roots) {
      act(() => root.unmount())
    }
    roots = []
    document.body.innerHTML = ''
  })

  it('shows files and links to a reader without modification controls', async () => {
    const view = await render(false)
    roots.push(view.root)
    expect(view.container.textContent).toContain('manual.pdf')
    expect(view.container.textContent).toContain('Carpeta de Drive')
    expect(view.container.textContent).toContain('drive.google.com')
    expect(view.container.textContent).not.toContain('Adjuntar archivo')
    expect(view.container.textContent).not.toContain('Agregar enlace')
    expect(
      view.container.querySelector('button[aria-label^="Eliminar"]'),
    ).toBeNull()
  })

  it('offers upload and link forms to an editor', async () => {
    const view = await render(true)
    roots.push(view.root)
    expect(view.container.textContent).toContain('Adjuntar archivo')
    expect(view.container.textContent).toContain('Agregar enlace')
  })
})

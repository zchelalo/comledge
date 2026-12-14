import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { articleApi } from '@/modules/article/adapters/http'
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

vi.mock('@/modules/article/adapters/http', () => ({
  articleApi: {
    confirmArticleFileUpload: vi.fn(),
    deleteArticleFile: vi.fn(),
    requestArticleFileUpload: vi.fn(),
    uploadToSignedUrl: vi.fn(),
  },
}))

vi.mock('@/modules/article/presentation/utils/download', () => ({
  downloadArticleAttachment: vi.fn(),
}))

vi.mock('@/modules/article/application/articles', () => ({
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

async function chooseFile(container: HTMLElement, file: File) {
  const input = container.querySelector(
    'input[type="file"]',
  ) as HTMLInputElement
  Object.defineProperty(input, 'files', {
    configurable: true,
    value: [file],
  })
  await act(async () => {
    input.dispatchEvent(new Event('change', { bubbles: true }))
    await Promise.resolve()
  })
}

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
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    vi.clearAllMocks()
    await i18n.changeLanguage('es')
    state.files = [
      {
        article_id: 'article',
        createdAt: '2026-09-28T17:00:00Z',
        id: 'file-1',
        mimeType: 'application/pdf',
        originalName: 'manual.pdf',
        sizeBytes: 2048,
        status: 'available',
        uploadedBy: 'user',
      },
    ]
    state.links = [
      {
        article_id: 'article',
        createdAt: '2026-09-28T17:00:00Z',
        createdBy: 'user',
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
    expect(
      view.container.querySelector('button[aria-label="Adjuntar archivo"]'),
    ).toBeNull()
    expect(
      view.container.querySelector('button[aria-label="Adjuntar enlace"]'),
    ).toBeNull()
    expect(
      view.container.querySelector('button[aria-label^="Eliminar"]'),
    ).toBeNull()
  })

  it('offers add controls and the link modal to an editor', async () => {
    const view = await render(true)
    roots.push(view.root)
    const addLink = view.container.querySelector(
      'button[aria-label="Adjuntar enlace"]',
    ) as HTMLButtonElement
    expect(
      view.container.querySelector('button[aria-label="Adjuntar archivo"]'),
    ).not.toBeNull()
    expect(addLink).not.toBeNull()

    await act(async () => addLink.click())

    expect(document.body.textContent).toContain('Adjuntar enlace')
    expect(
      document.body.querySelector('input[id$="-link-label"]'),
    ).not.toBeNull()
    expect(document.body.querySelector('input[id$="-link-url"]')).not.toBeNull()
  })

  it('shows the empty state instead of an error without attachments', async () => {
    state.files = []
    const view = await render(false)
    roots.push(view.root)
    expect(view.container.textContent).toContain(
      'Este artículo todavía no tiene archivos adjuntos.',
    )
    expect(view.container.textContent).not.toContain(
      'No se pudieron cargar los recursos.',
    )
  })

  it('shows an indeterminate upload state without the empty message', async () => {
    state.files = []
    vi.mocked(articleApi.requestArticleFileUpload).mockReturnValue(
      new Promise<never>(() => {}),
    )
    const view = await render(true)
    roots.push(view.root)

    await chooseFile(
      view.container,
      new File([new Uint8Array(10)], 'informe.pdf', {
        type: 'application/pdf',
      }),
    )

    expect(view.container.textContent).toContain('Adjuntando archivo…')
    expect(view.container.textContent).toContain('informe.pdf')
    expect(view.container.textContent).not.toContain(
      'Este artículo todavía no tiene archivos adjuntos.',
    )
    expect(view.container.textContent).not.toContain('Reintentar')
  })

  it('requests an upload for a script without a browser mime type', async () => {
    state.files = []
    vi.mocked(articleApi.requestArticleFileUpload).mockReturnValue(
      new Promise<never>(() => {}),
    )
    const view = await render(true)
    roots.push(view.root)

    await chooseFile(
      view.container,
      new File([new Uint8Array(10)], 'deploy.ps1', { type: '' }),
    )

    expect(articleApi.requestArticleFileUpload).toHaveBeenCalledWith(
      'article',
      {
        inlineImage: false,
        mimeType: 'application/octet-stream',
        originalName: 'deploy.ps1',
        sizeBytes: 10,
      },
    )
  })

  it('shows a recoverable failure with enabled actions', async () => {
    state.files = []
    vi.mocked(articleApi.requestArticleFileUpload).mockRejectedValueOnce(
      new Error('network'),
    )
    const view = await render(true)
    roots.push(view.root)

    await chooseFile(
      view.container,
      new File([new Uint8Array(10)], 'informe.pdf', {
        type: 'application/pdf',
      }),
    )

    expect(view.container.textContent).toContain(
      'No se pudo completar la operación.',
    )
    const retry = Array.from(view.container.querySelectorAll('button')).find(
      (button) => button.textContent?.includes('Reintentar'),
    )
    const cancel = Array.from(view.container.querySelectorAll('button')).find(
      (button) => button.textContent?.includes('Cancelar'),
    )
    expect(retry?.disabled).toBe(false)
    expect(cancel?.disabled).toBe(false)
    expect(view.container.textContent).not.toContain(
      'Este artículo todavía no tiene archivos adjuntos.',
    )
  })
})

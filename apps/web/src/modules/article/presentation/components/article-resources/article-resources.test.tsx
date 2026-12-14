import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { articleApi } from '@/modules/article/adapters/http'
import { articleAttachmentsQueryKey } from '@/modules/article/application/articles'
import { ArticleResources } from '@/modules/article/presentation/components/article-resources'
import { ApiError } from '@/shared/http/api-error'
import { APP_TOAST_EVENT, type ToastEventDetail } from '@/shared/utils/toast'

const state = vi.hoisted(() => ({
  files: [] as Record<string, unknown>[],
  links: [] as Record<string, unknown>[],
}))

const api = vi.hoisted(() => ({
  confirmArticleFileUpload: vi.fn(),
  createArticleExternalLink: vi.fn(),
  deleteArticleExternalLink: vi.fn(),
  deleteArticleFile: vi.fn(),
  listArticleAttachments: vi.fn(),
  listArticleExternalLinks: vi.fn(),
  requestArticleFileUpload: vi.fn(),
  uploadToSignedUrl: vi.fn(),
}))

vi.mock('@/modules/article/adapters/http', () => ({ articleApi: api }))

vi.mock('@/modules/article/presentation/utils/download', () => ({
  downloadArticleAttachment: vi.fn(),
}))

async function flush() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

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
  await flush()
}

function buttonByText(container: ParentNode, text: string) {
  return Array.from(container.querySelectorAll('button')).find((button) =>
    button.textContent?.includes(text),
  ) as HTMLButtonElement | undefined
}

function dialogDeleteButton() {
  const dialog = document.body.querySelector('[role="dialog"]')
  return buttonByText(dialog ?? document.body, 'Eliminar')
}

describe('ArticleResources', () => {
  let roots: Root[] = []
  let client: QueryClient

  function view(canEdit: boolean, articleId = 'article') {
    return (
      <QueryClientProvider client={client}>
        <ArticleResources articleId={articleId} canEdit={canEdit} />
      </QueryClientProvider>
    )
  }

  async function render(canEdit: boolean, articleId = 'article') {
    const container = document.createElement('div')
    document.body.appendChild(container)
    const root = createRoot(container)
    await act(async () => {
      root.render(view(canEdit, articleId))
    })
    await flush()
    roots.push(root)
    return { container, root }
  }

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    vi.clearAllMocks()
    await i18n.changeLanguage('es')
    client = new QueryClient({
      defaultOptions: {
        mutations: { retry: 0 },
        queries: { retry: 0 },
      },
    })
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
    api.listArticleAttachments.mockImplementation(async () => ({
      files: state.files,
      meta: { nextCursor: undefined },
    }))
    api.listArticleExternalLinks.mockImplementation(async () => ({
      links: state.links,
      meta: { nextCursor: undefined },
    }))
  })

  afterEach(() => {
    for (const root of roots) {
      act(() => root.unmount())
    }
    roots = []
    client.clear()
    document.body.innerHTML = ''
  })

  it('shows files and links to a reader without modification controls', async () => {
    const result = await render(false)
    expect(result.container.textContent).toContain('manual.pdf')
    expect(result.container.textContent).toContain('Carpeta de Drive')
    expect(result.container.textContent).toContain('drive.google.com')
    expect(
      result.container.querySelector('button[aria-label="Adjuntar archivo"]'),
    ).toBeNull()
    expect(
      result.container.querySelector('button[aria-label="Adjuntar enlace"]'),
    ).toBeNull()
    expect(
      result.container.querySelector('button[aria-label^="Eliminar"]'),
    ).toBeNull()
  })

  it('offers add controls and the link modal to an editor', async () => {
    const result = await render(true)
    const addLink = result.container.querySelector(
      'button[aria-label="Adjuntar enlace"]',
    ) as HTMLButtonElement
    expect(
      result.container.querySelector('button[aria-label="Adjuntar archivo"]'),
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
    const result = await render(false)
    expect(result.container.textContent).toContain(
      'Este artículo todavía no tiene archivos adjuntos.',
    )
    expect(result.container.textContent).not.toContain(
      'No se pudieron cargar los recursos.',
    )
  })

  it('shows an indeterminate upload state without the empty message', async () => {
    state.files = []
    api.requestArticleFileUpload.mockReturnValue(new Promise<never>(() => {}))
    const result = await render(true)

    await chooseFile(
      result.container,
      new File([new Uint8Array(10)], 'informe.pdf', {
        type: 'application/pdf',
      }),
    )

    expect(result.container.textContent).toContain('Adjuntando archivo…')
    expect(result.container.textContent).toContain('informe.pdf')
    expect(result.container.textContent).not.toContain(
      'Este artículo todavía no tiene archivos adjuntos.',
    )
    expect(result.container.textContent).not.toContain('Reintentar')
  })

  it('requests an upload for a script without a browser mime type', async () => {
    state.files = []
    api.requestArticleFileUpload.mockReturnValue(new Promise<never>(() => {}))
    const result = await render(true)

    await chooseFile(
      result.container,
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
    api.requestArticleFileUpload.mockRejectedValueOnce(new Error('network'))
    const result = await render(true)

    await chooseFile(
      result.container,
      new File([new Uint8Array(10)], 'informe.pdf', {
        type: 'application/pdf',
      }),
    )

    expect(result.container.textContent).toContain(
      'No se pudo completar la operación.',
    )
    const retry = buttonByText(result.container, 'Reintentar')
    const cancel = buttonByText(result.container, 'Cancelar')
    expect(retry?.disabled).toBe(false)
    expect(cancel?.disabled).toBe(false)
    expect(result.container.textContent).not.toContain(
      'Este artículo todavía no tiene archivos adjuntos.',
    )
  })

  it('retries a confirmation failure with the same upload and refreshes the list', async () => {
    state.files = []
    api.requestArticleFileUpload.mockResolvedValue({
      expiresAt: '2026-09-28T17:10:00Z',
      id: 'upload-1',
      uploadUrl: 'https://storage.example/put',
    })
    api.uploadToSignedUrl.mockResolvedValue(undefined)
    api.confirmArticleFileUpload
      .mockRejectedValueOnce(
        new ApiError({
          code: 'storage_unavailable',
          message: 'storage down',
          status: 503,
        }),
      )
      .mockResolvedValueOnce({ id: 'file-new' })
    const result = await render(true)
    const file = new File([new Uint8Array(10)], 'informe.pdf', {
      type: 'application/pdf',
    })

    await chooseFile(result.container, file)

    expect(result.container.textContent).toContain(
      'No se pudo completar la operación.',
    )
    const retry = buttonByText(result.container, 'Reintentar')
    expect(retry).toBeDefined()
    state.files = [
      {
        article_id: 'article',
        createdAt: '2026-09-28T17:00:00Z',
        id: 'file-new',
        mimeType: 'application/pdf',
        originalName: 'informe.pdf',
        sizeBytes: 10,
        status: 'available',
        uploadedBy: 'user',
      },
    ]

    await act(async () => retry?.click())
    await flush()

    expect(api.requestArticleFileUpload).toHaveBeenCalledTimes(1)
    expect(api.uploadToSignedUrl).toHaveBeenCalledTimes(1)
    expect(api.confirmArticleFileUpload).toHaveBeenCalledTimes(2)
    expect(api.confirmArticleFileUpload.mock.calls).toEqual([
      ['article', 'upload-1', 'available'],
      ['article', 'upload-1', 'available'],
    ])
    expect(api.listArticleAttachments).toHaveBeenCalledTimes(2)
    expect(result.container.textContent).toContain('informe.pdf')
    expect(result.container.textContent).not.toContain('Adjuntando archivo…')
  })

  it('ignores a second file selection while the first upload is in flight', async () => {
    state.files = []
    api.requestArticleFileUpload.mockReturnValue(new Promise<never>(() => {}))
    const result = await render(true)
    const input = result.container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement
    const first = new File([new Uint8Array(10)], 'primero.pdf', {
      type: 'application/pdf',
    })
    const second = new File([new Uint8Array(10)], 'segundo.pdf', {
      type: 'application/pdf',
    })

    await act(async () => {
      Object.defineProperty(input, 'files', {
        configurable: true,
        value: [first],
      })
      input.dispatchEvent(new Event('change', { bubbles: true }))
      Object.defineProperty(input, 'files', {
        configurable: true,
        value: [second],
      })
      input.dispatchEvent(new Event('change', { bubbles: true }))
      await Promise.resolve()
    })
    await flush()

    expect(api.requestArticleFileUpload).toHaveBeenCalledTimes(1)
    expect(api.requestArticleFileUpload).toHaveBeenCalledWith(
      'article',
      expect.objectContaining({ originalName: 'primero.pdf' }),
    )
  })

  it('clears a pending upload when the article id changes', async () => {
    state.files = []
    api.requestArticleFileUpload.mockReturnValue(new Promise<never>(() => {}))
    const result = await render(true, 'article-1')
    await chooseFile(
      result.container,
      new File([new Uint8Array(10)], 'pendiente.pdf', {
        type: 'application/pdf',
      }),
    )
    expect(result.container.textContent).toContain('pendiente.pdf')

    await act(async () => {
      result.root.render(view(true, 'article-2'))
    })
    await flush()

    expect(result.container.textContent).not.toContain('pendiente.pdf')
    expect(result.container.textContent).not.toContain('Adjuntando archivo…')
  })

  it('deletes a file, refreshes the list and keeps a refresh failure as a read error', async () => {
    api.deleteArticleFile.mockResolvedValue(undefined)
    const result = await render(true)
    const deleteButton = result.container.querySelector(
      'button[aria-label="Eliminar manual.pdf"]',
    ) as HTMLButtonElement

    await act(async () => deleteButton.click())
    api.listArticleAttachments.mockRejectedValueOnce(new Error('read failed'))
    await act(async () => dialogDeleteButton()?.click())
    await flush()

    expect(api.deleteArticleFile).toHaveBeenCalledTimes(1)
    expect(api.deleteArticleFile).toHaveBeenCalledWith('article', 'file-1')
    expect(result.container.textContent).toContain(
      'No se pudieron cargar los recursos.',
    )
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
    expect(
      client.getQueryState([...articleAttachmentsQueryKey('article')])?.status,
    ).toBe('error')

    const retry = buttonByText(result.container, 'Reintentar')
    await act(async () => retry?.click())
    await flush()

    expect(api.deleteArticleFile).toHaveBeenCalledTimes(1)
  })

  it('keeps the delete dialog and shows the referenced error without deleting', async () => {
    api.deleteArticleFile.mockRejectedValueOnce(
      new ApiError({
        code: 'article_file_referenced',
        message: 'referenced',
        status: 409,
      }),
    )
    const toasts: ToastEventDetail[] = []
    const listener = (event: Event) => {
      toasts.push((event as CustomEvent<ToastEventDetail>).detail)
    }
    window.addEventListener(APP_TOAST_EVENT, listener)
    const result = await render(true)
    const deleteButton = result.container.querySelector(
      'button[aria-label="Eliminar manual.pdf"]',
    ) as HTMLButtonElement

    try {
      await act(async () => deleteButton.click())
      await act(async () => dialogDeleteButton()?.click())
      await flush()
    } finally {
      window.removeEventListener(APP_TOAST_EVENT, listener)
    }

    expect(api.deleteArticleFile).toHaveBeenCalledTimes(1)
    expect(result.container.textContent).toContain('manual.pdf')
    expect(document.body.querySelector('[role="dialog"]')).not.toBeNull()
    expect(toasts).toContainEqual(
      expect.objectContaining({
        message:
          'El archivo se usa en una versión del artículo y no se puede eliminar.',
        type: 'error',
      }),
    )
  })

  it('ignores a second delete confirmation while the delete is in flight', async () => {
    let resolveDelete: (() => void) | undefined
    api.deleteArticleFile.mockReturnValue(
      new Promise<void>((resolve) => {
        resolveDelete = resolve
      }),
    )
    const result = await render(true)
    const deleteButton = result.container.querySelector(
      'button[aria-label="Eliminar manual.pdf"]',
    ) as HTMLButtonElement

    await act(async () => deleteButton.click())
    await act(async () => {
      const confirm = dialogDeleteButton()
      confirm?.click()
      confirm?.click()
      await Promise.resolve()
    })
    await flush()

    expect(api.deleteArticleFile).toHaveBeenCalledTimes(1)
    await act(async () => {
      resolveDelete?.()
      await Promise.resolve()
    })
    await flush()
  })
})

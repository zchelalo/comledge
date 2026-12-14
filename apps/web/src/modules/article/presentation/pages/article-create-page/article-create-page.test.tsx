import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import type { SelectOption } from '@/components/molecules/select/types'
import { ArticleCreatePage } from '@/modules/article/presentation/pages/article-create-page'
import { ApiError } from '@/shared/http/api-error'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'

const router = vi.hoisted(() => ({ navigate: vi.fn() }))

const queryState = vi.hoisted(() => ({
  levels: null as unknown as SelectOptionsController,
  sections: null as unknown as SelectOptionsController,
  types: null as unknown as SelectOptionsController,
}))

const createState = vi.hoisted(() => ({ mutateAsync: vi.fn() }))

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => router.navigate,
}))

vi.mock('@/modules/article/application/files', () => ({
  ArticleFileUploadError: class extends Error {},
  deleteArticleFile: vi.fn(),
  getArticleFile: vi.fn(),
  uploadArticleImage: vi.fn(),
  useDeleteArticleFileMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
  useUploadArticleFileMutation: () => ({
    isPending: false,
    mutateAsync: vi.fn(),
  }),
}))

vi.mock('@/modules/article/application/articles', () => ({
  readArticle: vi.fn(),
  saveArticleContent: vi.fn(),
  useCreateArticleMutation: () => ({
    isPending: false,
    mutateAsync: createState.mutateAsync,
  }),
}))

vi.mock('@/modules/article/application/article-options', () => ({
  useArticleSectionSelectOptions: () => queryState.sections,
  useCreatableArticleLevelSelectOptions: () => queryState.levels,
  useCreatableArticleTypeSelectOptions: () => queryState.types,
}))

vi.mock('@/modules/user/application/current-user', () => ({
  useCurrentUserQuery: () => ({ data: { id: 'user-1' } }),
}))

function controller(options: SelectOption[]): SelectOptionsController {
  return {
    hasMore: false,
    isError: false,
    isFetchingNextPage: false,
    isLoading: false,
    labelFor: () => undefined,
    loadMore: () => {},
    options,
    refetch: () => undefined,
    searchInput: '',
    setSearchInput: () => {},
  }
}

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

async function click(element: Element) {
  await act(async () => {
    element.dispatchEvent(new MouseEvent('click', { bubbles: true }))
  })
}

function seedStoredAttempt() {
  window.sessionStorage.setItem(
    'article.create.attempt.user-1',
    JSON.stringify({
      version: 1,
      actorId: 'user-1',
      idempotencyKey: 'key-1',
      // Version 1 records the request body exactly as it was sent to the API.
      input: {
        title: 'Recovered',
        slug: 'recovered',
        article_type_id: 'type-1',
        article_level_id: 'level-1',
        section_id: null,
        content_json: { type: 'doc', content: [] },
        content_text: '',
      },
      uploaded: {},
      contentSaved: false,
    }),
  )
}

function retryButton(container: HTMLElement) {
  return Array.from(container.querySelectorAll('button')).find((button) =>
    button.textContent?.includes('Reintentar'),
  )
}

describe('ArticleCreatePage draft retention', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    router.navigate.mockClear()
    createState.mutateAsync.mockReset()
    window.sessionStorage.clear()
    queryState.types = controller([{ label: 'Type 01', value: 'type-1' }])
    queryState.levels = controller([{ label: 'Level 01', value: 'level-1' }])
    queryState.sections = controller([])
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
    for (const layer of document.querySelectorAll('[data-select-layer]')) {
      layer.remove()
    }
  })

  it('keeps the draft mounted and blocks creation when availability fails after opening', async () => {
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    const title = container.querySelector('#article-title') as HTMLInputElement
    await setInputValue(title, 'Draft title')
    expect(title.value).toBe('Draft title')

    queryState.types = {
      ...controller([{ label: 'Type 01', value: 'type-1' }]),
      isError: true,
    }
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    const retained = container.querySelector(
      '#article-title',
    ) as HTMLInputElement
    expect(retained).toBe(title)
    expect(retained.value).toBe('Draft title')
    expect(container.querySelector('[role="alert"]')).not.toBeNull()
    expect(router.navigate).not.toHaveBeenCalled()

    queryState.types = controller([])
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    expect(container.querySelector('#article-title')).toBe(title)
    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('Draft title')
    expect(container.querySelector('[role="status"]')).not.toBeNull()
    expect(router.navigate).not.toHaveBeenCalled()
  })

  it('keeps the persisted v1 body in the API property names', async () => {
    seedStoredAttempt()
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    const raw = window.sessionStorage.getItem('article.create.attempt.user-1')
    expect(raw).not.toBeNull()
    const stored = JSON.parse(raw ?? '{}') as {
      input: Record<string, unknown>
    }
    expect(stored.input.article_type_id).toBe('type-1')
    expect(stored.input.article_level_id).toBe('level-1')
    expect(stored.input.content_text).toBe('')
    expect(stored.input).not.toHaveProperty('articleTypeId')
  })

  it('recovers a stored creation attempt after a reload and locks the form', async () => {
    seedStoredAttempt()
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    expect(container.textContent).toContain('Recuperamos')
    expect(container.textContent).toContain('Reintentar')
    expect(container.querySelector('button[type="submit"]')).toBeNull()
  })

  it('keeps the stored attempt when a rejection may hide a confirmed creation', async () => {
    seedStoredAttempt()
    createState.mutateAsync.mockRejectedValue(
      new ApiError({ code: 'forbidden', message: 'no', status: 403 }),
    )
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(retryButton(container) as Element)
    await flush()

    expect(container.textContent).toContain('No pudimos confirmar')
    expect(
      window.sessionStorage.getItem('article.create.attempt.user-1'),
    ).not.toBeNull()
  })

  it('never starts the create request when the attempt cannot be persisted', async () => {
    seedStoredAttempt()
    const setItem = vi
      .spyOn(Storage.prototype, 'setItem')
      .mockImplementation(() => {
        throw new Error('quota exceeded')
      })
    try {
      await act(async () => {
        root.render(<ArticleCreatePage />)
      })
      await flush()

      await click(retryButton(container) as Element)
      await flush()

      // A lost response could not be recovered without the stored key, so the
      // request must not leave the browser at all.
      expect(createState.mutateAsync).not.toHaveBeenCalled()
      expect(container.textContent).toContain('No pudimos confirmar')
    } finally {
      setItem.mockRestore()
    }
  })

  it('replays the stored key and body after an uncertain response', async () => {
    seedStoredAttempt()
    createState.mutateAsync.mockRejectedValue(new TypeError('network error'))
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(retryButton(container) as Element)
    await flush()
    await click(retryButton(container) as Element)
    await flush()

    expect(createState.mutateAsync).toHaveBeenCalledTimes(2)
    const first = createState.mutateAsync.mock.calls[0][0] as {
      idempotencyKey: string
      input: unknown
    }
    const second = createState.mutateAsync.mock.calls[1][0] as {
      idempotencyKey: string
      input: unknown
    }
    expect(second.idempotencyKey).toBe(first.idempotencyKey)
    expect(second.input).toEqual(first.input)
  })

  it('clears the stored attempt only for a definite input rejection', async () => {
    seedStoredAttempt()
    createState.mutateAsync.mockRejectedValue(
      new ApiError({ code: 'invalid_slug', message: 'bad', status: 400 }),
    )
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(retryButton(container) as Element)
    await flush()

    expect(
      window.sessionStorage.getItem('article.create.attempt.user-1'),
    ).toBeNull()
  })

  it('clears the stored attempt when the slug belongs to another article', async () => {
    seedStoredAttempt()
    createState.mutateAsync.mockRejectedValue(
      new ApiError({ code: 'slug_conflict', message: 'taken', status: 409 }),
    )
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(retryButton(container) as Element)
    await flush()

    // The write rolled back its reservation, so keeping the key would only
    // repeat the same rejection.
    expect(
      window.sessionStorage.getItem('article.create.attempt.user-1'),
    ).toBeNull()
  })

  it('restores the draft text when a corrected rejection unlocks a recovered attempt', async () => {
    seedStoredAttempt()
    createState.mutateAsync.mockRejectedValue(
      new ApiError({
        code: 'article_level_not_found',
        message: 'gone',
        status: 404,
      }),
    )
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(retryButton(container) as Element)
    await flush()

    expect(
      window.sessionStorage.getItem('article.create.attempt.user-1'),
    ).toBeNull()
    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('Recovered')
    expect(
      (container.querySelector('#article-slug') as HTMLInputElement).value,
    ).toBe('recovered')
    expect(container.querySelector('button[type="submit"]')).not.toBeNull()
  })

  it('unlocks a recovered attempt when the selected section is gone', async () => {
    seedStoredAttempt()
    createState.mutateAsync.mockRejectedValue(
      new ApiError({
        code: 'section_not_found',
        message: 'gone',
        status: 404,
      }),
    )
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(retryButton(container) as Element)
    await flush()

    expect(
      window.sessionStorage.getItem('article.create.attempt.user-1'),
    ).toBeNull()
    expect(container.querySelector('button[type="submit"]')).not.toBeNull()
  })

  it('clears an uncertain lock when a later rejection is correctable', async () => {
    seedStoredAttempt()
    createState.mutateAsync
      .mockRejectedValueOnce(new Error('network down'))
      .mockRejectedValueOnce(
        new ApiError({
          code: 'section_not_found',
          message: 'gone',
          status: 404,
        }),
      )
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(retryButton(container) as Element)
    await flush()
    expect(container.textContent).toContain('fallo de red')

    await click(retryButton(container) as Element)
    await flush()

    expect(container.textContent).not.toContain('fallo de red')
    expect(
      window.sessionStorage.getItem('article.create.attempt.user-1'),
    ).toBeNull()
    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('Recovered')
    expect(container.querySelector('button[type="submit"]')).not.toBeNull()
  })

  it('clears a manual check lock when a later rejection is correctable', async () => {
    seedStoredAttempt()
    createState.mutateAsync
      .mockRejectedValueOnce(
        new ApiError({ code: 'forbidden', message: 'no', status: 403 }),
      )
      .mockRejectedValueOnce(
        new ApiError({
          code: 'article_level_not_found',
          message: 'gone',
          status: 404,
        }),
      )
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(retryButton(container) as Element)
    await flush()
    expect(container.textContent).toContain('revisa la lista de artículos')

    await click(retryButton(container) as Element)
    await flush()

    expect(container.textContent).not.toContain('revisa la lista de artículos')
    expect(
      window.sessionStorage.getItem('article.create.attempt.user-1'),
    ).toBeNull()
    expect(container.querySelector('button[type="submit"]')).not.toBeNull()
  })

  it('opens the markdown import dialog from the header menu', async () => {
    await act(async () => {
      root.render(<ArticleCreatePage />)
    })
    await flush()

    await click(
      container.querySelector('button[aria-label="Más acciones"]') as Element,
    )
    const item = Array.from(
      document.querySelectorAll('[role="menu"] button'),
    ).find((button) => button.textContent?.includes('Importar Markdown'))
    expect(item).not.toBeUndefined()

    await click(item as Element)

    expect(document.querySelector('[role="dialog"]')).not.toBeNull()
    expect(document.body.textContent).toContain('Las imágenes no se adjuntan.')
  })
})

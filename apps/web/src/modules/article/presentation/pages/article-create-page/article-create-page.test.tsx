import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import type { SelectOption } from '@/components/molecules/select/types'
import { ArticleCreatePage } from '@/modules/article/presentation/pages/article-create-page'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'

const router = vi.hoisted(() => ({ navigate: vi.fn() }))

const queryState = vi.hoisted(() => ({
  levels: null as unknown as SelectOptionsController,
  sections: null as unknown as SelectOptionsController,
  types: null as unknown as SelectOptionsController,
}))

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => router.navigate,
}))

vi.mock('@/modules/article/application/articles', () => ({
  useArticleSectionSelectOptions: () => queryState.sections,
  useCreateArticleMutation: () => ({ isPending: false, mutateAsync: vi.fn() }),
  useCreatableArticleLevelSelectOptions: () => queryState.levels,
  useCreatableArticleTypeSelectOptions: () => queryState.types,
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

describe('ArticleCreatePage draft retention', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    router.navigate.mockClear()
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

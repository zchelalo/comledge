import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import type { SelectOption } from '@/components/molecules/select/types'
import { ArticleWorkspace } from '@/modules/article/presentation/components/article-workspace'

const queryState = vi.hoisted(() => ({
  creatable: {
    isError: false,
    options: [] as SelectOption[],
  },
  filter: {
    hasMore: false,
    isError: false,
    isFetchingNextPage: false,
    isLoading: false,
    labelFor: () => undefined,
    loadMore: () => {},
    options: [] as SelectOption[],
    refetch: () => {},
    searchInput: '',
    setSearchInput: () => {},
  },
}))

vi.mock('@tanstack/react-router', () => ({
  Outlet: () => null,
  useNavigate: () => vi.fn(),
  useParams: () => ({}),
  useRouterState: (options?: { select?: (state: unknown) => unknown }) =>
    options?.select
      ? options.select({ location: { pathname: '/articles', search: {} } })
      : undefined,
}))

vi.mock('@/modules/article/application/articles', () => ({
  useArticleLevelSelectOptions: () => queryState.filter,
  useArticleQuery: () => ({ data: undefined }),
  useArticleSectionOptions: () => ({ data: { sections: [] } }),
  useArticleTypeSelectOptions: () => queryState.filter,
  useArticlesQuery: () => ({ data: { articles: [] }, isLoading: false }),
  useCreatableArticleTypeSelectOptions: () => queryState.creatable,
}))

async function flush() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

function createButton(container: HTMLElement) {
  // The create affordance is the only workspace button with a title attribute.
  return container.querySelector('button[title]')
}

describe('ArticleWorkspace create affordance', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  it('shows the create button when a type is allowed', async () => {
    queryState.creatable = {
      isError: false,
      options: [{ label: 'Type 01', value: 'type-1' }],
    }

    await act(async () => {
      root.render(<ArticleWorkspace />)
    })
    await flush()

    expect(createButton(container)).not.toBeNull()
  })

  it('hides the create button when the availability query failed despite cached options', async () => {
    queryState.creatable = {
      isError: true,
      options: [{ label: 'Type 01', value: 'type-1' }],
    }

    await act(async () => {
      root.render(<ArticleWorkspace />)
    })
    await flush()

    expect(createButton(container)).toBeNull()
  })
})

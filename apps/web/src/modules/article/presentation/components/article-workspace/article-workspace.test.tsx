import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import type { SelectOption } from '@/components/molecules/select/types'
import { ArticleWorkspace } from '@/modules/article/presentation/components/article-workspace'
import { ArticlePages } from '@/modules/article/presentation/components/article-workspace/article-tree-results'
import { useWorkspaceFilters } from '@/modules/article/presentation/components/article-workspace/use-workspace-filters'

const queryState = vi.hoisted(() => ({
  articles: {
    data: { articles: [] as { id: string; slug: string; title: string }[] },
    isLoading: false,
  },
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
  navigate: vi.fn(),
  route: {
    pathname: '/articles',
    search: {} as Record<string, unknown>,
  },
}))

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: { children?: never }) => (
    <a href='/articles'>{children}</a>
  ),
  Outlet: () => null,
  useNavigate: () => queryState.navigate,
  useParams: () => ({}),
  useRouterState: (options?: { select?: (state: unknown) => unknown }) =>
    options?.select
      ? options.select({
          location: {
            pathname: queryState.route.pathname,
            search: queryState.route.search,
          },
        })
      : undefined,
}))

vi.mock('@/modules/article/application/articles', () => ({
  useArticleQuery: () => ({ data: undefined }),
  useArticlesQuery: () => queryState.articles,
}))

vi.mock('@/modules/article/application/article-options', () => ({
  useArticleLevelSelectOptions: () => queryState.filter,
  useArticleSectionOptions: () => ({ data: { sections: [] } }),
  useArticleTypeSelectOptions: () => queryState.filter,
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
    queryState.navigate = vi.fn()
    queryState.route = { pathname: '/articles', search: {} }
    queryState.articles = { data: { articles: [] }, isLoading: false }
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

function FiltersProbe() {
  const filters = useWorkspaceFilters({
    pathname: queryState.route.pathname,
    routeSearch: queryState.route.search,
  })
  return (
    <div>
      <span data-testid='level'>{filters.levelFilter}</span>
      <span data-testid='type'>{filters.typeFilter}</span>
      <button
        type='button'
        data-testid='change-type'
        onClick={() => filters.changeType('type-2')}
      >
        change
      </button>
    </div>
  )
}

describe('ArticleWorkspace filters', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    queryState.navigate = vi.fn()
    queryState.route = { pathname: '/articles', search: {} }
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  it('adopts the list route filters and preserves the local choice on a detail route', async () => {
    queryState.route = {
      pathname: '/articles',
      search: { articleLevelId: 'level-1', articleTypeId: 'type-1' },
    }
    await act(async () => {
      root.render(<FiltersProbe />)
    })
    await flush()
    expect(container.querySelector('[data-testid="type"]')?.textContent).toBe(
      'type-1',
    )

    queryState.route = {
      pathname: '/articles/any',
      search: { articleLevelId: 'level-2', articleTypeId: 'type-2' },
    }
    await act(async () => {
      root.render(<FiltersProbe />)
    })
    await flush()
    expect(container.querySelector('[data-testid="type"]')?.textContent).toBe(
      'type-1',
    )
    expect(container.querySelector('[data-testid="level"]')?.textContent).toBe(
      'level-1',
    )
  })

  it('keeps the list query when a filter changes', async () => {
    queryState.route = {
      pathname: '/articles',
      search: {
        articleTypeId: 'type-1',
        collection: 'owned',
        inContent: true,
        limit: 25,
        q: 'alpha',
        sectionId: 'section-1',
      },
    }
    await act(async () => {
      root.render(<FiltersProbe />)
    })
    await flush()

    act(() => {
      ;(
        container.querySelector('[data-testid="change-type"]') as HTMLElement
      ).click()
    })

    expect(queryState.navigate).toHaveBeenCalledWith({
      to: '/articles',
      search: expect.objectContaining({
        articleTypeId: 'type-2',
        collection: 'owned',
        inContent: true,
        limit: 25,
        q: 'alpha',
        sectionId: 'section-1',
      }),
    })
  })
})

describe('ArticlePages active fallback', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    queryState.navigate = vi.fn()
    queryState.articles = { data: { articles: [] }, isLoading: false }
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  it('adds the active article only when no filter hides it', async () => {
    await act(async () => {
      root.render(
        <ArticlePages
          sectionId='section-1'
          activeSlug='active'
          activeTitle='Active page'
          onNavigate={() => {}}
        />,
      )
    })
    await flush()
    expect(container.textContent).toContain('Active page')

    await act(async () => {
      root.render(
        <ArticlePages
          sectionId='section-1'
          activeSlug='active'
          activeTitle='Active page'
          articleTypeId='type-1'
          onNavigate={() => {}}
        />,
      )
    })
    await flush()
    expect(container.textContent).not.toContain('Active page')
  })
})

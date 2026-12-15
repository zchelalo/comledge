import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { CatalogACLEditor } from '@/modules/article/presentation/components/catalog-acl-editor'
import { emptyCatalogACLDraft } from '@/modules/article/presentation/components/catalog-acl-editor/types'

const state = vi.hoisted(() => ({
  acl: {
    data: { roles: [], users: [] } as unknown,
    isError: false,
    isLoading: false,
    refetch: vi.fn(),
  },
  permissions: {
    data: {
      meta: {},
      permissions: [
        {
          description: 'View',
          id: 'perm-1',
          key: 'article.view',
          scopes: ['article_type'],
        },
      ],
    } as unknown,
    isError: false,
    isLoading: false,
    isPlaceholderData: false,
    refetch: vi.fn(),
  },
  users: {
    data: { meta: {}, users: [] } as unknown,
    isError: false,
    isFetching: false,
    isLoading: false,
    isPlaceholderData: false,
    refetch: vi.fn(),
  },
  roles: {
    data: { meta: {}, roles: [] } as unknown,
    isError: false,
    isFetching: false,
    isLoading: false,
    isPlaceholderData: false,
    refetch: vi.fn(),
  },
  mutateAsync: vi.fn(),
}))

vi.mock('@/modules/article/application/catalogs', () => ({
  useCatalogACLQuery: () => state.acl,
  useCatalogPermissionMutation: () => ({
    isPending: false,
    mutateAsync: state.mutateAsync,
  }),
  useCatalogPermissionsQuery: () => state.permissions,
  useCatalogRolesQuery: () => state.roles,
  useCatalogUsersQuery: () => state.users,
}))

async function render(container: HTMLElement, element: React.ReactElement) {
  const root = createRoot(container)
  await act(async () => {
    root.render(element)
  })
  return root
}

describe('CatalogACLEditor access state', () => {
  let container: HTMLDivElement

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    await i18n.changeLanguage('es')
    window.matchMedia = vi.fn().mockImplementation(() => ({
      addEventListener: () => {},
      matches: true,
      removeEventListener: () => {},
    }))
    state.acl = {
      data: { roles: [], users: [] },
      isError: false,
      isLoading: false,
      refetch: vi.fn(),
    }
    state.permissions = {
      data: {
        meta: {},
        permissions: [
          {
            description: 'View',
            id: 'perm-1',
            key: 'article.view',
            scopes: ['article_type'],
          },
        ],
      },
      isError: false,
      isLoading: false,
      isPlaceholderData: false,
      refetch: vi.fn(),
    }
    state.users = {
      data: { meta: {}, users: [] },
      isError: false,
      isFetching: false,
      isLoading: false,
      isPlaceholderData: false,
      refetch: vi.fn(),
    }
    state.roles = {
      data: { meta: {}, roles: [] },
      isError: false,
      isFetching: false,
      isLoading: false,
      isPlaceholderData: false,
      refetch: vi.fn(),
    }
    state.mutateAsync.mockClear()
    container = document.createElement('div')
    document.body.appendChild(container)
  })

  afterEach(() => {
    container.remove()
  })

  async function renderEditor(catalogId?: string) {
    return render(
      container,
      <CatalogACLEditor
        catalogId={catalogId}
        draft={emptyCatalogACLDraft()}
        kind='article-types'
        onDraftChange={() => {}}
        scope='article_type'
      />,
    )
  }

  it('does not show permission effects while the current access loads', async () => {
    state.acl = { ...state.acl, isLoading: true }
    const root = await renderEditor('type-1')

    expect(container.textContent).toContain('Cargando el acceso actual')
    expect(
      container.querySelectorAll('button[aria-haspopup="listbox"]').length,
    ).toBe(0)
    act(() => root.unmount())
  })

  it('offers a retry instead of an empty access list when the read fails', async () => {
    const refetch = vi.fn()
    state.acl = { ...state.acl, isError: true, refetch }
    const root = await renderEditor('type-1')

    expect(container.textContent).toContain('No se pudo cargar el acceso')
    const retry = Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent?.trim() === 'Reintentar',
    )
    await act(async () => {
      retry?.click()
    })
    expect(refetch).toHaveBeenCalled()
    expect(
      container.querySelectorAll('button[aria-haspopup="listbox"]').length,
    ).toBe(0)
    act(() => root.unmount())
  })

  it('keeps a new catalog editable from its local draft', async () => {
    const onDraftChange = vi.fn()
    state.users = {
      data: {
        meta: {},
        users: [
          { displayName: 'Ada', email: 'ada@example.test', id: 'user-1' },
        ],
      },
      isError: false,
      isFetching: false,
      isLoading: false,
      isPlaceholderData: false,
      refetch: vi.fn(),
    }
    const root = await render(
      container,
      <CatalogACLEditor
        draft={emptyCatalogACLDraft()}
        kind='article-types'
        onDraftChange={onDraftChange}
        scope='article_type'
      />,
    )

    // A new catalog has no persisted ACL to read, so its draft is editable
    // immediately instead of waiting for or reporting a missing query.
    expect(container.textContent).not.toContain('Cargando el acceso actual')
    expect(container.textContent).not.toContain('No se pudo cargar el acceso')
    const principal = Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent?.includes('Ada'),
    )
    expect(container.querySelectorAll('input[type="search"]').length).toBe(2)
    await act(async () => {
      principal?.click()
    })
    expect(container.querySelectorAll('input[type="search"]').length).toBe(3)
    act(() => root.unmount())
  })

  it('does not select a principal from a previous search while the next page loads', async () => {
    state.users = {
      data: {
        meta: { nextCursor: 'next-page' },
        users: [
          { displayName: 'Ada', email: 'ada@example.test', id: 'user-1' },
        ],
      },
      isError: false,
      isFetching: true,
      isLoading: false,
      isPlaceholderData: true,
      refetch: vi.fn(),
    }
    const root = await renderEditor()

    const principal = Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent?.includes('Ada'),
    )
    expect(principal?.disabled).toBe(true)
    await act(async () => {
      principal?.click()
    })
    // The permission section only appears after a real selection.
    expect(container.querySelectorAll('input[type="search"]').length).toBe(2)

    const next = Array.from(container.querySelectorAll('button')).find(
      (button) => button.getAttribute('aria-label') === 'Siguiente',
    )
    expect(next?.disabled).toBe(true)
    act(() => root.unmount())
  })

  it('does not edit permissions while the list belongs to a previous query', async () => {
    state.users = {
      data: {
        meta: {},
        users: [
          { displayName: 'Ada', email: 'ada@example.test', id: 'user-1' },
        ],
      },
      isError: false,
      isFetching: false,
      isLoading: false,
      isPlaceholderData: false,
      refetch: vi.fn(),
    }
    const editor = () => (
      <CatalogACLEditor
        catalogId='type-1'
        draft={emptyCatalogACLDraft()}
        kind='article-types'
        onDraftChange={() => {}}
        scope='article_type'
      />
    )
    const root = await render(container, editor())
    const principal = Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent?.includes('Ada'),
    )
    await act(async () => {
      principal?.click()
    })
    expect(
      container.querySelectorAll('button[aria-haspopup="listbox"]').length,
    ).toBe(1)

    state.permissions = {
      ...state.permissions,
      isPlaceholderData: true,
    }
    await act(async () => {
      root.render(editor())
    })

    expect(container.textContent).toContain('Cargando el acceso actual')
    expect(
      container.querySelectorAll('button[aria-haspopup="listbox"]').length,
    ).toBe(0)
    expect(state.mutateAsync).not.toHaveBeenCalled()
    act(() => root.unmount())
  })
})

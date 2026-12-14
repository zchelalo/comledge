import {
  QueryClient,
  QueryClientProvider,
  type UseMutationResult,
} from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  articleOptionsQueryKey,
  articlesQueryKey,
} from '@/modules/article/application/articles'
import { useCatalogPermissionMutation } from '@/modules/article/application/catalogs'
import type { PermissionEffect } from '@/modules/article/domain/types'

const api = vi.hoisted(() => ({
  removeCatalogPermission: vi.fn(),
  setCatalogPermission: vi.fn(),
}))

vi.mock('@/modules/article/adapters/http', () => ({ articleApi: api }))

type Variables = {
  effect: PermissionEffect | 'unset'
  permissionId: string
  principalId: string
  principalKind: 'users' | 'roles'
}

let mutate: UseMutationResult<void, Error, Variables, unknown> | null = null

function Harness({ kind }: { kind: 'article-types' | 'articles' }) {
  mutate = useCatalogPermissionMutation(kind, 'catalog-1')
  return null
}

describe('useCatalogPermissionMutation', () => {
  let container: HTMLDivElement
  let root: Root
  let client: QueryClient

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    api.removeCatalogPermission.mockReset()
    api.setCatalogPermission.mockReset()
    client = new QueryClient()
    client.setQueryData(['article', 'catalog-acl', 'articles', 'catalog-1'], {})
    client.setQueryData([...articleOptionsQueryKey, 'types'], [])
    client.setQueryData([...articlesQueryKey, 'detail', 'guide'], {})
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
    client.clear()
    mutate = null
  })

  async function render(kind: 'article-types' | 'articles') {
    await act(async () => {
      root.render(
        <QueryClientProvider client={client}>
          <Harness kind={kind} />
        </QueryClientProvider>,
      )
    })
  }

  it('invalidates article lists and details when an article ACL changes', async () => {
    api.setCatalogPermission.mockResolvedValue(undefined)
    await render('articles')

    await act(async () => {
      await mutate?.mutateAsync({
        effect: 'allow',
        permissionId: 'perm-1',
        principalId: 'user-1',
        principalKind: 'users',
      })
    })

    expect(
      client.getQueryState([...articleOptionsQueryKey, 'types'])?.isInvalidated,
    ).toBe(true)
    expect(
      client.getQueryState([...articlesQueryKey, 'detail', 'guide'])
        ?.isInvalidated,
    ).toBe(true)
  })

  it('does not invalidate article queries for catalog ACL changes', async () => {
    api.setCatalogPermission.mockResolvedValue(undefined)
    await render('article-types')

    await act(async () => {
      await mutate?.mutateAsync({
        effect: 'allow',
        permissionId: 'perm-1',
        principalId: 'user-1',
        principalKind: 'users',
      })
    })

    expect(
      client.getQueryState([...articleOptionsQueryKey, 'types'])?.isInvalidated,
    ).toBe(true)
    expect(
      client.getQueryState([...articlesQueryKey, 'detail', 'guide'])
        ?.isInvalidated,
    ).toBe(false)
  })
})

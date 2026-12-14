import {
  QueryClient,
  QueryClientProvider,
  type UseMutationResult,
} from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  type CatalogPermissionBatch,
  useSaveCatalogACLPermissions,
} from '@/modules/article/application/catalogs'

const api = vi.hoisted(() => ({ setCatalogPermissions: vi.fn() }))

vi.mock('@/modules/article/adapters/http', () => ({ articleApi: api }))

const aclKey = ['article', 'catalog-acl', 'article-types', 'type-1'] as const
const optionsKey = ['article', 'options', 'types'] as const

let save: UseMutationResult<
  void,
  Error,
  { batches: CatalogPermissionBatch[]; id: string },
  unknown
> | null = null

function Harness() {
  save = useSaveCatalogACLPermissions('article-types')
  return null
}

function grants(count: number) {
  return Array.from({ length: count }, (_, index) => ({
    effect: 'allow' as const,
    permissionId: `perm-${index}`,
  }))
}

function batch(count: number): CatalogPermissionBatch {
  return {
    grants: grants(count),
    principalId: 'user-1',
    principalKind: 'users',
  }
}

describe('useSaveCatalogACLPermissions', () => {
  let container: HTMLDivElement
  let root: Root
  let client: QueryClient

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    api.setCatalogPermissions.mockReset()
    client = new QueryClient()
    // The invalidation only marks existing queries, so seed the two tables the
    // hook must refresh.
    client.setQueryData([...aclKey], {})
    client.setQueryData([...optionsKey], [])
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
    await act(async () => {
      root.render(
        <QueryClientProvider client={client}>
          <Harness />
        </QueryClientProvider>,
      )
    })
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
    client.clear()
    save = null
  })

  it('batches the grants and invalidates the ACL and the options once', async () => {
    api.setCatalogPermissions.mockResolvedValue(undefined)

    await act(async () => {
      await save?.mutateAsync({ batches: [batch(40)], id: 'type-1' })
    })

    expect(api.setCatalogPermissions).toHaveBeenCalledTimes(2)
    expect(api.setCatalogPermissions.mock.calls[0]?.[4]).toHaveLength(32)
    expect(api.setCatalogPermissions.mock.calls[1]?.[4]).toHaveLength(8)
    expect(client.getQueryState([...aclKey])?.isInvalidated).toBe(true)
    expect(client.getQueryState([...optionsKey])?.isInvalidated).toBe(true)
  })

  it('still invalidates when a later batch fails', async () => {
    api.setCatalogPermissions
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(new Error('access denied'))

    await act(async () => {
      await expect(
        save?.mutateAsync({ batches: [batch(40)], id: 'type-1' }),
      ).rejects.toThrow('access denied')
    })

    expect(api.setCatalogPermissions).toHaveBeenCalledTimes(2)
    expect(client.getQueryState([...aclKey])?.isInvalidated).toBe(true)
    expect(client.getQueryState([...optionsKey])?.isInvalidated).toBe(true)
  })
})

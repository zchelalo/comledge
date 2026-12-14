import {
  QueryClient,
  QueryClientProvider,
  type UseMutationResult,
} from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { capabilitiesQueryKey } from '@/modules/user/application/capabilities'
import { userQueryKey } from '@/modules/user/application/current-user'
import { useSetRolePermissionsMutation } from '@/modules/user/application/roles'
import type { PermissionEffect } from '@/modules/user/domain/types'

const api = vi.hoisted(() => ({ setRolePermissions: vi.fn() }))

vi.mock('@/modules/user/adapters/http', () => ({ userApi: api }))

type Variables = {
  grants: Array<{ effect: PermissionEffect; permissionId: string }>
  roleId: string
}

let save: UseMutationResult<void, Error, Variables, unknown> | null = null

function Harness() {
  save = useSetRolePermissionsMutation()
  return null
}

describe('useSetRolePermissionsMutation', () => {
  let container: HTMLDivElement
  let root: Root
  let client: QueryClient

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    api.setRolePermissions.mockReset()
    client = new QueryClient()
    client.setQueryData([...userQueryKey, 'role-permissions', 'role-1'], [])
    client.setQueryData([...capabilitiesQueryKey], [])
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

  it('batches grants and invalidates permissions and capabilities', async () => {
    api.setRolePermissions.mockResolvedValue(undefined)
    const grants = Array.from({ length: 40 }, (_, index) => ({
      effect: 'allow' as const,
      permissionId: `perm-${index}`,
    }))

    await act(async () => {
      await save?.mutateAsync({ grants, roleId: 'role-1' })
    })

    expect(api.setRolePermissions).toHaveBeenCalledTimes(2)
    expect(api.setRolePermissions.mock.calls[0]?.[1]).toHaveLength(32)
    expect(api.setRolePermissions.mock.calls[1]?.[1]).toHaveLength(8)
    expect(
      client.getQueryState([...userQueryKey, 'role-permissions', 'role-1'])
        ?.isInvalidated,
    ).toBe(true)
    expect(client.getQueryState([...capabilitiesQueryKey])?.isInvalidated).toBe(
      true,
    )
  })

  it('still invalidates after a later batch fails because earlier ones committed', async () => {
    api.setRolePermissions
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(new Error('access denied'))
    const grants = Array.from({ length: 40 }, (_, index) => ({
      effect: 'allow' as const,
      permissionId: `perm-${index}`,
    }))

    await act(async () => {
      await expect(
        save?.mutateAsync({ grants, roleId: 'role-1' }),
      ).rejects.toThrow('access denied')
    })

    expect(api.setRolePermissions).toHaveBeenCalledTimes(2)
    expect(
      client.getQueryState([...userQueryKey, 'role-permissions', 'role-1'])
        ?.isInvalidated,
    ).toBe(true)
    expect(client.getQueryState([...capabilitiesQueryKey])?.isInvalidated).toBe(
      true,
    )
  })
})

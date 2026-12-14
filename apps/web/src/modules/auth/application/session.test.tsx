import {
  QueryClient,
  QueryClientProvider,
  type UseMutationResult,
} from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useChangePasswordMutation } from '@/modules/auth/application/session'

const api = vi.hoisted(() => ({ changePassword: vi.fn() }))

vi.mock('@/modules/auth/adapters/http', () => ({ authApi: api }))

let change: UseMutationResult<
  void,
  Error,
  { currentPassword: string; newPassword: string },
  unknown
> | null = null

function Harness() {
  change = useChangePasswordMutation()
  return null
}

describe('useChangePasswordMutation', () => {
  let container: HTMLDivElement
  let root: Root
  let client: QueryClient

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    api.changePassword.mockReset()
    client = new QueryClient()
    client.setQueryData(['user', 'me'], { id: 'user-1' })
    client.setQueryData(['article', 'articles', 'list', { limit: 10 }], [])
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
    change = null
  })

  it('clears every cached query when the password changes', async () => {
    api.changePassword.mockResolvedValue(undefined)

    await act(async () => {
      await change?.mutateAsync({
        currentPassword: 'old-password',
        newPassword: 'new-password',
      })
    })

    expect(client.getQueryCache().getAll()).toHaveLength(0)
  })

  it('keeps the cache when the change fails', async () => {
    api.changePassword.mockRejectedValue(new Error('current password invalid'))

    await act(async () => {
      await expect(
        change?.mutateAsync({
          currentPassword: 'wrong',
          newPassword: 'new-password',
        }),
      ).rejects.toThrow('current password invalid')
    })

    expect(client.getQueryCache().getAll()).toHaveLength(2)
  })
})

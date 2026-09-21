import { isRedirect } from '@tanstack/react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  requireCapability,
  requireGuest,
  requireSession,
} from '@/app/router-guards'
import { capabilitiesQueryKey } from '@/modules/user/application/capabilities'
import { Capability } from '@/modules/user/domain/capabilities'
import { ApiError } from '@/shared/http/api-error'
import { queryClient } from '@/shared/query/client'

describe('requireGuest', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('allows the sign-in page when the session check is unavailable', async () => {
    vi.spyOn(queryClient, 'ensureQueryData').mockRejectedValue(
      new TypeError('API unavailable'),
    )

    await expect(requireGuest()).resolves.toBeUndefined()
  })

  it('redirects an authenticated user to a safe destination', async () => {
    vi.spyOn(queryClient, 'ensureQueryData').mockResolvedValue({})

    try {
      await requireGuest('/articles')
      throw new Error('expected requireGuest to redirect')
    } catch (error) {
      expect(isRedirect(error)).toBe(true)
      expect(error).toMatchObject({ options: { to: '/articles' } })
    }
  })
})

describe('requireSession', () => {
  afterEach(() => {
    queryClient.clear()
    vi.restoreAllMocks()
  })

  it('clears cached capabilities when the session is unauthorized', async () => {
    queryClient.setQueryData(capabilitiesQueryKey, ['user.manage'])
    vi.spyOn(queryClient, 'ensureQueryData').mockRejectedValue(
      new ApiError({
        code: 'unauthorized',
        message: 'unauthorized',
        status: 401,
      }),
    )

    await expect(requireSession('/users')).rejects.toSatisfy(isRedirect)
    expect(queryClient.getQueryData(capabilitiesQueryKey)).toBeUndefined()
  })

  it('prefetches capabilities before resolving an authenticated route', async () => {
    const user = { id: 'user-id' }
    vi.spyOn(queryClient, 'ensureQueryData').mockResolvedValue(user)
    const prefetch = vi
      .spyOn(queryClient, 'prefetchQuery')
      .mockResolvedValue(undefined)

    await expect(requireSession('/')).resolves.toBe(user)
    expect(prefetch).toHaveBeenCalledWith(
      expect.objectContaining({ queryKey: capabilitiesQueryKey }),
    )
  })

  it('keeps the shell available when capabilities cannot be prefetched', async () => {
    const user = { id: 'user-id' }
    vi.spyOn(queryClient, 'ensureQueryData').mockResolvedValue(user)
    vi.spyOn(queryClient, 'prefetchQuery').mockRejectedValue(
      new TypeError('capabilities unavailable'),
    )

    await expect(requireSession('/')).resolves.toBe(user)
  })
})

describe('requireCapability', () => {
  afterEach(() => {
    queryClient.clear()
    vi.restoreAllMocks()
  })

  it('allows the route when the capability is present', async () => {
    vi.spyOn(queryClient, 'ensureQueryData').mockResolvedValue([
      Capability.UserManage,
    ])

    await expect(
      requireCapability(Capability.UserManage),
    ).resolves.toBeUndefined()
  })

  it('redirects to home when the capability is missing', async () => {
    vi.spyOn(queryClient, 'ensureQueryData').mockResolvedValue([])

    await expect(requireCapability(Capability.UserManage)).rejects.toSatisfy(
      isRedirect,
    )
  })

  it('leaves authorization to the API when capabilities are unavailable', async () => {
    vi.spyOn(queryClient, 'ensureQueryData').mockRejectedValue(
      new TypeError('capabilities unavailable'),
    )

    await expect(
      requireCapability(Capability.UserManage),
    ).resolves.toBeUndefined()
  })
})

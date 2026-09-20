import { isRedirect } from '@tanstack/react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { requireGuest } from '@/app/router-guards'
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

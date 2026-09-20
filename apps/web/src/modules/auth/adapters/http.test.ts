import { afterEach, describe, expect, it, vi } from 'vitest'
import { authApi } from '@/modules/auth/adapters/http'

function response(status: number, body?: unknown) {
  return new Response(body === undefined ? undefined : JSON.stringify(body), {
    headers: { 'Content-Type': 'application/json' },
    status,
  })
}

describe('authApi.logout', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('refreshes an expired access token before retrying logout', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        response(401, {
          error: { code: 'unauthorized', message: 'access token expired' },
        }),
      )
      .mockResolvedValueOnce(response(200))
      .mockResolvedValueOnce(response(204))
    vi.stubGlobal('fetch', fetchMock)

    await expect(authApi.logout()).resolves.toBeUndefined()

    expect(fetchMock).toHaveBeenCalledTimes(3)
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual([
      '/api/v1/auth/logout',
      '/api/v1/auth/refresh',
      '/api/v1/auth/logout',
    ])
  })
})

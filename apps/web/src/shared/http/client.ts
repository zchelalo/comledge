import { i18n } from '@/i18n'
import { APP_CONFIG } from '@/shared/config/env'
import { ApiError } from '@/shared/http/api-error'
import type { ApiEnvelope } from '@/shared/http/types'

type RequestOptions = {
  path: string
  method?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE'
  body?: unknown
  idempotencyKey?: string
  signal?: AbortSignal
  skipAuthRefresh?: boolean
}

const blockedRefreshPaths = new Set([
  '/api/v1/auth/login',
  '/api/v1/auth/refresh',
])
let refreshPromise: Promise<boolean> | null = null

async function refreshSession() {
  if (refreshPromise) return refreshPromise

  refreshPromise = (async () => {
    try {
      const response = await fetch(
        `${APP_CONFIG.apiBaseUrl}/api/v1/auth/refresh`,
        {
          credentials: 'include',
          headers: {
            Accept: 'application/json',
            'Accept-Language': i18n.resolvedLanguage ?? i18n.language ?? 'es',
          },
          method: 'POST',
        },
      )
      return response.ok
    } catch {
      return false
    } finally {
      refreshPromise = null
    }
  })()

  return refreshPromise
}

async function fetchWithAuth(
  options: RequestOptions,
  attemptedRefresh: boolean,
): Promise<Response> {
  const response = await fetch(`${APP_CONFIG.apiBaseUrl}${options.path}`, {
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
    credentials: 'include',
    headers: {
      Accept: 'application/json',
      'Accept-Language': i18n.resolvedLanguage ?? i18n.language ?? 'es',
      ...(options.body === undefined
        ? {}
        : { 'Content-Type': 'application/json' }),
      ...(options.idempotencyKey
        ? { 'Idempotency-Key': options.idempotencyKey }
        : {}),
    },
    method: options.method ?? 'GET',
    signal: options.signal,
  })

  if (
    response.status === 401 &&
    !attemptedRefresh &&
    !options.skipAuthRefresh &&
    !blockedRefreshPaths.has(options.path)
  ) {
    if (await refreshSession()) return fetchWithAuth(options, true)
  }

  return response
}

export async function apiRequest<TData, TMeta = undefined>(
  options: RequestOptions,
) {
  const response = await fetchWithAuth(options, false)
  let envelope: ApiEnvelope<TData, TMeta> = {}

  try {
    envelope = (await response.json()) as ApiEnvelope<TData, TMeta>
  } catch {
    // A gateway may return a non-JSON error body.
  }

  if (!response.ok || envelope.error) {
    throw new ApiError({
      code: envelope.error?.code ?? 'unknown_error',
      details: envelope.error?.details,
      message: envelope.error?.message ?? 'Unexpected API error',
      requestId: envelope.request_id,
      status: response.status,
    })
  }

  return envelope
}

export async function apiResponse(options: RequestOptions) {
  const response = await fetchWithAuth(options, false)
  if (!response.ok) {
    let envelope: ApiEnvelope<unknown> = {}
    try {
      envelope = (await response.json()) as ApiEnvelope<unknown>
    } catch {
      // Binary endpoints may be proxied by a non-JSON gateway response.
    }
    throw new ApiError({
      code: envelope.error?.code ?? 'unknown_error',
      details: envelope.error?.details,
      message: envelope.error?.message ?? 'Unexpected API error',
      requestId: envelope.request_id,
      status: response.status,
    })
  }
  return response
}

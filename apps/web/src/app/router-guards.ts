import { redirect } from '@tanstack/react-router'
import { capabilitiesQueryOptions } from '@/modules/user/application/capabilities'
import {
  currentUserQueryOptions,
  userQueryKey,
} from '@/modules/user/application/current-user'
import {
  type Capability,
  hasCapability,
} from '@/modules/user/domain/capabilities'
import { ApiError } from '@/shared/http/api-error'
import { queryClient } from '@/shared/query/client'

export async function requireSession(pathname: string) {
  const cached = queryClient.getQueryData(currentUserQueryOptions.queryKey)
  let user = cached
  try {
    user = await queryClient.ensureQueryData(currentUserQueryOptions)
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401) {
      if (cached) return cached
      throw error
    }
    queryClient.removeQueries({ queryKey: userQueryKey })
    throw redirect({ search: { redirect: pathname }, to: '/sign-in' })
  }
  try {
    await queryClient.prefetchQuery(capabilitiesQueryOptions)
  } catch {
    // Capabilities only shape UI affordances; their failure must not block the shell.
  }
  return user
}

export async function requireGuest(redirectTo?: string) {
  try {
    await queryClient.ensureQueryData(currentUserQueryOptions)
  } catch {
    return
  }

  const destination =
    redirectTo?.startsWith('/') && !redirectTo.startsWith('//')
      ? redirectTo
      : '/'
  throw redirect({ to: destination })
}

export async function requireCapability(capability: Capability) {
  let capabilities: readonly string[]
  try {
    capabilities = await queryClient.ensureQueryData(capabilitiesQueryOptions)
  } catch {
    return
  }
  if (!hasCapability(capabilities, capability)) {
    throw redirect({ to: '/' })
  }
}

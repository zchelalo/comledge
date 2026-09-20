import { redirect } from '@tanstack/react-router'
import { currentUserQueryOptions } from '@/modules/user/application/current-user'
import { ApiError } from '@/shared/http/api-error'
import { queryClient } from '@/shared/query/client'

export async function requireSession(pathname: string) {
  const cached = queryClient.getQueryData(currentUserQueryOptions.queryKey)
  try {
    return await queryClient.ensureQueryData(currentUserQueryOptions)
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401) {
      if (cached) return cached
      throw error
    }
    queryClient.removeQueries({ queryKey: currentUserQueryOptions.queryKey })
    throw redirect({ search: { redirect: pathname }, to: '/sign-in' })
  }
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

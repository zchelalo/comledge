import { queryOptions, useQuery } from '@tanstack/react-query'
import { userApi } from '@/modules/user/adapters/http'

export const userQueryKey = ['user'] as const
export const currentUserQueryKey = [...userQueryKey, 'me'] as const
export const currentUserQueryOptions = queryOptions({
  queryFn: ({ signal }) => userApi.me(signal),
  queryKey: currentUserQueryKey,
})

export function useCurrentUserQuery() {
  return useQuery(currentUserQueryOptions)
}

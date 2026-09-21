import { queryOptions, useQuery } from '@tanstack/react-query'
import { userApi } from '@/modules/user/adapters/http'
import { userQueryKey } from '@/modules/user/application/current-user'

export const capabilitiesQueryKey = [...userQueryKey, 'capabilities'] as const
export const capabilitiesQueryOptions = queryOptions({
  queryFn: ({ signal }) => userApi.capabilities(signal),
  queryKey: capabilitiesQueryKey,
})

export function useCapabilitiesQuery() {
  return useQuery(capabilitiesQueryOptions)
}

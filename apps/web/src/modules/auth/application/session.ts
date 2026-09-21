import { useMutation, useQueryClient } from '@tanstack/react-query'
import { authApi } from '@/modules/auth/adapters/http'
import { userQueryKey } from '@/modules/user/application/current-user'

export function useSignInMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: authApi.login,
    onSuccess: () => queryClient.removeQueries({ queryKey: userQueryKey }),
  })
}

export function useSignOutMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: authApi.logout,
    onSuccess: () => queryClient.removeQueries({ queryKey: userQueryKey }),
  })
}

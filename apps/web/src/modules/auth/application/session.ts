import { useMutation, useQueryClient } from '@tanstack/react-query'
import { authApi } from '@/modules/auth/adapters/http'
import { currentUserQueryKey } from '@/modules/user/application/current-user'

export function useSignInMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: authApi.login,
    onSuccess: async () =>
      queryClient.invalidateQueries({ queryKey: currentUserQueryKey }),
  })
}

export function useSignOutMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: authApi.logout,
    onSuccess: () =>
      queryClient.removeQueries({ queryKey: currentUserQueryKey }),
  })
}

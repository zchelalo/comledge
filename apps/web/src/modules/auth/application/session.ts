import { useMutation, useQueryClient } from '@tanstack/react-query'
import { authApi } from '@/modules/auth/adapters/http'

export function useSignInMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: authApi.login,
    onSuccess: () => queryClient.clear(),
  })
}

export function useSignOutMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: authApi.logout,
    onSuccess: () => queryClient.clear(),
  })
}

export function useChangePasswordMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: { currentPassword: string; newPassword: string }) =>
      authApi.changePassword(input),
    // Changing the password revokes the session, so cached data must not
    // outlive it; sign-out clears the cache for the same reason.
    onSuccess: () => queryClient.clear(),
  })
}

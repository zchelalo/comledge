import { ApiError } from '@/shared/http/api-error'
import { apiRequest } from '@/shared/http/client'

export const authApi = {
  async login(input: { email: string; password: string }) {
    const envelope = await apiRequest<{ account_id: string }>({
      body: input,
      method: 'POST',
      path: '/api/v1/auth/login',
      skipAuthRefresh: true,
    })
    return envelope.data?.account_id ?? ''
  },
  async logout() {
    try {
      await apiRequest({
        method: 'POST',
        path: '/api/v1/auth/logout',
      })
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) return
      throw error
    }
  },
  async changePassword(input: {
    currentPassword: string
    newPassword: string
  }) {
    await apiRequest({
      body: {
        current_password: input.currentPassword,
        new_password: input.newPassword,
      },
      method: 'POST',
      path: '/api/v1/auth/change-password',
    })
  },
}

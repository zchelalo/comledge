import { userSchema } from '@/modules/user/domain/types'
import { apiRequest } from '@/shared/http/client'

export const userApi = {
  async me(signal?: AbortSignal) {
    const envelope = await apiRequest<{ user: unknown }>({
      path: '/api/v1/users/me',
      signal,
    })
    return userSchema.parse(envelope.data?.user)
  },
}

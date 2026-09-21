import { capabilitiesSchema } from '@/modules/user/domain/capabilities'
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
  async capabilities(signal?: AbortSignal) {
    const envelope = await apiRequest<{ capabilities: unknown }>({
      path: '/api/v1/users/me/capabilities',
      signal,
    })
    return capabilitiesSchema.parse(envelope.data?.capabilities)
  },
}

import { capabilitiesSchema } from '@/modules/user/domain/capabilities'
import {
  assignedPermissionSchema,
  assignedRoleSchema,
  permissionSchema,
  type RoleInput,
  roleSchema,
  type UserCreateInput,
  type UserProfileInput,
  userSchema,
} from '@/modules/user/domain/types'
import { apiRequest } from '@/shared/http/client'
import type { CursorMeta } from '@/shared/http/types'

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
  async list(
    options: {
      cursor?: string
      limit?: number
      search?: string
      status: 'active' | 'inactive'
    },
    signal?: AbortSignal,
  ) {
    const search = new URLSearchParams({
      limit: String(options.limit ?? 20),
      status: options.status,
    })
    if (options.cursor) search.set('cursor', options.cursor)
    if (options.search) search.set('search', options.search)
    const envelope = await apiRequest<{ users: unknown }, CursorMeta>({
      path: `/api/v1/users?${search.toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      users: userSchema.array().parse(envelope.data?.users),
    }
  },
  async get(id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ user: unknown }>({
      path: `/api/v1/users/${id}`,
      signal,
    })
    return userSchema.parse(envelope.data?.user)
  },
  async create(input: UserCreateInput) {
    const envelope = await apiRequest<{
      generated_password: unknown
      user: unknown
    }>({ body: input, method: 'POST', path: '/api/v1/users' })
    return {
      generatedPassword: String(envelope.data?.generated_password ?? ''),
      user: userSchema.parse(envelope.data?.user),
    }
  },
  async update(id: string, input: UserProfileInput) {
    await apiRequest({
      body: input,
      method: 'PATCH',
      path: `/api/v1/users/${id}`,
    })
  },
  async deactivate(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/users/${id}` })
  },
  async restore(id: string) {
    await apiRequest({ method: 'POST', path: `/api/v1/users/${id}/restore` })
  },
  async rotatePassword(id: string) {
    const envelope = await apiRequest<{ generated_password: unknown }>({
      method: 'POST',
      path: `/api/v1/users/${id}/password`,
    })
    return String(envelope.data?.generated_password ?? '')
  },
  async roles(
    options: { cursor?: string; limit: number; search?: string },
    signal?: AbortSignal,
  ) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    if (options.search) search.set('search', options.search)
    const envelope = await apiRequest<{ roles: unknown }, CursorMeta>({
      path: `/api/v1/roles?${search.toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      roles: roleSchema.array().parse(envelope.data?.roles),
    }
  },
  async getRoleByKey(key: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ role: unknown }>({
      path: `/api/v1/roles/${encodeURIComponent(key)}`,
      signal,
    })
    return roleSchema.parse(envelope.data?.role)
  },
  async createRole(input: RoleInput) {
    const envelope = await apiRequest<{ role: unknown }>({
      body: input,
      method: 'POST',
      path: '/api/v1/roles',
    })
    return roleSchema.parse(envelope.data?.role)
  },
  async updateRole(id: string, input: RoleInput) {
    await apiRequest({
      body: input,
      method: 'PATCH',
      path: `/api/v1/roles/${id}`,
    })
  },
  async deleteRole(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/roles/${id}` })
  },
  async rolePermissions(id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ permissions: unknown }>({
      path: `/api/v1/roles/${id}/permissions`,
      signal,
    })
    return assignedPermissionSchema.array().parse(envelope.data?.permissions)
  },
  async setRolePermission(
    id: string,
    permissionId: string,
    effect: 'allow' | 'deny',
  ) {
    await apiRequest({
      body: { effect },
      method: 'PUT',
      path: `/api/v1/roles/${id}/permissions/${permissionId}`,
    })
  },
  async removeRolePermission(id: string, permissionId: string) {
    await apiRequest({
      method: 'DELETE',
      path: `/api/v1/roles/${id}/permissions/${permissionId}`,
    })
  },
  async setRolePermissions(
    id: string,
    grants: Array<{ permission_id: string; effect: 'allow' | 'deny' }>,
  ) {
    await apiRequest({
      body: { grants },
      method: 'PUT',
      path: `/api/v1/roles/${id}/permissions`,
    })
  },
  async permissions(
    options: { cursor?: string; limit: number; search?: string },
    signal?: AbortSignal,
  ) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    if (options.search) search.set('search', options.search)
    const envelope = await apiRequest<{ permissions: unknown }, CursorMeta>({
      path: `/api/v1/permissions?${search.toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      permissions: permissionSchema.array().parse(envelope.data?.permissions),
    }
  },
  async assignedRoles(id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ roles: unknown }>({
      path: `/api/v1/users/${id}/roles`,
      signal,
    })
    return assignedRoleSchema.array().parse(envelope.data?.roles)
  },
  async assignedPermissions(id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ permissions: unknown }>({
      path: `/api/v1/users/${id}/permissions`,
      signal,
    })
    return assignedPermissionSchema.array().parse(envelope.data?.permissions)
  },
  async assignRole(userId: string, roleId: string) {
    await apiRequest({
      method: 'PUT',
      path: `/api/v1/users/${userId}/roles/${roleId}`,
    })
  },
  async removeRole(userId: string, roleId: string) {
    await apiRequest({
      method: 'DELETE',
      path: `/api/v1/users/${userId}/roles/${roleId}`,
    })
  },
  async setPermission(
    userId: string,
    permissionId: string,
    effect: 'allow' | 'deny',
  ) {
    await apiRequest({
      body: { effect },
      method: 'PUT',
      path: `/api/v1/users/${userId}/permissions/${permissionId}`,
    })
  },
  async removePermission(userId: string, permissionId: string) {
    await apiRequest({
      method: 'DELETE',
      path: `/api/v1/users/${userId}/permissions/${permissionId}`,
    })
  },
}

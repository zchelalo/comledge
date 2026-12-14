import {
  assignedPermissionWireSchema,
  assignedRoleWireSchema,
  permissionWireSchema,
  roleWireSchema,
  toAssignedPermission,
  toAssignedRole,
  toGrantsWire,
  toPermission,
  toProfileWire,
  toRole,
  toUser,
  userWireSchema,
} from '@/modules/user/adapters/http/wire'
import { capabilitiesSchema } from '@/modules/user/domain/capabilities'
import type {
  PermissionEffect,
  RoleInput,
  UserCreateInput,
  UserProfileInput,
} from '@/modules/user/domain/types'
import { apiRequest } from '@/shared/http/client'
import { type CursorMetaWire, toCursorMeta } from '@/shared/http/types'

export const userApi = {
  async me(signal?: AbortSignal) {
    const envelope = await apiRequest<{ user: unknown }>({
      path: '/api/v1/users/me',
      signal,
    })
    return toUser(userWireSchema.parse(envelope.data?.user))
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
    const envelope = await apiRequest<{ users: unknown }, CursorMetaWire>({
      path: `/api/v1/users?${search.toString()}`,
      signal,
    })
    return {
      meta: toCursorMeta(envelope.meta),
      users: userWireSchema.array().parse(envelope.data?.users).map(toUser),
    }
  },
  async get(id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ user: unknown }>({
      path: `/api/v1/users/${id}`,
      signal,
    })
    return toUser(userWireSchema.parse(envelope.data?.user))
  },
  async create(input: UserCreateInput) {
    const envelope = await apiRequest<{
      generated_password: unknown
      user: unknown
    }>({
      body: {
        ...toProfileWire(input),
        grants: toGrantsWire(input.grants),
        role_ids: input.roleIds,
      },
      method: 'POST',
      path: '/api/v1/users',
    })
    return {
      generatedPassword: String(envelope.data?.generated_password ?? ''),
      user: toUser(userWireSchema.parse(envelope.data?.user)),
    }
  },
  async update(id: string, input: UserProfileInput) {
    await apiRequest({
      body: toProfileWire(input),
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
    const envelope = await apiRequest<{ roles: unknown }, CursorMetaWire>({
      path: `/api/v1/roles?${search.toString()}`,
      signal,
    })
    return {
      meta: toCursorMeta(envelope.meta),
      roles: roleWireSchema.array().parse(envelope.data?.roles).map(toRole),
    }
  },
  async getRoleByKey(key: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ role: unknown }>({
      path: `/api/v1/roles/${encodeURIComponent(key)}`,
      signal,
    })
    return toRole(roleWireSchema.parse(envelope.data?.role))
  },
  async createRole(input: RoleInput) {
    const envelope = await apiRequest<{ role: unknown }>({
      body: input,
      method: 'POST',
      path: '/api/v1/roles',
    })
    return toRole(roleWireSchema.parse(envelope.data?.role))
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
    return assignedPermissionWireSchema
      .array()
      .parse(envelope.data?.permissions)
      .map(toAssignedPermission)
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
    grants: Array<{ effect: PermissionEffect; permissionId: string }>,
  ) {
    await apiRequest({
      body: { grants: toGrantsWire(grants) },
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
    const envelope = await apiRequest<{ permissions: unknown }, CursorMetaWire>(
      {
        path: `/api/v1/permissions?${search.toString()}`,
        signal,
      },
    )
    return {
      meta: toCursorMeta(envelope.meta),
      permissions: permissionWireSchema
        .array()
        .parse(envelope.data?.permissions)
        .map(toPermission),
    }
  },
  async assignedRoles(id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ roles: unknown }>({
      path: `/api/v1/users/${id}/roles`,
      signal,
    })
    return assignedRoleWireSchema
      .array()
      .parse(envelope.data?.roles)
      .map(toAssignedRole)
  },
  async assignedPermissions(id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ permissions: unknown }>({
      path: `/api/v1/users/${id}/permissions`,
      signal,
    })
    return assignedPermissionWireSchema
      .array()
      .parse(envelope.data?.permissions)
      .map(toAssignedPermission)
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

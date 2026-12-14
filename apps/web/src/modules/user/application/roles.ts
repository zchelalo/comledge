import {
  keepPreviousData,
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { userApi } from '@/modules/user/adapters/http'
import { capabilitiesQueryKey } from '@/modules/user/application/capabilities'
import { userQueryKey } from '@/modules/user/application/current-user'
import type { PermissionEffect, RoleInput } from '@/modules/user/domain/types'

export const rolesAdminQueryKey = [...userQueryKey, 'roles-admin'] as const

export type CatalogOptions = {
  cursor?: string
  limit: number
  search?: string
}

export function roleCatalogQueryOptions(options: CatalogOptions) {
  return queryOptions({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) => userApi.roles(options, signal),
    queryKey: [...userQueryKey, 'role-catalog', options] as const,
  })
}

export function permissionCatalogQueryOptions(options: CatalogOptions) {
  return queryOptions({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) => userApi.permissions(options, signal),
    queryKey: [...userQueryKey, 'permission-catalog', options] as const,
  })
}

export function useRoleCatalogQuery(options: CatalogOptions) {
  return useQuery(roleCatalogQueryOptions(options))
}

export function usePermissionCatalogQuery(options: CatalogOptions) {
  return useQuery(permissionCatalogQueryOptions(options))
}

export function roleAdminQueryOptions(options: CatalogOptions) {
  return queryOptions({
    queryFn: ({ signal }) => userApi.roles(options, signal),
    queryKey: [...rolesAdminQueryKey, options] as const,
  })
}

export function useRoleAdminQuery(options: CatalogOptions) {
  return useQuery(roleAdminQueryOptions(options))
}

export function roleDetailQueryOptions(key: string) {
  return queryOptions({
    enabled: Boolean(key),
    queryFn: ({ signal }) => userApi.getRoleByKey(key, signal),
    queryKey: [...userQueryKey, 'role-detail', key] as const,
  })
}

export function useRoleDetailQuery(key: string) {
  return useQuery(roleDetailQueryOptions(key))
}

export function useRolePermissionsQuery(id: string) {
  return useQuery({
    enabled: Boolean(id),
    queryFn: ({ signal }) => userApi.rolePermissions(id, signal),
    queryKey: [...userQueryKey, 'role-permissions', id] as const,
  })
}

function useInvalidateRoles() {
  const queryClient = useQueryClient()
  return async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: rolesAdminQueryKey }),
      queryClient.invalidateQueries({
        queryKey: [...userQueryKey, 'role-catalog'],
      }),
      queryClient.invalidateQueries({ queryKey: [...userQueryKey, 'roles'] }),
      queryClient.invalidateQueries({
        queryKey: [...userQueryKey, 'role-detail'],
      }),
      // Removing or changing a role can change the signed-in actor's own
      // effective capabilities.
      queryClient.invalidateQueries({ queryKey: capabilitiesQueryKey }),
    ])
  }
}

export function useCreateRoleMutation() {
  const invalidate = useInvalidateRoles()
  return useMutation({
    mutationFn: (input: RoleInput) => userApi.createRole(input),
    onSuccess: async () => invalidate(),
  })
}

export function useUpdateRoleMutation(id: string) {
  const invalidate = useInvalidateRoles()
  return useMutation({
    mutationFn: (input: RoleInput) => userApi.updateRole(id, input),
    onSuccess: async () => invalidate(),
  })
}

export function useDeleteRoleMutation() {
  const invalidate = useInvalidateRoles()
  return useMutation({
    mutationFn: (id: string) => userApi.deleteRole(id),
    onSuccess: async () => invalidate(),
  })
}

// Role permission writes are batched by the caller; this keeps the transport in
// the application layer.
export async function setRolePermissions(
  roleId: string,
  grants: Array<{ permissionId: string; effect: PermissionEffect }>,
) {
  for (let index = 0; index < grants.length; index += 32) {
    await userApi.setRolePermissions(roleId, grants.slice(index, index + 32))
  }
}

export function useRolePermissionMutation(id: string) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      effect,
      permissionId,
    }: {
      effect: PermissionEffect | 'unset'
      permissionId: string
    }) =>
      effect === 'unset'
        ? userApi.removeRolePermission(id, permissionId)
        : userApi.setRolePermission(id, permissionId, effect),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: [...userQueryKey, 'role-permissions', id],
        }),
        // A role definition change can grant or remove the actor's own
        // capabilities, so the session capabilities must be refreshed too.
        queryClient.invalidateQueries({ queryKey: capabilitiesQueryKey }),
      ])
    },
  })
}

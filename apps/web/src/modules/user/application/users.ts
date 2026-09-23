import {
  keepPreviousData,
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { userApi } from '@/modules/user/adapters/http'
import { userQueryKey } from '@/modules/user/application/current-user'
import type {
  PermissionEffect,
  RoleInput,
  UserCreateInput,
  UserProfileInput,
} from '@/modules/user/domain/types'

export type UserListOptions = {
  cursor?: string
  limit?: number
  search?: string
  status: 'active' | 'inactive'
}

export const usersQueryKey = [...userQueryKey, 'list'] as const
export const rolesAdminQueryKey = [...userQueryKey, 'roles-admin'] as const

export function usersQueryOptions(options: UserListOptions) {
  return queryOptions({
    queryFn: ({ signal }) => userApi.list(options, signal),
    queryKey: [...usersQueryKey, options] as const,
  })
}

export function useUsersQuery(options: UserListOptions) {
  return useQuery(usersQueryOptions(options))
}

export function userDetailQueryOptions(id: string) {
  return queryOptions({
    enabled: Boolean(id),
    queryFn: ({ signal }) => userApi.get(id, signal),
    queryKey: [...userQueryKey, 'detail', id] as const,
  })
}

export function useUserDetailQuery(id: string) {
  return useQuery(userDetailQueryOptions(id))
}

function useInvalidateUsers() {
  const queryClient = useQueryClient()
  return async (id?: string) => {
    await queryClient.invalidateQueries({ queryKey: usersQueryKey })
    if (id) {
      await queryClient.invalidateQueries({
        queryKey: [...userQueryKey, 'detail', id],
      })
    }
  }
}

export function useCreateUserMutation() {
  const invalidate = useInvalidateUsers()
  return useMutation({
    mutationFn: (input: UserCreateInput) => userApi.create(input),
    onSuccess: async ({ user }) => invalidate(user.id),
  })
}

export function useUpdateUserMutation(id: string) {
  const invalidate = useInvalidateUsers()
  return useMutation({
    mutationFn: (input: UserProfileInput) => userApi.update(id, input),
    onSuccess: async () => invalidate(id),
  })
}

export function useDeactivateUserMutation() {
  const invalidate = useInvalidateUsers()
  return useMutation({
    mutationFn: (id: string) => userApi.deactivate(id),
    onSuccess: async (_, id) => invalidate(id),
  })
}

export function useRestoreUserMutation() {
  const invalidate = useInvalidateUsers()
  return useMutation({
    mutationFn: (id: string) => userApi.restore(id),
    onSuccess: async (_, id) => invalidate(id),
  })
}

export function useRotatePasswordMutation(id: string) {
  return useMutation({ mutationFn: () => userApi.rotatePassword(id) })
}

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

export function roleDetailQueryOptions(id: string) {
  return queryOptions({
    enabled: Boolean(id),
    queryFn: ({ signal }) => userApi.getRole(id, signal),
    queryKey: [...userQueryKey, 'role-detail', id] as const,
  })
}

export function useRoleDetailQuery(id: string) {
  return useQuery(roleDetailQueryOptions(id))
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
  return async (id?: string) => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: rolesAdminQueryKey }),
      queryClient.invalidateQueries({
        queryKey: [...userQueryKey, 'role-catalog'],
      }),
      queryClient.invalidateQueries({ queryKey: [...userQueryKey, 'roles'] }),
      id
        ? queryClient.invalidateQueries({
            queryKey: [...userQueryKey, 'role-detail', id],
          })
        : Promise.resolve(),
    ])
  }
}

export function useCreateRoleMutation() {
  const invalidate = useInvalidateRoles()
  return useMutation({
    mutationFn: (input: RoleInput) => userApi.createRole(input),
    onSuccess: async (role) => invalidate(role.id),
  })
}

export function useUpdateRoleMutation(id: string) {
  const invalidate = useInvalidateRoles()
  return useMutation({
    mutationFn: (input: RoleInput) => userApi.updateRole(id, input),
    onSuccess: async () => invalidate(id),
  })
}

export function useDeleteRoleMutation() {
  const invalidate = useInvalidateRoles()
  return useMutation({
    mutationFn: (id: string) => userApi.deleteRole(id),
    onSuccess: async (_, id) => invalidate(id),
  })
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
    onSuccess: async () =>
      queryClient.invalidateQueries({
        queryKey: [...userQueryKey, 'role-permissions', id],
      }),
  })
}

export function useAssignedRolesQuery(id: string) {
  return useQuery({
    enabled: Boolean(id),
    queryFn: ({ signal }) => userApi.assignedRoles(id, signal),
    queryKey: [...userQueryKey, 'roles', id] as const,
  })
}

export function useAssignedPermissionsQuery(id: string) {
  return useQuery({
    enabled: Boolean(id),
    queryFn: ({ signal }) => userApi.assignedPermissions(id, signal),
    queryKey: [...userQueryKey, 'permissions', id] as const,
  })
}

export function useRoleAssignmentMutation(userId: string) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      assigned,
      roleId,
    }: {
      assigned: boolean
      roleId: string
    }) =>
      assigned
        ? userApi.assignRole(userId, roleId)
        : userApi.removeRole(userId, roleId),
    onSuccess: async () =>
      queryClient.invalidateQueries({
        queryKey: [...userQueryKey, 'roles', userId],
      }),
  })
}

export function usePermissionAssignmentMutation(userId: string) {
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
        ? userApi.removePermission(userId, permissionId)
        : userApi.setPermission(userId, permissionId, effect),
    onSuccess: async () =>
      queryClient.invalidateQueries({
        queryKey: [...userQueryKey, 'permissions', userId],
      }),
  })
}

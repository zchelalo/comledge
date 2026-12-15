import {
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { articleACLUsersQueryKey } from '@/modules/article/application/catalogs'
import { userApi } from '@/modules/user/adapters/http'
import { capabilitiesQueryKey } from '@/modules/user/application/capabilities'
import {
  currentUserQueryKey,
  userQueryKey,
} from '@/modules/user/application/current-user'
import type {
  PermissionEffect,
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
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: usersQueryKey }),
      // A user administration change can alter the actor's own capabilities and
      // profile when the target is the signed-in account.
      queryClient.invalidateQueries({ queryKey: currentUserQueryKey }),
      queryClient.invalidateQueries({ queryKey: capabilitiesQueryKey }),
      // Contextual ACL principal pickers include user labels and active state.
      queryClient.invalidateQueries({ queryKey: articleACLUsersQueryKey }),
    ])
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
      Promise.all([
        queryClient.invalidateQueries({
          queryKey: [...userQueryKey, 'roles', userId],
        }),
        queryClient.invalidateQueries({ queryKey: capabilitiesQueryKey }),
      ]),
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
      Promise.all([
        queryClient.invalidateQueries({
          queryKey: [...userQueryKey, 'permissions', userId],
        }),
        queryClient.invalidateQueries({ queryKey: capabilitiesQueryKey }),
      ]),
  })
}

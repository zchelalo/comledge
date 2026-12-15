import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Namespace } from '@/i18n/namespace'
import {
  useAssignedPermissionsQuery,
  useAssignedRolesQuery,
  usePermissionAssignmentMutation,
  useRoleAssignmentMutation,
} from '@/modules/user/application/users'
import type { PermissionEffect } from '@/modules/user/domain/types'
import { userErrorMessageKey } from '@/modules/user/presentation/utils/user-errors'
import { toast } from '@/shared/utils/toast'

export function useUserAccess(userId: string) {
  const { t } = useTranslation(Namespace.User)
  const assignedRoles = useAssignedRolesQuery(userId)
  const assignedPermissions = useAssignedPermissionsQuery(userId)
  const roleAssignment = useRoleAssignmentMutation(userId)
  const permissionAssignment = usePermissionAssignmentMutation(userId)
  const [roleIds, setRoleIds] = useState<Set<string>>(new Set())
  const mutationInFlight = useRef(false)
  const [permissionEffects, setPermissionEffects] = useState<
    Record<string, PermissionEffect | undefined>
  >({})

  // Never hydrate from an undefined read: an empty selection would look like
  // "no access" and the editor would write over the real assignment.
  useEffect(() => {
    if (!assignedRoles.data) return
    setRoleIds(new Set(assignedRoles.data.map((role) => role.roleId)))
  }, [assignedRoles.data])

  useEffect(() => {
    if (!assignedPermissions.data) return
    setPermissionEffects(
      Object.fromEntries(
        assignedPermissions.data.map((permission) => [
          permission.permissionId,
          permission.effect,
        ]),
      ),
    )
  }, [assignedPermissions.data])

  const accessLoading = assignedRoles.isLoading || assignedPermissions.isLoading
  const accessError = assignedRoles.isError || assignedPermissions.isError
  const accessReady = !accessLoading && !accessError

  const changeRole = async (roleId: string, assigned: boolean) => {
    if (!accessReady || mutationInFlight.current) return
    mutationInFlight.current = true
    setRoleIds((current) => {
      const next = new Set(current)
      if (assigned) next.add(roleId)
      else next.delete(roleId)
      return next
    })
    try {
      await roleAssignment.mutateAsync({ assigned, roleId })
      toast.success(t('feedback.accessUpdated'))
    } catch (error) {
      // Restore the last confirmed selection; the refetch then reconciles
      // with the server if the write actually reached it.
      setRoleIds((current) => {
        const next = new Set(current)
        if (assigned) next.delete(roleId)
        else next.add(roleId)
        return next
      })
      toast.error(t(userErrorMessageKey(error)))
      await assignedRoles.refetch()
    } finally {
      mutationInFlight.current = false
    }
  }

  const changePermission = async (
    permissionId: string,
    effect: PermissionEffect | 'unset',
  ) => {
    if (!accessReady || mutationInFlight.current) return
    mutationInFlight.current = true
    const previous = permissionEffects[permissionId]
    setPermissionEffects((current) => ({
      ...current,
      [permissionId]: effect === 'unset' ? undefined : effect,
    }))
    try {
      await permissionAssignment.mutateAsync({ effect, permissionId })
      toast.success(t('feedback.accessUpdated'))
    } catch (error) {
      setPermissionEffects((current) => ({
        ...current,
        [permissionId]: previous,
      }))
      toast.error(t(userErrorMessageKey(error)))
      await assignedPermissions.refetch()
    } finally {
      mutationInFlight.current = false
    }
  }

  return {
    accessError,
    accessLoading,
    accessReady,
    assignedPermissions,
    assignedRoles,
    changePermission,
    changeRole,
    permissionAssignment,
    permissionEffects,
    roleAssignment,
    roleIds,
  }
}

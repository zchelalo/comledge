import { useNavigate, useParams } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import { useCapabilitiesQuery } from '@/modules/user/application/capabilities'
import { useCurrentUserQuery } from '@/modules/user/application/current-user'
import {
  useAssignedPermissionsQuery,
  useAssignedRolesQuery,
  useDeactivateUserMutation,
  usePermissionAssignmentMutation,
  useRestoreUserMutation,
  useRoleAssignmentMutation,
  useRotatePasswordMutation,
  useUpdateUserMutation,
  useUserDetailQuery,
} from '@/modules/user/application/users'
import type {
  PermissionEffect,
  UserProfileInput,
} from '@/modules/user/domain/types'
import { AccessEditor } from '@/modules/user/presentation/components/access-editor'
import { GeneratedPasswordDialog } from '@/modules/user/presentation/components/generated-password-dialog'
import { UserProfileForm } from '@/modules/user/presentation/components/user-profile-form'
import styles from '@/modules/user/presentation/pages/user-edit-page/user-edit-page.module.css'
import { UserSecuritySection } from '@/modules/user/presentation/pages/user-edit-page/user-security-section'
import { userErrorMessageKey } from '@/modules/user/presentation/utils/user-errors'
import { toast } from '@/shared/utils/toast'

type ConfirmAction = 'deactivate' | 'restore' | 'rotate'

export function UserEditPage() {
  const { t } = useTranslation(Namespace.User)
  const navigate = useNavigate()
  const params = useParams({ strict: false }) as { userId?: string }
  const userId = params.userId ?? ''
  const user = useUserDetailQuery(userId)
  const currentUser = useCurrentUserQuery()
  const capabilities = useCapabilitiesQuery()
  const assignedRoles = useAssignedRolesQuery(userId)
  const assignedPermissions = useAssignedPermissionsQuery(userId)
  const update = useUpdateUserMutation(userId)
  const roleAssignment = useRoleAssignmentMutation(userId)
  const permissionAssignment = usePermissionAssignmentMutation(userId)
  const deactivate = useDeactivateUserMutation()
  const restore = useRestoreUserMutation()
  const rotate = useRotatePasswordMutation(userId)
  const [roleIds, setRoleIds] = useState<Set<string>>(new Set())
  const [permissionEffects, setPermissionEffects] = useState<
    Record<string, PermissionEffect | undefined>
  >({})
  const [confirmAction, setConfirmAction] = useState<ConfirmAction>()
  const [confirmationEmail, setConfirmationEmail] = useState('')
  const [generatedPassword, setGeneratedPassword] = useState<string>()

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

  const profile = useMemo<UserProfileInput | undefined>(() => {
    if (!user.data) return undefined
    return {
      email: user.data.email,
      firstLastName: user.data.firstLastName,
      firstName: user.data.firstName,
      secondLastName: user.data.secondLastName,
      secondName: user.data.secondName,
    }
  }, [user.data])

  const updateProfile = async (values: UserProfileInput) => {
    try {
      await update.mutateAsync(values)
      toast.success(t('feedback.updated'))
    } catch (error) {
      toast.error(t(userErrorMessageKey(error)))
    }
  }

  const changeRole = async (roleId: string, assigned: boolean) => {
    if (!accessReady) return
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
    }
  }

  const changePermission = async (
    permissionId: string,
    effect: PermissionEffect | 'unset',
  ) => {
    if (!accessReady) return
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
    }
  }

  const runConfirmedAction = async () => {
    if (!confirmAction) return
    try {
      if (confirmAction === 'rotate') {
        const password = await rotate.mutateAsync()
        setConfirmAction(undefined)
        setConfirmationEmail('')
        setGeneratedPassword(password)
        return
      }
      if (confirmAction === 'deactivate') {
        await deactivate.mutateAsync(userId)
        toast.success(t('feedback.deactivated'))
      } else {
        await restore.mutateAsync(userId)
        toast.success(t('feedback.restored'))
      }
      setConfirmAction(undefined)
      await user.refetch()
    } catch (error) {
      toast.error(t(userErrorMessageKey(error)))
    }
  }

  if (user.isError) {
    return (
      <main className={styles.root}>
        <Text role='alert'>{t('feedback.loadFailed')}</Text>
        <Button
          onClick={() =>
            void navigate({
              search: {
                cursor: undefined,
                limit: 20,
                q: undefined,
                status: 'active',
              },
              to: '/users',
            })
          }
        >
          {t('actions.backToUsers')}
        </Button>
      </main>
    )
  }

  if (user.isLoading || !profile || !user.data) {
    return (
      <main className={styles.root}>
        <Text>{t('access.loading')}</Text>
      </main>
    )
  }

  const detail = user.data
  const inactive = Boolean(detail.deletedAt)
  const ownUser = currentUser.data?.id === userId
  const actionPending =
    deactivate.isPending || restore.isPending || rotate.isPending

  return (
    <main className={styles.root}>
      <button
        type='button'
        className={styles.back}
        onClick={() =>
          void navigate({
            search: {
              cursor: undefined,
              limit: 20,
              q: undefined,
              status: 'active',
            },
            to: '/users',
          })
        }
      >
        <ArrowLeft /> {t('actions.backToUsers')}
      </button>
      <PageHeader
        title={detail.displayName || detail.email}
        description={t('edit.description', { email: detail.email })}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <div className={styles.sectionHeading}>
            <Title variant='h2' typographySize='extraLarge'>
              {t('form.profileTitle')}
            </Title>
            <Text>{t('form.profileDescription')}</Text>
          </div>
          <UserProfileForm
            defaultValues={profile}
            formId='edit-user'
            onSubmit={updateProfile}
            pending={update.isPending}
            submitLabel={t('actions.save')}
          />
        </section>
        <section className={styles.section}>
          {accessLoading ? (
            <Text role='status'>{t('access.loading')}</Text>
          ) : accessError ? (
            <div role='alert'>
              <Text>{t('access.loadFailed')}</Text>
              <Button
                appearance='outlined'
                onClick={() => {
                  void assignedRoles.refetch()
                  void assignedPermissions.refetch()
                }}
              >
                {t('actions.retry')}
              </Button>
            </div>
          ) : (
            <AccessEditor
              capabilities={capabilities.data}
              disabled={
                !accessReady ||
                roleAssignment.isPending ||
                permissionAssignment.isPending
              }
              roleIds={roleIds}
              permissionEffects={permissionEffects}
              onRoleChange={(roleId, assigned) =>
                void changeRole(roleId, assigned)
              }
              onPermissionChange={(permissionId, effect) =>
                void changePermission(permissionId, effect)
              }
            />
          )}
        </section>
        <UserSecuritySection
          actionPending={actionPending}
          confirmAction={confirmAction}
          confirmationEmail={confirmationEmail}
          email={detail.email}
          inactive={inactive}
          name={detail.displayName}
          ownUser={ownUser}
          onCancel={() => {
            setConfirmAction(undefined)
            setConfirmationEmail('')
          }}
          onConfirm={runConfirmedAction}
          onConfirmationEmailChange={setConfirmationEmail}
          onRequestAction={setConfirmAction}
        />
      </div>
      <GeneratedPasswordDialog
        password={generatedPassword}
        onClose={() => setGeneratedPassword(undefined)}
      />
    </main>
  )
}

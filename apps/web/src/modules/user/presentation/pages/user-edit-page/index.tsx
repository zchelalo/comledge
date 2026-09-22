import { useNavigate, useParams } from '@tanstack/react-router'
import { ArrowLeft, KeyRound, Power, PowerOff } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Dialog } from '@/components/molecules/dialog'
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

  useEffect(() => {
    setRoleIds(new Set(assignedRoles.data?.map((role) => role.role_id) ?? []))
  }, [assignedRoles.data])

  useEffect(() => {
    setPermissionEffects(
      Object.fromEntries(
        assignedPermissions.data?.map((permission) => [
          permission.permission_id,
          permission.effect,
        ]) ?? [],
      ),
    )
  }, [assignedPermissions.data])

  const profile = useMemo<UserProfileInput | undefined>(() => {
    if (!user.data) return undefined
    return {
      email: user.data.email,
      first_last_name: user.data.first_last_name,
      first_name: user.data.first_name,
      second_last_name: user.data.second_last_name,
      second_name: user.data.second_name,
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
      await assignedRoles.refetch()
      toast.error(t(userErrorMessageKey(error)))
    }
  }

  const changePermission = async (
    permissionId: string,
    effect: PermissionEffect | 'unset',
  ) => {
    setPermissionEffects((current) => ({
      ...current,
      [permissionId]: effect === 'unset' ? undefined : effect,
    }))
    try {
      await permissionAssignment.mutateAsync({ effect, permissionId })
      toast.success(t('feedback.accessUpdated'))
    } catch (error) {
      await assignedPermissions.refetch()
      toast.error(t(userErrorMessageKey(error)))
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
  const inactive = Boolean(detail.deleted_at)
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
        title={detail.display_name || detail.email}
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
          <AccessEditor
            capabilities={capabilities.data}
            disabled={
              roleAssignment.isPending || permissionAssignment.isPending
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
        </section>
        <section className={styles.dangerZone}>
          <div className={styles.sectionHeading}>
            <Title variant='h2' typographySize='large'>
              {t('security.title')}
            </Title>
            <Text>{t('security.description')}</Text>
          </div>
          <div className={styles.securityActions}>
            {!ownUser ? (
              <Button
                appearance='outlined'
                onClick={() => setConfirmAction('rotate')}
              >
                <KeyRound /> {t('actions.rotatePassword')}
              </Button>
            ) : null}
            {!ownUser ? (
              <Button
                variant={inactive ? 'success' : 'danger'}
                appearance='outlined'
                onClick={() =>
                  setConfirmAction(inactive ? 'restore' : 'deactivate')
                }
              >
                {inactive ? <Power /> : <PowerOff />}
                {t(inactive ? 'actions.restore' : 'actions.deactivate')}
              </Button>
            ) : null}
          </div>
        </section>
      </div>
      <Dialog
        open={Boolean(confirmAction)}
        onClose={() => {
          setConfirmAction(undefined)
          setConfirmationEmail('')
        }}
        title={t(`confirm.${confirmAction ?? 'deactivate'}.title`)}
        description={t(`confirm.${confirmAction ?? 'deactivate'}.description`, {
          name: detail.display_name || detail.email,
        })}
      >
        {confirmAction === 'rotate' ? (
          <div className={styles.confirmEmail}>
            <Text>{t('confirm.rotate.emailPrompt')}</Text>
            <InputText
              value={confirmationEmail}
              onChange={(event) => setConfirmationEmail(event.target.value)}
              placeholder={detail.email}
              aria-label={t('confirm.rotate.emailLabel')}
            />
          </div>
        ) : null}
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            onClick={() => setConfirmAction(undefined)}
          >
            {t('actions.cancel')}
          </Button>
          <Button
            variant={confirmAction === 'deactivate' ? 'danger' : 'default'}
            disabled={
              actionPending ||
              (confirmAction === 'rotate' && confirmationEmail !== detail.email)
            }
            onClick={() => void runConfirmedAction()}
          >
            {t(
              confirmAction === 'rotate'
                ? 'actions.rotatePassword'
                : `actions.${confirmAction ?? 'deactivate'}`,
            )}
          </Button>
        </div>
      </Dialog>
      <GeneratedPasswordDialog
        password={generatedPassword}
        onClose={() => setGeneratedPassword(undefined)}
      />
    </main>
  )
}

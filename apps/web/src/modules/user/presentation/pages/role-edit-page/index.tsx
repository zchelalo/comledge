import { useNavigate, useParams } from '@tanstack/react-router'
import { ArrowLeft, Trash2 } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Dialog } from '@/components/molecules/dialog'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import {
  useDeleteRoleMutation,
  useRoleDetailQuery,
  useRolePermissionMutation,
  useRolePermissionsQuery,
  useUpdateRoleMutation,
} from '@/modules/user/application/roles'
import type { PermissionEffect, RoleInput } from '@/modules/user/domain/types'
import { RoleForm } from '@/modules/user/presentation/components/role-form'
import { RolePermissionEditor } from '@/modules/user/presentation/components/role-permission-editor'
import { roleErrorMessageKey } from '@/modules/user/presentation/utils/role-errors'
import { toast } from '@/shared/utils/toast'
import styles from './role-edit-page.module.css'

export function RoleEditPage() {
  const { t } = useTranslation(Namespace.User)
  const navigate = useNavigate()
  const { roleKey = '' } = useParams({ strict: false }) as { roleKey?: string }
  const role = useRoleDetailQuery(roleKey)
  const roleID = role.data?.id ?? ''
  const permissions = useRolePermissionsQuery(roleID)
  const update = useUpdateRoleMutation(roleID)
  const remove = useDeleteRoleMutation()
  const assign = useRolePermissionMutation(roleID)
  const [effects, setEffects] = useState<
    Record<string, PermissionEffect | undefined>
  >({})
  const [confirm, setConfirm] = useState(false)
  const [confirmationName, setConfirmationName] = useState('')
  const mutationInFlight = useRef(false)

  // Never hydrate from an undefined read: an empty map would look like "no
  // permissions" and the editor would write over the real grant set.
  useEffect(() => {
    if (!permissions.data) return
    setEffects(
      Object.fromEntries(
        permissions.data.map((item) => [item.permissionId, item.effect]),
      ),
    )
  }, [permissions.data])

  const permissionsReady = !permissions.isLoading && !permissions.isError

  const values = useMemo<RoleInput | undefined>(
    () =>
      role.data
        ? {
            key: role.data.key,
            name: role.data.name,
            description: role.data.description,
          }
        : undefined,
    [role.data],
  )
  const back = () =>
    void navigate({
      to: '/roles',
      search: { cursor: undefined, limit: 20, q: undefined },
    })
  const changePermission = async (
    permissionId: string,
    effect: PermissionEffect | 'unset',
  ) => {
    if (!permissionsReady || mutationInFlight.current) return
    mutationInFlight.current = true
    const previous = effects[permissionId]
    setEffects((current) => ({
      ...current,
      [permissionId]: effect === 'unset' ? undefined : effect,
    }))
    try {
      await assign.mutateAsync({ effect, permissionId })
      toast.success(t('roles.feedback.accessUpdated'))
    } catch (error) {
      // Restore the last confirmed effect; the refetch reconciles with the
      // server if the write actually reached it.
      setEffects((current) => ({
        ...current,
        [permissionId]: previous,
      }))
      toast.error(t(roleErrorMessageKey(error)))
      await permissions.refetch()
    } finally {
      mutationInFlight.current = false
    }
  }
  const save = async (input: RoleInput) => {
    if (mutationInFlight.current) return
    mutationInFlight.current = true
    try {
      await update.mutateAsync(input)
      toast.success(t('roles.feedback.updated'))
      if (input.key !== roleKey) {
        void navigate({
          params: { roleKey: input.key },
          replace: true,
          to: '/roles/$roleKey',
        })
      }
    } catch (error) {
      toast.error(t(roleErrorMessageKey(error)))
    } finally {
      mutationInFlight.current = false
    }
  }
  const deleteRole = async () => {
    if (mutationInFlight.current) return
    mutationInFlight.current = true
    try {
      await remove.mutateAsync(roleID)
      toast.success(t('roles.feedback.deleted'))
      back()
    } catch (error) {
      toast.error(t(roleErrorMessageKey(error)))
    } finally {
      mutationInFlight.current = false
    }
  }

  if (role.isError) {
    return (
      <main className={styles.root}>
        <Text role='alert'>{t('roles.feedback.loadFailed')}</Text>
        <Button onClick={back}>{t('roles.actions.back')}</Button>
      </main>
    )
  }
  if (role.isLoading || !role.data || !values) {
    return (
      <main className={styles.root}>
        <Text>{t('roles.permissions.loading')}</Text>
      </main>
    )
  }

  return (
    <main className={styles.root}>
      <button
        type='button'
        className={styles.back}
        disabled={update.isPending || remove.isPending || assign.isPending}
        onClick={back}
      >
        <ArrowLeft /> {t('roles.actions.back')}
      </button>
      <PageHeader
        title={role.data.name}
        description={t('roles.edit.description', { key: role.data.key })}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <div className={styles.heading}>
            <Title variant='h2' typographySize='extraLarge'>
              {t('roles.form.title')}
            </Title>
            <Text>{t('roles.form.descriptionHelp')}</Text>
          </div>
          <RoleForm
            defaultValues={values}
            formId='edit-role'
            onSubmit={save}
            pending={update.isPending}
            submitLabel={t('roles.actions.save')}
          />
        </section>
        <section className={styles.section}>
          {permissions.isLoading ? (
            <Text role='status'>{t('roles.permissions.loading')}</Text>
          ) : permissions.isError ? (
            <div role='alert'>
              <Text>{t('roles.permissions.loadFailed')}</Text>
              <Button
                appearance='outlined'
                onClick={() => void permissions.refetch()}
              >
                {t('roles.actions.retry')}
              </Button>
            </div>
          ) : (
            <RolePermissionEditor
              disabled={assign.isPending}
              effects={effects}
              onChange={(id, effect) => void changePermission(id, effect)}
            />
          )}
        </section>
        <section className={styles.danger}>
          <div className={styles.dangerContent}>
            <div className={styles.heading}>
              <Title variant='h2' typographySize='large'>
                {t('roles.security.title')}
              </Title>
              <Text>{t('roles.security.description')}</Text>
            </div>
            <div className={styles.securityActions}>
              <Button
                appearance='outlined'
                variant='danger'
                onClick={() => setConfirm(true)}
              >
                <Trash2 /> {t('roles.actions.delete')}
              </Button>
            </div>
          </div>
        </section>
      </div>
      <Dialog
        dismissible={!remove.isPending}
        open={confirm}
        onClose={() => {
          setConfirm(false)
          setConfirmationName('')
        }}
        title={t('roles.confirm.delete.title')}
        description={t('roles.confirm.delete.description', {
          name: role.data.name,
        })}
      >
        <div className={styles.confirmName}>
          <Text>{t('roles.confirm.delete.namePrompt')}</Text>
          <InputText
            disabled={remove.isPending}
            value={confirmationName}
            onChange={(event) => setConfirmationName(event.target.value)}
            placeholder={role.data.name}
            aria-label={t('roles.confirm.delete.nameLabel')}
          />
        </div>
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={remove.isPending}
            onClick={() => {
              setConfirm(false)
              setConfirmationName('')
            }}
          >
            {t('roles.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={remove.isPending || confirmationName !== role.data.name}
            onClick={() => void deleteRole()}
          >
            {t('roles.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </main>
  )
}

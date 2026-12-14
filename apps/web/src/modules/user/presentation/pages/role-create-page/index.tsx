import { useNavigate } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Title } from '@/components/atoms/title'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import {
  useCreateRoleMutation,
  useSetRolePermissionsMutation,
} from '@/modules/user/application/roles'
import type { PermissionEffect, RoleInput } from '@/modules/user/domain/types'
import { RoleForm } from '@/modules/user/presentation/components/role-form'
import { RolePermissionEditor } from '@/modules/user/presentation/components/role-permission-editor'
import { roleErrorMessageKey } from '@/modules/user/presentation/utils/role-errors'
import { toast } from '@/shared/utils/toast'
import styles from './role-create-page.module.css'

export function RoleCreatePage() {
  const { t } = useTranslation(Namespace.User)
  const navigate = useNavigate()
  const create = useCreateRoleMutation()
  const setRolePermissions = useSetRolePermissionsMutation()
  const [effects, setEffects] = useState<
    Record<string, PermissionEffect | undefined>
  >({})
  const [submitting, setSubmitting] = useState(false)

  const back = () =>
    void navigate({
      to: '/roles',
      search: { cursor: undefined, limit: 20, q: undefined },
    })
  const submit = async (input: RoleInput) => {
    let createdKey: string | undefined
    setSubmitting(true)
    try {
      const role = await create.mutateAsync(input)
      createdKey = role.key
      const grants = Object.entries(effects)
        .filter((entry): entry is [string, PermissionEffect] =>
          Boolean(entry[1]),
        )
        .map(([permissionId, effect]) => ({ permissionId, effect }))
      await setRolePermissions.mutateAsync({ grants, roleId: role.id })
      void navigate({
        params: { roleKey: role.key },
        replace: true,
        to: '/roles/$roleKey',
      })
    } catch (error) {
      if (createdKey) {
        toast.error(t('roles.feedback.partialPermissions'))
        void navigate({
          params: { roleKey: createdKey },
          replace: true,
          to: '/roles/$roleKey',
        })
      } else {
        toast.error(t(roleErrorMessageKey(error)))
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className={styles.root}>
      <button
        type='button'
        className={styles.back}
        disabled={submitting}
        onClick={back}
      >
        <ArrowLeft /> {t('roles.actions.back')}
      </button>
      <PageHeader
        title={t('roles.create.title')}
        description={t('roles.create.description')}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <Title variant='h2' typographySize='extraLarge'>
            {t('roles.form.title')}
          </Title>
          <RoleForm
            formId='create-role'
            hideSubmit
            onSubmit={submit}
            pending={submitting}
          />
        </section>
        <section className={styles.section}>
          <RolePermissionEditor
            disabled={submitting}
            effects={effects}
            onChange={(id, effect) =>
              setEffects((current) => ({
                ...current,
                [id]: effect === 'unset' ? undefined : effect,
              }))
            }
          />
        </section>
        <footer className={styles.footer}>
          <Button appearance='outlined' disabled={submitting} onClick={back}>
            {t('roles.actions.cancel')}
          </Button>
          <Button form='create-role' type='submit' disabled={submitting}>
            {t('roles.actions.create')}
          </Button>
        </footer>
      </div>
    </main>
  )
}

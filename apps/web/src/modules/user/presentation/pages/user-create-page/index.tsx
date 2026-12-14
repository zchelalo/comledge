import { useNavigate } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Title } from '@/components/atoms/title'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import { useCapabilitiesQuery } from '@/modules/user/application/capabilities'
import { useCreateUserMutation } from '@/modules/user/application/users'
import type {
  PermissionEffect,
  UserProfileInput,
} from '@/modules/user/domain/types'
import { AccessEditor } from '@/modules/user/presentation/components/access-editor'
import { GeneratedPasswordDialog } from '@/modules/user/presentation/components/generated-password-dialog'
import { UserProfileForm } from '@/modules/user/presentation/components/user-profile-form'
import styles from '@/modules/user/presentation/pages/user-create-page/user-create-page.module.css'
import { userErrorMessageKey } from '@/modules/user/presentation/utils/user-errors'
import { ApiError } from '@/shared/http/api-error'
import { toast } from '@/shared/utils/toast'

export function UserCreatePage() {
  const { t } = useTranslation(Namespace.User)
  const navigate = useNavigate()
  const capabilities = useCapabilitiesQuery()
  const create = useCreateUserMutation()
  const [roleIds, setRoleIds] = useState<Set<string>>(new Set())
  const [permissionEffects, setPermissionEffects] = useState<
    Record<string, PermissionEffect | undefined>
  >({})
  const [generatedPassword, setGeneratedPassword] = useState<string>()
  const [createdUserId, setCreatedUserId] = useState<string>()

  const submit = async (profile: UserProfileInput) => {
    try {
      const result = await create.mutateAsync({
        ...profile,
        grants: Object.entries(permissionEffects)
          .filter((entry): entry is [string, PermissionEffect] =>
            Boolean(entry[1]),
          )
          .map(([permissionId, effect]) => ({
            effect,
            permissionId: permissionId,
          })),
        roleIds: [...roleIds],
      })
      setCreatedUserId(result.user.id)
      setGeneratedPassword(result.generatedPassword)
    } catch (error) {
      if (
        error instanceof ApiError &&
        error.code === 'email_belongs_to_deactivated_user'
      ) {
        toast.warning(t('feedback.emailBelongsToInactive'))
        return
      }
      toast.error(t(userErrorMessageKey(error)))
    }
  }

  return (
    <main className={styles.root}>
      <button
        type='button'
        className={styles.back}
        disabled={create.isPending}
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
        title={t('create.title')}
        description={t('create.description')}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <Title variant='h2' typographySize='extraLarge'>
            {t('form.profileTitle')}
          </Title>
          <UserProfileForm
            formId='create-user'
            hideSubmit
            onSubmit={submit}
            pending={create.isPending}
            submitLabel={t('actions.create')}
          />
        </section>
        <section className={styles.section}>
          <AccessEditor
            capabilities={capabilities.data}
            disabled={create.isPending}
            roleIds={roleIds}
            permissionEffects={permissionEffects}
            onRoleChange={(roleId, assigned) =>
              setRoleIds((current) => {
                const next = new Set(current)
                if (assigned) next.add(roleId)
                else next.delete(roleId)
                return next
              })
            }
            onPermissionChange={(permissionId, effect) =>
              setPermissionEffects((current) => ({
                ...current,
                [permissionId]: effect === 'unset' ? undefined : effect,
              }))
            }
          />
        </section>
        <footer className={styles.footer}>
          <Button
            appearance='outlined'
            disabled={create.isPending}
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
            {t('actions.cancel')}
          </Button>
          <Button
            form='create-user'
            type='submit'
            variant='default'
            disabled={create.isPending}
          >
            {t('actions.create')}
          </Button>
        </footer>
      </div>
      <GeneratedPasswordDialog
        password={generatedPassword}
        onClose={() => {
          setGeneratedPassword(undefined)
          if (createdUserId) {
            void navigate({
              params: { userId: createdUserId },
              replace: true,
              to: '/users/$userId',
            })
          }
        }}
      />
    </main>
  )
}

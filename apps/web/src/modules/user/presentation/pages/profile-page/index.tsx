import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import { useChangePasswordMutation } from '@/modules/auth/application/session'
import {
  useCurrentUserQuery,
  userQueryKey,
} from '@/modules/user/application/current-user'
import { ChangePasswordForm } from '@/modules/user/presentation/components/change-password-form'
import styles from '@/modules/user/presentation/pages/profile-page/profile-page.module.css'
import { passwordErrorMessageKey } from '@/modules/user/presentation/utils/profile-errors'
import { toast } from '@/shared/utils/toast'

export function ProfilePage() {
  const { t } = useTranslation(Namespace.User)
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const user = useCurrentUserQuery()
  const changePassword = useChangePasswordMutation()

  const submit = async (values: {
    currentPassword: string
    newPassword: string
  }) => {
    try {
      await changePassword.mutateAsync(values)
    } catch (error) {
      toast.error(t(passwordErrorMessageKey(error)))
      return
    }
    queryClient.removeQueries({ queryKey: userQueryKey })
    await navigate({
      search: { notice: 'password-changed', redirect: undefined },
      to: '/sign-in',
    })
  }

  if (user.isError) {
    return (
      <main className={styles.root}>
        <Text role='alert'>{t('profilePage.loadFailed')}</Text>
      </main>
    )
  }

  if (user.isLoading || !user.data) {
    return (
      <main className={styles.root}>
        <Text>{t('access.loading')}</Text>
      </main>
    )
  }

  const detail = user.data
  const displayName = detail.display_name.trim() || detail.email

  return (
    <main className={styles.root}>
      <PageHeader
        title={t('profilePage.title')}
        description={t('profilePage.description')}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <div className={styles.sectionHeading}>
            <Title variant='h2' typographySize='extraLarge'>
              {t('profilePage.identityTitle')}
            </Title>
            <Text>{t('profilePage.identityDescription')}</Text>
          </div>
          <dl className={styles.identity}>
            <div className={styles.identityRow}>
              <dt>{t('profilePage.name')}</dt>
              <dd>{displayName}</dd>
            </div>
            <div className={styles.identityRow}>
              <dt>{t('profilePage.email')}</dt>
              <dd>{detail.email}</dd>
            </div>
          </dl>
        </section>
        <section className={styles.section}>
          <div className={styles.sectionHeading}>
            <Title variant='h2' typographySize='extraLarge'>
              {t('profilePage.passwordTitle')}
            </Title>
            <Text>{t('profilePage.passwordDescription')}</Text>
          </div>
          <ChangePasswordForm
            onSubmit={submit}
            pending={changePassword.isPending}
          />
        </section>
      </div>
    </main>
  )
}

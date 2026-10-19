import { useSearch } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { Text } from '@/components/atoms/text'
import { AuthLayout } from '@/components/templates/auth-layout'
import { Namespace } from '@/i18n/namespace'
import { SignInForm } from '@/modules/auth/presentation/components/sign-in-form'
import styles from '@/modules/auth/presentation/pages/sign-in-page/sign-in-page.module.css'

export function SignInPage() {
  const { t } = useTranslation(Namespace.Auth)
  const search = useSearch({ strict: false }) as {
    notice?: string
    redirect?: string
  }
  return (
    <AuthLayout title={t('welcome')} description={t('signInDescription')}>
      {search.notice === 'password-changed' ? (
        <Text className={styles.notice} role='status' typographySize='small'>
          {t('passwordChangedNotice')}
        </Text>
      ) : null}
      <SignInForm redirect={search.redirect} />
    </AuthLayout>
  )
}

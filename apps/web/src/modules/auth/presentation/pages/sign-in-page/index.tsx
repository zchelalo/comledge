import { useSearch } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { AuthLayout } from '@/components/templates/auth-layout'
import { Namespace } from '@/i18n/namespace'
import { SignInForm } from '@/modules/auth/presentation/components/sign-in-form'

export function SignInPage() {
  const { t } = useTranslation(Namespace.Auth)
  const search = useSearch({ strict: false }) as { redirect?: string }
  return (
    <AuthLayout title={t('welcome')} description={t('signInDescription')}>
      <SignInForm redirect={search.redirect} />
    </AuthLayout>
  )
}

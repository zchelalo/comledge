import { useTranslation } from 'react-i18next'
import { PlaceholderPage } from '@/components/templates/placeholder-page'
import { Namespace } from '@/i18n/namespace'

export function RolesPage() {
  const { t } = useTranslation(Namespace.Common)
  return (
    <PlaceholderPage title={t('roles')} description={t('viewComingSoon')} />
  )
}

import { useTranslation } from 'react-i18next'
import { PlaceholderPage } from '@/components/templates/placeholder-page'
import { Namespace } from '@/i18n/namespace'

export function SectionsPage() {
  const { t } = useTranslation(Namespace.Common)
  return (
    <PlaceholderPage title={t('sections')} description={t('viewComingSoon')} />
  )
}

import { useTranslation } from 'react-i18next'
import { PlaceholderPage } from '@/components/templates/placeholder-page'
import { Namespace } from '@/i18n/namespace'

export function ArticleListPage() {
  const { t } = useTranslation(Namespace.Common)
  return (
    <PlaceholderPage title={t('articles')} description={t('viewComingSoon')} />
  )
}

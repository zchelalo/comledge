import { useTranslation } from 'react-i18next'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import { useCurrentUserQuery } from '@/modules/user/application/current-user'
import type { User } from '@/modules/user/domain/types'
import styles from '@/modules/user/presentation/pages/home-page/home-page.module.css'

export function getUserDisplayName(
  user: Pick<User, 'display_name' | 'email'> | undefined,
) {
  return user?.display_name.trim() || user?.email || ''
}

export function HomePage() {
  const { t } = useTranslation(Namespace.Common)
  const { data } = useCurrentUserQuery()
  const displayName = getUserDisplayName(data)
  const collections = [
    {
      description: t('continueArticlesDescription'),
      title: t('continueArticles'),
    },
    {
      description: t('myArticlesDescription'),
      title: t('myArticles'),
    },
    {
      description: t('contributedArticlesDescription'),
      title: t('contributedArticles'),
    },
  ]

  return (
    <main className={styles.root}>
      <header className={styles.header}>
        <Title typographySize='extraLarge3' typographyWeight='bold'>
          {t('welcomeTitle', { name: displayName })}
        </Title>
        <Text typographySize='large' className={styles.description}>
          {t('welcomeDescription')}
        </Text>
      </header>
      <div className={styles.collections}>
        {collections.map((collection) => (
          <section key={collection.title} className={styles.collection}>
            <div className={styles.collectionHeader}>
              <Title
                variant='h2'
                typographySize='extraLarge'
                typographyWeight='bold'
              >
                {collection.title}
              </Title>
              <Text className={styles.collectionDescription}>
                {collection.description}
              </Text>
            </div>
            <div className={styles.emptyState}>
              <span className={styles.emptyMarker} aria-hidden='true' />
              <Text typographyWeight='medium'>{t('articlesEmpty')}</Text>
              <Text className={styles.emptyHint} typographySize='small'>
                {t('articlesEmptyHint')}
              </Text>
            </div>
          </section>
        ))}
      </div>
    </main>
  )
}

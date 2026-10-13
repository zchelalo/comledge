import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import { useArticlesQuery } from '@/modules/article/application/articles'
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
      collection: 'continue' as const,
    },
    {
      description: t('myArticlesDescription'),
      title: t('myArticles'),
      collection: 'owned' as const,
    },
    {
      description: t('contributedArticlesDescription'),
      title: t('contributedArticles'),
      collection: 'contributed' as const,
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
        <Link
          className={styles.explore}
          to='/articles'
          search={{
            articleLevelId: undefined,
            articleTypeId: undefined,
            collection: undefined,
            cursor: undefined,
            inContent: false,
            limit: 20,
            q: undefined,
            sectionId: undefined,
          }}
        >
          {t('exploreArticles')}
        </Link>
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
            <ArticleCollection collection={collection.collection} />
          </section>
        ))}
      </div>
    </main>
  )
}

function ArticleCollection({
  collection,
}: {
  collection: 'owned' | 'continue' | 'contributed'
}) {
  const { t } = useTranslation(Namespace.Common)
  const query = useArticlesQuery({ collection, limit: 5 })
  if (query.isLoading) return <Text>{t('loading')}</Text>
  if (query.isError) return <Text role='alert'>{t('articlesLoadFailed')}</Text>
  if (!query.data?.articles.length)
    return (
      <div className={styles.emptyState}>
        <span className={styles.emptyMarker} aria-hidden='true' />
        <Text typographyWeight='medium'>{t('articlesEmpty')}</Text>
        <Text className={styles.emptyHint} typographySize='small'>
          {t('articlesEmptyHint')}
        </Text>
      </div>
    )
  return (
    <div className={styles.articleList}>
      {query.data.articles.map((article) => (
        <Link
          key={article.id}
          to='/articles/$articleSlug'
          params={{ articleSlug: article.slug }}
        >
          {article.title}
        </Link>
      ))}
      <Link
        className={styles.viewAll}
        to='/articles'
        search={{
          articleLevelId: undefined,
          articleTypeId: undefined,
          collection,
          cursor: undefined,
          inContent: false,
          limit: 20,
          q: undefined,
          sectionId: undefined,
        }}
      >
        {t('viewAllArticles')}
      </Link>
    </div>
  )
}

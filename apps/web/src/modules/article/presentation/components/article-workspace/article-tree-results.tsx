import { useNavigate } from '@tanstack/react-router'
import { FileText } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Namespace } from '@/i18n/namespace'
import { useArticlesQuery } from '@/modules/article/application/articles'
import styles from '@/modules/article/presentation/components/article-workspace/article-workspace.module.css'

// The tree shows the most recently updated pages of a section; search uses a
// larger page because it spans every section at once.
export function ArticlePages({
  sectionId,
  activeSlug,
  activeTitle,
  articleTypeId,
  articleLevelId,
  onNavigate,
}: {
  sectionId: string
  activeSlug?: string
  activeTitle?: string
  articleTypeId?: string
  articleLevelId?: string
  onNavigate: () => void
}) {
  const { t } = useTranslation(Namespace.Article)
  const query = useArticlesQuery({
    limit: 5,
    sectionId,
    sort: 'updated',
    articleTypeId,
    articleLevelId,
  })
  const articles = query.data?.articles ?? []
  const hasActiveFallback = Boolean(
    !articleTypeId &&
      !articleLevelId &&
      activeSlug &&
      activeTitle &&
      !articles.some((article) => article.slug === activeSlug),
  )
  if (query.isLoading)
    return (
      <Text className={styles.muted} typographySize='small'>
        {t('articles.feedback.loading')}
      </Text>
    )
  if (query.isError)
    return (
      <div className={styles.status} role='alert'>
        <Text className={styles.muted} typographySize='small'>
          {t('articles.feedback.loadFailed')}
        </Text>
        <Button appearance='outlined' onClick={() => void query.refetch()}>
          {t('articles.actions.retry')}
        </Button>
      </div>
    )
  return (
    <>
      {articles.map((article) => (
        <ArticleTreeLink
          key={article.id}
          slug={article.slug}
          title={article.title}
          active={article.slug === activeSlug}
          onNavigate={onNavigate}
        />
      ))}
      {hasActiveFallback ? (
        <ArticleTreeLink
          slug={activeSlug ?? ''}
          title={activeTitle ?? ''}
          active
          onNavigate={onNavigate}
        />
      ) : null}
      {articles.length === 0 && !hasActiveFallback ? (
        <Text className={styles.empty} typographySize='small'>
          {t('articles.list.empty')}
        </Text>
      ) : null}
    </>
  )
}

export function ArticleSearchResults({
  search,
  inContent,
  articleTypeId,
  articleLevelId,
  activeSlug,
  onNavigate,
}: {
  search: string
  inContent: boolean
  articleTypeId?: string
  articleLevelId?: string
  activeSlug?: string
  onNavigate: () => void
}) {
  const { t } = useTranslation(Namespace.Article)
  const query = useArticlesQuery({
    limit: 100,
    search,
    inContent,
    articleTypeId,
    articleLevelId,
  })
  if (query.isLoading)
    return (
      <Text className={styles.muted}>{t('articles.feedback.loading')}</Text>
    )
  if (query.isError)
    return (
      <div className={styles.status} role='alert'>
        <Text className={styles.muted} typographySize='small'>
          {t('articles.feedback.loadFailed')}
        </Text>
        <Button appearance='outlined' onClick={() => void query.refetch()}>
          {t('articles.actions.retry')}
        </Button>
      </div>
    )
  return (
    <>
      {(query.data?.articles ?? []).map((article) => (
        <ArticleTreeLink
          key={article.id}
          slug={article.slug}
          title={article.title}
          active={article.slug === activeSlug}
          onNavigate={onNavigate}
        />
      ))}
      {query.data?.articles.length === 0 ? (
        <Text className={styles.empty}>{t('articles.list.empty')}</Text>
      ) : null}
    </>
  )
}

export function ArticleTreeLink({
  slug,
  title,
  active,
  onNavigate,
}: {
  slug: string
  title: string
  active: boolean
  onNavigate: () => void
}) {
  const navigate = useNavigate()
  return (
    <button
      className={`${styles.articleLink} ${active ? styles.articleActive : ''}`}
      type='button'
      onClick={() => {
        onNavigate()
        void navigate({
          to: '/articles/$articleSlug',
          params: { articleSlug: slug },
        })
      }}
    >
      <FileText />
      <span>{title}</span>
    </button>
  )
}

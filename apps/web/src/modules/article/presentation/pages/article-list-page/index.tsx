import { useNavigate, useRouterState } from '@tanstack/react-router'
import { format } from 'date-fns'
import { enUS, es } from 'date-fns/locale'
import { ArrowRight, FileText } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import {
  useArticleOptions,
  useArticlesQuery,
} from '@/modules/article/application/articles'
import styles from './article-list-page.module.css'

type Search = {
  articleLevelId?: string
  articleTypeId?: string
  collection?: 'owned' | 'continue' | 'contributed'
  cursor?: string
  inContent: boolean
  limit: number
  q?: string
  sectionId?: string
}

export function ArticleListPage() {
  const { i18n, t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const params = useRouterState({
    select: (state) => state.location.search as Search,
  })
  const options = useArticleOptions()
  const query = useArticlesQuery({
    articleLevelId: params.articleLevelId,
    articleTypeId: params.articleTypeId,
    collection: params.collection,
    cursor: params.cursor,
    inContent: params.inContent,
    limit: params.limit,
    search: params.q,
    sectionId: params.sectionId,
  })
  const section = options.sections.data?.sections.find(
    (item) => item.id === params.sectionId,
  )
  const heading = params.q
    ? t('articles.workspace.searchResults')
    : params.collection
      ? t(`articles.collections.${params.collection}`)
      : params.sectionId === 'none'
        ? t('articles.form.noSection')
        : (section?.name ?? t('articles.workspace.welcome'))
  return (
    <main className={styles.root}>
      <header className={styles.header}>
        <Text className={styles.eyebrow} typographySize='small'>
          {t('articles.workspace.library')}
        </Text>
        <Title variant='h1' typographySize='extraLarge4'>
          {heading}
        </Title>
        <Text className={styles.description}>
          {t('articles.workspace.indexDescription')}
        </Text>
      </header>
      {query.isError ? (
        <div className={styles.feedback} role='alert'>
          <Text>{t('articles.feedback.loadFailed')}</Text>
          <Button appearance='outlined' onClick={() => void query.refetch()}>
            {t('articles.actions.retry')}
          </Button>
        </div>
      ) : null}
      {!query.isError &&
      !query.isLoading &&
      query.data?.articles.length === 0 ? (
        <div className={styles.empty}>
          <FileText className={styles.emptyIcon} />
          <Title variant='h2' typographySize='large'>
            {t('articles.list.empty')}
          </Title>
          <Text>{t('articles.workspace.emptyHint')}</Text>
        </div>
      ) : null}
      <div className={styles.articleList} aria-busy={query.isLoading}>
        {(query.data?.articles ?? []).map((article) => (
          <button
            key={article.id}
            className={styles.article}
            type='button'
            onClick={() =>
              void navigate({
                to: '/articles/$articleSlug',
                params: { articleSlug: article.slug },
              })
            }
          >
            <span className={styles.articleCopy}>
              <Title variant='h2' typographySize='large'>
                {article.title}
              </Title>
              <Text typographySize='small' className={styles.meta}>
                {article.article_type.name} ·{' '}
                {article.article_level.name || '—'} ·{' '}
                {format(new Date(article.updated_at), 'PP', {
                  locale: i18n.language.startsWith('es') ? es : enUS,
                })}
              </Text>
            </span>
            <ArrowRight aria-hidden='true' />
          </button>
        ))}
      </div>
      {query.data?.meta.next_cursor ? (
        <Button
          className={styles.more}
          appearance='outlined'
          onClick={() =>
            void navigate({
              to: '/articles',
              search: {
                articleLevelId: params.articleLevelId,
                articleTypeId: params.articleTypeId,
                collection: params.collection,
                cursor: query.data?.meta.next_cursor,
                inContent: params.inContent,
                limit: params.limit,
                q: params.q,
                sectionId: params.sectionId,
              },
            })
          }
        >
          {t('articles.workspace.more')}
        </Button>
      ) : null}
    </main>
  )
}

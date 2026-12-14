import { Link, useNavigate, useRouterState } from '@tanstack/react-router'
import { format } from 'date-fns'
import { enUS, es } from 'date-fns/locale'
import { ArrowRight, ChevronLeft, ChevronRight, FileText } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import { useArticleSectionOptions } from '@/modules/article/application/article-options'
import { useArticlesQuery } from '@/modules/article/application/articles'
import { SectionsButton } from '@/modules/article/presentation/components/sections-button'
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
  const sectionsQuery = useArticleSectionOptions()
  const recentView = !params.q && !params.collection
  const pageLimit = recentView ? 10 : params.limit
  const query = useArticlesQuery({
    articleLevelId: params.articleLevelId,
    articleTypeId: params.articleTypeId,
    collection: params.collection,
    cursor: params.cursor,
    inContent: params.inContent,
    limit: pageLimit,
    search: params.q,
    sectionId: params.sectionId,
    sort: recentView ? 'updated' : undefined,
  })
  const section = sectionsQuery.data?.sections.find(
    (item) => item.id === params.sectionId,
  )
  const subsections =
    params.sectionId && params.sectionId !== 'none'
      ? (sectionsQuery.data?.sections ?? []).filter(
          (item) => item.parentId === params.sectionId,
        )
      : []
  const heading = params.q
    ? t('articles.workspace.searchResults')
    : params.collection
      ? t(`articles.collections.${params.collection}`)
      : params.sectionId === 'none'
        ? t('articles.form.noSection')
        : (section?.name ?? t('articles.workspace.recent'))
  const routeSearch = (cursor?: string, sectionId = params.sectionId) => ({
    articleLevelId: params.articleLevelId,
    articleTypeId: params.articleTypeId,
    collection: params.collection,
    cursor,
    inContent: params.inContent,
    limit: pageLimit,
    q: params.q,
    sectionId,
  })
  return (
    <main className={styles.root}>
      <header className={styles.header}>
        <div className={styles.headerTop}>
          <Text className={styles.eyebrow} typographySize='small'>
            {t('articles.workspace.library')}
          </Text>
          <SectionsButton />
        </div>
        <Title variant='h1' typographySize='extraLarge4'>
          {heading}
        </Title>
        <Text className={styles.description}>
          {t('articles.workspace.indexDescription')}
        </Text>
      </header>
      {subsections.length > 0 ? (
        <nav
          className={styles.subsections}
          aria-label={t('articles.workspace.subsections')}
        >
          {subsections.map((subsection) => (
            <Link
              key={subsection.id}
              to='/articles'
              search={routeSearch(undefined, subsection.id)}
            >
              <span>{subsection.name}</span>
              <ArrowRight aria-hidden='true' />
            </Link>
          ))}
        </nav>
      ) : null}
      {query.isLoading ? (
        <div className={styles.feedback} role='status'>
          <Text>{t('articles.feedback.loading')}</Text>
        </div>
      ) : null}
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
      {query.data?.articles.length ? (
        <div className={styles.articleList} aria-busy={query.isLoading}>
          {query.data.articles.map((article) => (
            <Link
              key={article.id}
              className={styles.article}
              to='/articles/$articleSlug'
              params={{ articleSlug: article.slug }}
            >
              <div className={styles.articleCopy}>
                <Title variant='h2' typographySize='large'>
                  {article.title}
                </Title>
                <Text typographySize='small' className={styles.meta}>
                  {t('articles.list.meta', {
                    type: article.articleType.name,
                    level:
                      article.articleLevel.name || t('articles.list.noLevel'),
                    date: format(new Date(article.updatedAt), 'PP', {
                      locale: i18n.language.startsWith('es') ? es : enUS,
                    }),
                  })}
                </Text>
              </div>
              <ArrowRight aria-hidden='true' />
            </Link>
          ))}
        </div>
      ) : null}
      {query.data?.meta.prevCursor || query.data?.meta.nextCursor ? (
        <nav
          className={styles.pagination}
          aria-label={t('articles.workspace.pagination')}
        >
          <Button
            appearance='outlined'
            disabled={!query.data?.meta.prevCursor}
            onClick={() =>
              void navigate({
                to: '/articles',
                search: routeSearch(query.data?.meta.prevCursor),
              })
            }
          >
            <ChevronLeft /> {t('articles.actions.previous')}
          </Button>
          <Button
            appearance='outlined'
            disabled={!query.data?.meta.nextCursor}
            onClick={() =>
              void navigate({
                to: '/articles',
                search: routeSearch(query.data?.meta.nextCursor),
              })
            }
          >
            {t('articles.actions.next')} <ChevronRight />
          </Button>
        </nav>
      ) : null}
    </main>
  )
}

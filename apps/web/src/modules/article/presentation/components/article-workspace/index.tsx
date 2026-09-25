import { useQueries } from '@tanstack/react-query'
import {
  Outlet,
  useNavigate,
  useParams,
  useRouterState,
} from '@tanstack/react-router'
import {
  ChevronDown,
  ChevronRight,
  FileText,
  Menu,
  Plus,
  Search,
  X,
} from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { CheckboxField } from '@/components/molecules/checkbox-field'
import { Namespace } from '@/i18n/namespace'
import {
  articleListQueryOptions,
  useArticleOptions,
  useArticleQuery,
  useArticlesQuery,
} from '@/modules/article/application/articles'
import type { Section } from '@/modules/article/domain/types'
import styles from './article-workspace.module.css'

const emptySearch = {
  articleLevelId: undefined,
  articleTypeId: undefined,
  collection: undefined,
  cursor: undefined,
  inContent: false,
  limit: 20,
  q: undefined,
  sectionId: undefined,
}

export function ArticleWorkspace() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const { articleSlug } = useParams({ strict: false }) as {
    articleSlug?: string
  }
  const [open, setOpen] = useState(false)
  const [search, setSearch] = useState('')
  const [settledSearch, setSettledSearch] = useState('')
  const [inContent, setInContent] = useState(false)
  const options = useArticleOptions()
  const activeArticle = useArticleQuery(articleSlug ?? '')
  const activeSections = useMemo(
    () =>
      new Set(
        activeArticle.data?.section_path.map((section) => section.id) ?? [],
      ),
    [activeArticle.data?.section_path],
  )
  useEffect(() => {
    const timer = window.setTimeout(() => setSettledSearch(search.trim()), 300)
    return () => window.clearTimeout(timer)
  }, [search])
  const sections = options.sections.data?.sections ?? []
  const roots = useMemo(
    () => sections.filter((section) => !section.parent_id),
    [sections],
  )
  const children = useMemo(() => {
    const values = new Map<string, Section[]>()
    for (const section of sections) {
      if (!section.parent_id) continue
      const current = values.get(section.parent_id) ?? []
      current.push(section)
      values.set(section.parent_id, current)
    }
    return values
  }, [sections])
  const close = () => setOpen(false)
  return (
    <div className={styles.workspace}>
      <div className={styles.mobileBar}>
        <Button appearance='outlined' onClick={() => setOpen(true)}>
          <Menu />
          {t('articles.workspace.sections')}
        </Button>
      </div>
      <div className={styles.canvas}>
        <Outlet />
      </div>
      {open ? (
        <button
          className={styles.scrim}
          type='button'
          aria-label={t('articles.workspace.close')}
          onClick={close}
        />
      ) : null}
      <aside
        className={`${styles.navigator} ${open ? styles.navigatorOpen : ''}`}
        aria-label={t('articles.workspace.navigation')}
      >
        <header className={styles.navigatorHeader}>
          <div className={styles.navigatorHeading}>
            <Text typographyWeight='medium'>
              {t('articles.workspace.knowledge')}
            </Text>
            <Text typographySize='small' className={styles.muted}>
              {t('articles.workspace.description')}
            </Text>
          </div>
          <Button
            className={styles.createButton}
            variant='ghost'
            aria-label={t('articles.actions.create')}
            title={t('articles.actions.create')}
            onClick={() => {
              close()
              void navigate({ to: '/articles/new' })
            }}
          >
            <Plus />
          </Button>
          <Button
            className={styles.closeButton}
            appearance='outlined'
            aria-label={t('articles.workspace.close')}
            onClick={close}
          >
            <X />
          </Button>
        </header>
        <div className={styles.searchBlock}>
          <InputText
            iconStart={<Search />}
            type='search'
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder={t(
              inContent
                ? 'articles.workspace.searchContent'
                : 'articles.list.search',
            )}
            aria-label={t('articles.list.search')}
          />
          <CheckboxField
            checked={inContent}
            label={t('articles.filters.inContent')}
            onChange={(event) => setInContent(event.target.checked)}
          />
        </div>
        <div className={styles.tree}>
          {settledSearch ? (
            <ArticleSearchResults
              search={settledSearch}
              inContent={inContent}
              activeSlug={articleSlug}
              onNavigate={close}
            />
          ) : (
            <>
              {roots.map((section) => (
                <SectionNode
                  key={section.id}
                  section={section}
                  sectionsByParent={children}
                  activeSections={activeSections}
                  activeSlug={articleSlug}
                  onNavigate={close}
                />
              ))}
              <ArticleBranch
                label={t('articles.form.noSection')}
                sectionId='none'
                initiallyExpanded={Boolean(
                  articleSlug &&
                    activeArticle.data &&
                    !activeArticle.data.article.section_id,
                )}
                activeSlug={articleSlug}
                onNavigate={close}
              />
            </>
          )}
        </div>
        {pathname === '/articles/new' ? (
          <Text className={styles.contextHint} typographySize='small'>
            {t('articles.workspace.creating')}
          </Text>
        ) : null}
      </aside>
    </div>
  )
}

function SectionNode({
  section,
  sectionsByParent,
  activeSections,
  activeSlug,
  onNavigate,
}: {
  section: Section
  sectionsByParent: Map<string, Section[]>
  activeSections: Set<string>
  activeSlug?: string
  onNavigate: () => void
}) {
  const navigate = useNavigate()
  const [expanded, setExpanded] = useState(false)
  useEffect(() => {
    if (activeSections.has(section.id)) setExpanded(true)
  }, [activeSections, section.id])
  const nested = sectionsByParent.get(section.id) ?? []
  return (
    <div className={styles.node}>
      <TreeSectionRow
        expanded={expanded}
        label={section.name}
        onToggle={() => setExpanded((value) => !value)}
        onSelect={() => {
          setExpanded(true)
          onNavigate()
          void navigate({
            to: '/articles',
            search: { ...emptySearch, sectionId: section.id },
          })
        }}
      />
      {expanded ? (
        <div className={styles.children}>
          {nested.map((child) => (
            <SectionNode
              key={child.id}
              section={child}
              sectionsByParent={sectionsByParent}
              activeSections={activeSections}
              activeSlug={activeSlug}
              onNavigate={onNavigate}
            />
          ))}
          <ArticlePages
            sectionId={section.id}
            activeSlug={activeSlug}
            onNavigate={onNavigate}
          />
        </div>
      ) : null}
    </div>
  )
}

function ArticleBranch({
  label,
  sectionId,
  initiallyExpanded = false,
  activeSlug,
  onNavigate,
}: {
  label: string
  sectionId: string
  initiallyExpanded?: boolean
  activeSlug?: string
  onNavigate: () => void
}) {
  const [expanded, setExpanded] = useState(initiallyExpanded)
  const navigate = useNavigate()
  useEffect(() => {
    if (initiallyExpanded) setExpanded(true)
  }, [initiallyExpanded])
  return (
    <div className={styles.node}>
      <TreeSectionRow
        expanded={expanded}
        label={label}
        onToggle={() => setExpanded((value) => !value)}
        onSelect={() => {
          setExpanded(true)
          onNavigate()
          void navigate({
            to: '/articles',
            search: { ...emptySearch, sectionId },
          })
        }}
      />
      {expanded ? (
        <div className={styles.children}>
          <ArticlePages
            sectionId={sectionId}
            activeSlug={activeSlug}
            onNavigate={onNavigate}
          />
        </div>
      ) : null}
    </div>
  )
}

function TreeSectionRow({
  expanded,
  label,
  onSelect,
  onToggle,
}: {
  expanded: boolean
  label: string
  onSelect: () => void
  onToggle: () => void
}) {
  return (
    <div className={styles.sectionRow}>
      <button
        className={styles.expandButton}
        type='button'
        aria-expanded={expanded}
        aria-label={label}
        onClick={onToggle}
      >
        {expanded ? <ChevronDown /> : <ChevronRight />}
      </button>
      <button className={styles.sectionLink} type='button' onClick={onSelect}>
        {label}
      </button>
    </div>
  )
}

function ArticlePages({
  sectionId,
  activeSlug,
  onNavigate,
}: {
  sectionId: string
  activeSlug?: string
  onNavigate: () => void
}) {
  const { t } = useTranslation(Namespace.Article)
  const [cursors, setCursors] = useState<Array<string | undefined>>([undefined])
  const queries = useQueries({
    queries: cursors.map((cursor) =>
      articleListQueryOptions({ cursor, limit: 20, sectionId }),
    ),
  })
  const articles = queries.flatMap((query) => query.data?.articles ?? [])
  const next = queries.at(-1)?.data?.meta.next_cursor
  if (queries[0]?.isLoading)
    return (
      <Text className={styles.muted} typographySize='small'>
        {t('articles.feedback.loading')}
      </Text>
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
      {articles.length === 0 ? (
        <Text className={styles.empty} typographySize='small'>
          {t('articles.list.empty')}
        </Text>
      ) : null}
      {next ? (
        <button
          className={styles.more}
          type='button'
          onClick={() => setCursors((current) => [...current, next])}
        >
          {t('articles.workspace.more')}
        </button>
      ) : null}
    </>
  )
}

function ArticleSearchResults({
  search,
  inContent,
  activeSlug,
  onNavigate,
}: {
  search: string
  inContent: boolean
  activeSlug?: string
  onNavigate: () => void
}) {
  const { t } = useTranslation(Namespace.Article)
  const query = useArticlesQuery({ limit: 100, search, inContent })
  if (query.isLoading)
    return (
      <Text className={styles.muted}>{t('articles.feedback.loading')}</Text>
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

function ArticleTreeLink({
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

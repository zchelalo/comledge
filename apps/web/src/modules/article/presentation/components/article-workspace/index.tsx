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
  Plus,
  Search,
  X,
} from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { createPortal } from 'react-dom'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { CheckboxField } from '@/components/molecules/checkbox-field'
import { Select } from '@/components/molecules/select'
import type { SelectOption } from '@/components/molecules/select/types'
import { useShellOverlay } from '@/components/templates/dashboard-layout/shell-overlay'
import { useMediaQuery } from '@/hooks/use-media-query'
import { useVisualViewport } from '@/hooks/use-visual-viewport'
import { Namespace } from '@/i18n/namespace'
import {
  useArticleLevelSelectOptions,
  useArticleQuery,
  useArticleSectionOptions,
  useArticlesQuery,
  useArticleTypeSelectOptions,
  useCreatableArticleTypeSelectOptions,
} from '@/modules/article/application/articles'
import type { Section } from '@/modules/article/domain/types'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'
import styles from './article-workspace.module.css'

export function ArticleWorkspace() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const routeSearch = useRouterState({
    select: (state) => state.location.search,
  }) as {
    articleLevelId?: string
    articleTypeId?: string
    collection?: 'owned' | 'continue' | 'contributed'
    inContent?: boolean
    limit?: number
    q?: string
    sectionId?: string
  }
  const { articleSlug } = useParams({ strict: false }) as {
    articleSlug?: string
  }
  const { active, close, closeForNavigation } = useShellOverlay()
  const open = active === 'sections'
  const isDrawer = useMediaQuery('(max-width: 1099px)')
  const viewport = useVisualViewport()
  const [search, setSearch] = useState('')
  const [settledSearch, setSettledSearch] = useState('')
  const [inContent, setInContent] = useState(false)
  const [typeFilter, setTypeFilter] = useState(
    () => routeSearch.articleTypeId ?? '',
  )
  const [levelFilter, setLevelFilter] = useState(
    () => routeSearch.articleLevelId ?? '',
  )
  const sectionsQuery = useArticleSectionOptions()
  const creatableTypes = useCreatableArticleTypeSelectOptions()
  const typeOptions = useArticleTypeSelectOptions()
  const levelOptions = useArticleLevelSelectOptions()
  const articleTypeId = typeFilter || undefined
  const articleLevelId = levelFilter || undefined
  const navigateWithFilters = (next: {
    articleTypeId?: string
    articleLevelId?: string
  }) => {
    if (pathname !== '/articles') return
    void navigate({
      to: '/articles',
      search: {
        ...emptyArticleSearch(),
        articleLevelId: next.articleLevelId,
        articleTypeId: next.articleTypeId,
        collection: routeSearch.collection,
        inContent: routeSearch.inContent ?? false,
        limit: routeSearch.limit ?? 10,
        q: routeSearch.q,
        sectionId: routeSearch.sectionId,
      },
    })
  }
  // Retained options from a previous load must not keep the action visible when
  // the availability query now fails: authorization is unknown again.
  const canCreate = !creatableTypes.isError && creatableTypes.options.length > 0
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
  // While the list route is active, its validated search params are the source
  // of truth, so Back/Forward and external links keep the tree filters in sync.
  // On the detail route the local selection is preserved instead.
  useEffect(() => {
    if (pathname !== '/articles') return
    setTypeFilter(routeSearch.articleTypeId ?? '')
    setLevelFilter(routeSearch.articleLevelId ?? '')
  }, [pathname, routeSearch.articleTypeId, routeSearch.articleLevelId])
  const sections = sectionsQuery.data?.sections ?? []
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
  const activeIsUnsectioned = Boolean(
    articleSlug && activeArticle.data && !activeArticle.data.article.section_id,
  )
  const drawer = (
    <>
      {open ? (
        <button
          className={styles.scrim}
          type='button'
          aria-label={t('articles.workspace.close')}
          onClick={close}
        />
      ) : null}
      <aside
        id='article-sections'
        data-shell-drawer='sections'
        className={`${styles.navigator} ${open ? styles.navigatorOpen : ''}`}
        aria-label={t('articles.workspace.navigation')}
        aria-hidden={isDrawer && !open ? true : undefined}
        inert={isDrawer && !open ? true : undefined}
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
          {canCreate ? (
            <Button
              className={styles.createButton}
              variant='ghost'
              aria-label={t('articles.actions.create')}
              title={t('articles.actions.create')}
              onClick={() => {
                closeForNavigation()
                void navigate({ to: '/articles/new' })
              }}
            >
              <Plus />
            </Button>
          ) : null}
          <Button
            className={styles.closeButton}
            appearance='outlined'
            data-drawer-close='sections'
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
          <FilterSelect
            id='article-filter-type'
            label={t('articles.filters.type')}
            allLabel={t('articles.filters.allTypes')}
            placeholder={t('articles.filters.allTypes')}
            searchPlaceholder={t('articles.select.searchType')}
            value={typeFilter}
            onChange={(value) => {
              setTypeFilter(value)
              navigateWithFilters({
                articleTypeId: value || undefined,
                articleLevelId,
              })
            }}
            state={typeOptions}
          />
          <FilterSelect
            id='article-filter-level'
            label={t('articles.filters.level')}
            allLabel={t('articles.filters.allLevels')}
            placeholder={t('articles.filters.allLevels')}
            searchPlaceholder={t('articles.select.searchLevel')}
            value={levelFilter}
            onChange={(value) => {
              setLevelFilter(value)
              navigateWithFilters({
                articleTypeId,
                articleLevelId: value || undefined,
              })
            }}
            state={levelOptions}
          />
        </div>
        <div className={styles.tree}>
          {settledSearch ? (
            <ArticleSearchResults
              search={settledSearch}
              inContent={inContent}
              articleTypeId={articleTypeId}
              articleLevelId={articleLevelId}
              activeSlug={articleSlug}
              onNavigate={closeForNavigation}
            />
          ) : (
            <>
              {roots.map((section) => (
                <SectionNode
                  key={section.id}
                  section={section}
                  sectionsByParent={children}
                  activeSections={activeSections}
                  activeSectionId={
                    activeArticle.data?.article.section_id ?? undefined
                  }
                  activeSlug={articleSlug}
                  activeTitle={activeArticle.data?.version.title}
                  articleTypeId={articleTypeId}
                  articleLevelId={articleLevelId}
                  onNavigate={closeForNavigation}
                />
              ))}
              <ArticleBranch
                label={t('articles.form.noSection')}
                sectionId='none'
                initiallyExpanded={activeIsUnsectioned}
                activeSlug={activeIsUnsectioned ? articleSlug : undefined}
                activeTitle={
                  activeIsUnsectioned
                    ? activeArticle.data?.version.title
                    : undefined
                }
                articleTypeId={articleTypeId}
                articleLevelId={articleLevelId}
                onNavigate={closeForNavigation}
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
    </>
  )

  return (
    <div className={styles.workspace}>
      <div className={styles.canvas}>
        <Outlet />
      </div>
      {isDrawer
        ? createPortal(
            <div
              className={styles.drawerLayer}
              style={{ height: viewport.height, top: viewport.top }}
            >
              {drawer}
            </div>,
            document.body,
          )
        : drawer}
    </div>
  )
}

function SectionNode({
  section,
  sectionsByParent,
  activeSections,
  activeSectionId,
  activeSlug,
  activeTitle,
  articleTypeId,
  articleLevelId,
  onNavigate,
}: {
  section: Section
  sectionsByParent: Map<string, Section[]>
  activeSections: Set<string>
  activeSectionId?: string
  activeSlug?: string
  activeTitle?: string
  articleTypeId?: string
  articleLevelId?: string
  onNavigate: () => void
}) {
  const navigate = useNavigate()
  const [expanded, setExpanded] = useState(false)
  const [loadArticles, setLoadArticles] = useState(false)
  useEffect(() => {
    if (activeSections.has(section.id)) setExpanded(true)
  }, [activeSections, section.id])
  const nested = sectionsByParent.get(section.id) ?? []
  return (
    <div className={styles.node}>
      <TreeSectionRow
        expanded={expanded}
        label={section.name}
        onToggle={() => {
          if (!expanded) setLoadArticles(true)
          setExpanded((value) => !value)
        }}
        onSelect={() => {
          setExpanded(true)
          setLoadArticles(true)
          onNavigate()
          void navigate({
            to: '/articles',
            search: {
              ...emptyArticleSearch(),
              sectionId: section.id,
              articleTypeId,
              articleLevelId,
            },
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
              activeSectionId={activeSectionId}
              activeSlug={activeSlug}
              activeTitle={activeTitle}
              articleTypeId={articleTypeId}
              articleLevelId={articleLevelId}
              onNavigate={onNavigate}
            />
          ))}
          {loadArticles || section.id === activeSectionId ? (
            <ArticlePages
              sectionId={section.id}
              activeSlug={activeSlug}
              activeTitle={
                section.id === activeSectionId ? activeTitle : undefined
              }
              articleTypeId={articleTypeId}
              articleLevelId={articleLevelId}
              onNavigate={onNavigate}
            />
          ) : null}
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
  activeTitle,
  articleTypeId,
  articleLevelId,
  onNavigate,
}: {
  label: string
  sectionId: string
  initiallyExpanded?: boolean
  activeSlug?: string
  activeTitle?: string
  articleTypeId?: string
  articleLevelId?: string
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
            search: {
              ...emptyArticleSearch(),
              sectionId,
              articleTypeId,
              articleLevelId,
            },
          })
        }}
      />
      {expanded ? (
        <div className={styles.children}>
          <ArticlePages
            sectionId={sectionId}
            activeSlug={activeSlug}
            activeTitle={activeTitle}
            articleTypeId={articleTypeId}
            articleLevelId={articleLevelId}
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

function ArticleSearchResults({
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

function FilterSelect({
  id,
  label,
  allLabel,
  placeholder,
  searchPlaceholder,
  value,
  onChange,
  state,
}: {
  id: string
  label: string
  allLabel: string
  placeholder: string
  searchPlaceholder: string
  value: string
  onChange: (value: string) => void
  state: SelectOptionsController
}) {
  const { t } = useTranslation(Namespace.Article)
  const options: SelectOption[] = [
    { label: allLabel, value: '', local: true },
    ...state.options,
  ]
  return (
    <Select
      id={id}
      aria-label={label}
      placeholder={placeholder}
      value={value}
      onChange={onChange}
      options={options}
      selectedLabel={value ? state.labelFor(value) : allLabel}
      searchable
      searchPlaceholder={searchPlaceholder}
      searchValue={state.searchInput}
      onSearchChange={state.setSearchInput}
      hasMore={state.hasMore}
      isLoading={state.isLoading}
      isLoadingMore={state.isFetchingNextPage}
      isError={state.isError}
      onRetry={() => void state.refetch()}
      onLoadMore={state.loadMore}
      emptyLabel={t('articles.select.empty')}
      loadingLabel={t('articles.select.loading')}
      errorLabel={t('articles.select.error')}
      retryLabel={t('articles.select.retry')}
    />
  )
}

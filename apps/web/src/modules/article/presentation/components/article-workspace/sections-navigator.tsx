import { useNavigate } from '@tanstack/react-router'
import { Plus, X } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Namespace } from '@/i18n/namespace'
import type { ArticleDetail, Section } from '@/modules/article/domain/types'
import {
  ArticleBranch,
  SectionNode,
} from '@/modules/article/presentation/components/article-workspace/article-tree'
import { ArticleSearchResults } from '@/modules/article/presentation/components/article-workspace/article-tree-results'
import styles from '@/modules/article/presentation/components/article-workspace/article-workspace.module.css'
import type { WorkspaceFiltersController } from '@/modules/article/presentation/components/article-workspace/use-workspace-filters'
import { WorkspaceFilters } from '@/modules/article/presentation/components/article-workspace/workspace-filters'

export function SectionsNavigator({
  activeArticle,
  activeIsUnsectioned,
  activeSections,
  articleSlug,
  canCreate,
  close,
  closeForNavigation,
  filters,
  isDrawer,
  onRetrySections,
  open,
  pathname,
  roots,
  sectionsByParent,
  sectionsError,
  sectionsLoading,
}: {
  activeArticle?: ArticleDetail
  activeIsUnsectioned: boolean
  activeSections: Set<string>
  articleSlug?: string
  canCreate: boolean
  close: () => void
  closeForNavigation: () => void
  filters: WorkspaceFiltersController
  isDrawer: boolean
  onRetrySections: () => void
  open: boolean
  pathname: string
  roots: Section[]
  sectionsByParent: Map<string, Section[]>
  sectionsError: boolean
  sectionsLoading: boolean
}) {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  return (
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
        <WorkspaceFilters filters={filters} />
        <div className={styles.tree}>
          {filters.settledSearch ? (
            <ArticleSearchResults
              search={filters.settledSearch}
              inContent={filters.inContent}
              articleTypeId={filters.articleTypeId}
              articleLevelId={filters.articleLevelId}
              activeSlug={articleSlug}
              onNavigate={closeForNavigation}
            />
          ) : sectionsLoading ? (
            <Text className={styles.muted} typographySize='small'>
              {t('articles.feedback.loading')}
            </Text>
          ) : sectionsError ? (
            <div className={styles.status} role='alert'>
              <Text className={styles.muted} typographySize='small'>
                {t('articles.feedback.loadFailed')}
              </Text>
              <Button appearance='outlined' onClick={onRetrySections}>
                {t('articles.actions.retry')}
              </Button>
            </div>
          ) : (
            <>
              {roots.map((section) => (
                <SectionNode
                  key={section.id}
                  section={section}
                  sectionsByParent={sectionsByParent}
                  activeSections={activeSections}
                  activeSectionId={
                    activeArticle?.article.sectionId ?? undefined
                  }
                  activeSlug={articleSlug}
                  activeTitle={activeArticle?.version.title}
                  articleTypeId={filters.articleTypeId}
                  articleLevelId={filters.articleLevelId}
                  onNavigate={closeForNavigation}
                />
              ))}
              <ArticleBranch
                label={t('articles.form.noSection')}
                sectionId='none'
                active={activeIsUnsectioned}
                initiallyExpanded={activeIsUnsectioned}
                activeSlug={activeIsUnsectioned ? articleSlug : undefined}
                activeTitle={
                  activeIsUnsectioned ? activeArticle?.version.title : undefined
                }
                articleTypeId={filters.articleTypeId}
                articleLevelId={filters.articleLevelId}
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
}

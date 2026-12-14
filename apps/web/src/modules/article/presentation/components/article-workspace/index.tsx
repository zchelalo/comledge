import { Outlet, useParams, useRouterState } from '@tanstack/react-router'
import { useMemo } from 'react'
import { createPortal } from 'react-dom'
import { useShellOverlay } from '@/components/templates/dashboard-layout/overlay-context'
import { useMediaQuery } from '@/hooks/use-media-query'
import { useVisualViewport } from '@/hooks/use-visual-viewport'
import {
  useArticleSectionOptions,
  useCreatableArticleTypeSelectOptions,
} from '@/modules/article/application/article-options'
import { useArticleQuery } from '@/modules/article/application/articles'
import type { Section } from '@/modules/article/domain/types'
import styles from '@/modules/article/presentation/components/article-workspace/article-workspace.module.css'
import { SectionsNavigator } from '@/modules/article/presentation/components/article-workspace/sections-navigator'
import {
  useWorkspaceFilters,
  type WorkspaceSearch,
} from '@/modules/article/presentation/components/article-workspace/use-workspace-filters'

export function ArticleWorkspace() {
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const routeSearch = useRouterState({
    select: (state) => state.location.search,
  }) as WorkspaceSearch
  const { articleSlug } = useParams({ strict: false }) as {
    articleSlug?: string
  }
  const { active, close, closeForNavigation } = useShellOverlay()
  const open = active === 'sections'
  const isDrawer = useMediaQuery('(max-width: 1099px)')
  const viewport = useVisualViewport()
  const creatableTypes = useCreatableArticleTypeSelectOptions()
  const filters = useWorkspaceFilters({ pathname, routeSearch })
  const sectionsQuery = useArticleSectionOptions()
  const activeArticle = useArticleQuery(articleSlug ?? '')

  // Retained options from a previous load must not keep the action visible when
  // the availability query now fails: authorization is unknown again.
  const canCreate = !creatableTypes.isError && creatableTypes.options.length > 0
  const activeSections = useMemo(
    () =>
      new Set(
        activeArticle.data?.sectionPath.map((section) => section.id) ?? [],
      ),
    [activeArticle.data?.sectionPath],
  )
  const sections = sectionsQuery.data?.sections ?? []
  const roots = useMemo(
    () => sections.filter((section) => !section.parentId),
    [sections],
  )
  const children = useMemo(() => {
    const values = new Map<string, Section[]>()
    for (const section of sections) {
      if (!section.parentId) continue
      const current = values.get(section.parentId) ?? []
      current.push(section)
      values.set(section.parentId, current)
    }
    return values
  }, [sections])
  const activeIsUnsectioned = Boolean(
    articleSlug && activeArticle.data && !activeArticle.data.article.sectionId,
  )
  const drawer = (
    <SectionsNavigator
      activeArticle={activeArticle.data}
      activeIsUnsectioned={activeIsUnsectioned}
      activeSections={activeSections}
      articleSlug={articleSlug}
      canCreate={canCreate}
      close={close}
      closeForNavigation={closeForNavigation}
      filters={filters}
      isDrawer={isDrawer}
      open={open}
      pathname={pathname}
      roots={roots}
      sectionsByParent={children}
      sectionsError={sectionsQuery.isError}
      sectionsLoading={sectionsQuery.isLoading}
      onRetrySections={() => void sectionsQuery.refetch()}
    />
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

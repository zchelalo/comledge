import { useNavigate } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import {
  useArticleLevelSelectOptions,
  useArticleTypeSelectOptions,
} from '@/modules/article/application/article-options'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'

export type WorkspaceSearch = {
  articleLevelId?: string
  articleTypeId?: string
  collection?: 'owned' | 'continue' | 'contributed'
  inContent?: boolean
  limit?: number
  q?: string
  sectionId?: string
}

// Filters live above the navigator so promoting the drawer to a portal never
// remounts them; the settled search only feeds the query after a short pause.
export function useWorkspaceFilters({
  pathname,
  routeSearch,
}: {
  pathname: string
  routeSearch: WorkspaceSearch
}) {
  const navigate = useNavigate()
  const [search, setSearch] = useState('')
  const [settledSearch, setSettledSearch] = useState('')
  const [inContent, setInContent] = useState(false)
  const [typeFilter, setTypeFilter] = useState(
    () => routeSearch.articleTypeId ?? '',
  )
  const [levelFilter, setLevelFilter] = useState(
    () => routeSearch.articleLevelId ?? '',
  )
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

  return {
    articleLevelId,
    articleTypeId,
    changeLevel: (value: string) => {
      setLevelFilter(value)
      navigateWithFilters({
        articleTypeId,
        articleLevelId: value || undefined,
      })
    },
    changeType: (value: string) => {
      setTypeFilter(value)
      navigateWithFilters({
        articleTypeId: value || undefined,
        articleLevelId,
      })
    },
    inContent,
    levelFilter,
    levelOptions,
    search,
    setInContent,
    setSearch,
    settledSearch,
    typeFilter,
    typeOptions,
  }
}

export type WorkspaceFiltersController = ReturnType<typeof useWorkspaceFilters>

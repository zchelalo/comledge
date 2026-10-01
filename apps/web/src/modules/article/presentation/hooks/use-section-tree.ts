import { useQueries } from '@tanstack/react-query'
import { useCallback, useMemo, useState } from 'react'
import { sectionListQueryOptions } from '@/modules/article/application/sections'
import type { Section } from '@/modules/article/domain/types'

export type SectionTreeRow =
  | { depth: number; kind: 'section'; section: Section }
  | { depth: number; kind: 'more'; parentId: string }

export type SectionChildState = {
  error: boolean
  fetched: boolean
  loading: boolean
  nextCursor?: string
  refetch: () => Promise<unknown>
  sections: Section[]
}

type ChildRequest = { cursor: string; parentId: string }

const noSections: Section[] = []

export function useSectionTree({
  sections,
  searching,
}: {
  sections?: Section[]
  searching: boolean
}) {
  const items = sections ?? noSections
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [childPages, setChildPages] = useState<Record<string, string[]>>({})

  const childRequests = useMemo<ChildRequest[]>(
    () =>
      Object.entries(childPages).flatMap(([parentId, cursors]) =>
        cursors.map((cursor) => ({ cursor, parentId })),
      ),
    [childPages],
  )
  const childQueries = useQueries({
    queries: childRequests.map(({ cursor, parentId }) => ({
      ...sectionListQueryOptions({
        cursor: cursor || undefined,
        limit: 100,
        parentId,
      }),
      enabled: !searching && expanded.has(parentId),
    })),
  })
  const childrenByParent = useMemo(() => {
    const result = new Map<string, SectionChildState>()
    childRequests.forEach((request, index) => {
      const query = childQueries[index]
      const current = result.get(request.parentId) ?? {
        error: false,
        fetched: false,
        loading: false,
        refetch: async () => undefined,
        sections: [],
      }
      current.loading ||= query.isLoading
      current.error ||= query.isError
      current.fetched ||= query.isFetched
      current.sections.push(...(query.data?.sections ?? []))
      current.nextCursor =
        query.isError || query.isLoading
          ? undefined
          : query.data?.meta.next_cursor
      if (query.isError) {
        const previousRefetch = current.refetch
        current.refetch = async () => {
          await previousRefetch()
          await query.refetch()
        }
      }
      result.set(request.parentId, current)
    })
    return result
  }, [childQueries, childRequests])

  const rows = useMemo<SectionTreeRow[]>(() => {
    if (searching) {
      return items.map((section) => ({
        depth: 0,
        kind: 'section' as const,
        section,
      }))
    }
    const visible: SectionTreeRow[] = []
    const append = (
      section: Section,
      depth: number,
      ancestors: Set<string>,
    ) => {
      visible.push({ depth, kind: 'section', section })
      if (!expanded.has(section.id) || ancestors.has(section.id)) return
      const state = childrenByParent.get(section.id)
      if (!state) return
      const nextAncestors = new Set(ancestors).add(section.id)
      state.sections.forEach((child) => {
        append(child, depth + 1, nextAncestors)
      })
      if (state.nextCursor) {
        visible.push({ depth: depth + 1, kind: 'more', parentId: section.id })
      }
    }
    items.forEach((section) => {
      append(section, 0, new Set())
    })
    return visible
  }, [childrenByParent, expanded, items, searching])

  const toggle = useCallback((id: string) => {
    setExpanded((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
    setChildPages((current) =>
      current[id] ? current : { ...current, [id]: [''] },
    )
  }, [])

  const loadMore = useCallback(
    (parentId: string) => {
      const cursor = childrenByParent.get(parentId)?.nextCursor
      if (!cursor) return
      setChildPages((current) => ({
        ...current,
        [parentId]: current[parentId]?.includes(cursor)
          ? current[parentId]
          : [...(current[parentId] ?? ['']), cursor],
      }))
    },
    [childrenByParent],
  )

  const collapseAll = useCallback(() => setExpanded(new Set()), [])

  return { childrenByParent, collapseAll, expanded, loadMore, rows, toggle }
}

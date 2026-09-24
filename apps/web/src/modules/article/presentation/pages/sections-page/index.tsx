import { useQueries } from '@tanstack/react-query'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import type { ColumnDef } from '@tanstack/react-table'
import clsx from 'clsx'
import { format } from 'date-fns'
import { enUS, es } from 'date-fns/locale'
import {
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Pencil,
  Plus,
  Search,
  Trash2,
} from 'lucide-react'
import {
  type CSSProperties,
  useCallback,
  useEffect,
  useMemo,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Skeleton } from '@/components/atoms/skeleton'
import { Text } from '@/components/atoms/text'
import { Dialog } from '@/components/molecules/dialog'
import { PageHeader } from '@/components/molecules/page-header'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'
import { DataTable } from '@/components/organisms/data-table'
import { Namespace } from '@/i18n/namespace'
import {
  sectionListQueryOptions,
  useDeleteSectionMutation,
  useSectionsQuery,
} from '@/modules/article/application/sections'
import type { Section } from '@/modules/article/domain/types'
import { sectionErrorMessageKey } from '@/modules/article/presentation/utils/section-errors'
import { toast } from '@/shared/utils/toast'
import styles from './sections-page.module.css'

type TreeRow =
  | { depth: number; kind: 'section'; section: Section }
  | { depth: number; kind: 'more'; parentId: string }

type ChildRequest = { cursor: string; parentId: string }

export function SectionsPage() {
  const { i18n, t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const params = useRouterState({
    select: (state) =>
      state.location.search as {
        cursor?: string
        limit?: number
        q?: string
      },
  })
  const limit = params.limit ?? 20
  const searching = Boolean(params.q)
  const [search, setSearch] = useState(params.q ?? '')
  const [pageLimit, setPageLimit] = useState(String(limit))
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [childPages, setChildPages] = useState<Record<string, string[]>>({})
  const [pending, setPending] = useState<Section>()
  const sections = useSectionsQuery({
    cursor: params.cursor,
    limit,
    scope: searching ? 'all' : undefined,
    search: params.q,
  })
  const remove = useDeleteSectionMutation()

  useEffect(() => setSearch(params.q ?? ''), [params.q])
  useEffect(() => setPageLimit(String(limit)), [limit])
  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = search.trim() || undefined
      if (next !== params.q) {
        setExpanded(new Set())
        void navigate({
          to: '/sections',
          search: { cursor: undefined, limit, q: next },
        })
      }
    }, 300)
    return () => window.clearTimeout(timer)
  }, [limit, navigate, params.q, search])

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
    const result = new Map<
      string,
      {
        error: boolean
        fetched: boolean
        loading: boolean
        nextCursor?: string
        refetch: () => Promise<unknown>
        sections: Section[]
      }
    >()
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

  const rows = useMemo<TreeRow[]>(() => {
    if (searching) {
      return (sections.data?.sections ?? []).map((section) => ({
        depth: 0,
        kind: 'section' as const,
        section,
      }))
    }
    const visible: TreeRow[] = []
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
    ;(sections.data?.sections ?? []).forEach((section) => {
      append(section, 0, new Set())
    })
    return visible
  }, [childrenByParent, expanded, searching, sections.data?.sections])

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

  const columns = useMemo<Array<ColumnDef<TreeRow, unknown>>>(
    () => [
      {
        id: 'name',
        cell: ({ row }) => {
          const item = row.original
          if (item.kind === 'more') {
            return (
              <div
                className={styles.treeCell}
                style={
                  { '--tree-depth': Math.min(item.depth, 6) } as CSSProperties
                }
              >
                <span className={styles.disclosureSpacer} />
                <Button
                  appearance='outlined'
                  onClick={() => loadMore(item.parentId)}
                >
                  {t('sections.actions.showMore')}
                </Button>
              </div>
            )
          }
          const childState = childrenByParent.get(item.section.id)
          const isExpanded = expanded.has(item.section.id)
          const isKnownEmpty =
            Boolean(childState) &&
            childState?.fetched &&
            !childState?.loading &&
            !childState?.error &&
            childState?.sections.length === 0
          return (
            <div
              className={styles.treeCell}
              style={
                { '--tree-depth': Math.min(item.depth, 6) } as CSSProperties
              }
            >
              {searching || !item.section.has_children || isKnownEmpty ? (
                <span className={styles.disclosureSpacer} />
              ) : (
                <button
                  type='button'
                  className={styles.disclosure}
                  aria-expanded={isExpanded}
                  aria-label={t(
                    isExpanded
                      ? 'sections.actions.collapse'
                      : 'sections.actions.expand',
                    { name: item.section.name },
                  )}
                  aria-busy={childState?.loading || undefined}
                  disabled={childState?.loading}
                  onClick={() => toggle(item.section.id)}
                >
                  {isExpanded ? <ChevronDown /> : <ChevronRight />}
                </button>
              )}
              <div className={styles.identity}>
                <Text typographyWeight='medium'>{item.section.name}</Text>
                {item.section.description ? (
                  <Text className={styles.muted} typographySize='small'>
                    {item.section.description}
                  </Text>
                ) : null}
                {childState?.loading && isExpanded ? (
                  <Skeleton className={styles.childSkeleton} />
                ) : null}
                {childState?.error && isExpanded ? (
                  <>
                    <Text className={styles.muted} typographySize='small'>
                      {t('sections.feedback.loadFailed')}
                    </Text>
                    <Button
                      appearance='outlined'
                      onClick={() => void childState.refetch()}
                    >
                      {t('sections.actions.retry')}
                    </Button>
                  </>
                ) : null}
              </div>
            </div>
          )
        },
        header: t('sections.table.name'),
      },
      {
        id: 'slug',
        cell: ({ row }) =>
          row.original.kind === 'section' ? (
            <Text className={styles.muted}>{row.original.section.slug}</Text>
          ) : null,
        header: t('sections.table.slug'),
      },
      {
        id: 'sort_order',
        cell: ({ row }) =>
          row.original.kind === 'section' ? (
            <Text className={styles.muted}>
              {row.original.section.sort_order}
            </Text>
          ) : null,
        header: t('sections.table.sortOrder'),
      },
      {
        id: 'created_at',
        cell: ({ row }) =>
          row.original.kind === 'section' ? (
            <Text className={styles.muted}>
              {format(new Date(row.original.section.created_at), 'PP', {
                locale: i18n.language.startsWith('es') ? es : enUS,
              })}
            </Text>
          ) : null,
        header: t('sections.table.created'),
      },
      {
        id: 'actions',
        cell: ({ row }) => {
          if (row.original.kind !== 'section') return null
          const section = row.original.section
          return (
            <RowActionsMenu
              label={t('sections.actions.open', { name: section.name })}
            >
              <button
                type='button'
                role='menuitem'
                onClick={() =>
                  void navigate({
                    params: { sectionSlug: section.slug },
                    to: '/sections/$sectionSlug',
                  })
                }
              >
                <Pencil /> {t('sections.actions.edit')}
              </button>
              <button
                type='button'
                role='menuitem'
                onClick={() =>
                  void navigate({
                    to: '/sections/new',
                    search: { parent: section.id },
                  })
                }
              >
                <Plus /> {t('sections.actions.createChild')}
              </button>
              <button
                type='button'
                role='menuitem'
                onClick={() => setPending(section)}
              >
                <Trash2 /> {t('sections.actions.delete')}
              </button>
            </RowActionsMenu>
          )
        },
        header: '',
      },
    ],
    [
      childrenByParent,
      expanded,
      i18n.language,
      loadMore,
      navigate,
      searching,
      t,
      toggle,
    ],
  )

  const confirmDelete = async () => {
    if (!pending) return
    try {
      await remove.mutateAsync(pending.id)
      toast.success(t('sections.feedback.deleted'))
      setPending(undefined)
    } catch (error) {
      toast.error(t(sectionErrorMessageKey(error)))
    }
  }

  const applyPageLimit = () => {
    const parsed = Number.parseInt(pageLimit, 10)
    const next =
      Number.isInteger(parsed) && parsed >= 1 && parsed <= 100 ? parsed : 20
    setPageLimit(String(next))
    if (next !== limit) {
      setExpanded(new Set())
      void navigate({
        to: '/sections',
        search: { cursor: undefined, limit: next, q: params.q },
      })
    }
  }

  return (
    <main className={styles.root}>
      <PageHeader
        title={t('sections.list.title')}
        description={t('sections.list.description')}
        actions={
          <Button
            variant='default'
            onClick={() =>
              void navigate({
                to: '/sections/new',
                search: { parent: undefined },
              })
            }
          >
            <Plus /> {t('sections.actions.create')}
          </Button>
        }
      />
      <section className={styles.content}>
        <InputText
          className={styles.search}
          iconStart={<Search />}
          type='search'
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder={t('sections.list.searchPlaceholder')}
          aria-label={t('sections.list.searchLabel')}
        />
        {searching ? (
          <Text
            className={styles.summary}
            typographySize='small'
            aria-live='polite'
          >
            {t('sections.list.searchSummary')}
          </Text>
        ) : null}
        {sections.isError ? (
          <div className={styles.error} role='alert'>
            <Text typographyWeight='medium'>
              {t('sections.feedback.loadFailed')}
            </Text>
            <Button
              appearance='outlined'
              onClick={() => void sections.refetch()}
            >
              {t('sections.actions.retry')}
            </Button>
          </div>
        ) : (
          <div
            className={clsx(
              styles.tableRegion,
              sections.isFetching && !sections.isLoading && styles.isRefreshing,
            )}
          >
            <DataTable
              columns={columns}
              data={rows}
              emptyMessage={t('sections.list.empty')}
              loading={sections.isLoading}
            />
          </div>
        )}
        <footer className={styles.pagination}>
          <div className={styles.pageSize}>
            <label htmlFor='sections-page-limit'>
              {t('sections.list.pageSizeLabel')}
            </label>
            <InputText
              id='sections-page-limit'
              type='number'
              min={1}
              max={100}
              value={pageLimit}
              onChange={(event) => setPageLimit(event.target.value)}
              onBlur={applyPageLimit}
              onKeyDown={(event) => {
                if (event.key === 'Enter') event.currentTarget.blur()
              }}
              aria-label={t('sections.list.pageSizeLabel')}
            />
          </div>
          <div className={styles.pageButtons}>
            <Button
              appearance='outlined'
              aria-label={t('sections.actions.previous')}
              disabled={!sections.data?.meta.prev_cursor}
              onClick={() => {
                setExpanded(new Set())
                void navigate({
                  to: '/sections',
                  search: {
                    cursor: sections.data?.meta.prev_cursor,
                    limit,
                    q: params.q,
                  },
                })
              }}
            >
              <ChevronLeft />
            </Button>
            <Button
              appearance='outlined'
              aria-label={t('sections.actions.next')}
              disabled={!sections.data?.meta.next_cursor}
              onClick={() => {
                setExpanded(new Set())
                void navigate({
                  to: '/sections',
                  search: {
                    cursor: sections.data?.meta.next_cursor,
                    limit,
                    q: params.q,
                  },
                })
              }}
            >
              <ChevronRight />
            </Button>
          </div>
        </footer>
      </section>
      <Dialog
        open={Boolean(pending)}
        onClose={() => setPending(undefined)}
        title={t('sections.confirm.delete.title')}
        description={t('sections.confirm.delete.description', {
          name: pending?.name,
        })}
      >
        <div className={styles.dialogActions}>
          <Button appearance='outlined' onClick={() => setPending(undefined)}>
            {t('sections.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={remove.isPending}
            onClick={() => void confirmDelete()}
          >
            {t('sections.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </main>
  )
}

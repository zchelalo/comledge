import { useNavigate, useRouterState } from '@tanstack/react-router'
import clsx from 'clsx'
import { ChevronLeft, ChevronRight, Plus, Search } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Dialog } from '@/components/molecules/dialog'
import { PageHeader } from '@/components/molecules/page-header'
import { DataTable } from '@/components/organisms/data-table'
import { Namespace } from '@/i18n/namespace'
import {
  useDeleteSectionMutation,
  useSectionsQuery,
} from '@/modules/article/application/sections'
import type { Section } from '@/modules/article/domain/types'
import { buildSectionColumns } from '@/modules/article/presentation/components/section-tree'
import { useSectionTree } from '@/modules/article/presentation/hooks/use-section-tree'
import { sectionErrorMessageKey } from '@/modules/article/presentation/utils/section-errors'
import { toast } from '@/shared/utils/toast'
import styles from './sections-page.module.css'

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
  const [pending, setPending] = useState<Section>()
  const sections = useSectionsQuery({
    cursor: params.cursor,
    limit,
    scope: searching ? 'all' : undefined,
    search: params.q,
  })
  const { childrenByParent, collapseAll, expanded, loadMore, rows, toggle } =
    useSectionTree({
      sections: sections.data?.sections,
      searching,
    })
  const remove = useDeleteSectionMutation()

  useEffect(() => setSearch(params.q ?? ''), [params.q])
  useEffect(() => setPageLimit(String(limit)), [limit])
  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = search.trim() || undefined
      if (next !== params.q) {
        collapseAll()
        void navigate({
          to: '/sections',
          search: { cursor: undefined, limit, q: next },
        })
      }
    }, 300)
    return () => window.clearTimeout(timer)
  }, [collapseAll, limit, navigate, params.q, search])

  const columns = useMemo(
    () =>
      buildSectionColumns({
        childrenByParent,
        expanded,
        language: i18n.language,
        loadMore,
        onCreateChild: (section) =>
          void navigate({
            to: '/sections/new',
            search: { parent: section.id },
          }),
        onDelete: setPending,
        onEdit: (section) =>
          void navigate({
            params: { sectionSlug: section.slug },
            to: '/sections/$sectionSlug',
          }),
        searching,
        t,
        toggle,
      }),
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
      collapseAll()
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
              disabled={!sections.data?.meta.prevCursor}
              onClick={() => {
                collapseAll()
                void navigate({
                  to: '/sections',
                  search: {
                    cursor: sections.data?.meta.prevCursor,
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
              disabled={!sections.data?.meta.nextCursor}
              onClick={() => {
                collapseAll()
                void navigate({
                  to: '/sections',
                  search: {
                    cursor: sections.data?.meta.nextCursor,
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
        dismissible={!remove.isPending}
        open={Boolean(pending)}
        onClose={() => setPending(undefined)}
        title={t('sections.confirm.delete.title')}
        description={t('sections.confirm.delete.description', {
          name: pending?.name,
        })}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={remove.isPending}
            onClick={() => setPending(undefined)}
          >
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

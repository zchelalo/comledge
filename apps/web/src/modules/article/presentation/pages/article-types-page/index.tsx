import { useNavigate, useRouterState } from '@tanstack/react-router'
import type { ColumnDef } from '@tanstack/react-table'
import clsx from 'clsx'
import { format } from 'date-fns'
import { enUS, es } from 'date-fns/locale'
import {
  ChevronLeft,
  ChevronRight,
  Pencil,
  Plus,
  Search,
  Trash2,
} from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Dialog } from '@/components/molecules/dialog'
import { PageHeader } from '@/components/molecules/page-header'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'
import { DataTable } from '@/components/organisms/data-table'
import { Namespace } from '@/i18n/namespace'
import {
  useArticleTypesQuery,
  useDeleteArticleTypeMutation,
} from '@/modules/article/application/catalogs'
import type { ArticleType } from '@/modules/article/domain/types'
import { catalogErrorMessageKey } from '@/modules/article/presentation/utils/catalog-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-types-page.module.css'

export function ArticleTypesPage() {
  const { i18n, t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const params = useRouterState({
    select: (state) =>
      state.location.search as { cursor?: string; limit?: number; q?: string },
  })
  const limit = params.limit ?? 20
  const [search, setSearch] = useState(params.q ?? '')
  const [pageLimit, setPageLimit] = useState(String(limit))
  const [pending, setPending] = useState<ArticleType>()
  const query = useArticleTypesQuery({
    cursor: params.cursor,
    limit,
    search: params.q,
  })
  const remove = useDeleteArticleTypeMutation()

  useEffect(() => setSearch(params.q ?? ''), [params.q])
  useEffect(() => setPageLimit(String(limit)), [limit])
  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = search.trim() || undefined
      if (next !== params.q)
        void navigate({
          to: '/article-types',
          search: { cursor: undefined, limit, q: next },
        })
    }, 300)
    return () => window.clearTimeout(timer)
  }, [limit, navigate, params.q, search])

  const columns = useMemo<Array<ColumnDef<ArticleType, unknown>>>(
    () => [
      {
        accessorKey: 'name',
        header: t('articleTypes.table.name'),
        cell: ({ row }) => (
          <div className={styles.identity}>
            <Text typographyWeight='medium'>{row.original.name}</Text>
            {row.original.description ? (
              <Text className={styles.muted} typographySize='small'>
                {row.original.description}
              </Text>
            ) : null}
          </div>
        ),
      },
      {
        accessorKey: 'key',
        header: t('articleTypes.table.key'),
        cell: ({ getValue }) => (
          <Text className={styles.muted}>{String(getValue())}</Text>
        ),
      },
      {
        accessorKey: 'createdAt',
        header: t('articleTypes.table.created'),
        cell: ({ getValue }) => (
          <Text className={styles.muted}>
            {format(new Date(String(getValue())), 'PP', {
              locale: i18n.language.startsWith('es') ? es : enUS,
            })}
          </Text>
        ),
      },
      {
        id: 'actions',
        header: '',
        cell: ({ row }) => (
          <RowActionsMenu
            label={t('articleTypes.actions.open', { name: row.original.name })}
          >
            <button
              type='button'
              role='menuitem'
              onClick={() =>
                void navigate({
                  params: { typeKey: row.original.key },
                  to: '/article-types/$typeKey',
                })
              }
            >
              <Pencil /> {t('articleTypes.actions.edit')}
            </button>
            <button
              type='button'
              role='menuitem'
              onClick={() => setPending(row.original)}
            >
              <Trash2 /> {t('articleTypes.actions.delete')}
            </button>
          </RowActionsMenu>
        ),
      },
    ],
    [i18n.language, navigate, t],
  )

  const confirmDelete = async () => {
    if (!pending) return
    try {
      await remove.mutateAsync(pending.id)
      toast.success(t('articleTypes.feedback.deleted'))
      setPending(undefined)
    } catch (error) {
      toast.error(t(catalogErrorMessageKey(error, 'articleTypes')))
    }
  }
  const applyPageLimit = () => {
    const parsed = Number.parseInt(pageLimit, 10)
    const next =
      Number.isInteger(parsed) && parsed >= 1 && parsed <= 100 ? parsed : 20
    setPageLimit(String(next))
    if (next !== limit)
      void navigate({
        to: '/article-types',
        search: { cursor: undefined, limit: next, q: params.q },
      })
  }

  return (
    <main className={styles.root}>
      <PageHeader
        title={t('articleTypes.list.title')}
        description={t('articleTypes.list.description')}
        actions={
          <Button
            variant='default'
            onClick={() => void navigate({ to: '/article-types/new' })}
          >
            <Plus /> {t('articleTypes.actions.create')}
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
          placeholder={t('articleTypes.list.searchPlaceholder')}
          aria-label={t('articleTypes.list.searchLabel')}
        />
        {query.isError ? (
          <div className={styles.error} role='alert'>
            <Text typographyWeight='medium'>
              {t('articleTypes.feedback.loadFailed')}
            </Text>
            <Button appearance='outlined' onClick={() => void query.refetch()}>
              {t('articleTypes.actions.retry')}
            </Button>
          </div>
        ) : (
          <div
            className={clsx(
              styles.tableRegion,
              query.isFetching && !query.isLoading && styles.isRefreshing,
            )}
          >
            <DataTable
              columns={columns}
              data={query.data?.articleTypes ?? []}
              emptyMessage={t('articleTypes.list.empty')}
              loading={query.isLoading}
            />
          </div>
        )}
        <footer className={styles.pagination}>
          <div className={styles.pageSize}>
            <label htmlFor='article-types-limit'>
              {t('articleTypes.list.pageSizeLabel')}
            </label>
            <InputText
              id='article-types-limit'
              type='number'
              min={1}
              max={100}
              value={pageLimit}
              onChange={(event) => setPageLimit(event.target.value)}
              onBlur={applyPageLimit}
              onKeyDown={(event) => {
                if (event.key === 'Enter') event.currentTarget.blur()
              }}
              aria-label={t('articleTypes.list.pageSizeLabel')}
            />
          </div>
          <div className={styles.pageButtons}>
            <Button
              appearance='outlined'
              aria-label={t('articleTypes.actions.previous')}
              disabled={!query.data?.meta.prevCursor}
              onClick={() =>
                void navigate({
                  to: '/article-types',
                  search: {
                    cursor: query.data?.meta.prevCursor,
                    limit,
                    q: params.q,
                  },
                })
              }
            >
              <ChevronLeft />
            </Button>
            <Button
              appearance='outlined'
              aria-label={t('articleTypes.actions.next')}
              disabled={!query.data?.meta.nextCursor}
              onClick={() =>
                void navigate({
                  to: '/article-types',
                  search: {
                    cursor: query.data?.meta.nextCursor,
                    limit,
                    q: params.q,
                  },
                })
              }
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
        title={t('articleTypes.confirm.delete.title')}
        description={t('articleTypes.confirm.delete.description', {
          name: pending?.name,
        })}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={remove.isPending}
            onClick={() => setPending(undefined)}
          >
            {t('articleTypes.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={remove.isPending}
            onClick={() => void confirmDelete()}
          >
            {t('articleTypes.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </main>
  )
}

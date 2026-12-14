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
  useDeleteRoleMutation,
  useRoleAdminQuery,
} from '@/modules/user/application/roles'
import type { Role } from '@/modules/user/domain/types'
import { roleErrorMessageKey } from '@/modules/user/presentation/utils/role-errors'
import { toast } from '@/shared/utils/toast'
import styles from './roles-page.module.css'

export function RolesPage() {
  const { i18n, t } = useTranslation(Namespace.User)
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
  const [search, setSearch] = useState(params.q ?? '')
  const [pageLimit, setPageLimit] = useState(String(limit))
  const [pending, setPending] = useState<Role>()
  const roles = useRoleAdminQuery({
    cursor: params.cursor,
    limit,
    search: params.q,
  })
  const remove = useDeleteRoleMutation()

  useEffect(() => setSearch(params.q ?? ''), [params.q])
  useEffect(() => setPageLimit(String(limit)), [limit])
  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = search.trim() || undefined
      if (next !== params.q) {
        void navigate({
          to: '/roles',
          search: { cursor: undefined, limit, q: next },
        })
      }
    }, 300)
    return () => window.clearTimeout(timer)
  }, [limit, navigate, params.q, search])

  const columns = useMemo<Array<ColumnDef<Role, unknown>>>(
    () => [
      {
        accessorKey: 'name',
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
        header: t('roles.table.name'),
      },
      {
        accessorKey: 'key',
        cell: ({ getValue }) => (
          <Text className={styles.muted}>{String(getValue())}</Text>
        ),
        header: t('roles.table.key'),
      },
      {
        accessorKey: 'createdAt',
        cell: ({ getValue }) => (
          <Text className={styles.muted}>
            {format(new Date(String(getValue())), 'PP', {
              locale: i18n.language.startsWith('es') ? es : enUS,
            })}
          </Text>
        ),
        header: t('roles.table.created'),
      },
      {
        id: 'actions',
        cell: ({ row }) => (
          <RowActionsMenu
            label={t('roles.actions.open', { name: row.original.name })}
          >
            <button
              type='button'
              role='menuitem'
              onClick={() =>
                void navigate({
                  params: { roleKey: row.original.key },
                  to: '/roles/$roleKey',
                })
              }
            >
              <Pencil /> {t('roles.actions.edit')}
            </button>
            <button
              type='button'
              role='menuitem'
              onClick={() => setPending(row.original)}
            >
              <Trash2 /> {t('roles.actions.delete')}
            </button>
          </RowActionsMenu>
        ),
        header: '',
      },
    ],
    [i18n.language, navigate, t],
  )

  const confirmDelete = async () => {
    if (!pending) return
    try {
      await remove.mutateAsync(pending.id)
      toast.success(t('roles.feedback.deleted'))
      setPending(undefined)
    } catch (error) {
      toast.error(t(roleErrorMessageKey(error)))
    }
  }

  const applyPageLimit = () => {
    const parsed = Number.parseInt(pageLimit, 10)
    const next =
      Number.isInteger(parsed) && parsed >= 1 && parsed <= 100 ? parsed : 20
    setPageLimit(String(next))
    if (next !== limit) {
      void navigate({
        to: '/roles',
        search: { cursor: undefined, limit: next, q: params.q },
      })
    }
  }

  return (
    <main className={styles.root}>
      <PageHeader
        title={t('roles.list.title')}
        description={t('roles.list.description')}
        actions={
          <Button
            variant='default'
            onClick={() => void navigate({ to: '/roles/new' })}
          >
            <Plus /> {t('roles.actions.create')}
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
          placeholder={t('roles.list.searchPlaceholder')}
          aria-label={t('roles.list.searchLabel')}
        />
        {roles.isError ? (
          <div className={styles.error} role='alert'>
            <Text typographyWeight='medium'>
              {t('roles.feedback.loadFailed')}
            </Text>
            <Button appearance='outlined' onClick={() => void roles.refetch()}>
              {t('roles.actions.retry')}
            </Button>
          </div>
        ) : (
          <div
            className={clsx(
              styles.tableRegion,
              roles.isFetching && !roles.isLoading && styles.isRefreshing,
            )}
          >
            <DataTable
              columns={columns}
              data={roles.data?.roles ?? []}
              emptyMessage={t('roles.list.empty')}
              loading={roles.isLoading}
            />
          </div>
        )}
        <footer className={styles.pagination}>
          <div className={styles.pageSize}>
            <label htmlFor='roles-page-limit'>
              {t('roles.list.pageSizeLabel')}
            </label>
            <InputText
              id='roles-page-limit'
              type='number'
              min={1}
              max={100}
              value={pageLimit}
              onChange={(event) => setPageLimit(event.target.value)}
              onBlur={applyPageLimit}
              onKeyDown={(event) => {
                if (event.key === 'Enter') event.currentTarget.blur()
              }}
              aria-label={t('roles.list.pageSizeLabel')}
            />
          </div>
          <div className={styles.pageButtons}>
            <Button
              appearance='outlined'
              aria-label={t('roles.actions.previous')}
              disabled={!roles.data?.meta.prevCursor}
              onClick={() =>
                void navigate({
                  to: '/roles',
                  search: {
                    cursor: roles.data?.meta.prevCursor,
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
              aria-label={t('roles.actions.next')}
              disabled={!roles.data?.meta.nextCursor}
              onClick={() =>
                void navigate({
                  to: '/roles',
                  search: {
                    cursor: roles.data?.meta.nextCursor,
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
        title={t('roles.confirm.delete.title')}
        description={t('roles.confirm.delete.description', {
          name: pending?.name,
        })}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={remove.isPending}
            onClick={() => setPending(undefined)}
          >
            {t('roles.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={remove.isPending}
            onClick={() => void confirmDelete()}
          >
            {t('roles.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </main>
  )
}

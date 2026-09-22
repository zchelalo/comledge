import { useNavigate, useRouterState } from '@tanstack/react-router'
import type { ColumnDef } from '@tanstack/react-table'
import clsx from 'clsx'
import { format } from 'date-fns'
import { enUS, es } from 'date-fns/locale'
import {
  ChevronLeft,
  ChevronRight,
  ListFilter,
  Pencil,
  Power,
  PowerOff,
  Search,
  UserCheck,
  UserPlus,
  UserX,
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
import { useCurrentUserQuery } from '@/modules/user/application/current-user'
import {
  useDeactivateUserMutation,
  useRestoreUserMutation,
  useUsersQuery,
} from '@/modules/user/application/users'
import type { User } from '@/modules/user/domain/types'
import styles from '@/modules/user/presentation/pages/users-page/users-page.module.css'
import { userErrorMessageKey } from '@/modules/user/presentation/utils/user-errors'
import { toast } from '@/shared/utils/toast'

type UserStatus = 'active' | 'inactive'

type PendingAction = { type: 'deactivate' | 'restore'; user: User }

export function UsersPage() {
  const { i18n, t } = useTranslation(Namespace.User)
  const navigate = useNavigate()
  const searchParams = useRouterState({
    select: (state) =>
      state.location.search as {
        cursor?: string
        limit?: number
        q?: string
        status?: UserStatus
      },
  })
  const status = searchParams.status === 'inactive' ? 'inactive' : 'active'
  const limit = searchParams.limit ?? 20
  const [search, setSearch] = useState(searchParams.q ?? '')
  const [pageLimit, setPageLimit] = useState(String(limit))
  const [filtersOpen, setFiltersOpen] = useState(false)
  const [pendingAction, setPendingAction] = useState<PendingAction>()
  const currentUser = useCurrentUserQuery()
  const users = useUsersQuery({
    cursor: searchParams.cursor,
    limit,
    search: searchParams.q,
    status,
  })
  const deactivate = useDeactivateUserMutation()
  const restore = useRestoreUserMutation()

  useEffect(() => {
    setSearch(searchParams.q ?? '')
  }, [searchParams.q])

  useEffect(() => {
    setPageLimit(String(limit))
  }, [limit])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = search.trim() || undefined
      if (next !== searchParams.q) {
        void navigate({
          search: { cursor: undefined, limit, q: next, status },
          to: '/users',
        })
      }
    }, 300)
    return () => window.clearTimeout(timer)
  }, [limit, navigate, search, searchParams.q, status])

  const columns = useMemo<Array<ColumnDef<User, unknown>>>(
    () => [
      {
        accessorKey: 'display_name',
        cell: ({ row }) => (
          <div className={styles.identity}>
            <Text typographyWeight='medium'>
              {row.original.display_name || row.original.email}
            </Text>
            <Text className={styles.mobileEmail} typographySize='small'>
              {row.original.email}
            </Text>
          </div>
        ),
        header: t('table.name'),
      },
      {
        accessorKey: 'email',
        cell: ({ getValue }) => <Text>{String(getValue())}</Text>,
        header: t('table.email'),
      },
      {
        accessorKey: 'created_at',
        cell: ({ getValue }) => (
          <Text className={styles.muted}>
            {format(new Date(String(getValue())), 'PP', {
              locale: i18n.language.startsWith('es') ? es : enUS,
            })}
          </Text>
        ),
        header: t('table.created'),
      },
      {
        id: 'status',
        cell: () => (
          <Text className={styles.muted}>{t(`state.${status}`)}</Text>
        ),
        header: t('table.status'),
      },
      {
        id: 'actions',
        cell: ({ row }) => (
          <RowActionsMenu
            label={t('actions.open', { name: row.original.display_name })}
          >
            <button
              type='button'
              role='menuitem'
              onClick={() =>
                void navigate({
                  params: { userId: row.original.id },
                  to: '/users/$userId',
                })
              }
            >
              <Pencil /> {t('actions.edit')}
            </button>
            {status === 'active' && row.original.id !== currentUser.data?.id ? (
              <button
                type='button'
                role='menuitem'
                onClick={() =>
                  setPendingAction({ type: 'deactivate', user: row.original })
                }
              >
                <PowerOff /> {t('actions.deactivate')}
              </button>
            ) : null}
            {status === 'inactive' ? (
              <button
                type='button'
                role='menuitem'
                onClick={() =>
                  setPendingAction({ type: 'restore', user: row.original })
                }
              >
                <Power /> {t('actions.restore')}
              </button>
            ) : null}
          </RowActionsMenu>
        ),
        header: '',
      },
    ],
    [currentUser.data?.id, i18n.language, navigate, status, t],
  )

  const confirmAction = async () => {
    if (!pendingAction) return
    try {
      if (pendingAction.type === 'deactivate') {
        await deactivate.mutateAsync(pendingAction.user.id)
        toast.success(t('feedback.deactivated'))
      } else {
        await restore.mutateAsync(pendingAction.user.id)
        toast.success(t('feedback.restored'))
      }
      setPendingAction(undefined)
    } catch (error) {
      toast.error(t(userErrorMessageKey(error)))
    }
  }

  const selectStatus = (value: UserStatus) => {
    setFiltersOpen(false)
    if (value === status) return

    void navigate({
      search: {
        cursor: undefined,
        limit,
        q: searchParams.q,
        status: value,
      },
      to: '/users',
    })
  }

  const applyPageLimit = () => {
    const parsed = Number.parseInt(pageLimit, 10)
    const nextLimit =
      Number.isInteger(parsed) && parsed >= 1 && parsed <= 100 ? parsed : 20
    setPageLimit(String(nextLimit))
    if (nextLimit === limit) return
    void navigate({
      search: {
        cursor: undefined,
        limit: nextLimit,
        q: searchParams.q,
        status,
      },
      to: '/users',
    })
  }

  const renderStatusSwitch = () => (
    <fieldset className={styles.statusSwitch}>
      <legend>{t('list.statusLabel')}</legend>
      {(['active', 'inactive'] as const).map((value) => (
        <button
          key={value}
          type='button'
          className={status === value ? styles.isActive : undefined}
          aria-pressed={status === value}
          onClick={() => selectStatus(value)}
        >
          {value === 'active' ? <UserCheck /> : <UserX />}
          {t(`status.${value}`)}
        </button>
      ))}
    </fieldset>
  )

  return (
    <main className={styles.root}>
      <PageHeader
        title={t('list.title')}
        description={t('list.description')}
        actions={
          <Button
            variant='default'
            onClick={() => void navigate({ to: '/users/new' })}
          >
            <UserPlus /> {t('actions.create')}
          </Button>
        }
      />
      <section className={styles.content}>
        <div className={styles.toolbar}>
          <div className={styles.filterCluster}>
            <InputText
              className={styles.searchInput}
              iconStart={<Search />}
              type='search'
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder={t('list.searchPlaceholder')}
              aria-label={t('list.searchLabel')}
            />
            <div className={styles.desktopStatus}>{renderStatusSwitch()}</div>
          </div>
          <Button
            className={styles.mobileFilterButton}
            appearance='outlined'
            variant='default'
            aria-label={t('list.filters')}
            aria-haspopup='dialog'
            aria-expanded={filtersOpen}
            onClick={() => setFiltersOpen(true)}
          >
            <ListFilter />
            {status === 'inactive' ? (
              <span className={styles.filterIndicator} aria-hidden='true' />
            ) : null}
          </Button>
        </div>
        <Text
          className={styles.filterSummary}
          typographySize='small'
          aria-live='polite'
        >
          {t(
            status === 'active' ? 'list.showingActive' : 'list.showingInactive',
          )}
        </Text>
        {users.isError ? (
          <div className={styles.error} role='alert'>
            <Text typographyWeight='medium'>{t('feedback.loadFailed')}</Text>
            <Button appearance='outlined' onClick={() => void users.refetch()}>
              {t('actions.retry')}
            </Button>
          </div>
        ) : (
          <div
            className={clsx(
              styles.tableRegion,
              users.isFetching && !users.isLoading && styles.isRefreshing,
            )}
          >
            <DataTable
              columns={columns}
              data={users.data?.users ?? []}
              emptyMessage={t('list.empty')}
              loading={users.isLoading}
            />
          </div>
        )}
        <footer className={styles.pagination}>
          <div className={styles.pageSizeControl}>
            <label htmlFor='users-page-limit'>{t('list.pageSizeLabel')}</label>
            <InputText
              id='users-page-limit'
              type='number'
              min={1}
              max={100}
              value={pageLimit}
              onChange={(event) => setPageLimit(event.target.value)}
              onBlur={applyPageLimit}
              onKeyDown={(event) => {
                if (event.key === 'Enter') event.currentTarget.blur()
              }}
              aria-label={t('list.pageSizeLabel')}
            />
          </div>
          <div>
            <Button
              className={styles.paginationButton}
              appearance='outlined'
              disabled={!users.data?.meta.prev_cursor}
              aria-label={t('actions.previous')}
              onClick={() =>
                void navigate({
                  search: {
                    cursor: users.data?.meta.prev_cursor,
                    limit,
                    q: searchParams.q,
                    status,
                  },
                  to: '/users',
                })
              }
            >
              <ChevronLeft />
            </Button>
            <Button
              className={styles.paginationButton}
              appearance='outlined'
              disabled={!users.data?.meta.next_cursor}
              aria-label={t('actions.next')}
              onClick={() =>
                void navigate({
                  search: {
                    cursor: users.data?.meta.next_cursor,
                    limit,
                    q: searchParams.q,
                    status,
                  },
                  to: '/users',
                })
              }
            >
              <ChevronRight />
            </Button>
          </div>
        </footer>
      </section>
      <Dialog
        open={filtersOpen}
        onClose={() => setFiltersOpen(false)}
        title={t('list.filtersTitle')}
        description={t(
          status === 'active' ? 'list.showingActive' : 'list.showingInactive',
        )}
      >
        <div className={styles.filterDialog}>{renderStatusSwitch()}</div>
      </Dialog>
      <Dialog
        open={Boolean(pendingAction)}
        onClose={() => setPendingAction(undefined)}
        title={t(`confirm.${pendingAction?.type ?? 'deactivate'}.title`)}
        description={t(
          `confirm.${pendingAction?.type ?? 'deactivate'}.description`,
          {
            name: pendingAction?.user.display_name || pendingAction?.user.email,
          },
        )}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            onClick={() => setPendingAction(undefined)}
          >
            {t('actions.cancel')}
          </Button>
          <Button
            variant={
              pendingAction?.type === 'deactivate' ? 'danger' : 'default'
            }
            disabled={deactivate.isPending || restore.isPending}
            onClick={() => void confirmAction()}
          >
            {t(`actions.${pendingAction?.type ?? 'deactivate'}`)}
          </Button>
        </div>
      </Dialog>
    </main>
  )
}

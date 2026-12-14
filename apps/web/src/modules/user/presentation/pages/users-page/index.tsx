import { useNavigate, useRouterState } from '@tanstack/react-router'
import type { ColumnDef } from '@tanstack/react-table'
import clsx from 'clsx'
import { ListFilter, Search, UserCheck, UserPlus, UserX } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { PageHeader } from '@/components/molecules/page-header'
import { DataTable } from '@/components/organisms/data-table'
import { Namespace } from '@/i18n/namespace'
import { useCurrentUserQuery } from '@/modules/user/application/current-user'
import {
  useDeactivateUserMutation,
  useRestoreUserMutation,
  useUsersQuery,
} from '@/modules/user/application/users'
import type { User } from '@/modules/user/domain/types'
import { buildUserColumns } from '@/modules/user/presentation/pages/users-page/user-columns'
import { UserPageDialogs } from '@/modules/user/presentation/pages/users-page/user-dialogs'
import { UserPagination } from '@/modules/user/presentation/pages/users-page/user-pagination'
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
    () =>
      buildUserColumns({
        currentUserId: currentUser.data?.id,
        language: i18n.language,
        onDeactivate: (user) => setPendingAction({ type: 'deactivate', user }),
        onEdit: (id) =>
          void navigate({ params: { userId: id }, to: '/users/$userId' }),
        onRestore: (user) => setPendingAction({ type: 'restore', user }),
        status,
        t,
      }),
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
        <UserPagination
          limit={limit}
          nextCursor={users.data?.meta.nextCursor}
          onApplyPageLimit={applyPageLimit}
          onNext={() =>
            void navigate({
              search: {
                cursor: users.data?.meta.nextCursor,
                limit,
                q: searchParams.q,
                status,
              },
              to: '/users',
            })
          }
          onPageLimitChange={setPageLimit}
          onPrevious={() =>
            void navigate({
              search: {
                cursor: users.data?.meta.prevCursor,
                limit,
                q: searchParams.q,
                status,
              },
              to: '/users',
            })
          }
          pageLimit={pageLimit}
          previousCursor={users.data?.meta.prevCursor}
          t={t}
        />
      </section>
      <UserPageDialogs
        filtersOpen={filtersOpen}
        onCloseConfirm={() => setPendingAction(undefined)}
        onCloseFilters={() => setFiltersOpen(false)}
        onConfirm={confirmAction}
        pending={deactivate.isPending || restore.isPending}
        pendingAction={pendingAction}
        status={status}
        statusSwitch={renderStatusSwitch()}
        t={t}
      />
    </main>
  )
}

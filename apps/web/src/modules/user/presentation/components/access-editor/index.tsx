import clsx from 'clsx'
import { ChevronLeft, ChevronRight, Search } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Select } from '@/components/molecules/select'
import { Namespace } from '@/i18n/namespace'
import {
  usePermissionCatalogQuery,
  useRoleCatalogQuery,
} from '@/modules/user/application/users'
import { Capability } from '@/modules/user/domain/capabilities'
import type { PermissionEffect } from '@/modules/user/domain/types'
import styles from '@/modules/user/presentation/components/access-editor/access-editor.module.css'

const catalogLimit = 5

function useCatalogMinHeight(
  search: string,
  itemCount: number,
  isPlaceholderData: boolean,
) {
  const listRef = useRef<HTMLDivElement>(null)
  const [isDesktop, setIsDesktop] = useState(() =>
    typeof window === 'undefined'
      ? true
      : window.matchMedia('(min-width: 640px)').matches,
  )
  const [measurement, setMeasurement] = useState<{
    height: number
    search: string
  }>()

  useEffect(() => {
    const media = window.matchMedia('(min-width: 640px)')
    const update = () => setIsDesktop(media.matches)
    update()
    media.addEventListener('change', update)
    return () => media.removeEventListener('change', update)
  }, [])

  useEffect(() => {
    if (!isDesktop) setMeasurement(undefined)
  }, [isDesktop])

  useLayoutEffect(() => {
    if (
      !isDesktop ||
      isPlaceholderData ||
      itemCount < catalogLimit ||
      !listRef.current
    ) {
      return
    }
    const height = listRef.current.getBoundingClientRect().height
    setMeasurement((current) => ({
      height:
        current?.search === search ? Math.max(current.height, height) : height,
      search,
    }))
  }, [isDesktop, isPlaceholderData, itemCount, search])

  return {
    listRef,
    minHeight:
      isDesktop && measurement?.search === search
        ? measurement.height
        : undefined,
  }
}

export function AccessEditor({
  capabilities,
  disabled,
  onPermissionChange,
  onRoleChange,
  permissionEffects,
  roleIds,
}: {
  capabilities?: readonly string[]
  disabled?: boolean
  onPermissionChange: (
    permissionId: string,
    effect: PermissionEffect | 'unset',
  ) => void
  onRoleChange: (roleId: string, assigned: boolean) => void
  permissionEffects: Record<string, PermissionEffect | undefined>
  roleIds: ReadonlySet<string>
}) {
  const { t } = useTranslation(Namespace.User)
  const [roleSearchInput, setRoleSearchInput] = useState('')
  const [roleSearch, setRoleSearch] = useState('')
  const [roleCursor, setRoleCursor] = useState<string>()
  const [permissionSearchInput, setPermissionSearchInput] = useState('')
  const [permissionSearch, setPermissionSearch] = useState('')
  const [permissionCursor, setPermissionCursor] = useState<string>()
  const canManageSystemAdmin = capabilities?.includes(Capability.SystemAdmin)

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = roleSearchInput.trim()
      setRoleSearch((current) => {
        if (current !== next) setRoleCursor(undefined)
        return next
      })
    }, 300)
    return () => window.clearTimeout(timer)
  }, [roleSearchInput])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = permissionSearchInput.trim()
      setPermissionSearch((current) => {
        if (current !== next) setPermissionCursor(undefined)
        return next
      })
    }, 300)
    return () => window.clearTimeout(timer)
  }, [permissionSearchInput])

  const roles = useRoleCatalogQuery({
    cursor: roleCursor,
    limit: catalogLimit,
    search: roleSearch || undefined,
  })
  const permissions = usePermissionCatalogQuery({
    cursor: permissionCursor,
    limit: catalogLimit,
    search: permissionSearch || undefined,
  })
  const roleLayout = useCatalogMinHeight(
    roleSearch,
    roles.data?.roles.length ?? 0,
    roles.isPlaceholderData,
  )
  const permissionLayout = useCatalogMinHeight(
    permissionSearch,
    permissions.data?.permissions.length ?? 0,
    permissions.isPlaceholderData,
  )
  const visiblePermissions = permissions.data?.permissions
    .filter((permission) => permission.scopes.includes('global_user'))
    .filter(
      (permission) =>
        permission.key !== Capability.SystemAdmin || canManageSystemAdmin,
    )

  return (
    <div className={styles.root}>
      <section className={styles.section}>
        <div className={styles.heading}>
          <Title variant='h3' typographySize='large'>
            {t('access.rolesTitle')}
          </Title>
          <Text>{t('access.rolesDescription')}</Text>
        </div>
        <InputText
          iconStart={<Search />}
          type='search'
          value={roleSearchInput}
          onChange={(event) => setRoleSearchInput(event.target.value)}
          placeholder={t('access.searchRoles')}
          aria-label={t('access.searchRoles')}
        />
        {roles.isLoading ? <Text>{t('access.loading')}</Text> : null}
        {roles.isError ? (
          <Text role='alert' className={styles.error}>
            {t('access.loadFailed')}
          </Text>
        ) : null}
        {!roles.isLoading && roles.data?.roles.length === 0 ? (
          <Text className={styles.empty}>{t('access.noRoles')}</Text>
        ) : null}
        <div
          ref={roleLayout.listRef}
          className={clsx(
            styles.roles,
            roles.isFetching && !roles.isLoading && styles.isFetching,
          )}
          style={{ minHeight: roleLayout.minHeight }}
        >
          {roles.data?.roles.map((role) => (
            <label key={role.id} className={styles.role}>
              <input
                type='checkbox'
                checked={roleIds.has(role.id)}
                disabled={disabled}
                onChange={(event) =>
                  onRoleChange(role.id, event.target.checked)
                }
              />
              <span>
                <Text typographyWeight='medium'>{role.name}</Text>
                {role.description ? (
                  <Text typographySize='small' className={styles.muted}>
                    {role.description}
                  </Text>
                ) : null}
              </span>
            </label>
          ))}
        </div>
        <CatalogPagination
          ariaLabel={t('access.rolesPagination')}
          nextCursor={roles.data?.meta.next_cursor}
          previousCursor={roles.data?.meta.prev_cursor}
          onNext={() => setRoleCursor(roles.data?.meta.next_cursor)}
          onPrevious={() => setRoleCursor(roles.data?.meta.prev_cursor)}
          previousLabel={t('actions.previous')}
          nextLabel={t('actions.next')}
        />
      </section>
      <section className={styles.section}>
        <div className={styles.heading}>
          <Title variant='h3' typographySize='large'>
            {t('access.permissionsTitle')}
          </Title>
          <Text>{t('access.permissionsDescription')}</Text>
        </div>
        <InputText
          iconStart={<Search />}
          type='search'
          value={permissionSearchInput}
          onChange={(event) => setPermissionSearchInput(event.target.value)}
          placeholder={t('access.searchPermissions')}
          aria-label={t('access.searchPermissions')}
        />
        {permissions.isLoading ? <Text>{t('access.loading')}</Text> : null}
        {permissions.isError ? (
          <Text role='alert' className={styles.error}>
            {t('access.loadFailed')}
          </Text>
        ) : null}
        {!permissions.isLoading && visiblePermissions?.length === 0 ? (
          <Text className={styles.empty}>{t('access.noPermissions')}</Text>
        ) : null}
        <div
          ref={permissionLayout.listRef}
          className={clsx(
            styles.permissions,
            permissions.isFetching &&
              !permissions.isLoading &&
              styles.isFetching,
          )}
          style={{ minHeight: permissionLayout.minHeight }}
        >
          {visiblePermissions?.map((permission) => {
            const description =
              permission.description || t('access.unnamedPermission')
            return (
              <div key={permission.id} className={styles.permission}>
                <Text typographyWeight='medium'>{description}</Text>
                <Select
                  aria-label={description}
                  disabled={disabled}
                  options={[
                    { label: t('access.unset'), value: 'unset' },
                    { label: t('access.allow'), value: 'allow' },
                    ...(permission.key === Capability.SystemAdmin
                      ? []
                      : [{ label: t('access.deny'), value: 'deny' }]),
                  ]}
                  value={permissionEffects[permission.id] ?? 'unset'}
                  onChange={(value) =>
                    onPermissionChange(
                      permission.id,
                      value as PermissionEffect | 'unset',
                    )
                  }
                />
              </div>
            )
          })}
        </div>
        <CatalogPagination
          ariaLabel={t('access.permissionsPagination')}
          nextCursor={permissions.data?.meta.next_cursor}
          previousCursor={permissions.data?.meta.prev_cursor}
          onNext={() => setPermissionCursor(permissions.data?.meta.next_cursor)}
          onPrevious={() =>
            setPermissionCursor(permissions.data?.meta.prev_cursor)
          }
          previousLabel={t('actions.previous')}
          nextLabel={t('actions.next')}
        />
      </section>
    </div>
  )
}

function CatalogPagination({
  ariaLabel,
  nextCursor,
  nextLabel,
  onNext,
  onPrevious,
  previousCursor,
  previousLabel,
}: {
  ariaLabel: string
  nextCursor?: string
  nextLabel: string
  onNext: () => void
  onPrevious: () => void
  previousCursor?: string
  previousLabel: string
}) {
  if (!previousCursor && !nextCursor) return null

  return (
    <nav className={styles.pagination} aria-label={ariaLabel}>
      <Button
        appearance='outlined'
        aria-label={previousLabel}
        disabled={!previousCursor}
        onClick={onPrevious}
      >
        <ChevronLeft />
      </Button>
      <Button
        appearance='outlined'
        aria-label={nextLabel}
        disabled={!nextCursor}
        onClick={onNext}
      >
        <ChevronRight />
      </Button>
    </nav>
  )
}

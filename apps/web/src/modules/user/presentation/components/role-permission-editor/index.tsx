import clsx from 'clsx'
import { ChevronLeft, ChevronRight, Search } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Select } from '@/components/molecules/select'
import { Namespace } from '@/i18n/namespace'
import { usePermissionCatalogQuery } from '@/modules/user/application/roles'
import type { PermissionEffect } from '@/modules/user/domain/types'
import { permissionLabel } from '@/shared/i18n/permission-label'
import {
  catalogLimit,
  useCatalogMinHeight,
} from '@/shared/ui/catalog-min-height'
import styles from './role-permission-editor.module.css'

export function RolePermissionEditor({
  disabled,
  effects,
  onChange,
}: {
  disabled?: boolean
  effects: Record<string, PermissionEffect | undefined>
  onChange: (permissionId: string, effect: PermissionEffect | 'unset') => void
}) {
  const { t } = useTranslation(Namespace.User)
  const { t: tCommon } = useTranslation(Namespace.Common)
  const [input, setInput] = useState('')
  const [search, setSearch] = useState('')
  const [cursor, setCursor] = useState<string>()
  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearch((current) => {
        const next = input.trim()
        if (current !== next) setCursor(undefined)
        return next
      })
    }, 300)
    return () => window.clearTimeout(timer)
  }, [input])
  const permissions = usePermissionCatalogQuery({
    cursor,
    limit: catalogLimit,
    search: search || undefined,
  })
  const visible = permissions.data?.permissions.filter((item) =>
    item.scopes.includes('global_role'),
  )
  const layout = useCatalogMinHeight(
    search,
    permissions.data?.permissions.length ?? 0,
    permissions.isPlaceholderData,
    true,
  )

  return (
    <div className={styles.root}>
      <div className={styles.heading}>
        <Title variant='h3' typographySize='large'>
          {t('roles.permissions.title')}
        </Title>
        <Text>{t('roles.permissions.description')}</Text>
      </div>
      <InputText
        iconStart={<Search />}
        type='search'
        value={input}
        onChange={(event) => setInput(event.target.value)}
        placeholder={t('roles.permissions.search')}
        aria-label={t('roles.permissions.search')}
      />
      {permissions.isLoading ? (
        <Text>{t('roles.permissions.loading')}</Text>
      ) : null}
      {permissions.isError ? (
        <Text role='alert' className={styles.error}>
          {t('roles.permissions.loadFailed')}
        </Text>
      ) : null}
      {!permissions.isLoading && visible?.length === 0 ? (
        <Text className={styles.empty}>{t('roles.permissions.empty')}</Text>
      ) : null}
      <div
        ref={layout.listRef}
        className={clsx(
          styles.list,
          permissions.isFetching && !permissions.isLoading && styles.isFetching,
        )}
        style={{ minHeight: layout.minHeight }}
      >
        {visible?.map((permission) => (
          <div key={permission.id} className={styles.item}>
            {(() => {
              const label = permissionLabel(
                tCommon,
                permission.key,
                permission.description,
              )
              return (
                <>
                  <Text typographyWeight='medium'>{label}</Text>
                  <Select
                    aria-label={label}
                    disabled={disabled}
                    options={[
                      {
                        label: tCommon('permissionEffect.unset'),
                        value: 'unset',
                      },
                      {
                        label: tCommon('permissionEffect.allow'),
                        value: 'allow',
                      },
                      {
                        label: tCommon('permissionEffect.deny'),
                        value: 'deny',
                      },
                    ]}
                    value={effects[permission.id] ?? 'unset'}
                    onChange={(value) =>
                      onChange(
                        permission.id,
                        value as PermissionEffect | 'unset',
                      )
                    }
                  />
                </>
              )
            })()}
          </div>
        ))}
      </div>
      {permissions.data?.meta.nextCursor ||
      permissions.data?.meta.prevCursor ? (
        <nav
          className={styles.pagination}
          aria-label={t('roles.permissions.pagination')}
        >
          <Button
            appearance='outlined'
            aria-label={t('roles.actions.previous')}
            disabled={!permissions.data?.meta.prevCursor}
            onClick={() => setCursor(permissions.data?.meta.prevCursor)}
          >
            <ChevronLeft />
          </Button>
          <Button
            appearance='outlined'
            aria-label={t('roles.actions.next')}
            disabled={!permissions.data?.meta.nextCursor}
            onClick={() => setCursor(permissions.data?.meta.nextCursor)}
          >
            <ChevronRight />
          </Button>
        </nav>
      ) : null}
    </div>
  )
}

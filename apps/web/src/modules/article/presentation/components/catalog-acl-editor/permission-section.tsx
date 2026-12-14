import type { TFunction } from 'i18next'
import { ChevronLeft, ChevronRight, Search } from 'lucide-react'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Select } from '@/components/molecules/select'
import type { PermissionEffect } from '@/modules/article/domain/types'
import styles from '@/modules/article/presentation/components/catalog-acl-editor/catalog-acl-editor.module.css'
import type { PrincipalKind } from '@/modules/article/presentation/components/catalog-acl-editor/principal-section'
import { permissionLabel } from '@/shared/i18n/permission-label'

type PermissionItem = { description: string; id: string; key: string }

type PermissionQuery = {
  data?: { meta: { nextCursor?: string; prevCursor?: string } }
  isError: boolean
  isLoading: boolean
  isPlaceholderData: boolean
  refetch: () => unknown
}

export function PermissionSection({
  existingEffect,
  onChange,
  onCursor,
  onInput,
  pending,
  permissionInput,
  permissions,
  selected,
  t,
  tCommon,
  visiblePermissions,
}: {
  existingEffect: (
    kind: PrincipalKind,
    principalId: string,
    permissionId: string,
  ) => PermissionEffect | undefined
  onChange: (permissionId: string, effect: PermissionEffect | 'unset') => void
  onCursor: (cursor?: string) => void
  onInput: (value: string) => void
  pending: boolean
  permissionInput: string
  permissions: PermissionQuery
  selected?: { id: string; kind: PrincipalKind }
  t: TFunction
  tCommon: TFunction
  visiblePermissions: PermissionItem[]
}) {
  const loading = permissions.isLoading || permissions.isPlaceholderData
  return (
    <section className={styles.permissions}>
      <div className={styles.heading}>
        <Title variant='h3' typographySize='large'>
          {t('catalogAcl.permissions.title')}
        </Title>
        <Text>
          {selected
            ? t('catalogAcl.permissions.description')
            : t('catalogAcl.permissions.selectPrincipal')}
        </Text>
      </div>
      {selected ? (
        <>
          <InputText
            iconStart={<Search />}
            type='search'
            value={permissionInput}
            onChange={(event) => onInput(event.target.value)}
            placeholder={t('catalogAcl.permissions.search')}
            aria-label={t('catalogAcl.permissions.search')}
          />
          {loading ? (
            <Text className={styles.empty}>{t('catalogAcl.loading')}</Text>
          ) : permissions.isError ? (
            <div className={styles.empty} role='alert'>
              <Text>{t('catalogAcl.permissions.loadFailed')}</Text>
              <Button
                appearance='outlined'
                onClick={() => void permissions.refetch()}
              >
                {t('catalogAcl.retry')}
              </Button>
            </div>
          ) : visiblePermissions.length === 0 ? (
            <Text className={styles.empty}>
              {t('catalogAcl.permissions.empty')}
            </Text>
          ) : (
            <div className={styles.permissionList}>
              {visiblePermissions.map((permission) => {
                const label = permissionLabel(
                  tCommon,
                  permission.key,
                  permission.description,
                )
                return (
                  <div key={permission.id} className={styles.permission}>
                    <Text typographyWeight='medium'>{label}</Text>
                    <Select
                      aria-label={label}
                      disabled={pending}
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
                      value={
                        existingEffect(
                          selected.kind,
                          selected.id,
                          permission.id,
                        ) ?? 'unset'
                      }
                      onChange={(value) =>
                        onChange(
                          permission.id,
                          value as PermissionEffect | 'unset',
                        )
                      }
                    />
                  </div>
                )
              })}
            </div>
          )}
          <nav
            className={styles.pagination}
            aria-label={t('catalogAcl.pagination')}
          >
            <Button
              appearance='outlined'
              aria-label={t('catalogAcl.previous')}
              disabled={
                pending ||
                permissions.isPlaceholderData ||
                !permissions.data?.meta.prevCursor
              }
              onClick={() => onCursor(permissions.data?.meta.prevCursor)}
            >
              <ChevronLeft />
            </Button>
            <Button
              appearance='outlined'
              aria-label={t('catalogAcl.next')}
              disabled={
                pending ||
                permissions.isPlaceholderData ||
                !permissions.data?.meta.nextCursor
              }
              onClick={() => onCursor(permissions.data?.meta.nextCursor)}
            >
              <ChevronRight />
            </Button>
          </nav>
        </>
      ) : null}
    </section>
  )
}

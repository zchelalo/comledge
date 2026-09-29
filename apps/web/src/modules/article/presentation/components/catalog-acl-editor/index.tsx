import clsx from 'clsx'
import { ChevronLeft, ChevronRight, Search } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Select } from '@/components/molecules/select'
import { Namespace } from '@/i18n/namespace'
import {
  useCatalogACLQuery,
  useCatalogPermissionMutation,
  useCatalogPermissionsQuery,
  useCatalogRolesQuery,
  useCatalogUsersQuery,
} from '@/modules/article/application/catalogs'
import type { PermissionEffect } from '@/modules/article/domain/types'
import { permissionLabel } from '@/shared/i18n/permission-label'
import {
  catalogLimit,
  useCatalogMinHeight,
} from '@/shared/ui/catalog-min-height'
import { toast } from '@/shared/utils/toast'
import styles from './catalog-acl-editor.module.css'

type PrincipalKind = 'users' | 'roles'
type CatalogKind = 'article-types' | 'article-levels' | 'articles'

export type CatalogACLDraft = Record<
  PrincipalKind,
  Record<string, Record<string, PermissionEffect | undefined>>
>

export const emptyCatalogACLDraft = (): CatalogACLDraft => ({
  roles: {},
  users: {},
})

export function CatalogACLEditor({
  catalogId,
  draft,
  kind,
  onDraftChange,
  scope,
}: {
  catalogId?: string
  draft: CatalogACLDraft
  kind: CatalogKind
  onDraftChange: (draft: CatalogACLDraft) => void
  scope: 'article_type' | 'article_level' | 'article'
}) {
  const { t } = useTranslation(Namespace.Article)
  const { t: tCommon } = useTranslation(Namespace.Common)
  const [userInput, setUserInput] = useState('')
  const [userSearch, setUserSearch] = useState('')
  const [userCursor, setUserCursor] = useState<string>()
  const [roleInput, setRoleInput] = useState('')
  const [roleSearch, setRoleSearch] = useState('')
  const [roleCursor, setRoleCursor] = useState<string>()
  const [permissionInput, setPermissionInput] = useState('')
  const [permissionSearch, setPermissionSearch] = useState('')
  const [permissionCursor, setPermissionCursor] = useState<string>()
  const [selected, setSelected] = useState<{
    id: string
    kind: PrincipalKind
  }>()

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = userInput.trim()
      if (next !== userSearch) setUserCursor(undefined)
      setUserSearch(next)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [userInput, userSearch])
  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = roleInput.trim()
      if (next !== roleSearch) setRoleCursor(undefined)
      setRoleSearch(next)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [roleInput, roleSearch])
  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = permissionInput.trim()
      if (next !== permissionSearch) setPermissionCursor(undefined)
      setPermissionSearch(next)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [permissionInput, permissionSearch])

  const directoryArticleId = kind === 'articles' ? catalogId : undefined
  const principalLimit = kind === 'articles' ? 100 : catalogLimit
  const users = useCatalogUsersQuery(
    {
      cursor: userCursor,
      limit: principalLimit,
      search: userSearch || undefined,
    },
    directoryArticleId,
  )
  const roles = useCatalogRolesQuery(
    {
      cursor: roleCursor,
      limit: principalLimit,
      search: roleSearch || undefined,
    },
    directoryArticleId,
  )
  const permissions = useCatalogPermissionsQuery(
    {
      cursor: permissionCursor,
      limit: 100,
      search: permissionSearch || undefined,
    },
    directoryArticleId,
  )
  const acl = useCatalogACLQuery(kind, catalogId ?? '')
  const mutation = useCatalogPermissionMutation(kind, catalogId ?? '')
  const userLayout = useCatalogMinHeight(
    userSearch,
    users.data?.users.length ?? 0,
    users.isPlaceholderData,
  )
  const roleLayout = useCatalogMinHeight(
    roleSearch,
    roles.data?.roles.length ?? 0,
    roles.isPlaceholderData,
  )

  const userPrincipals = useMemo(() => {
    const current = (acl.data?.users ?? []).map((user) => ({
      detail: user.email,
      id: user.user_id,
      inactive: user.inactive,
      name: user.display_name,
    }))
    for (const user of users.data?.users ?? []) {
      if (!current.some((item) => item.id === user.id)) {
        current.push({
          detail: user.email,
          id: user.id,
          inactive: false,
          name: user.display_name,
        })
      }
    }
    return current
  }, [acl.data?.users, users.data?.users])
  const rolePrincipals = useMemo(() => {
    const current = (acl.data?.roles ?? []).map((role) => ({
      detail: role.key,
      id: role.role_id,
      inactive: role.inactive,
      name: role.name,
    }))
    for (const role of roles.data?.roles ?? []) {
      if (!current.some((item) => item.id === role.id)) {
        current.push({
          detail: role.key,
          id: role.id,
          inactive: false,
          name: role.name,
        })
      }
    }
    return current
  }, [acl.data?.roles, roles.data?.roles])

  const existingEffect = (
    principalKind: PrincipalKind,
    principalId: string,
    permissionId: string,
  ) => {
    const overrides = draft[principalKind][principalId]?.[permissionId]
    if (overrides) return overrides
    const principal =
      principalKind === 'users'
        ? acl.data?.users.find((item) => item.user_id === principalId)
        : acl.data?.roles.find((item) => item.role_id === principalId)
    return principal?.grants.find(
      (grant) => grant.permission_id === permissionId,
    )?.effect
  }

  const change = async (
    permissionId: string,
    effect: PermissionEffect | 'unset',
  ) => {
    if (!selected) return
    if (!catalogId) {
      const next = structuredClone(draft)
      next[selected.kind][selected.id] ??= {}
      next[selected.kind][selected.id][permissionId] =
        effect === 'unset' ? undefined : effect
      onDraftChange(next)
      return
    }
    try {
      await mutation.mutateAsync({
        effect,
        permissionId,
        principalId: selected.id,
        principalKind: selected.kind,
      })
      toast.success(t('catalogAcl.updated'))
    } catch {
      toast.error(t('catalogAcl.updateFailed'))
    }
  }

  const visiblePermissions =
    permissions.data?.permissions.filter(
      (permission) =>
        permission.key !== 'system.admin' && permission.scopes.includes(scope),
    ) ?? []

  const principalSection = (
    principalKind: PrincipalKind,
    input: string,
    setInput: (value: string) => void,
    principals: Array<{
      detail: string
      id: string
      inactive: boolean
      name: string
    }>,
    query: {
      data?: { meta: { next_cursor?: string; prev_cursor?: string } }
      isFetching: boolean
    },
    layout: ReturnType<typeof useCatalogMinHeight>,
    setCursor: (cursor?: string) => void,
  ) => (
    <section className={styles.principalSection}>
      <div className={styles.heading}>
        <Title variant='h3' typographySize='large'>
          {t(`catalogAcl.${principalKind}.title`)}
        </Title>
        <Text>{t(`catalogAcl.${principalKind}.description`)}</Text>
      </div>
      <InputText
        iconStart={<Search />}
        type='search'
        value={input}
        onChange={(event) => setInput(event.target.value)}
        placeholder={t(`catalogAcl.${principalKind}.search`)}
        aria-label={t(`catalogAcl.${principalKind}.search`)}
      />
      <div
        ref={layout.listRef}
        className={clsx(
          styles.principals,
          query.isFetching && styles.isFetching,
        )}
        style={{ minHeight: layout.minHeight }}
      >
        {principals.map((principal) => (
          <button
            key={principal.id}
            type='button'
            className={styles.principal}
            aria-current={
              selected?.kind === principalKind && selected.id === principal.id
                ? 'true'
                : undefined
            }
            onClick={() =>
              setSelected({ id: principal.id, kind: principalKind })
            }
          >
            <span>
              <Text typographyWeight='medium'>{principal.name}</Text>
              <Text typographySize='small' className={styles.muted}>
                {principal.detail}
              </Text>
            </span>
            {principal.inactive ? (
              <Text typographySize='small'>{t('catalogAcl.inactive')}</Text>
            ) : null}
          </button>
        ))}
      </div>
      <nav
        className={styles.pagination}
        aria-label={t('catalogAcl.pagination')}
      >
        <Button
          appearance='outlined'
          aria-label={t('catalogAcl.previous')}
          disabled={!query.data?.meta.prev_cursor}
          onClick={() => setCursor(query.data?.meta.prev_cursor)}
        >
          <ChevronLeft />
        </Button>
        <Button
          appearance='outlined'
          aria-label={t('catalogAcl.next')}
          disabled={!query.data?.meta.next_cursor}
          onClick={() => setCursor(query.data?.meta.next_cursor)}
        >
          <ChevronRight />
        </Button>
      </nav>
    </section>
  )

  return (
    <div className={styles.root}>
      <div className={styles.intro}>
        <Title variant='h2' typographySize='extraLarge'>
          {t('catalogAcl.title')}
        </Title>
        <Text>{t('catalogAcl.description')}</Text>
      </div>
      <div className={styles.principalGrid}>
        {principalSection(
          'users',
          userInput,
          setUserInput,
          userPrincipals,
          users,
          userLayout,
          setUserCursor,
        )}
        {principalSection(
          'roles',
          roleInput,
          setRoleInput,
          rolePrincipals,
          roles,
          roleLayout,
          setRoleCursor,
        )}
      </div>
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
              onChange={(event) => setPermissionInput(event.target.value)}
              placeholder={t('catalogAcl.permissions.search')}
              aria-label={t('catalogAcl.permissions.search')}
            />
            {!permissions.isLoading &&
            !permissions.isError &&
            visiblePermissions.length === 0 ? (
              <Text className={styles.empty}>
                {t('catalogAcl.permissions.empty')}
              </Text>
            ) : (
              <div className={styles.permissionList}>
                {visiblePermissions.map((permission) => (
                  <div key={permission.id} className={styles.permission}>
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
                            disabled={mutation.isPending}
                            options={[
                              { label: t('catalogAcl.unset'), value: 'unset' },
                              { label: t('catalogAcl.allow'), value: 'allow' },
                              { label: t('catalogAcl.deny'), value: 'deny' },
                            ]}
                            value={
                              existingEffect(
                                selected.kind,
                                selected.id,
                                permission.id,
                              ) ?? 'unset'
                            }
                            onChange={(value) =>
                              void change(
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
            )}
            <nav
              className={styles.pagination}
              aria-label={t('catalogAcl.pagination')}
            >
              <Button
                appearance='outlined'
                aria-label={t('catalogAcl.previous')}
                disabled={!permissions.data?.meta.prev_cursor}
                onClick={() =>
                  setPermissionCursor(permissions.data?.meta.prev_cursor)
                }
              >
                <ChevronLeft />
              </Button>
              <Button
                appearance='outlined'
                aria-label={t('catalogAcl.next')}
                disabled={!permissions.data?.meta.next_cursor}
                onClick={() =>
                  setPermissionCursor(permissions.data?.meta.next_cursor)
                }
              >
                <ChevronRight />
              </Button>
            </nav>
          </>
        ) : null}
      </section>
    </div>
  )
}

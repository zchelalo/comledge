import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import {
  useCatalogACLQuery,
  useCatalogPermissionMutation,
  useCatalogPermissionsQuery,
  useCatalogRolesQuery,
  useCatalogUsersQuery,
} from '@/modules/article/application/catalogs'
import type { PermissionEffect } from '@/modules/article/domain/types'
import { PermissionKey } from '@/shared/permissions'
import {
  catalogLimit,
  useCatalogMinHeight,
} from '@/shared/ui/catalog-min-height'
import { toast } from '@/shared/utils/toast'
import styles from './catalog-acl-editor.module.css'
import { PermissionSection } from './permission-section'
import { PrincipalSection } from './principal-section'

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
  disabled = false,
  draft,
  kind,
  onDraftChange,
  scope,
}: {
  catalogId?: string
  disabled?: boolean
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
  // A new catalog has no persisted ACL yet; its draft is the only source. An
  // existing one must be loaded before any effect is shown or written, or a
  // failed read would look like an empty access list.
  const aclReady = !catalogId || (!acl.isLoading && !acl.isError)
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
      id: user.userId,
      inactive: user.inactive,
      name: user.displayName,
    }))
    for (const user of users.data?.users ?? []) {
      if (!current.some((item) => item.id === user.id)) {
        current.push({
          detail: user.email,
          id: user.id,
          inactive: false,
          name: user.displayName,
        })
      }
    }
    return current
  }, [acl.data?.users, users.data?.users])
  const rolePrincipals = useMemo(() => {
    const current = (acl.data?.roles ?? []).map((role) => ({
      detail: role.key,
      id: role.roleId,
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
        ? acl.data?.users.find((item) => item.userId === principalId)
        : acl.data?.roles.find((item) => item.roleId === principalId)
    return principal?.grants.find(
      (grant) => grant.permissionId === permissionId,
    )?.effect
  }

  const change = async (
    permissionId: string,
    effect: PermissionEffect | 'unset',
  ) => {
    if (!selected || !aclReady || disabled || permissions.isPlaceholderData) {
      return
    }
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

  const selectPrincipal = (selection: { id: string; kind: PrincipalKind }) => {
    const source = selection.kind === 'users' ? users : roles
    if (source.isPlaceholderData) return
    setSelected(selection)
  }

  const visiblePermissions =
    permissions.data?.permissions.filter(
      (permission) =>
        permission.key !== PermissionKey.SystemAdmin &&
        permission.scopes.includes(scope),
    ) ?? []

  return (
    <div className={styles.root}>
      <div className={styles.intro}>
        <Title variant='h2' typographySize='extraLarge'>
          {t('catalogAcl.title')}
        </Title>
        <Text>{t('catalogAcl.description')}</Text>
      </div>
      <div className={styles.principalGrid}>
        <PrincipalSection
          input={userInput}
          layout={userLayout}
          onCursor={setUserCursor}
          onInput={setUserInput}
          disabled={disabled}
          onSelect={selectPrincipal}
          principalKind='users'
          principals={userPrincipals}
          query={users}
          selected={selected}
          t={t}
        />
        <PrincipalSection
          input={roleInput}
          layout={roleLayout}
          onCursor={setRoleCursor}
          onInput={setRoleInput}
          disabled={disabled}
          onSelect={selectPrincipal}
          principalKind='roles'
          principals={rolePrincipals}
          query={roles}
          selected={selected}
          t={t}
        />
      </div>
      {catalogId && acl.isLoading ? (
        <section className={styles.permissions} role='status'>
          <Text>{t('catalogAcl.loading')}</Text>
        </section>
      ) : catalogId && acl.isError ? (
        <section className={styles.permissions} role='alert'>
          <Text>{t('catalogAcl.loadFailed')}</Text>
          <Button appearance='outlined' onClick={() => void acl.refetch()}>
            {t('catalogAcl.retry')}
          </Button>
        </section>
      ) : (
        <PermissionSection
          existingEffect={existingEffect}
          onChange={(permissionId, effect) => void change(permissionId, effect)}
          onCursor={setPermissionCursor}
          onInput={setPermissionInput}
          pending={mutation.isPending || disabled}
          permissionInput={permissionInput}
          permissions={permissions}
          selected={selected}
          t={t}
          tCommon={tCommon}
          visiblePermissions={visiblePermissions}
        />
      )}
    </div>
  )
}

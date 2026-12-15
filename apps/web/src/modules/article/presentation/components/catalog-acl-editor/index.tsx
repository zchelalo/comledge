import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import type {
  CatalogACLDraft,
  CatalogKind,
} from '@/modules/article/presentation/components/catalog-acl-editor/types'
import { useCatalogACLEditor } from '@/modules/article/presentation/components/catalog-acl-editor/use-catalog-acl-editor'
import styles from './catalog-acl-editor.module.css'
import { PermissionSection } from './permission-section'
import { PrincipalSection } from './principal-section'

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
  const {
    acl,
    change,
    existingEffect,
    pending,
    permissionInput,
    permissions,
    roleInput,
    roleLayout,
    rolePrincipals,
    roles,
    selectPrincipal,
    selected,
    setPermissionCursor,
    setPermissionInput,
    setRoleCursor,
    setRoleInput,
    setUserCursor,
    setUserInput,
    t,
    tCommon,
    userInput,
    userLayout,
    userPrincipals,
    users,
    visiblePermissions,
  } = useCatalogACLEditor({
    catalogId,
    disabled,
    draft,
    kind,
    onDraftChange,
    scope,
  })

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
          pending={pending}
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

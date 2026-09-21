import { useTranslation } from 'react-i18next'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import {
  usePermissionCatalogQuery,
  useRoleCatalogQuery,
} from '@/modules/user/application/users'
import { Capability } from '@/modules/user/domain/capabilities'
import type { PermissionEffect } from '@/modules/user/domain/types'
import styles from '@/modules/user/presentation/components/access-editor/access-editor.module.css'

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
  const roles = useRoleCatalogQuery()
  const permissions = usePermissionCatalogQuery()
  const canManageSystemAdmin = capabilities?.includes(Capability.SystemAdmin)
  const visiblePermissions = permissions.data?.filter(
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
        {roles.isLoading ? <Text>{t('access.loading')}</Text> : null}
        {roles.isError ? (
          <Text role='alert' className={styles.error}>
            {t('access.loadFailed')}
          </Text>
        ) : null}
        <div className={styles.roles}>
          {roles.data?.map((role) => (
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
                <Text typographySize='small' className={styles.muted}>
                  {role.description || role.key}
                </Text>
              </span>
            </label>
          ))}
        </div>
      </section>
      <section className={styles.section}>
        <div className={styles.heading}>
          <Title variant='h3' typographySize='large'>
            {t('access.permissionsTitle')}
          </Title>
          <Text>{t('access.permissionsDescription')}</Text>
        </div>
        {permissions.isLoading ? <Text>{t('access.loading')}</Text> : null}
        {permissions.isError ? (
          <Text role='alert' className={styles.error}>
            {t('access.loadFailed')}
          </Text>
        ) : null}
        <div className={styles.permissions}>
          {visiblePermissions?.map((permission) => (
            <div key={permission.id} className={styles.permission}>
              <div>
                <Text typographyWeight='medium'>{permission.key}</Text>
                <Text typographySize='small' className={styles.muted}>
                  {permission.description}
                </Text>
              </div>
              <select
                value={permissionEffects[permission.id] ?? 'unset'}
                disabled={disabled}
                onChange={(event) =>
                  onPermissionChange(
                    permission.id,
                    event.target.value as PermissionEffect | 'unset',
                  )
                }
                aria-label={permission.key}
              >
                <option value='unset'>{t('access.unset')}</option>
                <option value='allow'>{t('access.allow')}</option>
                {permission.key !== Capability.SystemAdmin ? (
                  <option value='deny'>{t('access.deny')}</option>
                ) : null}
              </select>
            </div>
          ))}
        </div>
      </section>
    </div>
  )
}

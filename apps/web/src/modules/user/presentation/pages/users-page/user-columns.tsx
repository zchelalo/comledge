import type { ColumnDef } from '@tanstack/react-table'
import { format } from 'date-fns'
import { enUS, es } from 'date-fns/locale'
import type { TFunction } from 'i18next'
import { Pencil, Power, PowerOff } from 'lucide-react'
import { Text } from '@/components/atoms/text'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'
import type { User } from '@/modules/user/domain/types'
import styles from '@/modules/user/presentation/pages/users-page/users-page.module.css'

export type UserListStatus = 'active' | 'inactive'

export function buildUserColumns({
  currentUserId,
  language,
  onDeactivate,
  onEdit,
  onRestore,
  status,
  t,
}: {
  currentUserId?: string
  language: string
  onDeactivate: (user: User) => void
  onEdit: (id: string) => void
  onRestore: (user: User) => void
  status: UserListStatus
  t: TFunction
}): Array<ColumnDef<User, unknown>> {
  return [
    {
      accessorKey: 'displayName',
      cell: ({ row }) => (
        <div className={styles.identity}>
          <Text typographyWeight='medium'>
            {row.original.displayName || row.original.email}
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
      accessorKey: 'createdAt',
      cell: ({ getValue }) => (
        <Text className={styles.muted}>
          {format(new Date(String(getValue())), 'PP', {
            locale: language.startsWith('es') ? es : enUS,
          })}
        </Text>
      ),
      header: t('table.created'),
    },
    {
      id: 'status',
      cell: () => <Text className={styles.muted}>{t(`state.${status}`)}</Text>,
      header: t('table.status'),
    },
    {
      id: 'actions',
      cell: ({ row }) => (
        <RowActionsMenu
          label={t('actions.open', { name: row.original.displayName })}
        >
          <button
            type='button'
            role='menuitem'
            onClick={() => onEdit(row.original.id)}
          >
            <Pencil /> {t('actions.edit')}
          </button>
          {status === 'active' && row.original.id !== currentUserId ? (
            <button
              type='button'
              role='menuitem'
              onClick={() => onDeactivate(row.original)}
            >
              <PowerOff /> {t('actions.deactivate')}
            </button>
          ) : null}
          {status === 'inactive' ? (
            <button
              type='button'
              role='menuitem'
              onClick={() => onRestore(row.original)}
            >
              <Power /> {t('actions.restore')}
            </button>
          ) : null}
        </RowActionsMenu>
      ),
      header: '',
    },
  ]
}

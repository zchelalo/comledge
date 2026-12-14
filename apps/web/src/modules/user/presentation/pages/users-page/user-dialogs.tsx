import type { TFunction } from 'i18next'
import type { ReactNode } from 'react'
import { Button } from '@/components/atoms/button'
import { Dialog } from '@/components/molecules/dialog'
import type { User } from '@/modules/user/domain/types'
import styles from '@/modules/user/presentation/pages/users-page/users-page.module.css'

export type PendingUserAction = {
  type: 'deactivate' | 'restore'
  user: User
}

export function UserPageDialogs({
  filtersOpen,
  onCloseConfirm,
  onCloseFilters,
  onConfirm,
  pending,
  pendingAction,
  status,
  statusSwitch,
  t,
}: {
  filtersOpen: boolean
  onCloseConfirm: () => void
  onCloseFilters: () => void
  onConfirm: () => Promise<void> | void
  pending: boolean
  pendingAction?: PendingUserAction
  status: 'active' | 'inactive'
  statusSwitch: ReactNode
  t: TFunction
}) {
  return (
    <>
      <Dialog
        open={filtersOpen}
        onClose={onCloseFilters}
        title={t('list.filtersTitle')}
        description={t(
          status === 'active' ? 'list.showingActive' : 'list.showingInactive',
        )}
      >
        <div className={styles.filterDialog}>{statusSwitch}</div>
      </Dialog>
      <Dialog
        dismissible={!pending}
        open={Boolean(pendingAction)}
        onClose={onCloseConfirm}
        title={t(`confirm.${pendingAction?.type ?? 'deactivate'}.title`)}
        description={t(
          `confirm.${pendingAction?.type ?? 'deactivate'}.description`,
          {
            name: pendingAction?.user.displayName || pendingAction?.user.email,
          },
        )}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={pending}
            onClick={onCloseConfirm}
          >
            {t('actions.cancel')}
          </Button>
          <Button
            variant={
              pendingAction?.type === 'deactivate' ? 'danger' : 'default'
            }
            disabled={pending}
            onClick={() => void onConfirm()}
          >
            {t(`actions.${pendingAction?.type ?? 'deactivate'}`)}
          </Button>
        </div>
      </Dialog>
    </>
  )
}

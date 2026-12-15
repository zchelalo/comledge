import { KeyRound, Power, PowerOff } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Dialog } from '@/components/molecules/dialog'
import { Namespace } from '@/i18n/namespace'
import styles from '@/modules/user/presentation/pages/user-edit-page/user-edit-page.module.css'

export type UserSecurityAction = 'deactivate' | 'restore' | 'rotate'

export function UserSecuritySection({
  actionPending,
  confirmAction,
  confirmationEmail,
  email,
  inactive,
  name,
  ownUser,
  onCancel,
  onConfirm,
  onConfirmationEmailChange,
  onRequestAction,
}: {
  actionPending: boolean
  confirmAction?: UserSecurityAction
  confirmationEmail: string
  email: string
  inactive: boolean
  name: string
  ownUser: boolean
  onCancel: () => void
  onConfirm: () => Promise<void> | void
  onConfirmationEmailChange: (value: string) => void
  onRequestAction: (action: UserSecurityAction) => void
}) {
  const { t } = useTranslation(Namespace.User)

  return (
    <>
      <section className={styles.dangerZone}>
        <div className={styles.sectionHeading}>
          <Title variant='h2' typographySize='large'>
            {t('security.title')}
          </Title>
          <Text>{t('security.description')}</Text>
        </div>
        <div className={styles.securityActions}>
          {!ownUser ? (
            <Button
              appearance='outlined'
              onClick={() => onRequestAction('rotate')}
            >
              <KeyRound /> {t('actions.rotatePassword')}
            </Button>
          ) : null}
          {!ownUser ? (
            <Button
              variant={inactive ? 'success' : 'danger'}
              appearance='outlined'
              onClick={() =>
                onRequestAction(inactive ? 'restore' : 'deactivate')
              }
            >
              {inactive ? <Power /> : <PowerOff />}
              {t(inactive ? 'actions.restore' : 'actions.deactivate')}
            </Button>
          ) : null}
        </div>
      </section>
      <Dialog
        dismissible={!actionPending}
        open={Boolean(confirmAction)}
        onClose={onCancel}
        title={t(`confirm.${confirmAction ?? 'deactivate'}.title`)}
        description={t(`confirm.${confirmAction ?? 'deactivate'}.description`, {
          name: name || email,
        })}
      >
        {confirmAction === 'rotate' ? (
          <div className={styles.confirmEmail}>
            <Text>{t('confirm.rotate.emailPrompt')}</Text>
            <InputText
              disabled={actionPending}
              value={confirmationEmail}
              onChange={(event) =>
                onConfirmationEmailChange(event.target.value)
              }
              placeholder={email}
              aria-label={t('confirm.rotate.emailLabel')}
            />
          </div>
        ) : null}
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={actionPending}
            onClick={onCancel}
          >
            {t('actions.cancel')}
          </Button>
          <Button
            variant={confirmAction === 'deactivate' ? 'danger' : 'default'}
            disabled={
              actionPending ||
              (confirmAction === 'rotate' && confirmationEmail !== email)
            }
            onClick={() => void onConfirm()}
          >
            {t(
              confirmAction === 'rotate'
                ? 'actions.rotatePassword'
                : `actions.${confirmAction ?? 'deactivate'}`,
            )}
          </Button>
        </div>
      </Dialog>
    </>
  )
}

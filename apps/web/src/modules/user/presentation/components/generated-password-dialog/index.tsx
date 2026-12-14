import { Check, Copy } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Dialog } from '@/components/molecules/dialog'
import { Namespace } from '@/i18n/namespace'
import styles from '@/modules/user/presentation/components/generated-password-dialog/generated-password-dialog.module.css'

export function GeneratedPasswordDialog({
  onClose,
  password,
}: {
  onClose: () => void
  password?: string
}) {
  const { t } = useTranslation(Namespace.User)
  const [copied, setCopied] = useState(false)

  // A new password must not keep the "copied" confirmation of the previous one.
  useEffect(() => setCopied(false), [])

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(password ?? '')
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }

  return (
    <Dialog
      open={Boolean(password)}
      onClose={onClose}
      dismissible={false}
      title={t('password.title')}
      description={t('password.description')}
    >
      <div className={styles.root}>
        <div className={styles.password}>
          <InputText
            value={password ?? ''}
            readOnly
            aria-label={t('password.label')}
          />
          <Button appearance='outlined' onClick={() => void copy()}>
            {copied ? <Check /> : <Copy />}
            {t(copied ? 'password.copied' : 'password.copy')}
          </Button>
        </div>
        <Text className={styles.warning}>{t('password.warning')}</Text>
        <Button variant='default' fullWidth onClick={onClose}>
          {t('password.done')}
        </Button>
      </div>
    </Dialog>
  )
}

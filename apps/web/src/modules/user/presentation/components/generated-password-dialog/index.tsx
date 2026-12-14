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
  const [copyFailed, setCopyFailed] = useState(false)

  // A new password must not keep any status from the previous one.
  // biome-ignore lint/correctness/useExhaustiveDependencies: reset when the password prop changes.
  useEffect(() => {
    setCopied(false)
    setCopyFailed(false)
  }, [password])

  const copy = async () => {
    if (!password) return
    try {
      await navigator.clipboard.writeText(password)
      setCopied(true)
      setCopyFailed(false)
    } catch {
      setCopied(false)
      setCopyFailed(true)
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
        {copyFailed ? (
          <Text className={styles.error} role='alert' typographySize='small'>
            {t('password.copyFailed')}
          </Text>
        ) : null}
        <Text className={styles.warning}>{t('password.warning')}</Text>
        <Button variant='default' fullWidth onClick={onClose}>
          {t('password.done')}
        </Button>
      </div>
    </Dialog>
  )
}

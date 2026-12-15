import { Check, Copy } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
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
  const copyAttempt = useRef(0)

  // A new password must not keep any status from the previous one, and a
  // pending clipboard write from an earlier password must be ignored.
  // biome-ignore lint/correctness/useExhaustiveDependencies: reset when the password prop changes.
  useEffect(() => {
    copyAttempt.current += 1
    setCopied(false)
    setCopyFailed(false)
    return () => {
      copyAttempt.current += 1
    }
  }, [password])

  const copy = async () => {
    if (!password) return
    const current = ++copyAttempt.current
    try {
      await navigator.clipboard.writeText(password)
      if (copyAttempt.current !== current) return
      setCopied(true)
      setCopyFailed(false)
    } catch {
      if (copyAttempt.current !== current) return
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

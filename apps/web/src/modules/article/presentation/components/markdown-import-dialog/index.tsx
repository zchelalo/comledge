import { FileUp } from 'lucide-react'
import { type ChangeEvent, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Dialog } from '@/components/molecules/dialog'
import type { MarkdownParseResult } from '@/components/organisms/rich-text-editor'
import { Namespace } from '@/i18n/namespace'
import {
  MarkdownImportError,
  type MarkdownImportFailure,
  type PreparedMarkdownImport,
  prepareMarkdownImport,
} from '@/modules/article/presentation/utils/markdown-import'
import styles from './markdown-import-dialog.module.css'

export type MarkdownImportOutcome = 'applied' | 'cancelled' | 'failed'

export function MarkdownImportDialog({
  open,
  resetKey,
  onClose,
  onImport,
  parseMarkdown,
}: {
  open: boolean
  resetKey: string
  onClose: () => void
  onImport: (
    value: PreparedMarkdownImport,
    startedFor: string,
  ) => MarkdownImportOutcome
  parseMarkdown: (markdown: string) => MarkdownParseResult
}) {
  const { t } = useTranslation(Namespace.Article)
  const fileRef = useRef<HTMLInputElement>(null)
  const attempt = useRef(0)
  // Read the current target synchronously when an async read resolves, so a
  // change of article cannot route the imported content to the wrong one.
  const resetKeyRef = useRef(resetKey)
  resetKeyRef.current = resetKey
  const [failure, setFailure] = useState<MarkdownImportFailure | null>(null)
  const [importing, setImporting] = useState(false)

  useEffect(() => {
    if (!open) return
    attempt.current += 1
    setFailure(null)
    setImporting(false)
    // resetKey identifies the target article; a change invalidates the attempt.
    void resetKey
  }, [open, resetKey])

  // Invalidate any in-flight read when the dialog unmounts, so a late result
  // never mutates a different article.
  useEffect(
    () => () => {
      attempt.current += 1
    },
    [],
  )

  const close = () => {
    attempt.current += 1
    setFailure(null)
    setImporting(false)
    onClose()
  }

  const importFile = async (file: File) => {
    const current = ++attempt.current
    const startedFor = resetKeyRef.current
    setFailure(null)
    setImporting(true)
    try {
      const prepared = await prepareMarkdownImport(file, parseMarkdown)
      if (attempt.current !== current) return
      if (resetKeyRef.current !== startedFor) return
      const outcome = onImport(prepared, startedFor)
      if (outcome === 'failed') {
        setFailure({ key: 'articles.import.convertFailed' })
        return
      }
      attempt.current += 1
      onClose()
    } catch (error) {
      if (attempt.current !== current) return
      if (resetKeyRef.current !== startedFor) return
      setFailure(
        error instanceof MarkdownImportError
          ? error.failure
          : { key: 'articles.import.unreadable' },
      )
    } finally {
      setImporting(false)
    }
  }

  const selectFile = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (file) void importFile(file)
  }

  return (
    <Dialog
      open={open}
      dismissible={!importing}
      onClose={close}
      title={t('articles.import.title')}
      description={t('articles.import.scope')}
    >
      {failure ? (
        <div className={styles.error} role='alert'>
          <Text>{t(failure.key, failure.options)}</Text>
        </div>
      ) : null}
      <div className={styles.actions}>
        <Button appearance='outlined' type='button' onClick={close}>
          {t('articles.actions.cancel')}
        </Button>
        <Button
          type='button'
          disabled={importing}
          onClick={() => fileRef.current?.click()}
        >
          <FileUp size={16} aria-hidden='true' />
          {t('articles.import.selectFile')}
        </Button>
      </div>
      <input
        ref={fileRef}
        hidden
        type='file'
        accept='.md,.markdown,text/markdown'
        onChange={selectFile}
      />
    </Dialog>
  )
}

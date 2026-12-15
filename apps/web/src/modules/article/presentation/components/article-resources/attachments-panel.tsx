import { Download, LoaderCircle, Plus, RefreshCw, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import type { ArticleFile } from '@/modules/article/domain/types'
import styles from '@/modules/article/presentation/components/article-resources/article-resources.module.css'
import { FileIcon } from '@/modules/article/presentation/components/article-resources/file-icon'
import type { PendingUpload } from '@/modules/article/presentation/components/article-resources/use-attachment-actions'
import type { AttachmentFailure } from '@/modules/article/presentation/utils/attachments'
import { formatFileSize } from '@/modules/article/presentation/utils/attachments'

type AttachmentsQuery = {
  data?: unknown
  fetchNextPage: () => Promise<unknown>
  hasNextPage?: boolean
  isError: boolean
  isFetchingNextPage: boolean
  isLoading: boolean
  refetch: () => Promise<unknown>
}

export function AttachmentsPanel({
  attachments,
  canEdit,
  downloadingIds,
  failure,
  failureMessage,
  fileAddRef,
  fileInputRef,
  files,
  headingId,
  language,
  onCancelPending,
  onDeleteFile,
  onDownload,
  onRetry,
  onSelectFile,
  pending,
  sectionRef,
  uploading,
  uploadError,
}: {
  attachments: AttachmentsQuery
  canEdit: boolean
  downloadingIds: ReadonlySet<string>
  failure: AttachmentFailure | null
  failureMessage: (value: AttachmentFailure) => string
  fileAddRef: React.RefObject<HTMLButtonElement | null>
  fileInputRef: React.RefObject<HTMLInputElement | null>
  files: ArticleFile[]
  headingId: string
  language: string
  onCancelPending: () => void
  onDeleteFile: (file: ArticleFile) => void
  onDownload: (file: ArticleFile) => void
  onRetry: () => void
  onSelectFile: (file: File) => void
  pending: PendingUpload | null
  sectionRef: React.RefObject<HTMLElement | null>
  uploading: boolean
  uploadError: string | null
}) {
  const { t } = useTranslation(Namespace.Article)
  return (
    <section
      ref={sectionRef}
      className={styles.panel}
      aria-labelledby={`${headingId}-files`}
    >
      <div className={styles.panelHeader}>
        <Title id={`${headingId}-files`} variant='h3' typographySize='large'>
          {t('articles.resources.files.title')}
        </Title>
        {canEdit ? (
          <Button
            ref={fileAddRef}
            className={styles.addButton}
            variant='ghost'
            aria-label={t('articles.resources.files.upload')}
            title={t('articles.resources.files.upload')}
            disabled={uploading || Boolean(pending)}
            onClick={() => fileInputRef.current?.click()}
          >
            <Plus aria-hidden='true' />
          </Button>
        ) : null}
      </div>
      <input
        ref={fileInputRef}
        hidden
        type='file'
        onChange={(event) => {
          const file = event.target.files?.[0]
          event.target.value = ''
          if (file) onSelectFile(file)
        }}
      />
      {failure ? (
        <div className={styles.error} role='alert'>
          <Text>{failureMessage(failure)}</Text>
        </div>
      ) : null}
      {uploading ? (
        <div className={styles.uploadState} role='status'>
          <LoaderCircle className={styles.spinner} aria-hidden='true' />
          <div className={styles.uploadText}>
            {pending ? (
              <Text className={styles.name}>{pending.file.name}</Text>
            ) : null}
            <Text className={styles.meta} typographySize='small'>
              {t('articles.resources.files.uploading')}
            </Text>
          </div>
        </div>
      ) : pending ? (
        <div
          className={
            uploadError
              ? `${styles.pending} ${styles.pendingError}`
              : styles.pending
          }
          role={uploadError ? 'alert' : 'status'}
        >
          <Text typographySize='small'>
            {uploadError ??
              t('articles.resources.files.pending', {
                name: pending.file.name,
              })}
          </Text>
          <div className={styles.pendingActions}>
            <Button variant='ghost' onClick={onCancelPending}>
              {t('articles.actions.cancel')}
            </Button>
            <Button appearance='outlined' onClick={onRetry}>
              <RefreshCw size={16} aria-hidden='true' />
              {t('articles.resources.retry')}
            </Button>
          </div>
        </div>
      ) : null}
      {attachments.isLoading ? (
        <Text className={styles.empty}>{t('articles.resources.loading')}</Text>
      ) : attachments.isError ? (
        <div className={styles.error} role='alert'>
          <Text>{t('articles.resources.loadError')}</Text>
          <Button
            appearance='outlined'
            onClick={() => void attachments.refetch()}
          >
            {t('articles.resources.retry')}
          </Button>
        </div>
      ) : files.length === 0 && pending ? null : files.length === 0 ? (
        <Text className={styles.empty}>
          {t('articles.resources.files.empty')}
        </Text>
      ) : (
        <ul className={styles.list}>
          {files.map((file) => (
            <li key={file.id} className={styles.item}>
              <div className={styles.itemMain}>
                <span className={styles.icon}>
                  <FileIcon mimeType={file.mimeType} />
                </span>
                <div className={styles.itemText}>
                  <Text className={styles.name}>{file.originalName}</Text>
                  <Text className={styles.meta} typographySize='small'>
                    {formatFileSize(file.sizeBytes, language)}
                  </Text>
                </div>
              </div>
              <div className={styles.itemActions}>
                <button
                  type='button'
                  className={styles.iconButton}
                  disabled={downloadingIds.has(file.id)}
                  aria-label={t('articles.resources.files.download', {
                    name: file.originalName,
                  })}
                  title={t('articles.resources.files.download', {
                    name: file.originalName,
                  })}
                  onClick={() => onDownload(file)}
                >
                  <Download aria-hidden='true' />
                </button>
                {canEdit ? (
                  <button
                    type='button'
                    className={styles.iconButton}
                    aria-label={t('articles.resources.files.delete', {
                      name: file.originalName,
                    })}
                    title={t('articles.resources.files.delete', {
                      name: file.originalName,
                    })}
                    onClick={() => onDeleteFile(file)}
                  >
                    <Trash2 aria-hidden='true' />
                  </button>
                ) : null}
              </div>
            </li>
          ))}
        </ul>
      )}
      {attachments.hasNextPage ? (
        <Button
          appearance='outlined'
          disabled={attachments.isFetchingNextPage}
          onClick={() => void attachments.fetchNextPage()}
        >
          {t('articles.resources.loadMore')}
        </Button>
      ) : null}
    </section>
  )
}

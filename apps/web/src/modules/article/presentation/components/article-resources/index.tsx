import {
  Download,
  ExternalLink,
  FileImage,
  FileSpreadsheet,
  FileText,
  LoaderCircle,
  Plus,
  Presentation,
  RefreshCw,
  Trash2,
} from 'lucide-react'
import {
  type ChangeEvent,
  type FormEvent,
  forwardRef,
  useEffect,
  useId,
  useImperativeHandle,
  useMemo,
  useRef,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Dialog } from '@/components/molecules/dialog'
import { Namespace } from '@/i18n/namespace'
import { articleApi } from '@/modules/article/adapters/http'
import {
  downloadArticleAttachment,
  useArticleAttachmentsQuery,
  useArticleExternalLinksQuery,
  useCreateArticleExternalLinkMutation,
  useDeleteArticleExternalLinkMutation,
} from '@/modules/article/application/articles'
import type {
  ArticleExternalLink,
  ArticleFile,
} from '@/modules/article/domain/types'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import {
  ARTICLE_ATTACHMENT_ACCEPT,
  ARTICLE_ATTACHMENT_MAX_BYTES,
  type AttachmentFailure,
  attachmentMaxLabel,
  attachmentMimeType,
  formatFileSize,
  validateAttachment,
} from '@/modules/article/presentation/utils/attachments'
import { ApiError } from '@/shared/http/api-error'
import { toast } from '@/shared/utils/toast'
import styles from './article-resources.module.css'

type PendingUpload = {
  file: File
  uploadId?: string
}

function FileIcon({ mimeType }: { mimeType: string }) {
  if (mimeType.startsWith('image/')) return <FileImage aria-hidden='true' />
  if (mimeType.includes('spreadsheet') || mimeType.includes('excel')) {
    return <FileSpreadsheet aria-hidden='true' />
  }
  if (mimeType.includes('presentation') || mimeType.includes('powerpoint')) {
    return <Presentation aria-hidden='true' />
  }
  return <FileText aria-hidden='true' />
}

function linkHost(value: string) {
  try {
    return new URL(value).host
  } catch {
    return value
  }
}

function revealResource(
  panel: HTMLElement | null,
  control: HTMLButtonElement | null,
) {
  const reduceMotion =
    window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
  control?.focus({ preventScroll: true })
  panel?.scrollIntoView({
    behavior: reduceMotion ? 'auto' : 'smooth',
    block: 'start',
  })
}

export type ArticleResourcesHandle = {
  focusAttachments: () => void
  focusLinks: () => void
}

type ArticleResourcesProps = {
  articleId: string
  canEdit: boolean
  maxAttachmentBytes?: number
}

export const ArticleResources = forwardRef<
  ArticleResourcesHandle,
  ArticleResourcesProps
>(function ArticleResources(
  { articleId, canEdit, maxAttachmentBytes = ARTICLE_ATTACHMENT_MAX_BYTES },
  ref,
) {
  const { i18n, t } = useTranslation(Namespace.Article)
  const headingId = useId()
  const fileInputRef = useRef<HTMLInputElement>(null)
  const fileSectionRef = useRef<HTMLElement>(null)
  const linkSectionRef = useRef<HTMLElement>(null)
  const fileAddRef = useRef<HTMLButtonElement>(null)
  const linkAddRef = useRef<HTMLButtonElement>(null)
  const attachments = useArticleAttachmentsQuery(articleId)
  const links = useArticleExternalLinksQuery(articleId)
  const createLink = useCreateArticleExternalLinkMutation(articleId)
  const deleteLink = useDeleteArticleExternalLinkMutation(articleId)
  const [failure, setFailure] = useState<AttachmentFailure | null>(null)
  const [pending, setPending] = useState<PendingUpload | null>(null)
  const [uploading, setUploading] = useState(false)
  const [uploadError, setUploadError] = useState<string | null>(null)
  const [downloadingId, setDownloadingId] = useState<string | null>(null)
  const [fileToDelete, setFileToDelete] = useState<ArticleFile | null>(null)
  const [deletingFile, setDeletingFile] = useState(false)
  const [linkToDelete, setLinkToDelete] = useState<ArticleExternalLink | null>(
    null,
  )
  const [linkModalOpen, setLinkModalOpen] = useState(false)
  const [linkLabel, setLinkLabel] = useState('')
  const [linkURL, setLinkURL] = useState('')
  const [linkError, setLinkError] = useState<string | null>(null)

  const files = useMemo(
    () => attachments.data?.pages.flatMap((page) => page.items) ?? [],
    [attachments.data],
  )
  const externalLinks = useMemo(
    () => links.data?.pages.flatMap((page) => page.items) ?? [],
    [links.data],
  )
  const maxLabel = attachmentMaxLabel(maxAttachmentBytes, i18n.language)

  useEffect(() => {
    if (!linkModalOpen) return
    const timer = window.setTimeout(() => {
      document.getElementById(`${headingId}-link-label`)?.focus()
    }, 0)
    return () => window.clearTimeout(timer)
  }, [headingId, linkModalOpen])

  useImperativeHandle(ref, () => ({
    focusAttachments: () =>
      revealResource(fileSectionRef.current, fileAddRef.current),
    focusLinks: () =>
      revealResource(linkSectionRef.current, linkAddRef.current),
  }))

  const completeUpload = async () => {
    await attachments.refetch()
    setPending(null)
    setFailure(null)
    setUploadError(null)
    toast.success(t('articles.resources.files.uploaded'))
  }

  const createUpload = async (file: File) => {
    setPending({ file })
    const mimeType = attachmentMimeType(file)
    const upload = await articleApi.requestArticleFileUpload(articleId, {
      inline_image: false,
      mime_type: mimeType,
      original_name: file.name,
      size_bytes: file.size,
    })
    setPending({ file, uploadId: upload.id })
    const response = await fetch(upload.upload_url, {
      body: file,
      headers: { 'Content-Type': mimeType },
      method: 'PUT',
    })
    if (!response.ok) {
      throw new ApiError({
        code: 'upload_failed',
        message: 'attachment upload failed',
        status: response.status,
      })
    }
    await articleApi.confirmArticleFileUpload(articleId, upload.id)
    await completeUpload()
  }

  const startUpload = async (file: File) => {
    const invalid = validateAttachment(file, maxAttachmentBytes)
    if (invalid) {
      setFailure(invalid)
      setPending(null)
      setUploadError(null)
      return
    }
    setFailure(null)
    setUploadError(null)
    setPending({ file })
    setUploading(true)
    try {
      await createUpload(file)
    } catch (error) {
      setUploadError(t(articleErrorMessageKey(error)))
    } finally {
      setUploading(false)
    }
  }

  const retryUpload = async () => {
    if (!pending || uploading) return
    setUploading(true)
    setUploadError(null)
    try {
      if (pending.uploadId) {
        try {
          await articleApi.confirmArticleFileUpload(articleId, pending.uploadId)
          await completeUpload()
          return
        } catch (error) {
          if (
            !(error instanceof ApiError) ||
            (error.code !== 'article_file_not_ready' &&
              error.code !== 'article_file_not_found')
          ) {
            throw error
          }
          if (error.code === 'article_file_not_ready') {
            await articleApi
              .confirmArticleFileUpload(articleId, pending.uploadId, 'error')
              .catch(() => undefined)
          }
        }
      }
      await createUpload(pending.file)
    } catch (error) {
      setUploadError(t(articleErrorMessageKey(error)))
    } finally {
      setUploading(false)
    }
  }

  const selectFile = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file || uploading || pending) return
    void startUpload(file)
  }

  const download = async (file: ArticleFile) => {
    setDownloadingId(file.id)
    try {
      await downloadArticleAttachment(articleId, file.id)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    } finally {
      setDownloadingId(null)
    }
  }

  const confirmFileDelete = async () => {
    if (!fileToDelete) return
    setDeletingFile(true)
    try {
      await articleApi.deleteArticleFile(articleId, fileToDelete.id)
      await attachments.refetch()
      toast.success(t('articles.resources.files.deleted'))
      setFileToDelete(null)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    } finally {
      setDeletingFile(false)
    }
  }

  const submitLink = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!linkLabel.trim()) {
      setLinkError(t('articles.resources.links.invalidLabel'))
      return
    }
    if (!/^https:\/\//i.test(linkURL.trim())) {
      setLinkError(t('articles.resources.links.invalidUrl'))
      return
    }
    setLinkError(null)
    try {
      await createLink.mutateAsync({ label: linkLabel, url: linkURL })
      setLinkLabel('')
      setLinkURL('')
      setLinkError(null)
      setLinkModalOpen(false)
      toast.success(t('articles.resources.links.created'))
    } catch (error) {
      setLinkError(t(articleErrorMessageKey(error)))
    }
  }

  const confirmLinkDelete = async () => {
    if (!linkToDelete) return
    try {
      await deleteLink.mutateAsync(linkToDelete.id)
      toast.success(t('articles.resources.links.deleted'))
      setLinkToDelete(null)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    }
  }

  const failureMessage = (value: AttachmentFailure) => {
    if (value === 'empty') return t('articles.resources.files.emptyFile')
    if (value === 'tooLarge') {
      return t('articles.resources.files.tooLarge', {
        size: maxLabel,
      })
    }
    return t('articles.resources.files.invalidType')
  }

  return (
    <section className={styles.root} aria-labelledby={headingId}>
      <header className={styles.header}>
        <div>
          <Title id={headingId} variant='h2' typographySize='extraLarge'>
            {t('articles.resources.title')}
          </Title>
          <Text className={styles.description} typographySize='small'>
            {t('articles.resources.description', { size: maxLabel })}
          </Text>
        </div>
      </header>
      <div className={styles.grid}>
        <section
          ref={fileSectionRef}
          className={styles.panel}
          aria-labelledby={`${headingId}-files`}
        >
          <div className={styles.panelHeader}>
            <Title
              id={`${headingId}-files`}
              variant='h3'
              typographySize='large'
            >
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
            accept={ARTICLE_ATTACHMENT_ACCEPT}
            onChange={selectFile}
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
                <Button
                  variant='ghost'
                  onClick={() => {
                    setPending(null)
                    setUploadError(null)
                  }}
                >
                  {t('articles.actions.cancel')}
                </Button>
                <Button
                  appearance='outlined'
                  onClick={() => void retryUpload()}
                >
                  <RefreshCw size={16} aria-hidden='true' />
                  {t('articles.resources.retry')}
                </Button>
              </div>
            </div>
          ) : null}
          {attachments.isLoading ? (
            <Text className={styles.empty}>
              {t('articles.resources.loading')}
            </Text>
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
                      <FileIcon mimeType={file.mime_type} />
                    </span>
                    <div className={styles.itemText}>
                      <Text className={styles.name}>{file.original_name}</Text>
                      <Text className={styles.meta} typographySize='small'>
                        {formatFileSize(file.size_bytes, i18n.language)}
                      </Text>
                    </div>
                  </div>
                  <div className={styles.itemActions}>
                    <button
                      type='button'
                      className={styles.iconButton}
                      disabled={downloadingId === file.id}
                      aria-label={t('articles.resources.files.download', {
                        name: file.original_name,
                      })}
                      title={t('articles.resources.files.download', {
                        name: file.original_name,
                      })}
                      onClick={() => void download(file)}
                    >
                      <Download aria-hidden='true' />
                    </button>
                    {canEdit ? (
                      <button
                        type='button'
                        className={styles.iconButton}
                        aria-label={t('articles.resources.files.delete', {
                          name: file.original_name,
                        })}
                        title={t('articles.resources.files.delete', {
                          name: file.original_name,
                        })}
                        onClick={() => setFileToDelete(file)}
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
        <section
          ref={linkSectionRef}
          className={styles.panel}
          aria-labelledby={`${headingId}-links`}
        >
          <div className={styles.panelHeader}>
            <Title
              id={`${headingId}-links`}
              variant='h3'
              typographySize='large'
            >
              {t('articles.resources.links.title')}
            </Title>
            {canEdit ? (
              <Button
                ref={linkAddRef}
                className={styles.addButton}
                variant='ghost'
                aria-label={t('articles.resources.links.attach')}
                title={t('articles.resources.links.attach')}
                onClick={() => {
                  setLinkError(null)
                  setLinkModalOpen(true)
                }}
              >
                <Plus aria-hidden='true' />
              </Button>
            ) : null}
          </div>
          {links.isLoading ? (
            <Text className={styles.empty}>
              {t('articles.resources.loading')}
            </Text>
          ) : links.isError ? (
            <div className={styles.error} role='alert'>
              <Text>{t('articles.resources.loadError')}</Text>
              <Button
                appearance='outlined'
                onClick={() => void links.refetch()}
              >
                {t('articles.resources.retry')}
              </Button>
            </div>
          ) : externalLinks.length === 0 ? (
            <Text className={styles.empty}>
              {t('articles.resources.links.empty')}
            </Text>
          ) : (
            <ul className={styles.list}>
              {externalLinks.map((link) => (
                <li key={link.id} className={styles.item}>
                  <div className={styles.itemMain}>
                    <span className={styles.icon}>
                      <ExternalLink aria-hidden='true' />
                    </span>
                    <div className={styles.itemText}>
                      <a
                        className={styles.link}
                        href={link.url}
                        target='_blank'
                        rel='noopener noreferrer'
                        aria-label={t('articles.resources.links.open', {
                          name: link.label,
                        })}
                      >
                        {link.label}
                      </a>
                      <Text className={styles.meta} typographySize='small'>
                        {linkHost(link.url)}
                      </Text>
                    </div>
                  </div>
                  {canEdit ? (
                    <div className={styles.itemActions}>
                      <button
                        type='button'
                        className={styles.iconButton}
                        aria-label={t('articles.resources.links.delete', {
                          name: link.label,
                        })}
                        title={t('articles.resources.links.delete', {
                          name: link.label,
                        })}
                        onClick={() => setLinkToDelete(link)}
                      >
                        <Trash2 aria-hidden='true' />
                      </button>
                    </div>
                  ) : null}
                </li>
              ))}
            </ul>
          )}
          {links.hasNextPage ? (
            <Button
              appearance='outlined'
              disabled={links.isFetchingNextPage}
              onClick={() => void links.fetchNextPage()}
            >
              {t('articles.resources.loadMore')}
            </Button>
          ) : null}
        </section>
      </div>
      <Dialog
        open={linkModalOpen}
        onClose={() => {
          if (!createLink.isPending) setLinkModalOpen(false)
        }}
        title={t('articles.resources.links.dialogTitle')}
        dismissible={!createLink.isPending}
      >
        <form className={styles.form} onSubmit={submitLink}>
          <div className={styles.field}>
            <Label htmlFor={`${headingId}-link-label`}>
              {t('articles.resources.links.label')}
            </Label>
            <InputText
              id={`${headingId}-link-label`}
              maxLength={200}
              placeholder={t('articles.resources.links.labelPlaceholder')}
              value={linkLabel}
              onChange={(event) => setLinkLabel(event.target.value)}
            />
          </div>
          <div className={styles.field}>
            <Label htmlFor={`${headingId}-link-url`}>
              {t('articles.resources.links.url')}
            </Label>
            <InputText
              id={`${headingId}-link-url`}
              maxLength={2048}
              placeholder={t('articles.resources.links.urlPlaceholder')}
              type='url'
              value={linkURL}
              onChange={(event) => setLinkURL(event.target.value)}
            />
          </div>
          {linkError ? (
            <div className={styles.error} role='alert'>
              <Text>{linkError}</Text>
            </div>
          ) : null}
          <div className={styles.dialogActions}>
            <Button
              appearance='outlined'
              disabled={createLink.isPending}
              onClick={() => setLinkModalOpen(false)}
            >
              {t('articles.actions.cancel')}
            </Button>
            <Button type='submit' disabled={createLink.isPending}>
              <Plus size={16} aria-hidden='true' />
              {t('articles.resources.links.add')}
            </Button>
          </div>
        </form>
      </Dialog>
      <Dialog
        open={fileToDelete !== null}
        onClose={() => setFileToDelete(null)}
        title={t('articles.resources.confirm.fileTitle')}
        description={t('articles.resources.confirm.fileDescription', {
          name: fileToDelete?.original_name ?? '',
        })}
        dismissible={!deletingFile}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={deletingFile}
            onClick={() => setFileToDelete(null)}
          >
            {t('articles.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={deletingFile}
            onClick={() => void confirmFileDelete()}
          >
            {t('articles.actions.delete')}
          </Button>
        </div>
      </Dialog>
      <Dialog
        open={linkToDelete !== null}
        onClose={() => setLinkToDelete(null)}
        title={t('articles.resources.confirm.linkTitle')}
        description={t('articles.resources.confirm.linkDescription', {
          name: linkToDelete?.label ?? '',
        })}
        dismissible={!deleteLink.isPending}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={deleteLink.isPending}
            onClick={() => setLinkToDelete(null)}
          >
            {t('articles.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={deleteLink.isPending}
            onClick={() => void confirmLinkDelete()}
          >
            {t('articles.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </section>
  )
})

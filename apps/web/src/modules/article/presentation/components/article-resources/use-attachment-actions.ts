import type { TFunction } from 'i18next'
import { useState } from 'react'
import {
  completeArticleFileUpload,
  confirmArticleFileUpload,
  deleteArticleFile,
  requestArticleFileUpload,
} from '@/modules/article/application/files'
import type { ArticleFile } from '@/modules/article/domain/types'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import {
  type AttachmentFailure,
  attachmentMimeType,
  validateAttachment,
} from '@/modules/article/presentation/utils/attachments'
import { downloadArticleAttachment } from '@/modules/article/presentation/utils/download'
import { ApiError } from '@/shared/http/api-error'
import { toast } from '@/shared/utils/toast'

export type PendingUpload = {
  file: File
  uploadId?: string
}

export function useAttachmentActions({
  articleId,
  maxAttachmentBytes,
  maxLabel,
  onChanged,
  t,
}: {
  articleId: string
  maxAttachmentBytes: number
  maxLabel: string
  onChanged: () => Promise<unknown>
  t: TFunction
}) {
  const [failure, setFailure] = useState<AttachmentFailure | null>(null)
  const [pending, setPending] = useState<PendingUpload | null>(null)
  const [uploading, setUploading] = useState(false)
  const [uploadError, setUploadError] = useState<string | null>(null)
  const [downloadingId, setDownloadingId] = useState<string | null>(null)
  const [fileToDelete, setFileToDelete] = useState<ArticleFile | null>(null)
  const [deletingFile, setDeletingFile] = useState(false)

  const completeUpload = async () => {
    await onChanged()
    setPending(null)
    setFailure(null)
    setUploadError(null)
    toast.success(t('articles.resources.files.uploaded'))
  }

  const createUpload = async (file: File) => {
    setPending({ file })
    const mimeType = attachmentMimeType(file)
    const upload = await requestArticleFileUpload(articleId, {
      inlineImage: false,
      mimeType: mimeType,
      originalName: file.name,
      sizeBytes: file.size,
    })
    setPending({ file, uploadId: upload.id })
    await completeArticleFileUpload(articleId, upload, file, mimeType)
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
          await confirmArticleFileUpload(articleId, pending.uploadId)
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
            await confirmArticleFileUpload(
              articleId,
              pending.uploadId,
              'error',
            ).catch(() => undefined)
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
      await deleteArticleFile(articleId, fileToDelete.id)
      await onChanged()
      toast.success(t('articles.resources.files.deleted'))
      setFileToDelete(null)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    } finally {
      setDeletingFile(false)
    }
  }

  const failureMessage = (value: AttachmentFailure) =>
    value === 'empty'
      ? t('articles.resources.files.emptyFile')
      : t('articles.resources.files.tooLarge', { size: maxLabel })

  return {
    confirmFileDelete,
    deletingFile,
    download,
    downloadingId,
    failure,
    failureMessage,
    fileToDelete,
    pending,
    retryUpload,
    selectFile: (file: File) => {
      if (uploading || pending) return
      void startUpload(file)
    },
    setFileToDelete,
    setPending,
    setUploadError,
    uploading,
    uploadError,
  }
}

import type { TFunction } from 'i18next'
import { useRef, useState } from 'react'
import {
  ArticleFileUploadError,
  useDeleteArticleFileMutation,
  useUploadArticleFileMutation,
} from '@/modules/article/application/files'
import type { ArticleFile } from '@/modules/article/domain/types'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import {
  type AttachmentFailure,
  attachmentMimeType,
  validateAttachment,
} from '@/modules/article/presentation/utils/attachments'
import { downloadArticleAttachment } from '@/modules/article/presentation/utils/download'
import { toast } from '@/shared/utils/toast'

export type PendingUpload = {
  file: File
  uploadId?: string
}

export function useAttachmentActions({
  articleId,
  maxAttachmentBytes,
  maxLabel,
  t,
}: {
  articleId: string
  maxAttachmentBytes: number
  maxLabel: string
  t: TFunction
}) {
  const uploadMutation = useUploadArticleFileMutation(articleId)
  const deleteMutation = useDeleteArticleFileMutation(articleId)
  const uploadGuard = useRef(false)
  const deleteGuard = useRef(false)
  const [failure, setFailure] = useState<AttachmentFailure | null>(null)
  const [pending, setPending] = useState<PendingUpload | null>(null)
  const [uploadError, setUploadError] = useState<string | null>(null)
  const [downloadingIds, setDownloadingIds] = useState<ReadonlySet<string>>(
    new Set(),
  )
  const downloadingRef = useRef(new Set<string>())
  const [fileToDelete, setFileToDelete] = useState<ArticleFile | null>(null)

  const runUpload = async (file: File, uploadId?: string) => {
    if (uploadGuard.current) return
    uploadGuard.current = true
    setFailure(null)
    setUploadError(null)
    setPending({ file, uploadId })
    try {
      await uploadMutation.mutateAsync({
        file,
        mimeType: attachmentMimeType(file),
        uploadId,
      })
      setPending(null)
      setFailure(null)
      setUploadError(null)
      toast.success(t('articles.resources.files.uploaded'))
    } catch (error) {
      const nextUploadId =
        error instanceof ArticleFileUploadError ? error.uploadId : uploadId
      setPending({ file, uploadId: nextUploadId })
      setUploadError(t(articleErrorMessageKey(error)))
    } finally {
      uploadGuard.current = false
    }
  }

  const selectFile = (file: File) => {
    if (uploadGuard.current || pending) return
    const invalid = validateAttachment(file, maxAttachmentBytes)
    if (invalid) {
      setFailure(invalid)
      setPending(null)
      setUploadError(null)
      return
    }
    void runUpload(file)
  }

  const retryUpload = () => {
    if (!pending || uploadGuard.current) return
    void runUpload(pending.file, pending.uploadId)
  }

  const download = async (file: ArticleFile) => {
    if (downloadingRef.current.has(file.id)) return
    downloadingRef.current.add(file.id)
    setDownloadingIds(new Set(downloadingRef.current))
    try {
      await downloadArticleAttachment(articleId, file.id)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    } finally {
      downloadingRef.current.delete(file.id)
      setDownloadingIds(new Set(downloadingRef.current))
    }
  }

  const confirmFileDelete = async () => {
    if (!fileToDelete || deleteGuard.current) return
    deleteGuard.current = true
    try {
      await deleteMutation.mutateAsync(fileToDelete.id)
      toast.success(t('articles.resources.files.deleted'))
      setFileToDelete(null)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    } finally {
      deleteGuard.current = false
    }
  }

  const failureMessage = (value: AttachmentFailure) =>
    value === 'empty'
      ? t('articles.resources.files.emptyFile')
      : t('articles.resources.files.tooLarge', { size: maxLabel })

  return {
    confirmFileDelete,
    deletingFile: deleteMutation.isPending,
    download,
    downloadingIds,
    failure,
    failureMessage,
    fileToDelete,
    pending,
    retryUpload,
    selectFile,
    setFileToDelete,
    setPending,
    setUploadError,
    uploading: uploadMutation.isPending,
    uploadError,
  }
}

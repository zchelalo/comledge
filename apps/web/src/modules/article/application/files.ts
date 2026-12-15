import {
  onlineManager,
  useMutation,
  useQueryClient,
} from '@tanstack/react-query'
import { articleApi } from '@/modules/article/adapters/http'
import { articleAttachmentsQueryKey } from '@/modules/article/application/articles'
import type {
  ArticleFile,
  ArticleFileUploadInput,
  ArticleUpload,
} from '@/modules/article/domain/types'
import { ApiError } from '@/shared/http/api-error'

// File transport belongs to the application layer: components ask for an
// upload, a URL, or a deletion and never talk to the storage or the API
// directly.

export async function requestArticleFileUpload(
  articleId: string,
  input: ArticleFileUploadInput,
): Promise<ArticleUpload> {
  return articleApi.requestArticleFileUpload(articleId, input)
}

export async function confirmArticleFileUpload(
  articleId: string,
  fileId: string,
  status: 'available' | 'error' = 'available',
): Promise<ArticleFile> {
  return articleApi.confirmArticleFileUpload(articleId, fileId, status)
}

// completeArticleFileUpload writes the object to the pre-signed URL and confirms
// it. A confirmation retry must not repeat the PUT, so callers keep the upload
// returned by requestArticleFileUpload between attempts.
export async function completeArticleFileUpload(
  articleId: string,
  upload: ArticleUpload,
  file: File,
  mimeType: string,
): Promise<ArticleFile> {
  await articleApi.uploadToSignedUrl(upload.uploadUrl, file, mimeType)
  return confirmArticleFileUpload(articleId, upload.id)
}

export async function deleteArticleFile(articleId: string, fileId: string) {
  await articleApi.deleteArticleFile(articleId, fileId)
}

export async function getArticleFile(
  articleId: string,
  fileId: string,
  signal?: AbortSignal,
): Promise<ArticleFile> {
  return articleApi.getArticleFile(articleId, fileId, signal)
}

export async function resolveArticleFileUrl(
  articleId: string,
  fileId: string,
): Promise<string> {
  const file = await getArticleFile(articleId, fileId)
  if (!file.downloadUrl) throw new Error('article file unavailable')
  return file.downloadUrl
}

// uploadArticleFile requests, writes, and confirms an inline image or a normal
// attachment in one step.
export async function uploadArticleFile(
  articleId: string,
  file: File,
  options: { inlineImage: boolean; mimeType?: string },
): Promise<{ fileId: string; downloadUrl: string }> {
  const mimeType = options.mimeType ?? (file.type || 'application/octet-stream')
  const upload = await requestArticleFileUpload(articleId, {
    inlineImage: options.inlineImage,
    mimeType: mimeType,
    originalName: file.name,
    sizeBytes: file.size,
  })
  const confirmed = await completeArticleFileUpload(
    articleId,
    upload,
    file,
    mimeType,
  )
  return { downloadUrl: confirmed.downloadUrl ?? '', fileId: confirmed.id }
}

export async function uploadArticleImage(articleId: string, file: File) {
  return uploadArticleFile(articleId, file, { inlineImage: true })
}

export type ArticleFileUploadAttempt = {
  file: File
  mimeType: string
  uploadId?: string
}

export class ArticleOfflineError extends Error {
  constructor() {
    super('article attachment mutation requires a network connection')
    this.name = 'ArticleOfflineError'
  }
}

function requireOnline() {
  if (!onlineManager.isOnline()) throw new ArticleOfflineError()
}

// The application layer keeps the recoverable upload id when a request fails so
// presentation can offer an explicit retry without interpreting HTTP codes.
export class ArticleFileUploadError extends Error {
  readonly original: unknown
  readonly uploadId?: string

  constructor(original: unknown, uploadId?: string) {
    super(
      original instanceof Error
        ? original.message
        : 'article file upload failed',
    )
    this.name = 'ArticleFileUploadError'
    this.original = original
    this.uploadId = uploadId
  }
}

function isUploadConflict(error: unknown, code: string) {
  return error instanceof ApiError && error.code === code
}

// resumeArticleFileUpload first confirms an existing upload attempt, because a
// lost response must not repeat the object PUT. Only missing or expired uploads
// open one replacement attempt.
export async function resumeArticleFileUpload(
  articleId: string,
  input: ArticleFileUploadAttempt,
): Promise<ArticleFile> {
  let uploadId = input.uploadId
  try {
    requireOnline()
    if (uploadId) {
      try {
        return await confirmArticleFileUpload(articleId, uploadId)
      } catch (error) {
        if (isUploadConflict(error, 'article_file_not_ready')) {
          await confirmArticleFileUpload(articleId, uploadId, 'error').catch(
            () => undefined,
          )
        } else if (!isUploadConflict(error, 'article_file_not_found')) {
          throw error
        }
        uploadId = undefined
      }
    }
    const upload = await requestArticleFileUpload(articleId, {
      inlineImage: false,
      mimeType: input.mimeType,
      originalName: input.file.name,
      sizeBytes: input.file.size,
    })
    uploadId = upload.id
    await articleApi.uploadToSignedUrl(
      upload.uploadUrl,
      input.file,
      input.mimeType,
    )
    return await confirmArticleFileUpload(articleId, upload.id)
  } catch (error) {
    throw new ArticleFileUploadError(error, uploadId)
  }
}

export function useUploadArticleFileMutation(articleId: string) {
  const queryClient = useQueryClient()
  return useMutation<
    ArticleFile,
    ArticleFileUploadError,
    ArticleFileUploadAttempt
  >({
    mutationFn: (input: ArticleFileUploadAttempt) =>
      resumeArticleFileUpload(articleId, input),
    networkMode: 'always',
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: articleAttachmentsQueryKey(articleId),
      }),
  })
}

export function useDeleteArticleFileMutation(articleId: string) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (fileId: string) => {
      requireOnline()
      return deleteArticleFile(articleId, fileId)
    },
    networkMode: 'always',
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: articleAttachmentsQueryKey(articleId),
      }),
  })
}

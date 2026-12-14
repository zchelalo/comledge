import { articleApi } from '@/modules/article/adapters/http'
import type {
  ArticleFile,
  ArticleFileUploadInput,
  ArticleUpload,
} from '@/modules/article/domain/types'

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

import { z } from 'zod'
import {
  toArticleExternalLink,
  toArticleFile,
  toArticleUpload,
  toFileUploadWire,
} from '@/modules/article/adapters/http/map-article'
import {
  articleExternalLinkWireSchema,
  articleFileWireSchema,
  articleUploadWireSchema,
} from '@/modules/article/adapters/http/wire-article'
import type {
  ArticleExternalLink,
  ArticleExternalLinkInput,
  ArticleFile,
  ArticleFileUploadInput,
  ArticleUpload,
} from '@/modules/article/domain/types'
import { ApiError } from '@/shared/http/api-error'
import { apiRequest } from '@/shared/http/client'
import { type CursorMetaWire, toCursorMeta } from '@/shared/http/types'

export const resourceApi = {
  async listArticleAttachments(
    articleId: string,
    options: { cursor?: string; limit: number },
    signal?: AbortSignal,
  ) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    const envelope = await apiRequest<unknown, CursorMetaWire>({
      path: `/api/v1/articles/${articleId}/files?${search.toString()}`,
      signal,
    })
    return {
      files: z
        .array(articleFileWireSchema)
        .parse(envelope.data)
        .map(toArticleFile),
      meta: toCursorMeta(envelope.meta),
    }
  },
  async listArticleExternalLinks(
    articleId: string,
    options: { cursor?: string; limit: number },
    signal?: AbortSignal,
  ) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    const envelope = await apiRequest<
      { external_links: unknown },
      CursorMetaWire
    >({
      path: `/api/v1/articles/${articleId}/external-links?${search.toString()}`,
      signal,
    })
    return {
      links: z
        .array(articleExternalLinkWireSchema)
        .parse(envelope.data?.external_links)
        .map(toArticleExternalLink),
      meta: toCursorMeta(envelope.meta),
    }
  },
  async createArticleExternalLink(
    articleId: string,
    input: ArticleExternalLinkInput,
  ): Promise<ArticleExternalLink> {
    const envelope = await apiRequest<{ external_link: unknown }>({
      body: input,
      method: 'POST',
      path: `/api/v1/articles/${articleId}/external-links`,
    })
    return toArticleExternalLink(
      articleExternalLinkWireSchema.parse(envelope.data?.external_link),
    )
  },
  async deleteArticleExternalLink(articleId: string, linkId: string) {
    await apiRequest({
      method: 'DELETE',
      path: `/api/v1/articles/${articleId}/external-links/${linkId}`,
    })
  },
  async requestArticleFileUpload(
    articleId: string,
    input: ArticleFileUploadInput,
  ): Promise<ArticleUpload> {
    const envelope = await apiRequest<unknown>({
      body: toFileUploadWire(input),
      method: 'POST',
      path: `/api/v1/articles/${articleId}/files`,
    })
    return toArticleUpload(articleUploadWireSchema.parse(envelope.data))
  },
  async confirmArticleFileUpload(
    articleId: string,
    fileId: string,
    status: 'available' | 'error' = 'available',
  ): Promise<ArticleFile> {
    const envelope = await apiRequest<unknown>({
      body: { status },
      method: 'POST',
      path: `/api/v1/articles/${articleId}/files/${fileId}/confirm`,
    })
    return toArticleFile(articleFileWireSchema.parse(envelope.data))
  },
  async getArticleFile(
    articleId: string,
    fileId: string,
    signal?: AbortSignal,
  ): Promise<ArticleFile> {
    const envelope = await apiRequest<unknown>({
      path: `/api/v1/articles/${articleId}/files/${fileId}`,
      signal,
    })
    return toArticleFile(articleFileWireSchema.parse(envelope.data))
  },
  async deleteArticleFile(articleId: string, fileId: string) {
    await apiRequest({
      method: 'DELETE',
      path: `/api/v1/articles/${articleId}/files/${fileId}`,
    })
  },
  // The pre-signed URL is a direct storage PUT: it must not carry the API
  // credentials or the JSON content type used by the application client.
  async uploadToSignedUrl(url: string, body: Blob, contentType: string) {
    const response = await fetch(url, {
      body,
      headers: { 'Content-Type': contentType },
      method: 'PUT',
    })
    if (!response.ok) {
      throw new ApiError({
        code: 'upload_failed',
        message: 'storage upload failed',
        status: response.status,
      })
    }
  },
}

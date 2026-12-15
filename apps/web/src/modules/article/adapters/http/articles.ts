import {
  parseArticleMutation,
  toArticleCreateWire,
  toArticleDetail,
  toArticleListItem,
  toContentBody,
  toIdentityWire,
} from '@/modules/article/adapters/http/map-article'
import {
  articleDetailWireSchema,
  articleListItemWireSchema,
} from '@/modules/article/adapters/http/wire-article'
import type {
  ArticleContentBase,
  ArticleContentInput,
  ArticleIdentityInput,
  ArticleInput,
  ArticleListOptions,
  ServerArticleExportFormat,
} from '@/modules/article/domain/types'
import { apiRequest, apiResponse } from '@/shared/http/client'
import { type CursorMetaWire, toCursorMeta } from '@/shared/http/types'

export const articleCrudApi = {
  async articles(options: ArticleListOptions, signal?: AbortSignal) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    if (options.search) search.set('search', options.search)
    if (options.inContent) search.set('in_content', 'true')
    if (options.sectionId) search.set('section_id', options.sectionId)
    if (options.articleTypeId)
      search.set('article_type_id', options.articleTypeId)
    if (options.articleLevelId)
      search.set('article_level_id', options.articleLevelId)
    if (options.collection) search.set('collection', options.collection)
    if (options.sort) search.set('sort', options.sort)
    const envelope = await apiRequest<{ articles: unknown }, CursorMetaWire>({
      path: `/api/v1/articles?${search.toString()}`,
      signal,
    })
    return {
      articles: articleListItemWireSchema
        .array()
        .parse(envelope.data?.articles)
        .map(toArticleListItem),
      meta: toCursorMeta(envelope.meta),
    }
  },
  async getArticle(slugOrId: string, signal?: AbortSignal) {
    const envelope = await apiRequest<Record<string, unknown>>({
      path: `/api/v1/articles/${encodeURIComponent(slugOrId)}`,
      signal,
    })
    return toArticleDetail(articleDetailWireSchema.parse(envelope.data))
  },
  async createArticle(input: ArticleInput, idempotencyKey?: string) {
    const envelope = await apiRequest<{ article: unknown; version: unknown }>({
      body: toArticleCreateWire(input),
      idempotencyKey,
      method: 'POST',
      path: '/api/v1/articles',
    })
    return parseArticleMutation(envelope.data)
  },
  async updateArticle(
    id: string,
    input: ArticleContentInput,
    base?: ArticleContentBase,
  ) {
    const envelope = await apiRequest<{ article: unknown; version: unknown }>({
      body: toContentBody(input, base),
      method: 'PATCH',
      path: `/api/v1/articles/${id}`,
    })
    return parseArticleMutation(envelope.data)
  },
  async renameArticle(id: string, input: ArticleIdentityInput) {
    const envelope = await apiRequest<{ article: unknown; version: unknown }>({
      body: toIdentityWire(input),
      method: 'PATCH',
      path: `/api/v1/articles/${id}/identity`,
    })
    return parseArticleMutation(envelope.data)
  },
  async publishArticle(
    id: string,
    input?: ArticleContentInput,
    base?: ArticleContentBase,
  ) {
    const body = input ? toContentBody(input, base) : undefined
    const envelope = await apiRequest<{ article: unknown; version: unknown }>({
      method: 'POST',
      path: `/api/v1/articles/${id}/publish`,
      ...(body ? { body } : {}),
    })
    return parseArticleMutation(envelope.data)
  },
  async archiveArticle(id: string) {
    await apiRequest({ method: 'POST', path: `/api/v1/articles/${id}/archive` })
  },
  async deleteArticle(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/articles/${id}` })
  },
  async reassignArticleOwner(id: string, ownerId: string) {
    await apiRequest({
      body: { owner_id: ownerId },
      method: 'PATCH',
      path: `/api/v1/articles/${id}/owner`,
    })
  },
  async exportArticle(id: string, format: ServerArticleExportFormat) {
    const response = await apiResponse({
      body: { format },
      method: 'POST',
      path: `/api/v1/articles/${id}/exports`,
    })
    const disposition = response.headers.get('Content-Disposition') ?? ''
    const filename =
      disposition.match(/filename="?([^";]+)"?/i)?.[1] ??
      `article.${format === 'plain_text' ? 'txt' : 'pdf'}`
    return { blob: await response.blob(), filename }
  },
}

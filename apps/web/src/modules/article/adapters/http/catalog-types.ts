import { catalogSearch } from '@/modules/article/adapters/http/query'
import {
  articleLevelWireSchema,
  articleTypeWireSchema,
  toArticleLevel,
  toArticleLevelWire,
  toArticleType,
  toArticleTypeWire,
} from '@/modules/article/adapters/http/wire-catalog'
import type { CatalogListOptions } from '@/modules/article/domain/list-options'
import type {
  ArticleLevelInput,
  ArticleTypeInput,
} from '@/modules/article/domain/types'
import { apiRequest } from '@/shared/http/client'
import { type CursorMetaWire, toCursorMeta } from '@/shared/http/types'

export const catalogTypesApi = {
  async articleTypeOptionsPage(
    options: CatalogListOptions,
    signal?: AbortSignal,
  ) {
    const envelope = await apiRequest<
      { article_types: unknown },
      CursorMetaWire
    >({
      path: `/api/v1/article-options/types?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      articleTypes: articleTypeWireSchema
        .array()
        .parse(envelope.data?.article_types)
        .map(toArticleType),
      meta: toCursorMeta(envelope.meta),
    }
  },
  async articleLevelOptionsPage(
    options: CatalogListOptions,
    signal?: AbortSignal,
  ) {
    const envelope = await apiRequest<
      { article_levels: unknown },
      CursorMetaWire
    >({
      path: `/api/v1/article-options/levels?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      articleLevels: articleLevelWireSchema
        .array()
        .parse(envelope.data?.article_levels)
        .map(toArticleLevel),
      meta: toCursorMeta(envelope.meta),
    }
  },
  async articleTypes(options: CatalogListOptions, signal?: AbortSignal) {
    const envelope = await apiRequest<
      { article_types: unknown },
      CursorMetaWire
    >({
      path: `/api/v1/article-types?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: toCursorMeta(envelope.meta),
      articleTypes: articleTypeWireSchema
        .array()
        .parse(envelope.data?.article_types)
        .map(toArticleType),
    }
  },
  async getArticleType(keyOrId: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ article_type: unknown }>({
      path: `/api/v1/article-types/${encodeURIComponent(keyOrId)}`,
      signal,
    })
    return toArticleType(
      articleTypeWireSchema.parse(envelope.data?.article_type),
    )
  },
  async createArticleType(input: ArticleTypeInput) {
    const envelope = await apiRequest<{ article_type: unknown }>({
      body: toArticleTypeWire(input),
      method: 'POST',
      path: '/api/v1/article-types',
    })
    return toArticleType(
      articleTypeWireSchema.parse(envelope.data?.article_type),
    )
  },
  async updateArticleType(id: string, input: ArticleTypeInput) {
    await apiRequest({
      body: toArticleTypeWire(input),
      method: 'PATCH',
      path: `/api/v1/article-types/${id}`,
    })
  },
  async deleteArticleType(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/article-types/${id}` })
  },
  async articleLevels(options: CatalogListOptions, signal?: AbortSignal) {
    const envelope = await apiRequest<
      { article_levels: unknown },
      CursorMetaWire
    >({
      path: `/api/v1/article-levels?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: toCursorMeta(envelope.meta),
      articleLevels: articleLevelWireSchema
        .array()
        .parse(envelope.data?.article_levels)
        .map(toArticleLevel),
    }
  },
  async getArticleLevel(keyOrId: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ article_level: unknown }>({
      path: `/api/v1/article-levels/${encodeURIComponent(keyOrId)}`,
      signal,
    })
    return toArticleLevel(
      articleLevelWireSchema.parse(envelope.data?.article_level),
    )
  },
  async createArticleLevel(input: ArticleLevelInput) {
    const envelope = await apiRequest<{ article_level: unknown }>({
      body: toArticleLevelWire(input),
      method: 'POST',
      path: '/api/v1/article-levels',
    })
    return toArticleLevel(
      articleLevelWireSchema.parse(envelope.data?.article_level),
    )
  },
  async updateArticleLevel(id: string, input: ArticleLevelInput) {
    await apiRequest({
      body: toArticleLevelWire(input),
      method: 'PATCH',
      path: `/api/v1/article-levels/${id}`,
    })
  },
  async deleteArticleLevel(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/article-levels/${id}` })
  },
}

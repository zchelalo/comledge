import { z } from 'zod'
import {
  type ArticleContentBase,
  type ArticleContentInput,
  type ArticleExternalLink,
  type ArticleExternalLinkInput,
  type ArticleFile,
  type ArticleFileUploadInput,
  type ArticleIdentityInput,
  type ArticleInput,
  type ArticleLevelInput,
  type ArticleListOptions,
  type ArticleMutationResult,
  type ArticleTypeInput,
  type ArticleUpload,
  articleDetailSchema,
  articleExternalLinkSchema,
  articleFileSchema,
  articleLevelSchema,
  articleListItemSchema,
  articleSchema,
  articleTypeSchema,
  articleUploadSchema,
  articleVersionSchema,
  catalogACLSchema,
  catalogPermissionSchema,
  catalogRoleSchema,
  catalogUserSchema,
  type PermissionEffect,
  type SectionInput,
  type ServerArticleExportFormat,
  sectionSchema,
} from '@/modules/article/domain/types'
import { apiRequest, apiResponse } from '@/shared/http/client'
import type { CursorMeta } from '@/shared/http/types'

export type SectionListOptions = {
  cursor?: string
  limit: number
  parentId?: string
  scope?: 'all'
  search?: string
}

export type CatalogListOptions = {
  articleTypeId?: string
  cursor?: string
  intent?: 'create'
  limit: number
  search?: string
}

type CatalogKind = 'article-types' | 'article-levels' | 'articles'
type PrincipalKind = 'users' | 'roles'

function parseArticleMutation(
  data: { article: unknown; version: unknown } | undefined,
): ArticleMutationResult {
  return {
    article: articleSchema.parse(data?.article),
    version: articleVersionSchema.parse(data?.version),
  }
}

function catalogSearch(options: CatalogListOptions) {
  const search = new URLSearchParams({ limit: String(options.limit) })
  if (options.cursor) search.set('cursor', options.cursor)
  if (options.intent) search.set('intent', options.intent)
  if (options.articleTypeId)
    search.set('article_type_id', options.articleTypeId)
  if (options.search) search.set('search', options.search)
  return search
}

export const articleApi = {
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
    const envelope = await apiRequest<{ articles: unknown }, CursorMeta>({
      path: `/api/v1/articles?${search.toString()}`,
      signal,
    })
    return {
      articles: articleListItemSchema.array().parse(envelope.data?.articles),
      meta: envelope.meta ?? {},
    }
  },
  async getArticle(slugOrId: string, signal?: AbortSignal) {
    const envelope = await apiRequest<Record<string, unknown>>({
      path: `/api/v1/articles/${encodeURIComponent(slugOrId)}`,
      signal,
    })
    return articleDetailSchema.parse(envelope.data)
  },
  async createArticle(input: ArticleInput, idempotencyKey?: string) {
    const envelope = await apiRequest<{ article: unknown; version: unknown }>({
      body: input,
      idempotencyKey,
      method: 'POST',
      path: '/api/v1/articles',
    })
    return parseArticleMutation(envelope.data)
  },
  async listArticleAttachments(
    articleId: string,
    options: { cursor?: string; limit: number },
    signal?: AbortSignal,
  ) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    const envelope = await apiRequest<unknown, CursorMeta>({
      path: `/api/v1/articles/${articleId}/files?${search.toString()}`,
      signal,
    })
    const meta: CursorMeta = envelope.meta ?? {}
    return {
      files: z.array(articleFileSchema).parse(envelope.data),
      meta,
    }
  },
  async listArticleExternalLinks(
    articleId: string,
    options: { cursor?: string; limit: number },
    signal?: AbortSignal,
  ) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    const envelope = await apiRequest<{ external_links: unknown }, CursorMeta>({
      path: `/api/v1/articles/${articleId}/external-links?${search.toString()}`,
      signal,
    })
    const meta: CursorMeta = envelope.meta ?? {}
    return {
      links: z
        .array(articleExternalLinkSchema)
        .parse(envelope.data?.external_links),
      meta,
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
    return articleExternalLinkSchema.parse(envelope.data?.external_link)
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
      body: input,
      method: 'POST',
      path: `/api/v1/articles/${articleId}/files`,
    })
    return articleUploadSchema.parse(envelope.data)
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
    return articleFileSchema.parse(envelope.data)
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
    return articleFileSchema.parse(envelope.data)
  },
  async deleteArticleFile(articleId: string, fileId: string) {
    await apiRequest({
      method: 'DELETE',
      path: `/api/v1/articles/${articleId}/files/${fileId}`,
    })
  },
  async updateArticle(
    id: string,
    input: ArticleContentInput,
    base?: ArticleContentBase,
  ) {
    const envelope = await apiRequest<{ article: unknown; version: unknown }>({
      body: {
        ...input,
        base_revision: base?.revision,
        base_version_id: base?.versionId,
      },
      method: 'PATCH',
      path: `/api/v1/articles/${id}`,
    })
    return parseArticleMutation(envelope.data)
  },
  async renameArticle(id: string, input: ArticleIdentityInput) {
    const envelope = await apiRequest<{ article: unknown; version: unknown }>({
      body: input,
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
    const body = input
      ? {
          ...input,
          base_revision: base?.revision,
          base_version_id: base?.versionId,
        }
      : undefined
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
    return apiResponse({
      body: { format },
      method: 'POST',
      path: `/api/v1/articles/${id}/exports`,
    })
  },
  async articleTypeOptionsPage(
    options: CatalogListOptions,
    signal?: AbortSignal,
  ) {
    const envelope = await apiRequest<{ article_types: unknown }, CursorMeta>({
      path: `/api/v1/article-options/types?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      articleTypes: articleTypeSchema
        .array()
        .parse(envelope.data?.article_types),
      meta: envelope.meta ?? {},
    }
  },
  async articleLevelOptionsPage(
    options: CatalogListOptions,
    signal?: AbortSignal,
  ) {
    const envelope = await apiRequest<{ article_levels: unknown }, CursorMeta>({
      path: `/api/v1/article-options/levels?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      articleLevels: articleLevelSchema
        .array()
        .parse(envelope.data?.article_levels),
      meta: envelope.meta ?? {},
    }
  },
  async articleSectionOptionsPage(
    options: CatalogListOptions,
    signal?: AbortSignal,
  ) {
    const envelope = await apiRequest<{ sections: unknown }, CursorMeta>({
      path: `/api/v1/article-options/sections?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      sections: sectionSchema.array().parse(envelope.data?.sections),
    }
  },
  async articleOptionSections(
    options: CatalogListOptions,
    signal?: AbortSignal,
  ) {
    const sections: Array<ReturnType<typeof sectionSchema.parse>> = []
    let cursor = options.cursor
    let lastMeta: CursorMeta = {}
    let hasNext = true
    while (hasNext) {
      const page = await this.articleSectionOptionsPage(
        { ...options, cursor },
        signal,
      )
      sections.push(...page.sections)
      lastMeta = page.meta
      const next = lastMeta.next_cursor
      hasNext = Boolean(next) && next !== cursor
      cursor = next
    }
    return {
      sections,
      meta: lastMeta,
    }
  },
  async sections(options: SectionListOptions, signal?: AbortSignal) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    if (options.parentId) search.set('parent_id', options.parentId)
    if (options.scope) search.set('scope', options.scope)
    if (options.search) search.set('search', options.search)
    const envelope = await apiRequest<{ sections: unknown }, CursorMeta>({
      path: `/api/v1/sections?${search.toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      sections: sectionSchema.array().parse(envelope.data?.sections),
    }
  },
  async getSection(slugOrId: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ section: unknown }>({
      path: `/api/v1/sections/${encodeURIComponent(slugOrId)}`,
      signal,
    })
    return sectionSchema.parse(envelope.data?.section)
  },
  async createSection(input: SectionInput) {
    const envelope = await apiRequest<{ section: unknown }>({
      body: input,
      method: 'POST',
      path: '/api/v1/sections',
    })
    return sectionSchema.parse(envelope.data?.section)
  },
  async updateSection(id: string, input: SectionInput) {
    await apiRequest({
      body: input,
      method: 'PATCH',
      path: `/api/v1/sections/${id}`,
    })
  },
  async deleteSection(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/sections/${id}` })
  },
  async articleTypes(options: CatalogListOptions, signal?: AbortSignal) {
    const envelope = await apiRequest<{ article_types: unknown }, CursorMeta>({
      path: `/api/v1/article-types?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      articleTypes: articleTypeSchema
        .array()
        .parse(envelope.data?.article_types),
    }
  },
  async getArticleType(keyOrId: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ article_type: unknown }>({
      path: `/api/v1/article-types/${encodeURIComponent(keyOrId)}`,
      signal,
    })
    return articleTypeSchema.parse(envelope.data?.article_type)
  },
  async createArticleType(input: ArticleTypeInput) {
    const envelope = await apiRequest<{ article_type: unknown }>({
      body: input,
      method: 'POST',
      path: '/api/v1/article-types',
    })
    return articleTypeSchema.parse(envelope.data?.article_type)
  },
  async updateArticleType(id: string, input: ArticleTypeInput) {
    await apiRequest({
      body: input,
      method: 'PATCH',
      path: `/api/v1/article-types/${id}`,
    })
  },
  async deleteArticleType(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/article-types/${id}` })
  },
  async articleLevels(options: CatalogListOptions, signal?: AbortSignal) {
    const envelope = await apiRequest<{ article_levels: unknown }, CursorMeta>({
      path: `/api/v1/article-levels?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      articleLevels: articleLevelSchema
        .array()
        .parse(envelope.data?.article_levels),
    }
  },
  async getArticleLevel(keyOrId: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ article_level: unknown }>({
      path: `/api/v1/article-levels/${encodeURIComponent(keyOrId)}`,
      signal,
    })
    return articleLevelSchema.parse(envelope.data?.article_level)
  },
  async createArticleLevel(input: ArticleLevelInput) {
    const envelope = await apiRequest<{ article_level: unknown }>({
      body: input,
      method: 'POST',
      path: '/api/v1/article-levels',
    })
    return articleLevelSchema.parse(envelope.data?.article_level)
  },
  async updateArticleLevel(id: string, input: ArticleLevelInput) {
    await apiRequest({
      body: input,
      method: 'PATCH',
      path: `/api/v1/article-levels/${id}`,
    })
  },
  async deleteArticleLevel(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/article-levels/${id}` })
  },
  async catalogUsers(
    options: CatalogListOptions,
    signal?: AbortSignal,
    articleId?: string,
  ) {
    const search = catalogSearch(options)
    search.set('status', 'active')
    const envelope = await apiRequest<{ users: unknown }, CursorMeta>({
      path: articleId
        ? `/api/v1/articles/${articleId}/directory/users?${search.toString()}`
        : `/api/v1/users?${search.toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      users: catalogUserSchema.array().parse(envelope.data?.users),
    }
  },
  async catalogRoles(
    options: CatalogListOptions,
    signal?: AbortSignal,
    articleId?: string,
  ) {
    const envelope = await apiRequest<{ roles: unknown }, CursorMeta>({
      path: articleId
        ? `/api/v1/articles/${articleId}/directory/roles?${catalogSearch(options).toString()}`
        : `/api/v1/roles?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      roles: catalogRoleSchema.array().parse(envelope.data?.roles),
    }
  },
  async catalogPermissions(
    options: CatalogListOptions,
    signal?: AbortSignal,
    articleId?: string,
  ) {
    const envelope = await apiRequest<{ permissions: unknown }, CursorMeta>({
      path: articleId
        ? `/api/v1/articles/${articleId}/directory/permissions?${catalogSearch(options).toString()}`
        : `/api/v1/permissions?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      permissions: catalogPermissionSchema
        .array()
        .parse(envelope.data?.permissions),
    }
  },
  async catalogACL(kind: CatalogKind, id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ users: unknown; roles: unknown }>({
      path: `/api/v1/${kind}/${id}/permissions`,
      signal,
    })
    return catalogACLSchema.parse(envelope.data)
  },
  async setCatalogPermission(
    kind: CatalogKind,
    id: string,
    principalKind: PrincipalKind,
    principalId: string,
    permissionId: string,
    effect: PermissionEffect,
  ) {
    await apiRequest({
      body: { effect },
      method: 'PUT',
      path: `/api/v1/${kind}/${id}/${principalKind}/${principalId}/permissions/${permissionId}`,
    })
  },
  async removeCatalogPermission(
    kind: CatalogKind,
    id: string,
    principalKind: PrincipalKind,
    principalId: string,
    permissionId: string,
  ) {
    await apiRequest({
      method: 'DELETE',
      path: `/api/v1/${kind}/${id}/${principalKind}/${principalId}/permissions/${permissionId}`,
    })
  },
  async setCatalogPermissions(
    kind: CatalogKind,
    id: string,
    principalKind: PrincipalKind,
    principalId: string,
    grants: Array<{ permission_id: string; effect: PermissionEffect }>,
  ) {
    await apiRequest({
      body: { grants },
      method: 'PUT',
      path: `/api/v1/${kind}/${id}/${principalKind}/${principalId}/permissions`,
    })
  },
}

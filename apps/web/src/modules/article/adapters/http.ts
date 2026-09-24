import {
  type ArticleLevelInput,
  type ArticleTypeInput,
  articleLevelSchema,
  articleTypeSchema,
  catalogACLSchema,
  catalogPermissionSchema,
  catalogRoleSchema,
  catalogUserSchema,
  type PermissionEffect,
  type SectionInput,
  sectionSchema,
} from '@/modules/article/domain/types'
import { apiRequest } from '@/shared/http/client'
import type { CursorMeta } from '@/shared/http/types'

export type SectionListOptions = {
  cursor?: string
  limit: number
  parentId?: string
  scope?: 'all'
  search?: string
}

export type CatalogListOptions = {
  cursor?: string
  limit: number
  search?: string
}

type CatalogKind = 'article-types' | 'article-levels'
type PrincipalKind = 'users' | 'roles'

function catalogSearch(options: CatalogListOptions) {
  const search = new URLSearchParams({ limit: String(options.limit) })
  if (options.cursor) search.set('cursor', options.cursor)
  if (options.search) search.set('search', options.search)
  return search
}

export const articleApi = {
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
  async catalogUsers(options: CatalogListOptions, signal?: AbortSignal) {
    const search = catalogSearch(options)
    search.set('status', 'active')
    const envelope = await apiRequest<{ users: unknown }, CursorMeta>({
      path: `/api/v1/users?${search.toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      users: catalogUserSchema.array().parse(envelope.data?.users),
    }
  },
  async catalogRoles(options: CatalogListOptions, signal?: AbortSignal) {
    const envelope = await apiRequest<{ roles: unknown }, CursorMeta>({
      path: `/api/v1/roles?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: envelope.meta ?? {},
      roles: catalogRoleSchema.array().parse(envelope.data?.roles),
    }
  },
  async catalogPermissions(options: CatalogListOptions, signal?: AbortSignal) {
    const envelope = await apiRequest<{ permissions: unknown }, CursorMeta>({
      path: `/api/v1/permissions?${catalogSearch(options).toString()}`,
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

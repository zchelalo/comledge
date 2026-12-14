import { catalogSearch } from '@/modules/article/adapters/http/query'
import {
  catalogACLWireSchema,
  catalogPermissionWireSchema,
  catalogRoleWireSchema,
  catalogUserWireSchema,
  toCatalogACL,
  toCatalogPermission,
  toCatalogRole,
  toCatalogUser,
} from '@/modules/article/adapters/http/wire-catalog'
import type { CatalogListOptions } from '@/modules/article/domain/list-options'
import type { PermissionEffect } from '@/modules/article/domain/types'
import { apiRequest } from '@/shared/http/client'
import { type CursorMetaWire, toCursorMeta } from '@/shared/http/types'

type CatalogKind = 'article-types' | 'article-levels' | 'articles'
type PrincipalKind = 'users' | 'roles'

export const directoryApi = {
  async catalogUsers(
    options: CatalogListOptions,
    signal?: AbortSignal,
    articleId?: string,
  ) {
    const search = catalogSearch(options)
    search.set('status', 'active')
    const envelope = await apiRequest<{ users: unknown }, CursorMetaWire>({
      path: articleId
        ? `/api/v1/articles/${articleId}/directory/users?${search.toString()}`
        : `/api/v1/users?${search.toString()}`,
      signal,
    })
    return {
      meta: toCursorMeta(envelope.meta),
      users: catalogUserWireSchema
        .array()
        .parse(envelope.data?.users)
        .map(toCatalogUser),
    }
  },
  async catalogRoles(
    options: CatalogListOptions,
    signal?: AbortSignal,
    articleId?: string,
  ) {
    const envelope = await apiRequest<{ roles: unknown }, CursorMetaWire>({
      path: articleId
        ? `/api/v1/articles/${articleId}/directory/roles?${catalogSearch(options).toString()}`
        : `/api/v1/roles?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: toCursorMeta(envelope.meta),
      roles: catalogRoleWireSchema
        .array()
        .parse(envelope.data?.roles)
        .map(toCatalogRole),
    }
  },
  async catalogPermissions(
    options: CatalogListOptions,
    signal?: AbortSignal,
    articleId?: string,
  ) {
    const envelope = await apiRequest<{ permissions: unknown }, CursorMetaWire>(
      {
        path: articleId
          ? `/api/v1/articles/${articleId}/directory/permissions?${catalogSearch(options).toString()}`
          : `/api/v1/permissions?${catalogSearch(options).toString()}`,
        signal,
      },
    )
    return {
      meta: toCursorMeta(envelope.meta),
      permissions: catalogPermissionWireSchema
        .array()
        .parse(envelope.data?.permissions)
        .map(toCatalogPermission),
    }
  },
  async catalogACL(kind: CatalogKind, id: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ users: unknown; roles: unknown }>({
      path: `/api/v1/${kind}/${id}/permissions`,
      signal,
    })
    return toCatalogACL(catalogACLWireSchema.parse(envelope.data))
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
    grants: Array<{ effect: PermissionEffect; permissionId: string }>,
  ) {
    await apiRequest({
      body: {
        grants: grants.map((grant) => ({
          effect: grant.effect,
          permission_id: grant.permissionId,
        })),
      },
      method: 'PUT',
      path: `/api/v1/${kind}/${id}/${principalKind}/${principalId}/permissions`,
    })
  },
}

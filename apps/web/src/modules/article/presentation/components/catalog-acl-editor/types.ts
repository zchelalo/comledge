import type { PermissionEffect } from '@/modules/article/domain/types'

export type PrincipalKind = 'users' | 'roles'
export type CatalogKind = 'article-types' | 'article-levels' | 'articles'

export type CatalogACLDraft = Record<
  PrincipalKind,
  Record<string, Record<string, PermissionEffect | undefined>>
>

export const emptyCatalogACLDraft = (): CatalogACLDraft => ({
  roles: {},
  users: {},
})

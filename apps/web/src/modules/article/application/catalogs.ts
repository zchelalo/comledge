import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import {
  articleApi,
  type CatalogListOptions,
} from '@/modules/article/adapters/http'
import type {
  ArticleLevelInput,
  ArticleTypeInput,
  CatalogUser,
  PermissionEffect,
} from '@/modules/article/domain/types'
import { useSelectOptions } from '@/shared/ui/use-select-options'

type CatalogKind = 'article-types' | 'article-levels' | 'articles'
type PrincipalKind = 'users' | 'roles'

export const articleTypesQueryKey = ['article', 'types'] as const
export const articleLevelsQueryKey = ['article', 'levels'] as const
const catalogACLQueryKey = ['article', 'catalog-acl'] as const

export function useArticleTypesQuery(options: CatalogListOptions) {
  return useQuery({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) => articleApi.articleTypes(options, signal),
    queryKey: [...articleTypesQueryKey, 'list', options] as const,
  })
}

export function useArticleTypeQuery(keyOrId: string) {
  return useQuery({
    enabled: Boolean(keyOrId),
    queryFn: ({ signal }) => articleApi.getArticleType(keyOrId, signal),
    queryKey: [...articleTypesQueryKey, 'detail', keyOrId] as const,
  })
}

export function useArticleLevelsQuery(options: CatalogListOptions) {
  return useQuery({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) => articleApi.articleLevels(options, signal),
    queryKey: [...articleLevelsQueryKey, 'list', options] as const,
  })
}

export function useArticleLevelQuery(keyOrId: string) {
  return useQuery({
    enabled: Boolean(keyOrId),
    queryFn: ({ signal }) => articleApi.getArticleLevel(keyOrId, signal),
    queryKey: [...articleLevelsQueryKey, 'detail', keyOrId] as const,
  })
}

function useInvalidateCatalog(queryKey: readonly string[]) {
  const queryClient = useQueryClient()
  return async () => queryClient.invalidateQueries({ queryKey })
}

export function useCreateArticleTypeMutation() {
  const invalidate = useInvalidateCatalog(articleTypesQueryKey)
  return useMutation({
    mutationFn: (input: ArticleTypeInput) =>
      articleApi.createArticleType(input),
    onSuccess: invalidate,
  })
}

export function useUpdateArticleTypeMutation(id: string) {
  const invalidate = useInvalidateCatalog(articleTypesQueryKey)
  return useMutation({
    mutationFn: (input: ArticleTypeInput) =>
      articleApi.updateArticleType(id, input),
    onSuccess: invalidate,
  })
}

export function useDeleteArticleTypeMutation() {
  const invalidate = useInvalidateCatalog(articleTypesQueryKey)
  return useMutation({
    mutationFn: (id: string) => articleApi.deleteArticleType(id),
    onSuccess: invalidate,
  })
}

export function useCreateArticleLevelMutation() {
  const invalidate = useInvalidateCatalog(articleLevelsQueryKey)
  return useMutation({
    mutationFn: (input: ArticleLevelInput) =>
      articleApi.createArticleLevel(input),
    onSuccess: invalidate,
  })
}

export function useUpdateArticleLevelMutation(id: string) {
  const invalidate = useInvalidateCatalog(articleLevelsQueryKey)
  return useMutation({
    mutationFn: (input: ArticleLevelInput) =>
      articleApi.updateArticleLevel(id, input),
    onSuccess: invalidate,
  })
}

export function useDeleteArticleLevelMutation() {
  const invalidate = useInvalidateCatalog(articleLevelsQueryKey)
  return useMutation({
    mutationFn: (id: string) => articleApi.deleteArticleLevel(id),
    onSuccess: invalidate,
  })
}

const toCatalogUserOption = (user: CatalogUser) => ({
  label: `${user.display_name} · ${user.email}`,
  value: user.id,
})

export function useCatalogUserSelectOptions(articleId?: string) {
  return useSelectOptions({
    queryFn: async ({ cursor, limit, search, signal }) => {
      const page = await articleApi.catalogUsers(
        { cursor, limit, search },
        signal,
        articleId,
      )
      return { items: page.users, nextCursor: page.meta.next_cursor }
    },
    queryKey: ['article', 'acl-users', 'select', articleId ?? 'all'] as const,
    toOption: toCatalogUserOption,
  })
}

export function useCatalogUsersQuery(
  options: CatalogListOptions,
  articleId?: string,
) {
  return useQuery({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) =>
      articleApi.catalogUsers(options, signal, articleId),
    queryKey: ['article', 'acl-users', articleId, options] as const,
  })
}

export function useCatalogRolesQuery(
  options: CatalogListOptions,
  articleId?: string,
) {
  return useQuery({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) =>
      articleApi.catalogRoles(options, signal, articleId),
    queryKey: ['article', 'acl-roles', articleId, options] as const,
  })
}

export function useCatalogPermissionsQuery(
  options: CatalogListOptions,
  articleId?: string,
) {
  return useQuery({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) =>
      articleApi.catalogPermissions(options, signal, articleId),
    queryKey: ['article', 'acl-permissions', articleId, options] as const,
  })
}

export function useCatalogACLQuery(kind: CatalogKind, id: string) {
  return useQuery({
    enabled: Boolean(id),
    queryFn: ({ signal }) => articleApi.catalogACL(kind, id, signal),
    queryKey: [...catalogACLQueryKey, kind, id] as const,
  })
}

export function useCatalogPermissionMutation(kind: CatalogKind, id: string) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      effect,
      permissionId,
      principalId,
      principalKind,
    }: {
      effect: PermissionEffect | 'unset'
      permissionId: string
      principalId: string
      principalKind: PrincipalKind
    }) =>
      effect === 'unset'
        ? articleApi.removeCatalogPermission(
            kind,
            id,
            principalKind,
            principalId,
            permissionId,
          )
        : articleApi.setCatalogPermission(
            kind,
            id,
            principalKind,
            principalId,
            permissionId,
            effect,
          ),
    onSuccess: async () =>
      queryClient.invalidateQueries({
        queryKey: [...catalogACLQueryKey, kind, id],
      }),
  })
}

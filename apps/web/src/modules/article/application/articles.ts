import {
  queryOptions,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { articleApi } from '@/modules/article/adapters/http'
import type {
  ArticleContentBase,
  ArticleContentInput,
  ArticleExternalLink,
  ArticleExternalLinkInput,
  ArticleFile,
  ArticleIdentityInput,
  ArticleInput,
  ArticleListOptions,
  ServerArticleExportFormat,
} from '@/modules/article/domain/types'

export const articlesQueryKey = ['article', 'articles'] as const
export const articleOptionsQueryKey = ['article', 'options'] as const

export function articleListQueryOptions(options: ArticleListOptions) {
  return queryOptions({
    queryFn: ({ signal }) => articleApi.articles(options, signal),
    queryKey: [...articlesQueryKey, 'list', options] as const,
  })
}

// Read-through helpers for flows that verify a mutation outside TanStack Query
// (for example the resumable create attempt). Presentation never calls the HTTP
// adapter directly.

export async function readArticle(slugOrId: string, signal?: AbortSignal) {
  return articleApi.getArticle(slugOrId, signal)
}

// The export endpoint answers with a binary body and its download name; the
// presentation layer only turns the result into a browser download.
export async function readArticleExport(
  id: string,
  format: ServerArticleExportFormat,
): Promise<{ blob: Blob; filename: string }> {
  const response = await articleApi.exportArticle(id, format)
  const disposition = response.headers.get('Content-Disposition') ?? ''
  const filename =
    disposition.match(/filename="?([^";]+)"?/i)?.[1] ??
    `article.${format === 'plain_text' ? 'txt' : 'pdf'}`
  return { blob: await response.blob(), filename }
}

export async function saveArticleContent(
  id: string,
  input: ArticleContentInput,
  base?: ArticleContentBase,
) {
  return articleApi.updateArticle(id, input, base)
}

export function articleAttachmentsQueryKey(articleId: string) {
  return [...articlesQueryKey, 'attachments', articleId] as const
}

export function articleExternalLinksQueryKey(articleId: string) {
  return [...articlesQueryKey, 'external-links', articleId] as const
}

export function useArticleAttachmentsQuery(articleId: string) {
  return useInfiniteQuery<{ items: ArticleFile[]; nextCursor?: string }>({
    enabled: Boolean(articleId),
    getNextPageParam: (lastPage) => lastPage.nextCursor,
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam, signal }) => {
      const page = await articleApi.listArticleAttachments(
        articleId,
        { cursor: pageParam as string | undefined, limit: 10 },
        signal,
      )
      return { items: page.files, nextCursor: page.meta.nextCursor }
    },
    queryKey: articleAttachmentsQueryKey(articleId),
  })
}

export function useArticleExternalLinksQuery(articleId: string) {
  return useInfiniteQuery<{
    items: ArticleExternalLink[]
    nextCursor?: string
  }>({
    enabled: Boolean(articleId),
    getNextPageParam: (lastPage) => lastPage.nextCursor,
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam, signal }) => {
      const page = await articleApi.listArticleExternalLinks(
        articleId,
        { cursor: pageParam as string | undefined, limit: 10 },
        signal,
      )
      return { items: page.links, nextCursor: page.meta.nextCursor }
    },
    queryKey: articleExternalLinksQueryKey(articleId),
  })
}

export function useCreateArticleExternalLinkMutation(articleId: string) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: ArticleExternalLinkInput) =>
      articleApi.createArticleExternalLink(articleId, input),
    onSuccess: () =>
      client.invalidateQueries({
        queryKey: articleExternalLinksQueryKey(articleId),
      }),
  })
}

export function useDeleteArticleExternalLinkMutation(articleId: string) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (linkId: string) =>
      articleApi.deleteArticleExternalLink(articleId, linkId),
    onSuccess: () =>
      client.invalidateQueries({
        queryKey: articleExternalLinksQueryKey(articleId),
      }),
  })
}

export function useArticlesQuery(options: ArticleListOptions) {
  return useQuery(articleListQueryOptions(options))
}

export function useArticleQuery(slugOrId: string) {
  return useQuery({
    enabled: Boolean(slugOrId),
    queryFn: ({ signal }) => articleApi.getArticle(slugOrId, signal),
    queryKey: [...articlesQueryKey, 'detail', slugOrId] as const,
  })
}

function useInvalidateArticles() {
  const client = useQueryClient()
  return () =>
    Promise.all([
      client.invalidateQueries({ queryKey: [...articlesQueryKey, 'list'] }),
      // Detail views are invalidated without an immediate refetch: the article
      // page verifies the mutation with its own read, so an eager refetch here
      // would duplicate that request.
      client.invalidateQueries({
        queryKey: [...articlesQueryKey, 'detail'],
        refetchType: 'none',
      }),
    ])
}

export function useCreateArticleMutation() {
  const invalidate = useInvalidateArticles()
  return useMutation({
    mutationFn: (variables: { idempotencyKey?: string; input: ArticleInput }) =>
      articleApi.createArticle(variables.input, variables.idempotencyKey),
    onSuccess: invalidate,
  })
}

export function useUpdateArticleMutation(id: string) {
  const invalidate = useInvalidateArticles()
  return useMutation({
    mutationFn: (variables: {
      input: ArticleContentInput
      base?: ArticleContentBase
    }) => articleApi.updateArticle(id, variables.input, variables.base),
    onSuccess: invalidate,
  })
}

export function useRenameArticleMutation(id: string) {
  const invalidate = useInvalidateArticles()
  return useMutation({
    mutationFn: (input: ArticleIdentityInput) =>
      articleApi.renameArticle(id, input),
    onSuccess: invalidate,
  })
}

export function usePublishArticleMutation(id: string) {
  const invalidate = useInvalidateArticles()
  return useMutation({
    mutationFn: (variables?: {
      input?: ArticleContentInput
      base?: ArticleContentBase
    }) => articleApi.publishArticle(id, variables?.input, variables?.base),
    onSuccess: invalidate,
  })
}

export function useArchiveArticleMutation(id: string) {
  const invalidate = useInvalidateArticles()
  return useMutation({
    mutationFn: () => articleApi.archiveArticle(id),
    onSuccess: invalidate,
  })
}

export function useDeleteArticleMutation(id: string) {
  const invalidate = useInvalidateArticles()
  return useMutation({
    mutationFn: () => articleApi.deleteArticle(id),
    onSuccess: invalidate,
  })
}

export function useReassignArticleOwnerMutation(id: string) {
  const invalidate = useInvalidateArticles()
  return useMutation({
    mutationFn: (ownerId: string) =>
      articleApi.reassignArticleOwner(id, ownerId),
    onSuccess: invalidate,
  })
}

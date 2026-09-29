import {
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import {
  articleApi,
  type CatalogListOptions,
} from '@/modules/article/adapters/http'
import type {
  ArticleContentBase,
  ArticleContentInput,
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

export async function downloadArticle(
  id: string,
  format: ServerArticleExportFormat,
) {
  const response = await articleApi.exportArticle(id, format)
  const disposition = response.headers.get('Content-Disposition') ?? ''
  const filename =
    disposition.match(/filename="?([^";]+)"?/i)?.[1] ??
    `article.${format === 'plain_text' ? 'txt' : 'pdf'}`
  const url = URL.createObjectURL(await response.blob())
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  anchor.click()
  URL.revokeObjectURL(url)
}

export function downloadMarkdownArticle(
  slug: string,
  title: string,
  markdown: string,
) {
  const content = `# ${title}\n\n${markdown}`.trimEnd()
  const url = URL.createObjectURL(
    new Blob([content], { type: 'text/markdown;charset=utf-8' }),
  )
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = `${slug}.md`
  anchor.click()
  URL.revokeObjectURL(url)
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

export function useArticleOptions(
  options: CatalogListOptions = { limit: 100 },
) {
  const types = useQuery({
    queryFn: ({ signal }) => articleApi.articleOptionTypes(options, signal),
    queryKey: [...articleOptionsQueryKey, 'types', options] as const,
  })
  const levels = useQuery({
    queryFn: ({ signal }) => articleApi.articleOptionLevels(options, signal),
    queryKey: [...articleOptionsQueryKey, 'levels', options] as const,
  })
  const sections = useQuery({
    queryFn: ({ signal }) => articleApi.articleOptionSections(options, signal),
    queryKey: [...articleOptionsQueryKey, 'sections', options] as const,
  })
  return { levels, sections, types }
}

export function useArticleSectionOptions(
  options: CatalogListOptions = { limit: 100 },
) {
  return useQuery({
    queryFn: ({ signal }) => articleApi.articleOptionSections(options, signal),
    queryKey: [...articleOptionsQueryKey, 'sections', options] as const,
  })
}

function useInvalidateArticles() {
  const client = useQueryClient()
  return () =>
    client.invalidateQueries({ queryKey: [...articlesQueryKey, 'list'] })
}

export function useCreateArticleMutation() {
  const invalidate = useInvalidateArticles()
  return useMutation({
    mutationFn: (input: ArticleInput) => articleApi.createArticle(input),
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

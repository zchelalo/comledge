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
  ArticleLevel,
  ArticleListOptions,
  ArticleType,
  Section,
  ServerArticleExportFormat,
} from '@/modules/article/domain/types'
import { useSelectOptions } from '@/shared/ui/use-select-options'

export const articlesQueryKey = ['article', 'articles'] as const
export const articleOptionsQueryKey = ['article', 'options'] as const

const toArticleTypeOption = (item: ArticleType) => ({
  label: item.name,
  value: item.id,
})

const toArticleLevelOption = (item: ArticleLevel) => ({
  label: item.name,
  value: item.id,
})

const toSectionOption = (item: Section) => ({
  label: item.name,
  value: item.id,
})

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

export function useCreatableArticleTypeSelectOptions() {
  return useSelectOptions({
    queryFn: async ({ cursor, limit, search, signal }) => {
      const page = await articleApi.articleTypeOptionsPage(
        { cursor, intent: 'create', limit, search },
        signal,
      )
      return { items: page.articleTypes, nextCursor: page.meta.next_cursor }
    },
    queryKey: [...articleOptionsQueryKey, 'create', 'types'] as const,
    toOption: toArticleTypeOption,
  })
}

export function useCreatableArticleLevelSelectOptions(articleTypeId?: string) {
  return useSelectOptions({
    enabled: Boolean(articleTypeId),
    queryFn: async ({ cursor, limit, search, signal }) => {
      const page = await articleApi.articleLevelOptionsPage(
        { articleTypeId, cursor, intent: 'create', limit, search },
        signal,
      )
      return { items: page.articleLevels, nextCursor: page.meta.next_cursor }
    },
    queryKey: [
      ...articleOptionsQueryKey,
      'create',
      'levels',
      articleTypeId,
    ] as const,
    toOption: toArticleLevelOption,
  })
}

export function useArticleSectionSelectOptions() {
  return useSelectOptions({
    queryFn: async ({ cursor, limit, search, signal }) => {
      const page = await articleApi.articleSectionOptionsPage(
        { cursor, limit, search },
        signal,
      )
      return { items: page.sections, nextCursor: page.meta.next_cursor }
    },
    queryKey: [...articleOptionsQueryKey, 'select', 'sections'] as const,
    toOption: toSectionOption,
  })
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

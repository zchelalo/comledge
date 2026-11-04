import {
  queryOptions,
  useInfiniteQuery,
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
  ArticleExternalLink,
  ArticleExternalLinkInput,
  ArticleFile,
  ArticleIdentityInput,
  ArticleInput,
  ArticleLevel,
  ArticleListOptions,
  ArticleType,
  Section,
  ServerArticleExportFormat,
} from '@/modules/article/domain/types'
import { ApiError } from '@/shared/http/api-error'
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

export async function uploadArticleImage(articleId: string, file: File) {
  const upload = await articleApi.requestArticleFileUpload(articleId, {
    inline_image: true,
    mime_type: file.type,
    original_name: file.name,
    size_bytes: file.size,
  })
  const response = await fetch(upload.upload_url, {
    body: file,
    headers: { 'Content-Type': file.type },
    method: 'PUT',
  })
  if (!response.ok) {
    throw new ApiError({
      code: 'upload_failed',
      message: 'image upload failed',
      status: response.status,
    })
  }
  const confirmed = await articleApi.confirmArticleFileUpload(
    articleId,
    upload.id,
  )
  return { fileId: confirmed.id, url: confirmed.download_url ?? '' }
}

export async function resolveArticleImageUrl(
  articleId: string,
  fileId: string,
) {
  const file = await articleApi.getArticleFile(articleId, fileId)
  if (!file.download_url) throw new Error('image unavailable')
  return file.download_url
}

export async function downloadArticleAttachment(
  articleId: string,
  fileId: string,
) {
  const file = await articleApi.getArticleFile(articleId, fileId)
  if (!file.download_url) throw new Error('attachment unavailable')
  const anchor = document.createElement('a')
  anchor.href = file.download_url
  anchor.rel = 'noopener noreferrer'
  anchor.click()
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
      return { items: page.files, nextCursor: page.meta.next_cursor }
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
      return { items: page.links, nextCursor: page.meta.next_cursor }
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

export function useArticleTypeSelectOptions() {
  return useSelectOptions({
    queryFn: async ({ cursor, limit, search, signal }) => {
      const page = await articleApi.articleTypeOptionsPage(
        { cursor, limit, search },
        signal,
      )
      return { items: page.articleTypes, nextCursor: page.meta.next_cursor }
    },
    queryKey: [...articleOptionsQueryKey, 'select', 'types'] as const,
    toOption: toArticleTypeOption,
  })
}

export function useArticleLevelSelectOptions() {
  return useSelectOptions({
    queryFn: async ({ cursor, limit, search, signal }) => {
      const page = await articleApi.articleLevelOptionsPage(
        { cursor, limit, search },
        signal,
      )
      return { items: page.articleLevels, nextCursor: page.meta.next_cursor }
    },
    queryKey: [...articleOptionsQueryKey, 'select', 'levels'] as const,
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

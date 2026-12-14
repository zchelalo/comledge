import {
  keepPreviousData,
  queryOptions,
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { articleApi } from '@/modules/article/adapters/http'
import {
  articleOptionsQueryKey,
  articlesQueryKey,
} from '@/modules/article/application/articles'
import type { SectionListOptions } from '@/modules/article/domain/list-options'
import type { Section, SectionInput } from '@/modules/article/domain/types'
import { useSelectOptions } from '@/shared/ui/use-select-options'

export const sectionsQueryKey = ['article', 'sections'] as const

const toSectionOption = (section: Section) => ({
  label: section.name,
  value: section.id,
})

export function useSectionSelectOptions() {
  return useSelectOptions({
    queryFn: async ({ cursor, limit, search, signal }) => {
      const page = await articleApi.sections(
        { cursor, limit, scope: 'all', search },
        signal,
      )
      return { items: page.sections, nextCursor: page.meta.nextCursor }
    },
    queryKey: [...sectionsQueryKey, 'select'] as const,
    toOption: toSectionOption,
  })
}

export function sectionListQueryOptions(options: SectionListOptions) {
  return queryOptions({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) => articleApi.sections(options, signal),
    queryKey: [...sectionsQueryKey, 'list', options] as const,
  })
}

export function useSectionsQuery(options: SectionListOptions) {
  return useQuery(sectionListQueryOptions(options))
}

export type SectionChildrenQueryRequest = {
  cursor?: string
  enabled: boolean
  parentId: string
}

// Child pages of the section tree share the same cached query factory as the
// flat list, so expanding a node never invents a second cache key.
export function useSectionChildrenQueries(
  requests: SectionChildrenQueryRequest[],
) {
  return useQueries({
    queries: requests.map(({ cursor, enabled, parentId }) => ({
      ...sectionListQueryOptions({ cursor, limit: 100, parentId }),
      enabled,
    })),
  })
}

export function sectionDetailQueryOptions(slugOrId: string) {
  return queryOptions({
    enabled: Boolean(slugOrId),
    queryFn: ({ signal }) => articleApi.getSection(slugOrId, signal),
    queryKey: [...sectionsQueryKey, 'detail', slugOrId] as const,
  })
}

export function useSectionDetailQuery(slugOrId: string) {
  return useQuery(sectionDetailQueryOptions(slugOrId))
}

function useInvalidateSections() {
  const queryClient = useQueryClient()
  return async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: sectionsQueryKey }),
      // Section labels feed the article option catalogs, breadcrumbs, and the
      // article list filters, so they must not keep the previous label.
      queryClient.invalidateQueries({ queryKey: articleOptionsQueryKey }),
      queryClient.invalidateQueries({ queryKey: articlesQueryKey }),
    ])
  }
}

export function useCreateSectionMutation() {
  const invalidate = useInvalidateSections()
  return useMutation({
    mutationFn: (input: SectionInput) => articleApi.createSection(input),
    onSuccess: async () => invalidate(),
  })
}

export function useUpdateSectionMutation(id: string) {
  const invalidate = useInvalidateSections()
  return useMutation({
    mutationFn: (input: SectionInput) => articleApi.updateSection(id, input),
    onSuccess: async () => invalidate(),
  })
}

export function useDeleteSectionMutation() {
  const invalidate = useInvalidateSections()
  return useMutation({
    mutationFn: (id: string) => articleApi.deleteSection(id),
    onSuccess: async () => invalidate(),
  })
}

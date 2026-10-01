import {
  keepPreviousData,
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import {
  articleApi,
  type SectionListOptions,
} from '@/modules/article/adapters/http'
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
      return { items: page.sections, nextCursor: page.meta.next_cursor }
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
  return async () =>
    queryClient.invalidateQueries({ queryKey: sectionsQueryKey })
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

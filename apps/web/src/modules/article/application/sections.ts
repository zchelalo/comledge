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
import type { SectionInput } from '@/modules/article/domain/types'

export const sectionsQueryKey = ['article', 'sections'] as const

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

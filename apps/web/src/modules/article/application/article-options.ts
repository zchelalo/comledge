import { useQuery } from '@tanstack/react-query'
import { articleApi } from '@/modules/article/adapters/http'
import { articleOptionsQueryKey } from '@/modules/article/application/articles'
import type { CatalogListOptions } from '@/modules/article/domain/list-options'
import type {
  ArticleLevel,
  ArticleType,
  Section,
} from '@/modules/article/domain/types'
import { useSelectOptions } from '@/shared/ui/use-select-options'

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

export function useCreatableArticleTypeSelectOptions() {
  return useSelectOptions({
    queryFn: async ({ cursor, limit, search, signal }) => {
      const page = await articleApi.articleTypeOptionsPage(
        { cursor, intent: 'create', limit, search },
        signal,
      )
      return { items: page.articleTypes, nextCursor: page.meta.nextCursor }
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
      return { items: page.articleLevels, nextCursor: page.meta.nextCursor }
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
      return { items: page.articleTypes, nextCursor: page.meta.nextCursor }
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
      return { items: page.articleLevels, nextCursor: page.meta.nextCursor }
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
      return { items: page.sections, nextCursor: page.meta.nextCursor }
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

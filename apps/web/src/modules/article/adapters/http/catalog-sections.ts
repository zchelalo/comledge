import { catalogSearch } from '@/modules/article/adapters/http/query'
import {
  sectionWireSchema,
  toSection,
  toSectionWire,
} from '@/modules/article/adapters/http/wire-catalog'
import type {
  CatalogListOptions,
  SectionListOptions,
} from '@/modules/article/domain/list-options'
import type { Section, SectionInput } from '@/modules/article/domain/types'
import { apiRequest } from '@/shared/http/client'
import { type CursorMetaWire, toCursorMeta } from '@/shared/http/types'

export const catalogSectionsApi = {
  async articleSectionOptionsPage(
    options: CatalogListOptions,
    signal?: AbortSignal,
  ) {
    const envelope = await apiRequest<{ sections: unknown }, CursorMetaWire>({
      path: `/api/v1/article-options/sections?${catalogSearch(options).toString()}`,
      signal,
    })
    return {
      meta: toCursorMeta(envelope.meta),
      sections: sectionWireSchema
        .array()
        .parse(envelope.data?.sections)
        .map(toSection),
    }
  },
  async articleOptionSections(
    options: CatalogListOptions,
    signal?: AbortSignal,
  ) {
    const sections: Section[] = []
    let cursor = options.cursor
    let lastMeta = toCursorMeta()
    let hasNext = true
    while (hasNext) {
      const page = await catalogSectionsApi.articleSectionOptionsPage(
        { ...options, cursor },
        signal,
      )
      sections.push(...page.sections)
      lastMeta = page.meta
      const next = lastMeta.nextCursor
      hasNext = Boolean(next) && next !== cursor
      cursor = next
    }
    return {
      sections,
      meta: lastMeta,
    }
  },
  async sections(options: SectionListOptions, signal?: AbortSignal) {
    const search = new URLSearchParams({ limit: String(options.limit) })
    if (options.cursor) search.set('cursor', options.cursor)
    if (options.parentId) search.set('parent_id', options.parentId)
    if (options.scope) search.set('scope', options.scope)
    if (options.search) search.set('search', options.search)
    const envelope = await apiRequest<{ sections: unknown }, CursorMetaWire>({
      path: `/api/v1/sections?${search.toString()}`,
      signal,
    })
    return {
      meta: toCursorMeta(envelope.meta),
      sections: sectionWireSchema
        .array()
        .parse(envelope.data?.sections)
        .map(toSection),
    }
  },
  async getSection(slugOrId: string, signal?: AbortSignal) {
    const envelope = await apiRequest<{ section: unknown }>({
      path: `/api/v1/sections/${encodeURIComponent(slugOrId)}`,
      signal,
    })
    return toSection(sectionWireSchema.parse(envelope.data?.section))
  },
  async createSection(input: SectionInput) {
    const envelope = await apiRequest<{ section: unknown }>({
      body: toSectionWire(input),
      method: 'POST',
      path: '/api/v1/sections',
    })
    return toSection(sectionWireSchema.parse(envelope.data?.section))
  },
  async updateSection(id: string, input: SectionInput) {
    await apiRequest({
      body: toSectionWire(input),
      method: 'PATCH',
      path: `/api/v1/sections/${id}`,
    })
  },
  async deleteSection(id: string) {
    await apiRequest({ method: 'DELETE', path: `/api/v1/sections/${id}` })
  },
}

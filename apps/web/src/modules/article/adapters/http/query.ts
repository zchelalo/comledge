import type { CatalogListOptions } from '@/modules/article/domain/list-options'

export function catalogSearch(options: CatalogListOptions) {
  const search = new URLSearchParams({ limit: String(options.limit) })
  if (options.cursor) search.set('cursor', options.cursor)
  if (options.intent) search.set('intent', options.intent)
  if (options.articleTypeId)
    search.set('article_type_id', options.articleTypeId)
  if (options.search) search.set('search', options.search)
  return search
}

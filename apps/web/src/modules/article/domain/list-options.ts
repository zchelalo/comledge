export type SectionListOptions = {
  cursor?: string
  limit: number
  parentId?: string
  scope?: 'all'
  search?: string
}

export type CatalogListOptions = {
  articleTypeId?: string
  cursor?: string
  intent?: 'create'
  limit: number
  search?: string
}

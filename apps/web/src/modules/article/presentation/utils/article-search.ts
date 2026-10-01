export type ArticleSearch = {
  articleLevelId: string | undefined
  articleTypeId: string | undefined
  collection: 'owned' | 'continue' | 'contributed' | undefined
  cursor: string | undefined
  inContent: boolean
  limit: number
  q: string | undefined
  sectionId: string | undefined
}

export function emptyArticleSearch(): ArticleSearch {
  return {
    articleLevelId: undefined,
    articleTypeId: undefined,
    collection: undefined,
    cursor: undefined,
    inContent: false,
    limit: 10,
    q: undefined,
    sectionId: undefined,
  }
}

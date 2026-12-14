export type ArticleLocalErrorCode =
  | 'draft_not_confirmed'
  | 'publish_not_confirmed'
  | 'unresolved_images'

// Client-side verification failures belong to the article domain, not to the
// HTTP transport. ApiError stays reserved for responses from the API.
export class ArticleLocalError extends Error {
  readonly code: ArticleLocalErrorCode

  constructor(code: ArticleLocalErrorCode, message: string) {
    super(message)
    this.name = 'ArticleLocalError'
    this.code = code
  }
}

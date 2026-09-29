import { ApiError } from '@/shared/http/api-error'

export function articleErrorMessageKey(error: unknown) {
  if (!(error instanceof ApiError)) return 'articles.feedback.requestFailed'
  switch (error.code) {
    case 'persistence_conflict':
      return 'articles.feedback.conflict'
    case 'invalid_slug':
    case 'invalid_title':
      return 'articles.feedback.invalid'
    case 'forbidden':
      return 'articles.feedback.forbidden'
    case 'version_not_publishable':
      return 'articles.feedback.emptyPublish'
    case 'version_conflict':
      return 'articles.feedback.versionConflict'
    case 'draft_not_confirmed':
    case 'publish_not_confirmed':
      return 'articles.feedback.notConfirmed'
    case 'article_not_found':
    case 'article_level_not_found':
    case 'article_type_not_found':
    case 'section_not_found':
      return 'articles.feedback.notFound'
    default:
      return 'articles.feedback.requestFailed'
  }
}

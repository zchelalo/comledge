import { ArticleFileUploadError } from '@/modules/article/application/files'
import { ArticleLocalError } from '@/modules/article/domain/errors'
import { ApiError } from '@/shared/http/api-error'

export function articleErrorMessageKey(error: unknown) {
  const original =
    error instanceof ArticleFileUploadError ? error.original : error
  if (original instanceof ArticleLocalError) {
    switch (original.code) {
      case 'draft_not_confirmed':
      case 'publish_not_confirmed':
        return 'articles.feedback.notConfirmed'
      case 'unresolved_images':
        return 'articles.feedback.unresolvedImages'
    }
  }
  if (!(original instanceof ApiError)) return 'articles.feedback.requestFailed'
  switch (original.code) {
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
    case 'identity_conflict':
      return 'articles.rename.conflict'
    case 'slug_conflict':
      return 'articles.rename.slugConflict'
    case 'upload_failed':
      return 'articles.resources.files.storageUploadFailed'
    case 'article_not_found':
    case 'article_level_not_found':
    case 'article_type_not_found':
    case 'section_not_found':
      return 'articles.feedback.notFound'
    case 'invalid_external_link_label':
      return 'articles.resources.links.invalidLabel'
    case 'invalid_external_link_url':
      return 'articles.resources.links.invalidUrl'
    case 'article_external_link_not_found':
      return 'articles.resources.links.notFound'
    case 'article_file_referenced':
      return 'articles.resources.files.referenced'
    case 'invalid_file_size':
      return 'articles.resources.files.invalidSize'
    case 'invalid_mime_type':
      return 'articles.resources.files.invalidType'
    case 'article_file_not_ready':
    case 'article_file_not_found':
      return 'articles.resources.files.uploadFailed'
    default:
      return 'articles.feedback.requestFailed'
  }
}

import { ApiError } from '@/shared/http/api-error'

export function sectionErrorMessageKey(error: unknown) {
  if (!(error instanceof ApiError)) return 'sections.feedback.requestFailed'
  switch (error.code) {
    case 'persistence_conflict':
      return 'sections.feedback.conflict'
    case 'section_not_found':
      return 'sections.feedback.notFound'
    case 'section_cycle':
      return 'sections.feedback.cycle'
    case 'section_self_parent':
      return 'sections.feedback.selfParent'
    case 'invalid_id':
    case 'invalid_slug':
      return 'sections.feedback.invalid'
    default:
      return 'sections.feedback.requestFailed'
  }
}

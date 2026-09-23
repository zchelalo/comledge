import { ApiError } from '@/shared/http/api-error'

export function roleErrorMessageKey(error: unknown) {
  if (!(error instanceof ApiError)) return 'roles.feedback.requestFailed'
  switch (error.code) {
    case 'persistence_conflict':
      return 'roles.feedback.conflict'
    case 'role_not_found':
      return 'roles.feedback.notFound'
    case 'invalid_permission_scope':
    case 'system_admin_direct_only':
    case 'invalid_permission_batch':
      return 'roles.feedback.invalidPermission'
    default:
      return 'roles.feedback.requestFailed'
  }
}

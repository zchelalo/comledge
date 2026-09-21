import { ApiError } from '@/shared/http/api-error'

export function userErrorMessageKey(error: unknown) {
  if (!(error instanceof ApiError)) return 'feedback.requestFailed'

  switch (error.code) {
    case 'email_taken':
      return 'feedback.emailTaken'
    case 'email_belongs_to_deactivated_user':
      return 'feedback.emailBelongsToInactive'
    case 'last_superadmin':
      return 'feedback.lastSuperadmin'
    case 'cannot_deactivate_self':
      return 'feedback.cannotDeactivateSelf'
    case 'cannot_rotate_own_password':
      return 'feedback.cannotRotateOwnPassword'
    case 'system_admin_requires_superadmin':
      return 'feedback.systemAdminRequiresSuperadmin'
    default:
      return 'feedback.requestFailed'
  }
}

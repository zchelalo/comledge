import { z } from 'zod'
import { PermissionKey } from '@/shared/permissions'

export const Capability = {
  ArticleLevelManage: 'article_level.manage',
  ArticleTypeManage: 'article_type.manage',
  RoleManage: 'role.manage',
  SectionManage: 'section.manage',
  SystemAdmin: PermissionKey.SystemAdmin,
  UserManage: 'user.manage',
} as const

export type Capability = (typeof Capability)[keyof typeof Capability]

export const capabilitiesSchema = z.array(z.string())

export function hasCapability(
  capabilities: readonly string[] | undefined,
  capability: Capability,
) {
  return capabilities?.includes(capability) ?? false
}

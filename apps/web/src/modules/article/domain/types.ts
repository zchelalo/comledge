import { z } from 'zod'

export const sectionSchema = z.object({
  id: z.string(),
  parent_id: z.string().nullable().optional(),
  name: z.string(),
  slug: z.string(),
  description: z.string(),
  sort_order: z.number().int(),
  created_by: z.string(),
  created_at: z.string(),
  updated_at: z.string(),
  has_children: z.boolean().optional().default(false),
})

export type Section = z.infer<typeof sectionSchema>

export type SectionInput = {
  parent_id: string | null
  name: string
  slug: string
  description: string
  sort_order: number
}

export const articleTypeSchema = z.object({
  id: z.string(),
  key: z.string(),
  name: z.string(),
  description: z.string(),
  owner_can_edit: z.boolean(),
  owner_can_manage_permissions: z.boolean(),
  requires_publication: z.boolean(),
  created_at: z.string(),
  updated_at: z.string(),
})

export const articleLevelSchema = z.object({
  id: z.string(),
  key: z.string(),
  name: z.string(),
  description: z.string(),
  sort_order: z.number().int(),
  created_at: z.string(),
  updated_at: z.string(),
})

export const catalogUserSchema = z.object({
  id: z.string(),
  email: z.string(),
  display_name: z.string(),
})

export const catalogRoleSchema = z.object({
  id: z.string(),
  key: z.string(),
  name: z.string(),
  description: z.string(),
  created_at: z.string(),
  updated_at: z.string(),
})

export const catalogPermissionSchema = z.object({
  id: z.string(),
  key: z.string(),
  description: z.string(),
  scopes: z.array(z.string()),
  created_at: z.string(),
  updated_at: z.string(),
})

const aclGrantSchema = z.object({
  permission_id: z.string(),
  key: z.string(),
  effect: z.enum(['allow', 'deny']),
  granted_by: z.string().optional(),
  created_at: z.string(),
  updated_at: z.string(),
})

export const catalogACLSchema = z.object({
  users: z.array(
    z.object({
      user_id: z.string(),
      display_name: z.string(),
      email: z.string(),
      inactive: z.boolean(),
      grants: z.array(aclGrantSchema),
    }),
  ),
  roles: z.array(
    z.object({
      role_id: z.string(),
      name: z.string(),
      key: z.string(),
      inactive: z.boolean(),
      grants: z.array(aclGrantSchema),
    }),
  ),
})

export type ArticleType = z.infer<typeof articleTypeSchema>
export type ArticleLevel = z.infer<typeof articleLevelSchema>
export type CatalogUser = z.infer<typeof catalogUserSchema>
export type CatalogRole = z.infer<typeof catalogRoleSchema>
export type CatalogPermission = z.infer<typeof catalogPermissionSchema>
export type CatalogACL = z.infer<typeof catalogACLSchema>
export type PermissionEffect = 'allow' | 'deny'

export type ArticleTypeInput = {
  key: string
  name: string
  description: string
  owner_can_edit: boolean
  owner_can_manage_permissions: boolean
  requires_publication: boolean
}

export type ArticleLevelInput = {
  key: string
  name: string
  description: string
  sort_order: number
}

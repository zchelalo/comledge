import { z } from 'zod'
import type {
  ArticleLevel,
  ArticleLevelInput,
  ArticleType,
  ArticleTypeInput,
  CatalogACL,
  CatalogPermission,
  CatalogRole,
  CatalogUser,
  Section,
  SectionInput,
} from '@/modules/article/domain/types'

export const sectionWireSchema = z.object({
  created_at: z.string(),
  created_by: z.string(),
  description: z.string(),
  has_children: z.boolean().optional().default(false),
  id: z.string(),
  name: z.string(),
  parent_id: z.string().nullable().optional(),
  slug: z.string(),
  sort_order: z.number().int(),
  updated_at: z.string(),
})

export const articleTypeWireSchema = z.object({
  created_at: z.string(),
  description: z.string(),
  id: z.string(),
  key: z.string(),
  name: z.string(),
  owner_can_edit: z.boolean(),
  owner_can_manage_permissions: z.boolean(),
  requires_publication: z.boolean(),
  updated_at: z.string(),
})

export const articleLevelWireSchema = z.object({
  created_at: z.string(),
  description: z.string(),
  id: z.string(),
  key: z.string(),
  name: z.string(),
  sort_order: z.number().int(),
  updated_at: z.string(),
})

export const catalogUserWireSchema = z.object({
  display_name: z.string(),
  email: z.string(),
  id: z.string(),
})

export const catalogRoleWireSchema = z.object({
  created_at: z.string(),
  description: z.string(),
  id: z.string(),
  key: z.string(),
  name: z.string(),
  updated_at: z.string(),
})

export const catalogPermissionWireSchema = z.object({
  created_at: z.string(),
  description: z.string(),
  id: z.string(),
  key: z.string(),
  scopes: z.array(z.string()),
  updated_at: z.string(),
})

const aclGrantWireSchema = z.object({
  created_at: z.string(),
  effect: z.enum(['allow', 'deny']),
  granted_by: z.string().optional(),
  key: z.string(),
  permission_id: z.string(),
  updated_at: z.string(),
})

export const catalogACLWireSchema = z.object({
  roles: z.array(
    z.object({
      grants: z.array(aclGrantWireSchema),
      inactive: z.boolean(),
      key: z.string(),
      name: z.string(),
      role_id: z.string(),
    }),
  ),
  users: z.array(
    z.object({
      display_name: z.string(),
      email: z.string(),
      grants: z.array(aclGrantWireSchema),
      inactive: z.boolean(),
      user_id: z.string(),
    }),
  ),
})

export function toSection(wire: z.infer<typeof sectionWireSchema>): Section {
  return {
    createdAt: wire.created_at,
    createdBy: wire.created_by,
    description: wire.description,
    hasChildren: wire.has_children,
    id: wire.id,
    name: wire.name,
    parentId: wire.parent_id,
    slug: wire.slug,
    sortOrder: wire.sort_order,
    updatedAt: wire.updated_at,
  }
}

export function toArticleType(
  wire: z.infer<typeof articleTypeWireSchema>,
): ArticleType {
  return {
    createdAt: wire.created_at,
    description: wire.description,
    id: wire.id,
    key: wire.key,
    name: wire.name,
    ownerCanEdit: wire.owner_can_edit,
    ownerCanManagePermissions: wire.owner_can_manage_permissions,
    requiresPublication: wire.requires_publication,
    updatedAt: wire.updated_at,
  }
}

export function toArticleLevel(
  wire: z.infer<typeof articleLevelWireSchema>,
): ArticleLevel {
  return {
    createdAt: wire.created_at,
    description: wire.description,
    id: wire.id,
    key: wire.key,
    name: wire.name,
    sortOrder: wire.sort_order,
    updatedAt: wire.updated_at,
  }
}

export function toCatalogUser(
  wire: z.infer<typeof catalogUserWireSchema>,
): CatalogUser {
  return { displayName: wire.display_name, email: wire.email, id: wire.id }
}

export function toCatalogRole(
  wire: z.infer<typeof catalogRoleWireSchema>,
): CatalogRole {
  return {
    createdAt: wire.created_at,
    description: wire.description,
    id: wire.id,
    key: wire.key,
    name: wire.name,
    updatedAt: wire.updated_at,
  }
}

export function toCatalogPermission(
  wire: z.infer<typeof catalogPermissionWireSchema>,
): CatalogPermission {
  return {
    createdAt: wire.created_at,
    description: wire.description,
    id: wire.id,
    key: wire.key,
    scopes: wire.scopes,
    updatedAt: wire.updated_at,
  }
}

function toGrant(wire: z.infer<typeof aclGrantWireSchema>) {
  return {
    createdAt: wire.created_at,
    effect: wire.effect,
    grantedBy: wire.granted_by,
    key: wire.key,
    permissionId: wire.permission_id,
    updatedAt: wire.updated_at,
  }
}

export function toCatalogACL(
  wire: z.infer<typeof catalogACLWireSchema>,
): CatalogACL {
  return {
    roles: wire.roles.map((role) => ({
      grants: role.grants.map(toGrant),
      inactive: role.inactive,
      key: role.key,
      name: role.name,
      roleId: role.role_id,
    })),
    users: wire.users.map((user) => ({
      displayName: user.display_name,
      email: user.email,
      grants: user.grants.map(toGrant),
      inactive: user.inactive,
      userId: user.user_id,
    })),
  }
}

export function toSectionWire(input: SectionInput) {
  return {
    description: input.description,
    name: input.name,
    parent_id: input.parentId,
    slug: input.slug,
    sort_order: input.sortOrder,
  }
}

export function toArticleTypeWire(input: ArticleTypeInput) {
  return {
    description: input.description,
    key: input.key,
    name: input.name,
    owner_can_edit: input.ownerCanEdit,
    owner_can_manage_permissions: input.ownerCanManagePermissions,
    requires_publication: input.requiresPublication,
  }
}

export function toArticleLevelWire(input: ArticleLevelInput) {
  return {
    description: input.description,
    key: input.key,
    name: input.name,
    sort_order: input.sortOrder,
  }
}

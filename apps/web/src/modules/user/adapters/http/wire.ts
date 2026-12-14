import { z } from 'zod'
import type {
  AssignedPermission,
  AssignedRole,
  Permission,
  PermissionEffect,
  Role,
  User,
  UserProfileInput,
} from '@/modules/user/domain/types'

// The API keeps snake_case properties. These schemas validate the wire shape and
// map it to the camelCase model the application and the views consume.
const userWireSchema = z.object({
  created_at: z.string(),
  deleted_at: z.string().nullable().optional(),
  display_name: z.string(),
  email: z.email(),
  first_last_name: z.string(),
  first_name: z.string(),
  id: z.string(),
  second_last_name: z.string(),
  second_name: z.string(),
  updated_at: z.string(),
})

const roleWireSchema = z.object({
  created_at: z.string(),
  description: z.string(),
  id: z.string(),
  key: z.string(),
  name: z.string(),
  updated_at: z.string(),
})

const permissionWireSchema = z.object({
  created_at: z.string(),
  description: z.string(),
  id: z.string(),
  key: z.string(),
  scopes: z.array(z.string()),
  updated_at: z.string(),
})

const assignedRoleWireSchema = z.object({
  assigned_by: z.string(),
  created_at: z.string(),
  key: z.string(),
  name: z.string(),
  role_id: z.string(),
})

const assignedPermissionWireSchema = z.object({
  created_at: z.string(),
  effect: z.enum(['allow', 'deny']),
  granted_by: z.string().optional(),
  key: z.string(),
  permission_id: z.string(),
  updated_at: z.string(),
})

function toUser(wire: z.infer<typeof userWireSchema>): User {
  return {
    createdAt: wire.created_at,
    deletedAt: wire.deleted_at,
    displayName: wire.display_name,
    email: wire.email,
    firstName: wire.first_name,
    firstLastName: wire.first_last_name,
    id: wire.id,
    secondLastName: wire.second_last_name,
    secondName: wire.second_name,
    updatedAt: wire.updated_at,
  }
}

function toRole(wire: z.infer<typeof roleWireSchema>): Role {
  return {
    createdAt: wire.created_at,
    description: wire.description,
    id: wire.id,
    key: wire.key,
    name: wire.name,
    updatedAt: wire.updated_at,
  }
}

function toPermission(wire: z.infer<typeof permissionWireSchema>): Permission {
  return {
    createdAt: wire.created_at,
    description: wire.description,
    id: wire.id,
    key: wire.key,
    scopes: wire.scopes,
    updatedAt: wire.updated_at,
  }
}

function toAssignedRole(
  wire: z.infer<typeof assignedRoleWireSchema>,
): AssignedRole {
  return {
    assignedBy: wire.assigned_by,
    createdAt: wire.created_at,
    key: wire.key,
    name: wire.name,
    roleId: wire.role_id,
  }
}

function toAssignedPermission(
  wire: z.infer<typeof assignedPermissionWireSchema>,
): AssignedPermission {
  return {
    createdAt: wire.created_at,
    effect: wire.effect,
    grantedBy: wire.granted_by,
    key: wire.key,
    permissionId: wire.permission_id,
    updatedAt: wire.updated_at,
  }
}

function toProfileWire(input: UserProfileInput) {
  return {
    email: input.email,
    first_last_name: input.firstLastName,
    first_name: input.firstName,
    second_last_name: input.secondLastName,
    second_name: input.secondName,
  }
}

function toGrantsWire(
  grants: Array<{ effect: PermissionEffect; permissionId: string }>,
) {
  return grants.map((grant) => ({
    effect: grant.effect,
    permission_id: grant.permissionId,
  }))
}

export {
  assignedPermissionWireSchema,
  assignedRoleWireSchema,
  permissionWireSchema,
  roleWireSchema,
  toAssignedPermission,
  toAssignedRole,
  toGrantsWire,
  toPermission,
  toProfileWire,
  toRole,
  toUser,
  userWireSchema,
}

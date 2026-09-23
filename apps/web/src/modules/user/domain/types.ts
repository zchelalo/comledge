import { z } from 'zod'

export const userSchema = z.object({
  id: z.string(),
  email: z.email(),
  first_name: z.string(),
  second_name: z.string(),
  first_last_name: z.string(),
  second_last_name: z.string(),
  display_name: z.string(),
  created_at: z.string(),
  updated_at: z.string(),
  deleted_at: z.string().nullable().optional(),
})

export type User = z.infer<typeof userSchema>

export const roleSchema = z.object({
  id: z.string(),
  key: z.string(),
  name: z.string(),
  description: z.string(),
  created_at: z.string(),
  updated_at: z.string(),
})

export const permissionSchema = z.object({
  id: z.string(),
  key: z.string(),
  description: z.string(),
  scopes: z.array(z.string()),
  created_at: z.string(),
  updated_at: z.string(),
})

export const assignedRoleSchema = z.object({
  role_id: z.string(),
  key: z.string(),
  name: z.string(),
  assigned_by: z.string(),
  created_at: z.string(),
})

export const assignedPermissionSchema = z.object({
  permission_id: z.string(),
  key: z.string(),
  effect: z.enum(['allow', 'deny']),
  granted_by: z.string().optional(),
  created_at: z.string(),
  updated_at: z.string(),
})

export type Role = z.infer<typeof roleSchema>
export type Permission = z.infer<typeof permissionSchema>
export type AssignedRole = z.infer<typeof assignedRoleSchema>
export type AssignedPermission = z.infer<typeof assignedPermissionSchema>

export type PermissionEffect = 'allow' | 'deny'

export type UserProfileInput = {
  email: string
  first_name: string
  second_name: string
  first_last_name: string
  second_last_name: string
}

export type UserCreateInput = UserProfileInput & {
  role_ids: string[]
  grants: Array<{ permission_id: string; effect: PermissionEffect }>
}

export type RoleInput = {
  key: string
  name: string
  description: string
}

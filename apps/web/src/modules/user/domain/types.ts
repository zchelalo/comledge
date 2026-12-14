export type PermissionEffect = 'allow' | 'deny'

export type User = {
  createdAt: string
  deletedAt?: string | null
  displayName: string
  email: string
  firstName: string
  firstLastName: string
  id: string
  secondLastName: string
  secondName: string
  updatedAt: string
}

export type Role = {
  createdAt: string
  description: string
  id: string
  key: string
  name: string
  updatedAt: string
}

export type Permission = {
  createdAt: string
  description: string
  id: string
  key: string
  scopes: string[]
  updatedAt: string
}

export type AssignedRole = {
  assignedBy: string
  createdAt: string
  key: string
  name: string
  roleId: string
}

export type AssignedPermission = {
  createdAt: string
  effect: PermissionEffect
  grantedBy?: string
  key: string
  permissionId: string
  updatedAt: string
}

export type UserProfileInput = {
  email: string
  firstName: string
  firstLastName: string
  secondLastName: string
  secondName: string
}

export type UserCreateInput = UserProfileInput & {
  grants: Array<{ effect: PermissionEffect; permissionId: string }>
  roleIds: string[]
}

export type RoleInput = {
  description: string
  key: string
  name: string
}

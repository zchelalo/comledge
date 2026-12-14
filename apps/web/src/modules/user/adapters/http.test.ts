import { beforeEach, describe, expect, it, vi } from 'vitest'
import { userApi } from '@/modules/user/adapters/http'

const request = vi.hoisted(() => vi.fn())

vi.mock('@/shared/http/client', () => ({
  apiRequest: request,
  apiResponse: vi.fn(),
}))

const wireUser = {
  created_at: '2026-09-19T10:00:00Z',
  display_name: 'Admin User',
  email: 'admin@example.com',
  first_last_name: 'User',
  first_name: 'Admin',
  id: 'user-1',
  second_last_name: '',
  second_name: '',
  updated_at: '2026-09-19T10:00:00Z',
}

describe('userApi', () => {
  beforeEach(() => {
    request.mockReset()
  })

  it('maps the wire user to the camelCase model', async () => {
    request.mockResolvedValue({ data: { user: wireUser } })

    const user = await userApi.me()

    expect(user).toEqual({
      createdAt: '2026-09-19T10:00:00Z',
      deletedAt: undefined,
      displayName: 'Admin User',
      email: 'admin@example.com',
      firstName: 'Admin',
      firstLastName: 'User',
      id: 'user-1',
      secondLastName: '',
      secondName: '',
      updatedAt: '2026-09-19T10:00:00Z',
    })
    expect(user).not.toHaveProperty('display_name')
  })

  it('rejects malformed email addresses from the wire', async () => {
    request.mockResolvedValue({
      data: { user: { ...wireUser, email: 'invalid' } },
    })

    await expect(userApi.me()).rejects.toThrow()
  })

  it('serializes camelCase profile input with the API property names', async () => {
    request.mockResolvedValue({})

    await userApi.update('user-1', {
      email: 'admin@example.com',
      firstName: 'Ada',
      firstLastName: 'Lovelace',
      secondLastName: '',
      secondName: '',
    })

    expect(request).toHaveBeenCalledWith({
      body: {
        email: 'admin@example.com',
        first_last_name: 'Lovelace',
        first_name: 'Ada',
        second_last_name: '',
        second_name: '',
      },
      method: 'PATCH',
      path: '/api/v1/users/user-1',
    })
  })

  it('serializes create input with role ids and grants for the API', async () => {
    request.mockResolvedValue({
      data: { generated_password: 'secret', user: wireUser },
    })

    const result = await userApi.create({
      email: 'admin@example.com',
      firstName: 'Ada',
      firstLastName: 'Lovelace',
      grants: [{ effect: 'allow', permissionId: 'permission-1' }],
      roleIds: ['role-1'],
      secondLastName: '',
      secondName: '',
    })

    expect(request).toHaveBeenCalledWith({
      body: {
        email: 'admin@example.com',
        first_last_name: 'Lovelace',
        first_name: 'Ada',
        grants: [{ effect: 'allow', permission_id: 'permission-1' }],
        role_ids: ['role-1'],
        second_last_name: '',
        second_name: '',
      },
      method: 'POST',
      path: '/api/v1/users',
    })
    expect(result.generatedPassword).toBe('secret')
    expect(result.user.displayName).toBe('Admin User')
  })

  it('maps assigned roles and permissions to camelCase', async () => {
    request
      .mockResolvedValueOnce({
        data: {
          roles: [
            {
              assigned_by: 'admin-1',
              created_at: '2026-09-19T10:00:00Z',
              key: 'editor',
              name: 'Editor',
              role_id: 'role-1',
            },
          ],
        },
      })
      .mockResolvedValueOnce({
        data: {
          permissions: [
            {
              created_at: '2026-09-19T10:00:00Z',
              effect: 'allow',
              granted_by: 'admin-1',
              key: 'user.manage',
              permission_id: 'perm-1',
              updated_at: '2026-09-19T10:00:00Z',
            },
          ],
        },
      })

    await expect(userApi.assignedRoles('user-1')).resolves.toEqual([
      {
        assignedBy: 'admin-1',
        createdAt: '2026-09-19T10:00:00Z',
        key: 'editor',
        name: 'Editor',
        roleId: 'role-1',
      },
    ])
    await expect(userApi.assignedPermissions('user-1')).resolves.toEqual([
      {
        createdAt: '2026-09-19T10:00:00Z',
        effect: 'allow',
        grantedBy: 'admin-1',
        key: 'user.manage',
        permissionId: 'perm-1',
        updatedAt: '2026-09-19T10:00:00Z',
      },
    ])
  })
})

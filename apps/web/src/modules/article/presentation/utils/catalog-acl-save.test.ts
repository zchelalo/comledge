import { describe, expect, it } from 'vitest'
import type { CatalogACLDraft } from '@/modules/article/presentation/components/catalog-acl-editor/types'
import { buildCatalogACLBatches } from '@/modules/article/presentation/utils/catalog-acl-save'

describe('buildCatalogACLBatches', () => {
  it('keeps only effective grants and a stable order', () => {
    const draft: CatalogACLDraft = {
      users: {
        'user-1': { 'perm-a': 'allow' },
        'user-2': { 'perm-b': 'deny', 'perm-c': undefined },
      },
      roles: {
        'role-1': {},
        'role-2': { 'perm-a': 'deny' },
      },
    }

    expect(buildCatalogACLBatches(draft)).toEqual([
      {
        grants: [{ effect: 'allow', permissionId: 'perm-a' }],
        principalId: 'user-1',
        principalKind: 'users',
      },
      {
        grants: [{ effect: 'deny', permissionId: 'perm-b' }],
        principalId: 'user-2',
        principalKind: 'users',
      },
      {
        grants: [{ effect: 'deny', permissionId: 'perm-a' }],
        principalId: 'role-2',
        principalKind: 'roles',
      },
    ])
  })

  it('returns no batches for an empty draft', () => {
    expect(buildCatalogACLBatches({ roles: {}, users: {} })).toEqual([])
  })
})

import type { CatalogPermissionBatch } from '@/modules/article/application/catalogs'
import type { PermissionEffect } from '@/modules/article/domain/types'
import type { CatalogACLDraft } from '@/modules/article/presentation/components/catalog-acl-editor/types'

// Creating a catalog and saving its access are separate operations. The draft is
// flattened into stable batches so retrying over an already created catalog only
// repeats the failed batch instead of recreating the catalog.
export function buildCatalogACLBatches(
  draft: CatalogACLDraft,
): CatalogPermissionBatch[] {
  const batches: CatalogPermissionBatch[] = []
  for (const principalKind of ['users', 'roles'] as const) {
    for (const [principalId, effects] of Object.entries(draft[principalKind])) {
      const grants = Object.entries(effects)
        .filter((entry): entry is [string, PermissionEffect] =>
          Boolean(entry[1]),
        )
        .map(([permissionId, effect]) => ({ permissionId, effect }))
      if (grants.length > 0) {
        batches.push({ grants, principalId, principalKind })
      }
    }
  }
  return batches
}

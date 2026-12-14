import { articleCrudApi } from '@/modules/article/adapters/http/articles'
import { catalogSectionsApi } from '@/modules/article/adapters/http/catalog-sections'
import { catalogTypesApi } from '@/modules/article/adapters/http/catalog-types'
import { directoryApi } from '@/modules/article/adapters/http/directory'
import { resourceApi } from '@/modules/article/adapters/http/resources'

// Public adapter module. Each family keeps its own schemas, mappers, and
// endpoints; this object preserves the existing `articleApi` surface.
export const articleApi = {
  ...articleCrudApi,
  ...resourceApi,
  ...catalogTypesApi,
  ...catalogSectionsApi,
  ...directoryApi,
}

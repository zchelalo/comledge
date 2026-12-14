export type PermissionEffect = 'allow' | 'deny'

export type ArticleOption = {
  id: string
  key: string
  name: string
}

export type SectionOption = {
  id: string
  name: string
  slug: string
}

export type Section = {
  createdAt: string
  createdBy: string
  description: string
  hasChildren: boolean
  id: string
  name: string
  parentId?: string | null
  slug: string
  sortOrder: number
  updatedAt: string
}

export type SectionInput = {
  description: string
  name: string
  parentId: string | null
  slug: string
  sortOrder: number
}

export type ArticleType = {
  createdAt: string
  description: string
  id: string
  key: string
  name: string
  ownerCanEdit: boolean
  ownerCanManagePermissions: boolean
  requiresPublication: boolean
  updatedAt: string
}

export type ArticleLevel = {
  createdAt: string
  description: string
  id: string
  key: string
  name: string
  sortOrder: number
  updatedAt: string
}

export type ArticleTypeInput = {
  description: string
  key: string
  name: string
  ownerCanEdit: boolean
  ownerCanManagePermissions: boolean
  requiresPublication: boolean
}

export type ArticleLevelInput = {
  description: string
  key: string
  name: string
  sortOrder: number
}

export type CatalogUser = {
  displayName: string
  email: string
  id: string
}

export type CatalogRole = {
  createdAt: string
  description: string
  id: string
  key: string
  name: string
  updatedAt: string
}

export type CatalogPermission = {
  createdAt: string
  description: string
  id: string
  key: string
  scopes: string[]
  updatedAt: string
}

export type CatalogACLGrant = {
  createdAt: string
  effect: PermissionEffect
  grantedBy?: string
  key: string
  permissionId: string
  updatedAt: string
}

export type CatalogACLEntry = {
  grants: CatalogACLGrant[]
}

export type CatalogACLUser = CatalogACLEntry & {
  displayName: string
  email: string
  inactive: boolean
  userId: string
}

export type CatalogACLRole = CatalogACLEntry & {
  inactive: boolean
  key: string
  name: string
  roleId: string
}

export type CatalogACL = {
  roles: CatalogACLRole[]
  users: CatalogACLUser[]
}

export type ArticleListItem = {
  articleLevel: ArticleOption
  articleLevelId: string
  articleType: ArticleOption
  articleTypeId: string
  createdAt: string
  createdBy: string
  draftVersionId?: string | null
  id: string
  ownerId: string
  publishedVersionId?: string | null
  section?: SectionOption | null
  sectionId?: string | null
  slug: string
  title: string
  updatedAt: string
}

export type Article = {
  archivedAt?: string | null
  articleLevelId: string
  articleTypeId: string
  createdAt: string
  createdBy: string
  draftVersionId?: string | null
  id: string
  metadataRevision: number
  ownerId: string
  publishedVersionId?: string | null
  sectionId?: string | null
  slug: string
  sortOrder: number
  updatedAt: string
}

export type ArticleVersionStatus = 'draft' | 'published' | 'archived'

export type ArticleVersion = {
  archivedAt?: string | null
  articleId: string
  contentJson: unknown
  contentText: string
  createdAt: string
  createdBy: string
  id: string
  lastUpdatedBy: string
  publishedAt?: string | null
  revision: number
  status: ArticleVersionStatus
  title: string
  updatedAt: string
  versionNumber: number
}

export type ArticleContributor = {
  displayName: string
  firstContributedAt: string
  lastContributedAt: string
  userId: string
}

export type ArticleDetail = {
  article: Article
  articleLevel: ArticleLevel
  articleType: ArticleType
  attachmentMaxBytes?: number
  capabilities: string[]
  contributors: ArticleContributor[]
  owner: { displayName: string; userId: string }
  sectionPath: SectionOption[]
  version: ArticleVersion
}

export type ArticleMutationResult = {
  article: Article
  version: ArticleVersion
}

export type ArticleContentInput = {
  contentJson: unknown
  contentText: string
  title: string
}

export type ArticleContentBase = {
  revision?: number
  versionId?: string
}

export type ArticleInput = ArticleContentInput & {
  articleLevelId: string
  articleTypeId: string
  sectionId: string | null
  slug: string
}

export type ArticleIdentityInput = {
  baseMetadataRevision: number
  baseRevision: number
  baseVersionId: string
  slug: string
  title: string
}

export type { CatalogListOptions, SectionListOptions } from './list-options'

export type ArticleListOptions = {
  articleLevelId?: string
  articleTypeId?: string
  collection?: 'owned' | 'continue' | 'contributed'
  cursor?: string
  inContent?: boolean
  limit: number
  search?: string
  sectionId?: string
  sort?: 'updated'
}

export type ArticleExportFormat = 'markdown' | 'pdf' | 'plain_text'
export type ServerArticleExportFormat = Exclude<ArticleExportFormat, 'markdown'>

export type ArticleFile = {
  articleId: string
  createdAt: string
  downloadUrl?: string
  expiresAt?: string
  id: string
  mimeType: string
  originalName: string
  sizeBytes: number
  status: 'uploading' | 'available' | 'error' | 'deleted'
  uploadedAt?: string | null
  uploadedBy: string
}

export type ArticleUpload = {
  expiresAt: string
  id: string
  uploadUrl: string
}

export type ArticleFileUploadInput = {
  inlineImage?: boolean
  mimeType: string
  originalName: string
  sizeBytes: number
}

export type ArticleExternalLink = {
  articleId: string
  createdAt: string
  createdBy: string
  id: string
  label: string
  url: string
}

export type ArticleExternalLinkInput = {
  label: string
  url: string
}

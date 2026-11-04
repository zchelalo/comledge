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

const articleOptionSchema = z.object({
  id: z.string(),
  key: z.string(),
  name: z.string(),
})

const sectionOptionSchema = z.object({
  id: z.string(),
  slug: z.string(),
  name: z.string(),
})

export const articleListItemSchema = z.object({
  id: z.string(),
  slug: z.string(),
  title: z.string(),
  article_type_id: z.string(),
  article_level_id: z.string(),
  section_id: z.string().nullable().optional(),
  created_by: z.string(),
  owner_id: z.string(),
  published_version_id: z.string().nullable().optional(),
  draft_version_id: z.string().nullable().optional(),
  created_at: z.string(),
  updated_at: z.string(),
  article_type: articleOptionSchema,
  article_level: articleOptionSchema,
  section: sectionOptionSchema.nullable().optional(),
})

export const articleSchema = z.object({
  id: z.string(),
  slug: z.string(),
  article_type_id: z.string(),
  article_level_id: z.string(),
  section_id: z.string().nullable().optional(),
  created_by: z.string(),
  owner_id: z.string(),
  published_version_id: z.string().nullable().optional(),
  draft_version_id: z.string().nullable().optional(),
  sort_order: z.number().int(),
  metadata_revision: z.number().int().optional().default(0),
  created_at: z.string(),
  updated_at: z.string(),
  archived_at: z.string().nullable().optional(),
})

export const articleVersionSchema = z.object({
  id: z.string(),
  article_id: z.string(),
  version_number: z.number().int(),
  revision: z.number().int(),
  title: z.string(),
  content_json: z.unknown(),
  content_text: z.string(),
  status: z.enum(['draft', 'published', 'archived']),
  created_by: z.string(),
  last_updated_by: z.string(),
  created_at: z.string(),
  updated_at: z.string(),
  published_at: z.string().nullable().optional(),
  archived_at: z.string().nullable().optional(),
})

export const articleDetailSchema = z.object({
  article: articleSchema,
  version: articleVersionSchema,
  article_type: articleTypeSchema,
  article_level: articleLevelSchema,
  section_path: z.array(sectionOptionSchema),
  capabilities: z.array(z.string()),
  attachment_max_bytes: z.number().int().optional(),
  owner: z.object({ user_id: z.string(), display_name: z.string() }),
  contributors: z.array(
    z.object({
      user_id: z.string(),
      display_name: z.string(),
      first_contributed_at: z.string(),
      last_contributed_at: z.string(),
    }),
  ),
})

export type ArticleListItem = z.infer<typeof articleListItemSchema>
export type ArticleDetail = z.infer<typeof articleDetailSchema>
export type ArticleVersion = z.infer<typeof articleVersionSchema>
export type ArticleMutationResult = {
  article: z.infer<typeof articleSchema>
  version: ArticleVersion
}
export type ArticleContentInput = {
  title: string
  content_json: unknown
  content_text: string
}

export type ArticleContentBase = {
  versionId?: string
  revision?: number
}

export type ArticleInput = ArticleContentInput & {
  slug: string
  article_type_id: string
  article_level_id: string
  section_id: string | null
}

export type ArticleIdentityInput = {
  title: string
  slug: string
  base_version_id: string
  base_revision: number
  base_metadata_revision: number
}

export type ArticleListOptions = {
  cursor?: string
  limit: number
  search?: string
  inContent?: boolean
  sectionId?: string
  articleTypeId?: string
  articleLevelId?: string
  collection?: 'owned' | 'continue' | 'contributed'
  sort?: 'updated'
}

export type ArticleExportFormat = 'markdown' | 'pdf' | 'plain_text'
export type ServerArticleExportFormat = Exclude<ArticleExportFormat, 'markdown'>

export const articleFileSchema = z.object({
  id: z.string(),
  article_id: z.string(),
  original_name: z.string(),
  mime_type: z.string(),
  size_bytes: z.number(),
  status: z.enum(['uploading', 'available', 'error', 'deleted']),
  uploaded_by: z.string(),
  uploaded_at: z.string().nullable().optional(),
  created_at: z.string(),
  download_url: z.string().optional(),
  expires_at: z.string().optional(),
})

export type ArticleFile = z.infer<typeof articleFileSchema>

export const articleUploadSchema = z.object({
  id: z.string(),
  upload_url: z.string(),
  expires_at: z.string(),
})

export type ArticleUpload = z.infer<typeof articleUploadSchema>

export type ArticleFileUploadInput = {
  original_name: string
  mime_type: string
  size_bytes: number
  inline_image?: boolean
}

export const articleExternalLinkSchema = z.object({
  id: z.string(),
  article_id: z.string(),
  label: z.string(),
  url: z.string(),
  created_by: z.string(),
  created_at: z.string(),
})

export type ArticleExternalLink = z.infer<typeof articleExternalLinkSchema>

export type ArticleExternalLinkInput = {
  label: string
  url: string
}

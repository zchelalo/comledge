import { z } from 'zod'
import {
  articleLevelWireSchema,
  articleTypeWireSchema,
} from '@/modules/article/adapters/http/wire-catalog'
import {
  articleOptionWireSchema,
  sectionOptionWireSchema,
} from '@/modules/article/adapters/http/wire-shared'

export const articleListItemWireSchema = z.object({
  article_level: articleOptionWireSchema,
  article_level_id: z.string(),
  article_type: articleOptionWireSchema,
  article_type_id: z.string(),
  created_at: z.string(),
  created_by: z.string(),
  draft_version_id: z.string().nullable().optional(),
  id: z.string(),
  owner_id: z.string(),
  published_version_id: z.string().nullable().optional(),
  section: sectionOptionWireSchema.nullable().optional(),
  section_id: z.string().nullable().optional(),
  slug: z.string(),
  title: z.string(),
  updated_at: z.string(),
})

export const articleWireSchema = z.object({
  archived_at: z.string().nullable().optional(),
  article_level_id: z.string(),
  article_type_id: z.string(),
  created_at: z.string(),
  created_by: z.string(),
  draft_version_id: z.string().nullable().optional(),
  id: z.string(),
  metadata_revision: z.number().int().optional().default(0),
  owner_id: z.string(),
  published_version_id: z.string().nullable().optional(),
  section_id: z.string().nullable().optional(),
  slug: z.string(),
  sort_order: z.number().int(),
  updated_at: z.string(),
})

export const articleVersionWireSchema = z.object({
  archived_at: z.string().nullable().optional(),
  article_id: z.string(),
  content_json: z.unknown(),
  content_text: z.string(),
  created_at: z.string(),
  created_by: z.string(),
  id: z.string(),
  last_updated_by: z.string(),
  published_at: z.string().nullable().optional(),
  revision: z.number().int(),
  status: z.enum(['draft', 'published', 'archived']),
  title: z.string(),
  updated_at: z.string(),
  version_number: z.number().int(),
})

export const articleDetailWireSchema = z.object({
  article: articleWireSchema,
  article_level: articleLevelWireSchema,
  article_type: articleTypeWireSchema,
  attachment_max_bytes: z.number().int().optional(),
  capabilities: z.array(z.string()),
  contributors: z.array(
    z.object({
      display_name: z.string(),
      first_contributed_at: z.string(),
      last_contributed_at: z.string(),
      user_id: z.string(),
    }),
  ),
  owner: z.object({ display_name: z.string(), user_id: z.string() }),
  section_path: z.array(sectionOptionWireSchema),
  version: articleVersionWireSchema,
})

export const articleFileWireSchema = z.object({
  article_id: z.string(),
  created_at: z.string(),
  download_url: z.string().optional(),
  expires_at: z.string().optional(),
  id: z.string(),
  mime_type: z.string(),
  original_name: z.string(),
  size_bytes: z.number(),
  status: z.enum(['uploading', 'available', 'error', 'deleted']),
  uploaded_at: z.string().nullable().optional(),
  uploaded_by: z.string(),
})

export const articleUploadWireSchema = z.object({
  expires_at: z.string(),
  id: z.string(),
  upload_url: z.string(),
})

export const articleExternalLinkWireSchema = z.object({
  article_id: z.string(),
  created_at: z.string(),
  created_by: z.string(),
  id: z.string(),
  label: z.string(),
  url: z.string(),
})

import type { z } from 'zod'
import {
  type articleDetailWireSchema,
  type articleExternalLinkWireSchema,
  type articleFileWireSchema,
  type articleListItemWireSchema,
  type articleUploadWireSchema,
  articleVersionWireSchema,
  articleWireSchema,
} from '@/modules/article/adapters/http/wire-article'
import {
  toArticleLevel,
  toArticleType,
} from '@/modules/article/adapters/http/wire-catalog'
import {
  toArticleOption,
  toSectionOption,
} from '@/modules/article/adapters/http/wire-shared'
import type {
  Article,
  ArticleContentBase,
  ArticleContentInput,
  ArticleDetail,
  ArticleExternalLink,
  ArticleFile,
  ArticleFileUploadInput,
  ArticleIdentityInput,
  ArticleInput,
  ArticleListItem,
  ArticleMutationResult,
  ArticleUpload,
  ArticleVersion,
} from '@/modules/article/domain/types'

export function toArticleListItem(
  wire: z.infer<typeof articleListItemWireSchema>,
): ArticleListItem {
  return {
    articleLevel: toArticleOption(wire.article_level),
    articleLevelId: wire.article_level_id,
    articleType: toArticleOption(wire.article_type),
    articleTypeId: wire.article_type_id,
    createdAt: wire.created_at,
    createdBy: wire.created_by,
    draftVersionId: wire.draft_version_id,
    id: wire.id,
    ownerId: wire.owner_id,
    publishedVersionId: wire.published_version_id,
    section: wire.section ? toSectionOption(wire.section) : wire.section,
    sectionId: wire.section_id,
    slug: wire.slug,
    title: wire.title,
    updatedAt: wire.updated_at,
  }
}

export function toArticle(wire: z.infer<typeof articleWireSchema>): Article {
  return {
    archivedAt: wire.archived_at,
    articleLevelId: wire.article_level_id,
    articleTypeId: wire.article_type_id,
    createdAt: wire.created_at,
    createdBy: wire.created_by,
    draftVersionId: wire.draft_version_id,
    id: wire.id,
    metadataRevision: wire.metadata_revision,
    ownerId: wire.owner_id,
    publishedVersionId: wire.published_version_id,
    sectionId: wire.section_id,
    slug: wire.slug,
    sortOrder: wire.sort_order,
    updatedAt: wire.updated_at,
  }
}

export function toArticleVersion(
  wire: z.infer<typeof articleVersionWireSchema>,
): ArticleVersion {
  return {
    archivedAt: wire.archived_at,
    articleId: wire.article_id,
    contentJson: wire.content_json,
    contentText: wire.content_text,
    createdAt: wire.created_at,
    createdBy: wire.created_by,
    id: wire.id,
    lastUpdatedBy: wire.last_updated_by,
    publishedAt: wire.published_at,
    revision: wire.revision,
    status: wire.status,
    title: wire.title,
    updatedAt: wire.updated_at,
    versionNumber: wire.version_number,
  }
}

export function toArticleDetail(
  wire: z.infer<typeof articleDetailWireSchema>,
): ArticleDetail {
  return {
    article: toArticle(wire.article),
    articleLevel: toArticleLevel(wire.article_level),
    articleType: toArticleType(wire.article_type),
    attachmentMaxBytes: wire.attachment_max_bytes,
    capabilities: wire.capabilities,
    contributors: wire.contributors.map((contributor) => ({
      displayName: contributor.display_name,
      firstContributedAt: contributor.first_contributed_at,
      lastContributedAt: contributor.last_contributed_at,
      userId: contributor.user_id,
    })),
    owner: {
      displayName: wire.owner.display_name,
      userId: wire.owner.user_id,
    },
    sectionPath: wire.section_path.map(toSectionOption),
    version: toArticleVersion(wire.version),
  }
}

export function toArticleFile(
  wire: z.infer<typeof articleFileWireSchema>,
): ArticleFile {
  return {
    articleId: wire.article_id,
    createdAt: wire.created_at,
    downloadUrl: wire.download_url,
    expiresAt: wire.expires_at,
    id: wire.id,
    mimeType: wire.mime_type,
    originalName: wire.original_name,
    sizeBytes: wire.size_bytes,
    status: wire.status,
    uploadedAt: wire.uploaded_at,
    uploadedBy: wire.uploaded_by,
  }
}

export function toArticleUpload(
  wire: z.infer<typeof articleUploadWireSchema>,
): ArticleUpload {
  return {
    expiresAt: wire.expires_at,
    id: wire.id,
    uploadUrl: wire.upload_url,
  }
}

export function toArticleExternalLink(
  wire: z.infer<typeof articleExternalLinkWireSchema>,
): ArticleExternalLink {
  return {
    articleId: wire.article_id,
    createdAt: wire.created_at,
    createdBy: wire.created_by,
    id: wire.id,
    label: wire.label,
    url: wire.url,
  }
}

export function parseArticleMutation(
  data: { article: unknown; version: unknown } | undefined,
): ArticleMutationResult {
  return {
    article: toArticle(articleWireSchema.parse(data?.article)),
    version: toArticleVersion(articleVersionWireSchema.parse(data?.version)),
  }
}

export function toContentWire(input: ArticleContentInput) {
  return {
    content_json: input.contentJson,
    content_text: input.contentText,
    title: input.title,
  }
}

export function toContentBody(
  input: ArticleContentInput,
  base?: ArticleContentBase,
) {
  return {
    ...toContentWire(input),
    base_revision: base?.revision,
    base_version_id: base?.versionId,
  }
}

export function toArticleCreateWire(input: ArticleInput) {
  return {
    ...toContentWire(input),
    article_level_id: input.articleLevelId,
    article_type_id: input.articleTypeId,
    section_id: input.sectionId,
    slug: input.slug,
  }
}

export function toIdentityWire(input: ArticleIdentityInput) {
  return {
    base_metadata_revision: input.baseMetadataRevision,
    base_revision: input.baseRevision,
    base_version_id: input.baseVersionId,
    slug: input.slug,
    title: input.title,
  }
}

export function toFileUploadWire(input: ArticleFileUploadInput) {
  return {
    inline_image: input.inlineImage,
    mime_type: input.mimeType,
    original_name: input.originalName,
    size_bytes: input.sizeBytes,
  }
}

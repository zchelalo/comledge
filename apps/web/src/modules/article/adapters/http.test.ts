import { beforeEach, describe, expect, it, vi } from 'vitest'
import { articleApi } from '@/modules/article/adapters/http'

const request = vi.hoisted(() => vi.fn())

vi.mock('@/shared/http/client', () => ({
  apiRequest: request,
  apiResponse: vi.fn(),
}))

const wireDetail = {
  article: {
    archived_at: null,
    article_level_id: 'level-1',
    article_type_id: 'type-1',
    created_at: '2026-09-19T10:00:00Z',
    created_by: 'user-1',
    draft_version_id: 'draft-1',
    id: 'article-1',
    metadata_revision: 2,
    owner_id: 'user-1',
    published_version_id: null,
    section_id: null,
    slug: 'guide',
    sort_order: 0,
    updated_at: '2026-09-19T10:00:00Z',
  },
  article_level: {
    created_at: '2026-09-19T10:00:00Z',
    description: '',
    id: 'level-1',
    key: 'internal',
    name: 'Internal',
    sort_order: 0,
    updated_at: '2026-09-19T10:00:00Z',
  },
  article_type: {
    created_at: '2026-09-19T10:00:00Z',
    description: '',
    id: 'type-1',
    key: 'guide',
    name: 'Guide',
    owner_can_edit: true,
    owner_can_manage_permissions: true,
    requires_publication: false,
    updated_at: '2026-09-19T10:00:00Z',
  },
  capabilities: ['article.edit'],
  contributors: [
    {
      display_name: 'Ada',
      first_contributed_at: '2026-09-19T10:00:00Z',
      last_contributed_at: '2026-09-19T10:00:00Z',
      user_id: 'user-1',
    },
  ],
  owner: { display_name: 'Ada', user_id: 'user-1' },
  section_path: [],
  version: {
    article_id: 'article-1',
    content_json: { type: 'doc' },
    content_text: 'Body',
    created_at: '2026-09-19T10:00:00Z',
    created_by: 'user-1',
    id: 'draft-1',
    last_updated_by: 'user-1',
    revision: 3,
    status: 'draft',
    title: 'Guide',
    updated_at: '2026-09-19T10:00:00Z',
    version_number: 1,
  },
}

describe('articleApi', () => {
  beforeEach(() => {
    request.mockReset()
  })

  it('maps the article detail to the camelCase model', async () => {
    request.mockResolvedValue({ data: wireDetail })

    const detail = await articleApi.getArticle('guide')

    expect(detail.article.articleTypeId).toBe('type-1')
    expect(detail.article.metadataRevision).toBe(2)
    expect(detail.articleType.ownerCanEdit).toBe(true)
    expect(detail.articleLevel.sortOrder).toBe(0)
    expect(detail.version.contentJson).toEqual({ type: 'doc' })
    expect(detail.version.lastUpdatedBy).toBe('user-1')
    expect(detail.owner.userId).toBe('user-1')
    expect(detail.contributors[0]?.firstContributedAt).toBe(
      '2026-09-19T10:00:00Z',
    )
    expect(detail.article).not.toHaveProperty('article_type_id')
  })

  it('serializes the create body with the API property names', async () => {
    request.mockResolvedValue({
      data: { article: wireDetail.article, version: wireDetail.version },
    })

    await articleApi.createArticle({
      articleLevelId: 'level-1',
      articleTypeId: 'type-1',
      contentJson: { type: 'doc' },
      contentText: '',
      sectionId: null,
      slug: 'guide',
      title: 'Guide',
    })

    expect(request).toHaveBeenCalledWith({
      body: {
        article_level_id: 'level-1',
        article_type_id: 'type-1',
        content_json: { type: 'doc' },
        content_text: '',
        section_id: null,
        slug: 'guide',
        title: 'Guide',
      },
      idempotencyKey: undefined,
      method: 'POST',
      path: '/api/v1/articles',
    })
  })

  it('serializes identity preconditions with the API property names', async () => {
    request.mockResolvedValue({
      data: { article: wireDetail.article, version: wireDetail.version },
    })

    await articleApi.renameArticle('article-1', {
      baseMetadataRevision: 2,
      baseRevision: 3,
      baseVersionId: 'draft-1',
      slug: 'guide',
      title: 'Guide',
    })

    expect(request).toHaveBeenCalledWith({
      body: {
        base_metadata_revision: 2,
        base_revision: 3,
        base_version_id: 'draft-1',
        slug: 'guide',
        title: 'Guide',
      },
      method: 'PATCH',
      path: '/api/v1/articles/article-1/identity',
    })
  })

  it('serializes file upload metadata and maps the upload response', async () => {
    request.mockResolvedValue({
      data: {
        expires_at: '2026-09-19T10:15:00Z',
        id: 'file-1',
        upload_url: 'https://storage.test/file-1',
      },
    })

    const upload = await articleApi.requestArticleFileUpload('article-1', {
      inlineImage: true,
      mimeType: 'image/png',
      originalName: 'image.png',
      sizeBytes: 10,
    })

    expect(request).toHaveBeenCalledWith({
      body: {
        inline_image: true,
        mime_type: 'image/png',
        original_name: 'image.png',
        size_bytes: 10,
      },
      method: 'POST',
      path: '/api/v1/articles/article-1/files',
    })
    expect(upload.uploadUrl).toBe('https://storage.test/file-1')
    expect(upload).not.toHaveProperty('upload_url')
  })

  it('serializes catalog grants with permission ids', async () => {
    request.mockResolvedValue({})

    await articleApi.setCatalogPermissions(
      'article-types',
      'type-1',
      'users',
      'user-1',
      [{ effect: 'allow', permissionId: 'permission-1' }],
    )

    expect(request).toHaveBeenCalledWith({
      body: { grants: [{ effect: 'allow', permission_id: 'permission-1' }] },
      method: 'PUT',
      path: '/api/v1/article-types/type-1/users/user-1/permissions',
    })
  })
})

import { describe, expect, it } from 'vitest'
import {
  type ContentSnapshot,
  isDraftConfirmed,
  isDraftReadBack,
  isPublishConfirmed,
  isPublishReadBack,
  jsonEquals,
  type VerifiableDetail,
} from '@/modules/article/presentation/utils/publish-verification'

const snapshot: ContentSnapshot = {
  title: 'Edited title',
  content_json: { type: 'doc', content: [{ type: 'paragraph' }] },
  content_text: 'edited content',
}

function result(overrides: {
  publishedVersionId?: string | null
  draftVersionId?: string | null
  versionId?: string
  status?: string
  title?: string
  contentText?: string
  contentJSON?: unknown
}): VerifiableDetail {
  const versionId = overrides.versionId ?? 'v2'
  return {
    article: {
      draft_version_id: overrides.draftVersionId ?? null,
      published_version_id: overrides.publishedVersionId ?? 'v2',
    },
    version: {
      content_json: overrides.contentJSON ?? snapshot.content_json,
      content_text: overrides.contentText ?? snapshot.content_text,
      id: versionId,
      status: overrides.status ?? 'published',
      title: overrides.title ?? snapshot.title,
    },
  }
}

describe('jsonEquals', () => {
  it('ignores object key order like jsonb does', () => {
    const submitted = {
      type: 'doc',
      content: [
        {
          content: [{ text: 'test', type: 'text' }],
          type: 'paragraph',
        },
      ],
    }
    const read = {
      content: [
        {
          type: 'paragraph',
          content: [{ type: 'text', text: 'test' }],
        },
      ],
      type: 'doc',
    }
    expect(jsonEquals(submitted, read)).toBe(true)
  })

  it('still detects real content changes', () => {
    expect(
      jsonEquals({ type: 'doc', content: [] }, snapshot.content_json),
    ).toBe(false)
    expect(
      jsonEquals(
        { type: 'doc', content: [{ type: 'paragraph', extra: 1 }] },
        snapshot.content_json,
      ),
    ).toBe(false)
  })

  it('preserves array order', () => {
    expect(
      jsonEquals(
        [{ text: 'a' }, { text: 'b' }],
        [{ text: 'b' }, { text: 'a' }],
      ),
    ).toBe(false)
  })

  it('distinguishes missing keys and value types', () => {
    expect(jsonEquals({ a: 1 }, { a: 1, b: undefined })).toBe(false)
    expect(jsonEquals({ a: 1 }, { a: '1' })).toBe(false)
  })
})

describe('isPublishConfirmed', () => {
  it('accepts a published version that points to the selected article version', () => {
    expect(isPublishConfirmed(result({}), snapshot)).toBe(true)
  })

  it('ignores whitespace the server trims from the title', () => {
    expect(
      isPublishConfirmed(result({}), {
        ...snapshot,
        title: '  Edited title  ',
      }),
    ).toBe(true)
  })

  it('accepts a version without a submitted snapshot', () => {
    expect(isPublishConfirmed(result({}), undefined)).toBe(true)
  })

  it('rejects a version that is still a draft', () => {
    expect(isPublishConfirmed(result({ status: 'draft' }), snapshot)).toBe(
      false,
    )
  })

  it('rejects a published version the article did not select', () => {
    expect(
      isPublishConfirmed(result({ publishedVersionId: 'v1' }), snapshot),
    ).toBe(false)
  })

  it('rejects content that does not match what was submitted', () => {
    expect(isPublishConfirmed(result({ contentText: 'stale' }), snapshot)).toBe(
      false,
    )
    expect(
      isPublishConfirmed(
        result({ contentJSON: { type: 'doc', content: [] } }),
        snapshot,
      ),
    ).toBe(false)
  })
})

describe('isDraftConfirmed', () => {
  it('accepts a saved draft carrying the submitted content', () => {
    expect(isDraftConfirmed(result({ status: 'draft' }), snapshot)).toBe(true)
  })

  it('rejects a draft whose content differs from what was submitted', () => {
    expect(
      isDraftConfirmed(result({ status: 'draft', title: 'Other' }), snapshot),
    ).toBe(false)
  })
})

describe('read-back checks', () => {
  it('accepts a read that returns the selected draft with the submitted content', () => {
    expect(
      isDraftReadBack(
        result({ draftVersionId: 'v2', status: 'draft' }),
        snapshot,
      ),
    ).toBe(true)
  })

  it('rejects a read whose draft pointer does not match the version', () => {
    expect(
      isDraftReadBack(
        result({ draftVersionId: 'v3', status: 'draft' }),
        snapshot,
      ),
    ).toBe(false)
  })

  it('rejects a read that returns empty content for a saved draft', () => {
    expect(
      isDraftReadBack(
        result({
          contentJSON: { type: 'doc', content: [] },
          contentText: '',
          draftVersionId: 'v2',
          status: 'draft',
        }),
        snapshot,
      ),
    ).toBe(false)
  })

  it('accepts a read whose jsonb key order changed', () => {
    const submitted: ContentSnapshot = {
      content_json: {
        type: 'doc',
        content: [
          {
            type: 'paragraph',
            content: [{ type: 'text', text: 'test' }],
          },
        ],
      },
      content_text: 'test',
      title: 'Updated',
    }
    expect(
      isDraftReadBack(
        result({
          contentJSON: {
            content: [
              {
                content: [{ text: 'test', type: 'text' }],
                type: 'paragraph',
              },
            ],
            type: 'doc',
          },
          contentText: 'test',
          draftVersionId: 'v2',
          status: 'draft',
          title: 'Updated',
        }),
        submitted,
      ),
    ).toBe(true)
  })

  it('accepts a read that returns the selected published version', () => {
    expect(isPublishReadBack(result({}), snapshot)).toBe(true)
    expect(isPublishReadBack(result({}), undefined)).toBe(true)
  })

  it('rejects a read whose published pointer does not match the version', () => {
    expect(
      isPublishReadBack(result({ publishedVersionId: 'v1' }), snapshot),
    ).toBe(false)
  })
})

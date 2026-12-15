import type { ArticleInput } from '@/modules/article/domain/types'

// A creation attempt survives a reload so a lost POST response cannot lead to a
// second key and a duplicate or slug conflict. Only the metadata needed to
// replay the original request is stored: never files, binaries, blob URLs, or
// signed URLs.
//
// The persisted record is a versioned contract independent from the internal
// model. Version 1 stores the request body exactly as it was sent to the API, so
// an attempt written before the model moved to camelCase still replays the same
// JSON with the same Idempotency-Key.
export type StoredCreateAttempt = {
  version: 1
  actorId: string
  idempotencyKey: string
  input: ArticleInput
  created?: { id: string; revision: number; slug: string; versionId: string }
  uploaded: Record<string, string>
  contentSaved: boolean
}

type StoredArticleInputV1 = {
  article_level_id?: unknown
  article_type_id?: unknown
  content_json?: unknown
  content_text?: unknown
  section_id?: unknown
  slug?: unknown
  title?: unknown
}

type StoredCreateAttemptV1 = {
  version: 1
  actorId: string
  idempotencyKey: string
  input: StoredArticleInputV1
  created?: { id: string; revision: number; slug: string; versionId: string }
  uploaded: Record<string, string>
  contentSaved: boolean
}

const STORAGE_PREFIX = 'article.create.attempt.'

function storageKey(actorId: string) {
  return `${STORAGE_PREFIX}${actorId}`
}

function toStoredInput(input: ArticleInput): StoredArticleInputV1 {
  return {
    article_level_id: input.articleLevelId,
    article_type_id: input.articleTypeId,
    content_json: input.contentJson,
    content_text: input.contentText,
    section_id: input.sectionId,
    slug: input.slug,
    title: input.title,
  }
}

function fromStoredInput(input: StoredArticleInputV1): ArticleInput | null {
  if (
    typeof input.article_level_id !== 'string' ||
    typeof input.article_type_id !== 'string' ||
    typeof input.content_text !== 'string' ||
    typeof input.slug !== 'string' ||
    typeof input.title !== 'string' ||
    (input.section_id !== null && typeof input.section_id !== 'string')
  ) {
    return null
  }
  return {
    articleLevelId: input.article_level_id,
    articleTypeId: input.article_type_id,
    contentJson: input.content_json,
    contentText: input.content_text,
    sectionId: typeof input.section_id === 'string' ? input.section_id : null,
    slug: input.slug,
    title: input.title,
  }
}

function parseStoredAttempt(
  value: unknown,
  actorId: string,
): StoredCreateAttempt | null {
  if (typeof value !== 'object' || value === null) return null
  const attempt = value as Partial<StoredCreateAttemptV1>
  if (
    attempt.version !== 1 ||
    attempt.actorId !== actorId ||
    typeof attempt.idempotencyKey !== 'string' ||
    typeof attempt.input !== 'object' ||
    attempt.input === null
  ) {
    return null
  }
  const input = fromStoredInput(attempt.input)
  if (!input) return null
  return {
    actorId: attempt.actorId,
    contentSaved: attempt.contentSaved ?? false,
    created: attempt.created,
    idempotencyKey: attempt.idempotencyKey,
    input,
    uploaded: attempt.uploaded ?? {},
    version: 1,
  }
}

export function readCreateAttempt(
  storage: Storage,
  actorId: string,
): StoredCreateAttempt | null {
  let raw: string | null = null
  try {
    raw = storage.getItem(storageKey(actorId))
  } catch {
    return null
  }
  if (!raw) return null
  try {
    const stored = parseStoredAttempt(JSON.parse(raw), actorId)
    if (!stored) {
      storage.removeItem(storageKey(actorId))
      return null
    }
    return stored
  } catch {
    try {
      storage.removeItem(storageKey(actorId))
    } catch {
      // Ignore storage cleanup failures; the entry is ignored anyway.
    }
    return null
  }
}

export function writeCreateAttempt(
  storage: Storage,
  attempt: StoredCreateAttempt,
) {
  const stored: StoredCreateAttemptV1 = {
    actorId: attempt.actorId,
    contentSaved: attempt.contentSaved,
    created: attempt.created,
    idempotencyKey: attempt.idempotencyKey,
    input: toStoredInput(attempt.input),
    uploaded: attempt.uploaded,
    version: 1,
  }
  storage.setItem(storageKey(attempt.actorId), JSON.stringify(stored))
}

export function clearCreateAttempt(storage: Storage, actorId: string) {
  try {
    storage.removeItem(storageKey(actorId))
  } catch {
    // A storage failure must not block finishing a verified creation.
  }
}

import type { ArticleInput } from '@/modules/article/domain/types'

// A creation attempt survives a reload so a lost POST response cannot lead to a
// second key and a duplicate or slug conflict. Only the metadata needed to
// replay the original request is stored: never files, binaries, blob URLs, or
// signed URLs.
export type StoredCreateAttempt = {
  version: 1
  actorId: string
  idempotencyKey: string
  input: ArticleInput
  created?: { id: string; revision: number; slug: string; versionId: string }
  uploaded: Record<string, string>
  contentSaved: boolean
}

const STORAGE_PREFIX = 'article.create.attempt.'

function storageKey(actorId: string) {
  return `${STORAGE_PREFIX}${actorId}`
}

function isStoredCreateAttempt(
  value: unknown,
  actorId: string,
): value is StoredCreateAttempt {
  if (typeof value !== 'object' || value === null) return false
  const attempt = value as Partial<StoredCreateAttempt>
  return (
    attempt.version === 1 &&
    attempt.actorId === actorId &&
    typeof attempt.idempotencyKey === 'string' &&
    typeof attempt.input === 'object' &&
    attempt.input !== null
  )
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
    const parsed: unknown = JSON.parse(raw)
    if (!isStoredCreateAttempt(parsed, actorId)) {
      storage.removeItem(storageKey(actorId))
      return null
    }
    return {
      ...parsed,
      uploaded: parsed.uploaded ?? {},
      contentSaved: parsed.contentSaved ?? false,
    }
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
  storage.setItem(storageKey(attempt.actorId), JSON.stringify(attempt))
}

export function clearCreateAttempt(storage: Storage, actorId: string) {
  try {
    storage.removeItem(storageKey(actorId))
  } catch {
    // A storage failure must not block finishing a verified creation.
  }
}

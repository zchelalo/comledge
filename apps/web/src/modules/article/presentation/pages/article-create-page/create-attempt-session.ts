import {
  clearCreateAttempt,
  readCreateAttempt,
  writeCreateAttempt,
} from '@/modules/article/adapters/storage/create-attempt-storage'
import type { ArticleInput } from '@/modules/article/domain/types'
import type { ArticleSubmissionSnapshot } from '@/modules/article/presentation/components/article-form/document'

// `snapshot === undefined` means it was not captured yet; `null` means there is
// no local snapshot to replay, as happens after a reload.
export type CreateAttemptSession = {
  contentSaved: boolean
  created?: { id: string; revision: number; slug: string; versionId: string }
  idempotencyKey?: string
  inFlight: boolean
  input?: ArticleInput
  snapshot?: ArticleSubmissionSnapshot | null
  uploaded: Record<string, string>
}

export function readStoredAttempt({
  actorId,
  storage,
}: {
  actorId: string
  storage: Storage
}) {
  try {
    return readCreateAttempt(storage, actorId)
  } catch {
    return null
  }
}

export function persistAttempt({
  actorId,
  postInput,
  session,
  storage,
}: {
  actorId?: string
  postInput: ArticleInput
  session: CreateAttemptSession
  storage: Storage
}): boolean {
  if (!actorId || !session.idempotencyKey) return false
  try {
    writeCreateAttempt(storage, {
      version: 1,
      actorId,
      idempotencyKey: session.idempotencyKey,
      input: postInput,
      created: session.created,
      uploaded: session.uploaded,
      contentSaved: session.contentSaved,
    })
    return true
  } catch {
    return false
  }
}

export function clearStoredAttempt({
  actorId,
  storage,
}: {
  actorId?: string
  storage: Storage
}) {
  if (!actorId) return
  try {
    clearCreateAttempt(storage, actorId)
  } catch {
    // A storage failure must not block finishing a verified creation.
  }
}

// A recovered session replays the stored POST only: no local files survive a
// reload, so the snapshot is cleared instead of trying to upload missing images.
export function restoreAttemptSession({
  actorId,
  session,
  storage,
}: {
  actorId: string
  session: CreateAttemptSession
  storage: Storage
}): boolean {
  const stored = readStoredAttempt({ actorId, storage })
  if (!stored) return false
  session.idempotencyKey = stored.idempotencyKey
  session.input = stored.input
  session.created = stored.created
  session.uploaded = stored.uploaded
  session.contentSaved = stored.contentSaved
  session.snapshot = null
  return true
}

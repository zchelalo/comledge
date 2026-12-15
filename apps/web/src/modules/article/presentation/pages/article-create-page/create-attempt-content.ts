import {
  readArticle,
  saveArticleContent,
} from '@/modules/article/application/articles'
import { isArticleFileNotReady } from '@/modules/article/application/attempt-errors'
import {
  type ArticleSubmissionSnapshot,
  resolveArticleSubmission,
} from '@/modules/article/presentation/components/article-form/document'
import type { CreateAttemptSession } from '@/modules/article/presentation/pages/article-create-page/create-attempt-session'
import { jsonEquals } from '@/modules/article/presentation/utils/publish-verification'

export function contentMatches(
  version: { contentJson: unknown; contentText: string },
  content: { json: unknown; text: string },
) {
  return (
    version.contentText === content.text &&
    jsonEquals(version.contentJson, content.json)
  )
}

// A lost response is only a success when the article actually holds the content
// that was sent; an unreadable article keeps the operation uncertain.
export async function verifySavedContent({
  session,
}: {
  session: CreateAttemptSession
}): Promise<boolean> {
  const created = session.created
  const snapshot = session.snapshot
  if (!created || !snapshot) return false
  const final = resolveArticleSubmission(snapshot, session.uploaded)
  if (!final) return false
  try {
    const detail = await readArticle(created.id)
    if (contentMatches(detail.version, final)) {
      session.contentSaved = true
      return true
    }
  } catch {
    // Verification is not possible; keep the operation uncertain.
  }
  return false
}

export async function saveCreatedDocument({
  created,
  snapshot,
  title,
  uploaded,
}: {
  created: NonNullable<CreateAttemptSession['created']>
  snapshot: ArticleSubmissionSnapshot
  title: string
  uploaded: Record<string, string>
}) {
  const final = resolveArticleSubmission(snapshot, uploaded)
  if (!final) throw new Error('unresolved article images')
  try {
    return await saveArticleContent(
      created.id,
      {
        contentJson: final.json,
        contentText: final.text,
        title,
      },
      { revision: created.revision, versionId: created.versionId },
    )
  } catch (error) {
    if (isArticleFileNotReady(error)) {
      return null
    }
    throw error
  }
}

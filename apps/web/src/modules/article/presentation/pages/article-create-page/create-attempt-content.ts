import {
  readArticle,
  saveArticleContent,
} from '@/modules/article/application/articles'
import {
  getArticleFile,
  uploadArticleImage,
} from '@/modules/article/application/files'
import {
  type ArticleSubmissionSnapshot,
  resolveArticleSubmission,
} from '@/modules/article/presentation/components/article-form/document'
import type { CreateAttemptSession } from '@/modules/article/presentation/pages/article-create-page/create-attempt-session'
import { jsonEquals } from '@/modules/article/presentation/utils/publish-verification'
import { ApiError } from '@/shared/http/api-error'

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
    if (error instanceof ApiError && error.code === 'article_file_not_ready') {
      return null
    }
    throw error
  }
}

// Cleanup may have removed a confirmed inline image while the editor was open.
// Re-upload it only when the local file is still available and the endpoint
// confirms it is gone; any uncertain answer leaves the attempt untouched.
export async function reuploadExpiredImages({
  articleId,
  persist,
  session,
  snapshot,
}: {
  articleId: string
  persist: () => void
  session: CreateAttemptSession
  snapshot: ArticleSubmissionSnapshot
}) {
  let recovered = false
  for (const image of snapshot.images) {
    const fileId = session.uploaded[image.tempId]
    if (!fileId) continue
    let missing = false
    try {
      await getArticleFile(articleId, fileId)
    } catch (error) {
      if (
        error instanceof ApiError &&
        error.code === 'article_file_not_found'
      ) {
        missing = true
      } else {
        return false
      }
    }
    if (!missing) continue
    const uploaded = await uploadArticleImage(articleId, image.file)
    session.uploaded[image.tempId] = uploaded.fileId
    persist()
    recovered = true
  }
  return recovered
}

import { isArticleFileNotFound } from '@/modules/article/application/attempt-errors'
import {
  getArticleFile,
  uploadArticleImage,
} from '@/modules/article/application/files'

export type ExpiredInlineImageCandidate = {
  // Resolve the local file lazily: when the remote file still exists, a local
  // preview is not needed.
  file: () => File | undefined
  fileId: string
  onReplaced: (fileId: string) => void
}

// Cleanup may remove a confirmed inline image while the editor is open. Re-upload
// it only when the local file is still available and the endpoint confirms it is
// gone; any uncertain answer leaves the operation untouched.
export async function recoverMissingInlineImages({
  articleId,
  candidates,
}: {
  articleId: string
  candidates: ExpiredInlineImageCandidate[]
}) {
  let recovered = false
  for (const candidate of candidates) {
    let missing = false
    try {
      await getArticleFile(articleId, candidate.fileId)
    } catch (error) {
      if (isArticleFileNotFound(error)) {
        missing = true
      } else {
        return false
      }
    }
    if (!missing) continue
    const file = candidate.file()
    if (!file) return false
    const uploaded = await uploadArticleImage(articleId, file)
    candidate.onReplaced(uploaded.fileId)
    recovered = true
  }
  return recovered
}

export async function recoverMissingAttemptImages({
  articleId,
  images,
  persist,
  uploaded,
}: {
  articleId: string
  images: Array<{ file: File; tempId: string }>
  persist: () => void
  uploaded: Record<string, string>
}) {
  return recoverMissingInlineImages({
    articleId,
    candidates: images.flatMap((image) => {
      const fileId = uploaded[image.tempId]
      if (!fileId) return []
      return [
        {
          file: () => image.file,
          fileId,
          onReplaced: (nextId: string) => {
            uploaded[image.tempId] = nextId
            persist()
          },
        },
      ]
    }),
  })
}

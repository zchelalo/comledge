import type { ArticleInput } from '@/modules/article/domain/types'
import type { ArticleSubmissionSnapshot } from './document'

export type ArticleFormHandle = {
  openImport: () => void
  prepareSubmission: () => ArticleSubmissionSnapshot | null
  clearPendingImages: () => void
  // Restores a previously submitted draft into the form without local files,
  // used to let the person correct a rejected attempt after a reload.
  hydrate: (input: ArticleInput) => void
}

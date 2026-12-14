import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { Namespace } from '@/i18n/namespace'
import type { useArticleQuery } from '@/modules/article/application/articles'
import type { ArticleMutationResult } from '@/modules/article/domain/types'
import type { ArticleDraft } from '@/modules/article/presentation/pages/article-detail-page/use-article-draft'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'
import { toast } from '@/shared/utils/toast'

// Saving and publishing share the in-flight guard so two writes cannot overlap;
// the other mutations only report their own result.
export function useArticleDetailActions({
  articleSlug,
  busy,
  draft,
  query,
  setBusy,
  setRenameOpen,
}: {
  articleSlug: string
  busy: boolean
  draft: ArticleDraft
  query: ReturnType<typeof useArticleQuery>
  setBusy: (value: boolean) => void
  setRenameOpen: (value: boolean) => void
}) {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const leave = () =>
    void navigate({ to: '/articles', search: emptyArticleSearch() })
  const mutate = async (
    operation: () => Promise<unknown>,
    message: string,
    shouldLeave = false,
  ) => {
    if (busy) return
    setBusy(true)
    try {
      await operation()
      toast.success(message)
      if (shouldLeave) leave()
      else await query.refetch()
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    } finally {
      setBusy(false)
    }
  }
  const submit = async (operation: () => Promise<void>, message: string) => {
    if (busy) return
    setBusy(true)
    try {
      await operation()
      toast.success(message)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    } finally {
      setBusy(false)
    }
  }
  const handleIdentitySaved = async (result: ArticleMutationResult) => {
    setRenameOpen(false)
    draft.applyIdentity(result)
    await query.refetch().catch(() => undefined)
    if (result.article.slug !== articleSlug) {
      await navigate({
        to: '/articles/$articleSlug',
        params: { articleSlug: result.article.slug },
        replace: true,
      })
    }
  }

  return { handleIdentitySaved, mutate, submit }
}

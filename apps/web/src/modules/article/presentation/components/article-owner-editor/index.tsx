import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Dialog } from '@/components/molecules/dialog'
import { Select } from '@/components/molecules/select'
import { Namespace } from '@/i18n/namespace'
import { useReassignArticleOwnerMutation } from '@/modules/article/application/articles'
import { useCatalogUsersQuery } from '@/modules/article/application/catalogs'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-owner-editor.module.css'

export function ArticleOwnerEditor({
  articleId,
  currentOwnerId,
  open,
  onClose,
  onUpdated,
}: {
  articleId: string
  currentOwnerId: string
  open: boolean
  onClose: () => void
  onUpdated: () => Promise<unknown>
}) {
  const { t } = useTranslation(Namespace.Article)
  const [ownerId, setOwnerId] = useState(currentOwnerId)
  const users = useCatalogUsersQuery({ limit: 100 }, articleId)
  const mutation = useReassignArticleOwnerMutation(articleId)
  const save = async () => {
    try {
      await mutation.mutateAsync(ownerId)
      toast.success(t('articles.feedback.ownerUpdated'))
      onClose()
      await onUpdated()
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    }
  }
  return (
    <Dialog
      open={open}
      onClose={onClose}
      title={t('articles.owner.title')}
      description={t('articles.owner.description')}
    >
      <Select
        aria-label={t('articles.owner.label')}
        value={ownerId}
        onChange={setOwnerId}
        options={(users.data?.users ?? []).map((user) => ({
          label: `${user.display_name} · ${user.email}`,
          value: user.id,
        }))}
      />
      <div className={styles.actions}>
        <Button appearance='outlined' onClick={onClose}>
          {t('articles.actions.cancel')}
        </Button>
        <Button
          disabled={!ownerId || mutation.isPending}
          onClick={() => void save()}
        >
          {t('articles.actions.saveOwner')}
        </Button>
      </div>
    </Dialog>
  )
}

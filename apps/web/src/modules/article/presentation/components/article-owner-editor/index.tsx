import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Dialog } from '@/components/molecules/dialog'
import { Select } from '@/components/molecules/select'
import { Namespace } from '@/i18n/namespace'
import { useReassignArticleOwnerMutation } from '@/modules/article/application/articles'
import { useCatalogUserSelectOptions } from '@/modules/article/application/catalogs'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-owner-editor.module.css'

export function ArticleOwnerEditor({
  articleId,
  currentOwnerId,
  currentOwnerName,
  open,
  onClose,
  onUpdated,
}: {
  articleId: string
  currentOwnerId: string
  currentOwnerName?: string
  open: boolean
  onClose: () => void
  onUpdated: () => Promise<unknown>
}) {
  const { t } = useTranslation(Namespace.Article)
  const [ownerId, setOwnerId] = useState(currentOwnerId)
  const [ownerLabel, setOwnerLabel] = useState(currentOwnerName)
  const users = useCatalogUserSelectOptions(articleId)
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
      dismissible={!mutation.isPending}
      open={open}
      onClose={onClose}
      title={t('articles.owner.title')}
      description={t('articles.owner.description')}
    >
      <Select
        aria-label={t('articles.owner.label')}
        value={ownerId}
        selectedLabel={ownerLabel}
        options={users.options}
        searchable
        searchPlaceholder={t('articles.select.searchOwner')}
        searchValue={users.searchInput}
        onSearchChange={users.setSearchInput}
        hasMore={users.hasMore}
        isLoading={users.isLoading}
        isLoadingMore={users.isFetchingNextPage}
        isError={users.isError}
        onRetry={() => void users.refetch()}
        onLoadMore={users.loadMore}
        emptyLabel={t('articles.select.empty')}
        loadingLabel={t('articles.select.loading')}
        errorLabel={t('articles.select.error')}
        retryLabel={t('articles.select.retry')}
        onChange={(value) => {
          setOwnerId(value)
          const option = users.options.find((item) => item.value === value)
          if (typeof option?.label === 'string') setOwnerLabel(option.label)
        }}
      />
      <div className={styles.actions}>
        <Button
          appearance='outlined'
          disabled={mutation.isPending}
          onClick={onClose}
        >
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

import { useTranslation } from 'react-i18next'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import type { ArticleDetail } from '@/modules/article/domain/types'
import { ArticleActions } from '@/modules/article/presentation/components/article-actions'
import styles from '@/modules/article/presentation/pages/article-detail-page/article-detail-page.module.css'

export function ArticleDetailHeader({
  detail,
  dirty,
  markdown,
  onArchive,
  onAttachFile,
  onAttachLink,
  onDelete,
  onImport,
  onOwnerUpdated,
  onPublish,
  onRename,
  pending,
  title,
}: {
  detail: ArticleDetail
  dirty: boolean
  markdown: string
  onArchive: () => Promise<void>
  onAttachFile?: () => void
  onAttachLink?: () => void
  onDelete: () => Promise<void>
  onImport?: () => void
  onOwnerUpdated: () => Promise<unknown>
  onPublish: () => Promise<void>
  onRename?: () => void
  pending: boolean
  title: string
}) {
  const { t } = useTranslation(Namespace.Article)
  return (
    <PageHeader
      title={title || detail.version.title}
      description={t('articles.detail.description', {
        type: detail.articleType.name,
        level: detail.articleLevel.name || t('articles.list.noLevel'),
        status: t(`articles.status.${detail.version.status}`),
      })}
      actions={
        <div className={styles.headerActions}>
          <ArticleActions
            articleId={detail.article.id}
            capabilities={detail.capabilities}
            currentOwnerId={detail.owner.userId}
            currentOwnerName={detail.owner.displayName}
            hasDraft={Boolean(detail.article.draftVersionId) || dirty}
            markdown={markdown}
            slug={detail.article.slug}
            title={title || detail.version.title}
            onAttachFile={onAttachFile}
            onAttachLink={onAttachLink}
            onPublish={onPublish}
            onArchive={onArchive}
            onDelete={onDelete}
            onImport={onImport}
            onOwnerUpdated={onOwnerUpdated}
            onRename={onRename}
            pending={pending}
            renameDisabledReason={
              dirty ? t('articles.rename.saveContentFirst') : undefined
            }
          />
        </div>
      }
    />
  )
}

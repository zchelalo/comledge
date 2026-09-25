import { Archive, Download, Send, Trash2, UserRoundCog } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Dialog } from '@/components/molecules/dialog'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'
import { Namespace } from '@/i18n/namespace'
import {
  downloadArticle,
  downloadMarkdownArticle,
} from '@/modules/article/application/articles'
import { ArticleOwnerEditor } from '@/modules/article/presentation/components/article-owner-editor'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-actions.module.css'

export function ArticleActions({
  articleId,
  capabilities,
  currentOwnerId,
  hasDraft,
  markdown,
  slug,
  title,
  onArchive,
  onDelete,
  onOwnerUpdated,
  onPublish,
}: {
  articleId: string
  capabilities: string[]
  currentOwnerId: string
  hasDraft: boolean
  markdown: string
  slug: string
  title: string
  onArchive: () => Promise<void>
  onDelete: () => Promise<void>
  onOwnerUpdated: () => Promise<unknown>
  onPublish: () => Promise<void>
}) {
  const { t } = useTranslation(Namespace.Article)
  const [confirm, setConfirm] = useState<'archive' | 'delete'>()
  const [ownerOpen, setOwnerOpen] = useState(false)
  const [name, setName] = useState('')
  const [pendingExport, setPendingExport] = useState(false)
  const canExport = capabilities.includes('article.export')
  const canPublish = capabilities.includes('article.publish') && hasDraft
  const canArchive = capabilities.includes('article.archive')
  const canDelete = capabilities.includes('article.delete')
  const canReassign = capabilities.includes('article.reassign_owner')
  const exportServer = async (format: 'pdf' | 'plain_text') => {
    try {
      setPendingExport(true)
      await downloadArticle(articleId, format)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    } finally {
      setPendingExport(false)
    }
  }
  return (
    <>
      <RowActionsMenu label={t('articles.actions.more')}>
        <button
          type='button'
          onClick={() => downloadMarkdownArticle(slug, title, markdown)}
        >
          <Download /> {t('articles.export.markdown')}
        </button>
        {canExport ? (
          <>
            <button
              type='button'
              disabled={pendingExport}
              onClick={() => void exportServer('plain_text')}
            >
              <Download /> {t('articles.export.plain_text')}
            </button>
            <button
              type='button'
              disabled={pendingExport}
              onClick={() => void exportServer('pdf')}
            >
              <Download /> {t('articles.export.pdf')}
            </button>
          </>
        ) : null}
        {canPublish ? (
          <button type='button' onClick={() => void onPublish()}>
            <Send /> {t('articles.actions.publish')}
          </button>
        ) : null}
        {canArchive ? (
          <button type='button' onClick={() => setConfirm('archive')}>
            <Archive /> {t('articles.actions.archive')}
          </button>
        ) : null}
        {canDelete ? (
          <button
            className={styles.dangerAction}
            type='button'
            onClick={() => setConfirm('delete')}
          >
            <Trash2 /> {t('articles.actions.delete')}
          </button>
        ) : null}
        {canReassign ? (
          <button type='button' onClick={() => setOwnerOpen(true)}>
            <UserRoundCog /> {t('articles.actions.reassignOwner')}
          </button>
        ) : null}
      </RowActionsMenu>
      <Dialog
        open={Boolean(confirm)}
        onClose={() => {
          setConfirm(undefined)
          setName('')
        }}
        title={t(`articles.confirm.${confirm ?? 'archive'}.title`)}
        description={t(`articles.confirm.${confirm ?? 'archive'}.description`, {
          title,
        })}
      >
        {confirm === 'delete' ? (
          <InputText
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder={title}
            aria-label={t('articles.confirm.delete.label')}
          />
        ) : null}
        <div className={styles.dialogActions}>
          <Button appearance='outlined' onClick={() => setConfirm(undefined)}>
            {t('articles.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={confirm === 'delete' && name !== title}
            onClick={() =>
              void (confirm === 'delete' ? onDelete() : onArchive())
            }
          >
            {t(`articles.actions.${confirm ?? 'archive'}`)}
          </Button>
        </div>
      </Dialog>
      {ownerOpen ? (
        <ArticleOwnerEditor
          articleId={articleId}
          currentOwnerId={currentOwnerId}
          open={ownerOpen}
          onClose={() => setOwnerOpen(false)}
          onUpdated={onOwnerUpdated}
        />
      ) : null}
    </>
  )
}

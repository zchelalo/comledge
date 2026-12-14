import {
  Archive,
  Download,
  FileUp,
  Link2,
  Paperclip,
  Pencil,
  Send,
  Trash2,
  UserRoundCog,
} from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Dialog } from '@/components/molecules/dialog'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'
import { Namespace } from '@/i18n/namespace'
import { ArticleOwnerEditor } from '@/modules/article/presentation/components/article-owner-editor'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import {
  downloadArticle,
  downloadMarkdownArticle,
} from '@/modules/article/presentation/utils/download'
import { PermissionKey } from '@/shared/permissions'
import { toast } from '@/shared/utils/toast'
import styles from './article-actions.module.css'

export function articleActionVisibility(
  capabilities: string[],
  hasDraft: boolean,
) {
  return {
    archive: capabilities.includes(PermissionKey.ArticleArchive),
    delete: capabilities.includes(PermissionKey.ArticleDelete),
    export: capabilities.includes(PermissionKey.ArticleExport),
    publish: capabilities.includes(PermissionKey.ArticlePublish) && hasDraft,
    reassign: capabilities.includes(PermissionKey.ArticleReassignOwner),
  }
}

export function ArticleActions({
  articleId,
  capabilities,
  currentOwnerId,
  currentOwnerName,
  hasDraft,
  markdown,
  slug,
  title,
  onArchive,
  onAttachFile,
  onAttachLink,
  onDelete,
  onImport,
  onOwnerUpdated,
  onPublish,
  onRename,
  pending = false,
  renameDisabledReason,
}: {
  articleId: string
  capabilities: string[]
  currentOwnerId: string
  currentOwnerName?: string
  hasDraft: boolean
  markdown: string
  slug: string
  title: string
  onArchive: () => Promise<void>
  onAttachFile?: () => void
  onAttachLink?: () => void
  onDelete: () => Promise<void>
  onImport?: () => void
  onOwnerUpdated: () => Promise<unknown>
  onPublish: () => Promise<void>
  onRename?: () => void
  pending?: boolean
  renameDisabledReason?: string
}) {
  const { t } = useTranslation(Namespace.Article)
  const [confirm, setConfirm] = useState<'archive' | 'delete'>()
  const [ownerOpen, setOwnerOpen] = useState(false)
  const [name, setName] = useState('')
  const [pendingExport, setPendingExport] = useState(false)
  const [confirming, setConfirming] = useState(false)
  // An in-flight deletion or archive must block a second submission and the
  // dialog dismissal; the page may also be busy saving or publishing.
  const busy = pending || confirming
  const closeConfirm = () => {
    if (busy) return
    setConfirm(undefined)
    setName('')
  }
  const runConfirm = async () => {
    if (busy) return
    setConfirming(true)
    try {
      await (confirm === 'delete' ? onDelete() : onArchive())
    } finally {
      setConfirming(false)
    }
  }
  const can = articleActionVisibility(capabilities, hasDraft)
  const canAttachFile =
    capabilities.includes(PermissionKey.ArticleEdit) && Boolean(onAttachFile)
  const canAttachLink =
    capabilities.includes(PermissionKey.ArticleEdit) && Boolean(onAttachLink)
  const canRename =
    capabilities.includes(PermissionKey.ArticleEdit) && Boolean(onRename)
  const hasAnyAction =
    Object.values(can).some(Boolean) ||
    Boolean(onImport) ||
    canAttachFile ||
    canAttachLink ||
    canRename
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
      {hasAnyAction ? (
        <RowActionsMenu label={t('articles.actions.more')}>
          {canRename ? (
            <button
              type='button'
              role='menuitem'
              disabled={busy || Boolean(renameDisabledReason)}
              title={renameDisabledReason}
              onClick={onRename}
            >
              <Pencil /> {t('articles.actions.rename')}
            </button>
          ) : null}
          {canAttachFile ? (
            <button
              type='button'
              role='menuitem'
              disabled={busy}
              onClick={onAttachFile}
            >
              <Paperclip /> {t('articles.actions.attachFile')}
            </button>
          ) : null}
          {canAttachLink ? (
            <button
              type='button'
              role='menuitem'
              disabled={busy}
              onClick={onAttachLink}
            >
              <Link2 /> {t('articles.actions.attachLink')}
            </button>
          ) : null}
          {can.export ? (
            <>
              <button
                type='button'
                role='menuitem'
                disabled={pendingExport}
                onClick={() => downloadMarkdownArticle(slug, title, markdown)}
              >
                <Download /> {t('articles.export.markdown')}
              </button>
              <button
                type='button'
                role='menuitem'
                disabled={pendingExport}
                onClick={() => void exportServer('plain_text')}
              >
                <Download /> {t('articles.export.plain_text')}
              </button>
              <button
                type='button'
                role='menuitem'
                disabled={pendingExport}
                onClick={() => void exportServer('pdf')}
              >
                <Download /> {t('articles.export.pdf')}
              </button>
            </>
          ) : null}
          {can.publish ? (
            <button
              type='button'
              role='menuitem'
              disabled={busy}
              onClick={() => void onPublish()}
            >
              <Send /> {t('articles.actions.publish')}
            </button>
          ) : null}
          {onImport ? (
            <button
              type='button'
              role='menuitem'
              disabled={busy}
              onClick={onImport}
            >
              <FileUp /> {t('articles.import.action')}
            </button>
          ) : null}
          {can.archive ? (
            <button
              type='button'
              role='menuitem'
              disabled={busy}
              onClick={() => setConfirm('archive')}
            >
              <Archive /> {t('articles.actions.archive')}
            </button>
          ) : null}
          {can.delete ? (
            <button
              className={styles.dangerAction}
              type='button'
              role='menuitem'
              disabled={busy}
              onClick={() => setConfirm('delete')}
            >
              <Trash2 /> {t('articles.actions.delete')}
            </button>
          ) : null}
          {can.reassign ? (
            <button
              type='button'
              role='menuitem'
              disabled={busy}
              onClick={() => setOwnerOpen(true)}
            >
              <UserRoundCog /> {t('articles.actions.reassignOwner')}
            </button>
          ) : null}
        </RowActionsMenu>
      ) : null}
      <Dialog
        open={Boolean(confirm)}
        dismissible={!busy}
        onClose={closeConfirm}
        title={t(`articles.confirm.${confirm ?? 'archive'}.title`)}
        description={t(`articles.confirm.${confirm ?? 'archive'}.description`, {
          title,
        })}
      >
        {confirm === 'delete' ? (
          <InputText
            value={name}
            disabled={busy}
            onChange={(event) => setName(event.target.value)}
            placeholder={title}
            aria-label={t('articles.confirm.delete.label')}
          />
        ) : null}
        <div className={styles.dialogActions}>
          <Button appearance='outlined' disabled={busy} onClick={closeConfirm}>
            {t('articles.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={busy || (confirm === 'delete' && name !== title)}
            onClick={() => void runConfirm()}
          >
            {t(`articles.actions.${confirm ?? 'archive'}`)}
          </Button>
        </div>
      </Dialog>
      {ownerOpen ? (
        <ArticleOwnerEditor
          articleId={articleId}
          currentOwnerId={currentOwnerId}
          currentOwnerName={currentOwnerName}
          open={ownerOpen}
          onClose={() => setOwnerOpen(false)}
          onUpdated={onOwnerUpdated}
        />
      ) : null}
    </>
  )
}

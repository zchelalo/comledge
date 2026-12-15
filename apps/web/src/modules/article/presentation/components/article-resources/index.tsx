import {
  forwardRef,
  useId,
  useImperativeHandle,
  useMemo,
  useRef,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Dialog } from '@/components/molecules/dialog'
import { Namespace } from '@/i18n/namespace'
import {
  useArticleAttachmentsQuery,
  useArticleExternalLinksQuery,
  useCreateArticleExternalLinkMutation,
  useDeleteArticleExternalLinkMutation,
} from '@/modules/article/application/articles'
import type { ArticleExternalLink } from '@/modules/article/domain/types'
import { AttachmentsPanel } from '@/modules/article/presentation/components/article-resources/attachments-panel'
import { ArticleLinkForm } from '@/modules/article/presentation/components/article-resources/link-form'
import { LinksPanel } from '@/modules/article/presentation/components/article-resources/links-panel'
import { useAttachmentActions } from '@/modules/article/presentation/components/article-resources/use-attachment-actions'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import {
  ARTICLE_ATTACHMENT_MAX_BYTES,
  attachmentMaxLabel,
} from '@/modules/article/presentation/utils/attachments'
import { toast } from '@/shared/utils/toast'
import styles from './article-resources.module.css'

function revealResource(
  panel: HTMLElement | null,
  control: HTMLButtonElement | null,
) {
  const reduceMotion =
    window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
  control?.focus({ preventScroll: true })
  panel?.scrollIntoView({
    behavior: reduceMotion ? 'auto' : 'smooth',
    block: 'start',
  })
}

export type ArticleResourcesHandle = {
  focusAttachments: () => void
  focusLinks: () => void
}

type ArticleResourcesProps = {
  articleId: string
  canEdit: boolean
  maxAttachmentBytes?: number
}

const ArticleResourcesPanel = forwardRef<
  ArticleResourcesHandle,
  ArticleResourcesProps
>(function ArticleResourcesPanel(
  { articleId, canEdit, maxAttachmentBytes = ARTICLE_ATTACHMENT_MAX_BYTES },
  ref,
) {
  const { i18n, t } = useTranslation(Namespace.Article)
  const headingId = useId()
  const fileInputRef = useRef<HTMLInputElement>(null)
  const fileSectionRef = useRef<HTMLElement>(null)
  const linkSectionRef = useRef<HTMLElement>(null)
  const fileAddRef = useRef<HTMLButtonElement>(null)
  const linkAddRef = useRef<HTMLButtonElement>(null)
  const attachments = useArticleAttachmentsQuery(articleId)
  const links = useArticleExternalLinksQuery(articleId)
  const createLink = useCreateArticleExternalLinkMutation(articleId)
  const deleteLink = useDeleteArticleExternalLinkMutation(articleId)
  const [linkToDelete, setLinkToDelete] = useState<ArticleExternalLink | null>(
    null,
  )
  const [linkModalOpen, setLinkModalOpen] = useState(false)

  const files = useMemo(
    () => attachments.data?.pages.flatMap((page) => page.items) ?? [],
    [attachments.data],
  )
  const externalLinks = useMemo(
    () => links.data?.pages.flatMap((page) => page.items) ?? [],
    [links.data],
  )
  const maxLabel = attachmentMaxLabel(maxAttachmentBytes, i18n.language)

  const {
    confirmFileDelete,
    deletingFile,
    download,
    downloadingIds,
    failure,
    failureMessage,
    fileToDelete,
    pending,
    retryUpload,
    selectFile,
    setFileToDelete,
    setPending,
    setUploadError,
    uploading,
    uploadError,
  } = useAttachmentActions({
    articleId,
    maxAttachmentBytes,
    maxLabel,
    t,
  })

  useImperativeHandle(ref, () => ({
    focusAttachments: () =>
      revealResource(fileSectionRef.current, fileAddRef.current),
    focusLinks: () =>
      revealResource(linkSectionRef.current, linkAddRef.current),
  }))

  const confirmLinkDelete = async () => {
    if (!linkToDelete) return
    try {
      await deleteLink.mutateAsync(linkToDelete.id)
      toast.success(t('articles.resources.links.deleted'))
      setLinkToDelete(null)
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    }
  }

  return (
    <section className={styles.root} aria-labelledby={headingId}>
      <header className={styles.header}>
        <div>
          <Title id={headingId} variant='h2' typographySize='extraLarge'>
            {t('articles.resources.title')}
          </Title>
          <Text className={styles.description} typographySize='small'>
            {t('articles.resources.description', { size: maxLabel })}
          </Text>
        </div>
      </header>
      <div className={styles.grid}>
        <AttachmentsPanel
          attachments={attachments}
          canEdit={canEdit}
          downloadingIds={downloadingIds}
          failure={failure}
          failureMessage={failureMessage}
          fileAddRef={fileAddRef}
          fileInputRef={fileInputRef}
          files={files}
          headingId={headingId}
          language={i18n.language}
          onCancelPending={() => {
            setPending(null)
            setUploadError(null)
          }}
          onDeleteFile={setFileToDelete}
          onDownload={(file) => void download(file)}
          onRetry={() => void retryUpload()}
          onSelectFile={selectFile}
          pending={pending}
          sectionRef={fileSectionRef}
          uploading={uploading}
          uploadError={uploadError}
        />
        <LinksPanel
          canEdit={canEdit}
          externalLinks={externalLinks}
          headingId={headingId}
          linkAddRef={linkAddRef}
          links={links}
          onAttach={() => setLinkModalOpen(true)}
          onDeleteLink={setLinkToDelete}
          sectionRef={linkSectionRef}
        />
      </div>
      <ArticleLinkForm
        headingId={headingId}
        onClose={() => setLinkModalOpen(false)}
        onCreate={createLink.mutateAsync}
        open={linkModalOpen}
        pending={createLink.isPending}
      />
      <Dialog
        open={fileToDelete !== null}
        onClose={() => setFileToDelete(null)}
        title={t('articles.resources.confirm.fileTitle')}
        description={t('articles.resources.confirm.fileDescription', {
          name: fileToDelete?.originalName ?? '',
        })}
        dismissible={!deletingFile}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={deletingFile}
            onClick={() => setFileToDelete(null)}
          >
            {t('articles.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={deletingFile}
            onClick={() => void confirmFileDelete()}
          >
            {t('articles.actions.delete')}
          </Button>
        </div>
      </Dialog>
      <Dialog
        open={linkToDelete !== null}
        onClose={() => setLinkToDelete(null)}
        title={t('articles.resources.confirm.linkTitle')}
        description={t('articles.resources.confirm.linkDescription', {
          name: linkToDelete?.label ?? '',
        })}
        dismissible={!deleteLink.isPending}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={deleteLink.isPending}
            onClick={() => setLinkToDelete(null)}
          >
            {t('articles.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={deleteLink.isPending}
            onClick={() => void confirmLinkDelete()}
          >
            {t('articles.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </section>
  )
})

export const ArticleResources = forwardRef<
  ArticleResourcesHandle,
  ArticleResourcesProps
>(function ArticleResources(props, ref) {
  return <ArticleResourcesPanel key={props.articleId} ref={ref} {...props} />
})

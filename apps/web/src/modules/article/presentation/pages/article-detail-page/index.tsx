import { useNavigate, useParams } from '@tanstack/react-router'
import { Save } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Breadcrumbs } from '@/components/molecules/breadcrumbs'
import {
  RichTextEditor,
  type RichTextEditorHandle,
} from '@/components/organisms/rich-text-editor'
import { useShellOverlay } from '@/components/templates/dashboard-layout/overlay-context'
import { useMediaQuery } from '@/hooks/use-media-query'
import { Namespace } from '@/i18n/namespace'
import {
  useArchiveArticleMutation,
  useArticleQuery,
  useDeleteArticleMutation,
  usePublishArticleMutation,
  useUpdateArticleMutation,
} from '@/modules/article/application/articles'
import { ArticleIdentityEditor } from '@/modules/article/presentation/components/article-identity-editor'
import {
  ArticleResources,
  type ArticleResourcesHandle,
} from '@/modules/article/presentation/components/article-resources'
import { CatalogACLEditor } from '@/modules/article/presentation/components/catalog-acl-editor'
import { emptyCatalogACLDraft } from '@/modules/article/presentation/components/catalog-acl-editor/types'
import {
  MarkdownImportDialog,
  type MarkdownImportOutcome,
} from '@/modules/article/presentation/components/markdown-import-dialog'
import { SectionsButton } from '@/modules/article/presentation/components/sections-button'
import { ArticleDetailHeader } from '@/modules/article/presentation/pages/article-detail-page/article-detail-header'
import { useArticleContentMutations } from '@/modules/article/presentation/pages/article-detail-page/use-article-content-mutations'
import { useArticleDetailActions } from '@/modules/article/presentation/pages/article-detail-page/use-article-detail-actions'
import { useArticleDraft } from '@/modules/article/presentation/pages/article-detail-page/use-article-draft'
import { useArticleInlineImages } from '@/modules/article/presentation/pages/article-detail-page/use-article-inline-images'
import { useMobileSaveDock } from '@/modules/article/presentation/pages/article-detail-page/use-mobile-save-dock'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'
import type { PreparedMarkdownImport } from '@/modules/article/presentation/utils/markdown-import'
import { PermissionKey } from '@/shared/permissions'
import styles from './article-detail-page.module.css'

export function ArticleDetailPage() {
  const { t } = useTranslation(Namespace.Article)
  const isMobile = useMediaQuery('(max-width: 768px)')
  const { active: activeDrawer } = useShellOverlay()
  const navigate = useNavigate()
  const { articleSlug = '' } = useParams({ strict: false }) as {
    articleSlug?: string
  }
  const query = useArticleQuery(articleSlug)
  const id = query.data?.article.id ?? ''
  const update = useUpdateArticleMutation(id)
  const publish = usePublishArticleMutation(id)
  const archive = useArchiveArticleMutation(id)
  const remove = useDeleteArticleMutation(id)
  const [aclDraft, setAclDraft] = useState(emptyCatalogACLDraft)
  const [busy, setBusy] = useState(false)
  const [markdown, setMarkdown] = useState('')
  const [importOpen, setImportOpen] = useState(false)
  const [renameOpen, setRenameOpen] = useState(false)
  const busyRef = useRef(false)
  const editableRef = useRef(false)
  const importKeyRef = useRef('')
  const operationBusy = busy || archive.isPending || remove.isPending
  busyRef.current = operationBusy
  const currentArticleId = query.data?.article.id ?? ''
  useEffect(() => {
    // Leaving or switching articles must not keep an import targeting the old one.
    void currentArticleId
    setImportOpen(false)
  }, [currentArticleId])
  const canonicalSlug = query.data?.article.slug
  useEffect(() => {
    if (!articleSlug || !canonicalSlug || canonicalSlug === articleSlug) return
    void navigate({
      to: '/articles/$articleSlug',
      params: { articleSlug: canonicalSlug },
      replace: true,
    })
  }, [articleSlug, canonicalSlug, navigate])
  const editorRef = useRef<RichTextEditorHandle>(null)
  const articleRef = useRef<HTMLElement>(null)
  const resourcesRef = useRef<ArticleResourcesHandle>(null)
  const saveDockRef = useRef<HTMLDivElement>(null)
  const images = useArticleInlineImages({ articleId: id })
  const draft = useArticleDraft({
    applyKnownImages: images.applyKnownImages,
    data: query.data,
    readEditorDocument: () => editorRef.current?.getDocument() ?? null,
  })
  const canEdit =
    query.data?.capabilities.includes(PermissionKey.ArticleEdit) ?? false
  const { publishCurrent, saveCurrent } = useArticleContentMutations({
    detail: query.data,
    draft,
    editable: canEdit,
    images,
    publish,
    query,
    update,
  })
  const { handleIdentitySaved, mutate, submit } = useArticleDetailActions({
    articleSlug,
    busy: operationBusy,
    draft,
    query,
    setBusy,
    setRenameOpen,
  })
  useMobileSaveDock({
    activeDrawer,
    articleRef,
    canEdit,
    isMobile,
    saveDockRef,
  })

  if (query.isLoading)
    return (
      <main className={styles.root}>
        <Text>{t('articles.feedback.loading')}</Text>
      </main>
    )
  if (query.isError || !query.data)
    return (
      <main className={styles.root}>
        <Text role='alert'>{t('articles.feedback.notFound')}</Text>
      </main>
    )
  const detail = query.data
  const editable = canEdit
  editableRef.current = editable
  // Identifies the exact article (id and slug) an import belongs to.
  const importKey = `${detail.article.id}:${articleSlug}`
  importKeyRef.current = importKey
  // Imported Markdown is appended to the local draft only; it is persisted by
  // the normal save flow, never by importing. A late file read is discarded when
  // the article changed, the user lost edit rights, or a save is in progress.
  const applyImport = (
    value: PreparedMarkdownImport,
    startedFor: string,
  ): MarkdownImportOutcome => {
    if (startedFor !== importKeyRef.current) return 'cancelled'
    if (!editableRef.current || busyRef.current) return 'cancelled'
    const applied = editorRef.current?.appendDocument(value.document)
    if (!applied) return 'failed'
    draft.applyDocument(applied)
    return 'applied'
  }
  const crumbs = [
    {
      label: t('articles.list.title'),
      to: '/articles',
      search: emptyArticleSearch(),
    },
    ...detail.sectionPath.map((section) => ({
      label: section.name,
      to: '/articles',
      search: { ...emptyArticleSearch(), sectionId: section.id },
    })),
    { label: detail.version.title },
  ]
  const saveButton = editable ? (
    <Button
      disabled={operationBusy}
      onClick={() => void submit(saveCurrent, t('articles.feedback.updated'))}
    >
      <Save />
      {t('articles.actions.save')}
    </Button>
  ) : null
  return (
    <main className={styles.root}>
      <div className={styles.context}>
        <Breadcrumbs label={t('articles.breadcrumbs')} items={crumbs} />
        <SectionsButton />
      </div>
      <ArticleDetailHeader
        detail={detail}
        dirty={draft.dirty}
        markdown={markdown}
        onArchive={() =>
          mutate(
            () => archive.mutateAsync(),
            t('articles.feedback.archived'),
            true,
          )
        }
        onAttachFile={
          editable ? () => resourcesRef.current?.focusAttachments() : undefined
        }
        onAttachLink={
          editable ? () => resourcesRef.current?.focusLinks() : undefined
        }
        onDelete={() =>
          mutate(
            () => remove.mutateAsync(),
            t('articles.feedback.deleted'),
            true,
          )
        }
        onImport={
          editable && !operationBusy ? () => setImportOpen(true) : undefined
        }
        onOwnerUpdated={() => query.refetch()}
        onPublish={() =>
          submit(publishCurrent, t('articles.feedback.published'))
        }
        onRename={editable ? () => setRenameOpen(true) : undefined}
        pending={operationBusy}
        title={draft.title}
      />
      <article ref={articleRef} className={styles.article}>
        {editable ? (
          <InputText
            className={styles.titleInput}
            value={draft.title}
            disabled={operationBusy}
            onChange={(event) => draft.applyTitle(event.target.value)}
            aria-label={t('articles.form.title')}
          />
        ) : null}
        <RichTextEditor
          ref={editorRef}
          label={t('articles.form.content')}
          editable={editable && !operationBusy}
          imageAdapter={images.imageAdapter}
          onImageFile={
            operationBusy
              ? undefined
              : async (file, meta) => {
                  draft.markDirty()
                  return images.captureImage(file, meta)
                }
          }
          variant={editable ? 'editor' : 'reader'}
          content={draft.content.json}
          footer={isMobile ? undefined : (saveButton ?? undefined)}
          onMarkdownChange={setMarkdown}
          onChange={(value) => draft.applyDocument(value)}
        />
      </article>
      <ArticleResources
        ref={resourcesRef}
        articleId={detail.article.id}
        canEdit={editable}
        maxAttachmentBytes={detail.attachmentMaxBytes}
      />
      <ArticleIdentityEditor
        articleId={detail.article.id}
        baseMetadataRevision={detail.article.metadataRevision ?? 0}
        baseRevision={detail.version.revision}
        baseVersionId={detail.version.id}
        contentDirty={draft.dirty}
        currentSlug={detail.article.slug}
        currentTitle={detail.version.title}
        open={renameOpen}
        onClose={() => setRenameOpen(false)}
        onSaved={handleIdentitySaved}
      />
      {detail.capabilities.includes(PermissionKey.ArticleManagePermissions) ? (
        <section className={styles.acl}>
          <CatalogACLEditor
            catalogId={detail.article.id}
            draft={aclDraft}
            kind='articles'
            onDraftChange={setAclDraft}
            scope='article'
          />
        </section>
      ) : null}
      <MarkdownImportDialog
        open={importOpen}
        resetKey={importKey}
        onClose={() => setImportOpen(false)}
        onImport={applyImport}
        parseMarkdown={(markdown) =>
          editorRef.current?.parseMarkdown(markdown) ?? { status: 'failed' }
        }
      />
      {isMobile && saveButton && !activeDrawer
        ? createPortal(
            <div ref={saveDockRef} className={styles.saveDock}>
              {saveButton}
            </div>,
            document.body,
          )
        : null}
    </main>
  )
}

import { useNavigate, useParams } from '@tanstack/react-router'
import type { JSONContent } from '@tiptap/react'
import { Save } from 'lucide-react'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Breadcrumbs } from '@/components/molecules/breadcrumbs'
import { PageHeader } from '@/components/molecules/page-header'
import {
  RichTextEditor,
  type RichTextEditorHandle,
} from '@/components/organisms/rich-text-editor'
import { useShellOverlay } from '@/components/templates/dashboard-layout/shell-overlay'
import { useMediaQuery } from '@/hooks/use-media-query'
import { Namespace } from '@/i18n/namespace'
import { articleApi } from '@/modules/article/adapters/http'
import {
  resolveArticleImageUrl,
  uploadArticleImage,
  useArchiveArticleMutation,
  useArticleQuery,
  useDeleteArticleMutation,
  usePublishArticleMutation,
  useUpdateArticleMutation,
} from '@/modules/article/application/articles'
import type { ArticleMutationResult } from '@/modules/article/domain/types'
import { ArticleActions } from '@/modules/article/presentation/components/article-actions'
import {
  collectArticleFileIds,
  collectArticleTempIds,
  replaceArticleTempImages,
  replaceKnownArticleTempImages,
} from '@/modules/article/presentation/components/article-form'
import { ArticleIdentityEditor } from '@/modules/article/presentation/components/article-identity-editor'
import {
  ArticleResources,
  type ArticleResourcesHandle,
} from '@/modules/article/presentation/components/article-resources'
import {
  CatalogACLEditor,
  emptyCatalogACLDraft,
} from '@/modules/article/presentation/components/catalog-acl-editor'
import {
  MarkdownImportDialog,
  type MarkdownImportOutcome,
} from '@/modules/article/presentation/components/markdown-import-dialog'
import { SectionsButton } from '@/modules/article/presentation/components/sections-button'
import { computeDockClamp } from '@/modules/article/presentation/pages/article-detail-page/dock-offset'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'
import type { PreparedMarkdownImport } from '@/modules/article/presentation/utils/markdown-import'
import {
  isDraftConfirmed,
  isDraftReadBack,
  isPublishConfirmed,
  isPublishReadBack,
  jsonEquals,
} from '@/modules/article/presentation/utils/publish-verification'
import { ApiError } from '@/shared/http/api-error'
import { toast } from '@/shared/utils/toast'
import styles from './article-detail-page.module.css'

function versionSignature(version: {
  id: string
  revision: number
  title: string
  content_text: string
  content_json: unknown
}) {
  return `${version.id}:${version.revision}:${version.title}:${version.content_text}:${JSON.stringify(version.content_json)}`
}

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
  const [title, setTitle] = useState('')
  const [content, setContent] = useState<{ json: JSONContent; text: string }>({
    json: { type: 'doc', content: [] },
    text: '',
  })
  const [aclDraft, setAclDraft] = useState(emptyCatalogACLDraft)
  const [dirty, setDirty] = useState(false)
  const [busy, setBusy] = useState(false)
  const [markdown, setMarkdown] = useState('')
  const [importOpen, setImportOpen] = useState(false)
  const [renameOpen, setRenameOpen] = useState(false)
  const busyRef = useRef(false)
  const editableRef = useRef(false)
  const importKeyRef = useRef('')
  busyRef.current = busy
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
  const appliedVersion = useRef('')
  const base = useRef<{ revision: number; versionId: string } | null>(null)
  const revision = useRef(0)
  useEffect(() => {
    if (!query.data || dirty) return
    const version = query.data.version
    const signature = versionSignature(version)
    if (appliedVersion.current === signature) return
    appliedVersion.current = signature
    base.current = { revision: version.revision, versionId: version.id }
    setTitle(version.title)
    setContent({
      json: version.content_json as JSONContent,
      text: version.content_text,
    })
  }, [dirty, query.data])
  const pendingImagesRef = useRef(
    new Map<string, { file: File; url: string }>(),
  )
  const uploadedRef = useRef<Record<string, string>>({})
  const editorRef = useRef<RichTextEditorHandle>(null)
  const articleRef = useRef<HTMLElement>(null)
  const resourcesRef = useRef<ArticleResourcesHandle>(null)
  const saveDockRef = useRef<HTMLDivElement>(null)
  const appliedDockOffsetRef = useRef(0)
  const clampedClass = styles.saveDockClamped
  const [previews, setPreviews] = useState<Record<string, string>>({})
  const [filePreviews, setFilePreviews] = useState<Record<string, string>>({})
  const filePreviewsRef = useRef<Record<string, string>>({})
  useEffect(() => {
    filePreviewsRef.current = filePreviews
  }, [filePreviews])
  const handleFilePreviewLoaded = useCallback((fileId: string) => {
    const url = filePreviewsRef.current[fileId]
    if (!url) return
    delete filePreviewsRef.current[fileId]
    URL.revokeObjectURL(url)
    setFilePreviews((current) => {
      if (!(fileId in current)) return current
      const next = { ...current }
      delete next[fileId]
      return next
    })
  }, [])
  const resolveImage = useCallback(
    (fileId: string) => resolveArticleImageUrl(id, fileId),
    [id],
  )
  const imageAdapter = useMemo(
    () =>
      id
        ? {
            previews,
            resolve: resolveImage,
            filePreviews,
            onFilePreviewLoaded: handleFilePreviewLoaded,
          }
        : undefined,
    [filePreviews, handleFilePreviewLoaded, id, previews, resolveImage],
  )
  const onImageFile = useCallback(
    async (file: File, meta: { alt: string; decorative: boolean }) => {
      const tempId = crypto.randomUUID()
      const url = URL.createObjectURL(file)
      pendingImagesRef.current.set(tempId, { file, url })
      setPreviews((current) => ({ ...current, [tempId]: url }))
      revision.current += 1
      setDirty(true)
      return {
        alt: meta.alt,
        decorative: meta.decorative,
        previewUrl: url,
        tempId,
      }
    },
    [],
  )

  useEffect(
    () => () => {
      for (const value of pendingImagesRef.current.values()) {
        URL.revokeObjectURL(value.url)
      }
      pendingImagesRef.current.clear()
      for (const url of Object.values(filePreviewsRef.current)) {
        URL.revokeObjectURL(url)
      }
    },
    [],
  )
  const resolveContent = useCallback(
    async (source: { json: JSONContent; text: string }) => {
      const present = collectArticleTempIds(source.json)
      if (present.size === 0) return source
      const images = Array.from(
        pendingImagesRef.current,
        ([tempId, value]) => ({ file: value.file, tempId }),
      ).filter((image) => present.has(image.tempId))
      for (const image of images) {
        if (uploadedRef.current[image.tempId]) continue
        const uploaded = await uploadArticleImage(id, image.file)
        uploadedRef.current[image.tempId] = uploaded.fileId
      }
      const json = replaceArticleTempImages(source.json, uploadedRef.current)
      if (!json) {
        throw new ApiError({
          code: 'unresolved_images',
          message: 'an image could not be attached',
          status: 409,
        })
      }
      return { json, text: source.text }
    },
    [id],
  )
  // Cleanup may remove a confirmed inline image while the editor is open. When
  // the write reports an unavailable file, re-upload it only if its local file
  // is still present and the endpoint confirms it is gone.
  const recoverExpiredInlineImages = useCallback(
    async (source: { json: JSONContent; text: string }) => {
      const present = collectArticleTempIds(source.json)
      let recovered = false
      for (const tempId of present) {
        const fileId = uploadedRef.current[tempId]
        if (!fileId) continue
        let missing = false
        try {
          await articleApi.getArticleFile(id, fileId)
        } catch (error) {
          if (
            error instanceof ApiError &&
            error.code === 'article_file_not_found'
          ) {
            missing = true
          } else {
            return false
          }
        }
        if (!missing) continue
        const local = pendingImagesRef.current.get(tempId)
        if (!local) return false
        const uploaded = await uploadArticleImage(id, local.file)
        uploadedRef.current[tempId] = uploaded.fileId
        recovered = true
      }
      return recovered
    },
    [id],
  )
  // Keeps the local preview alive under the confirmed file id until the
  // authenticated URL loads. Only files still present in the visible document
  // keep a preview; an image removed while saving is revoked right away.
  const releaseImages = useCallback(
    (savedJson: JSONContent, visibleJson: JSONContent) => {
      const saved = collectArticleTempIds(savedJson)
      const visibleFileIds = collectArticleFileIds(visibleJson)
      const moved: Record<string, string> = {}
      for (const tempId of saved) {
        const fileId = uploadedRef.current[tempId]
        const value = pendingImagesRef.current.get(tempId)
        if (value) pendingImagesRef.current.delete(tempId)
        // Keep the temporary-id -> confirmed-file mapping so an editor update
        // that still carries the temporary node (or a later publish) can resolve
        // it to the same confirmed file instead of failing.
        if (!value) continue
        if (fileId && visibleFileIds.has(fileId)) {
          moved[fileId] = value.url
        } else {
          URL.revokeObjectURL(value.url)
        }
      }
      if (Object.keys(moved).length > 0) {
        setFilePreviews((current) => ({ ...current, ...moved }))
      }
      setPreviews((current) => {
        const next = { ...current }
        for (const tempId of saved) delete next[tempId]
        return next
      })
    },
    [],
  )
  // Applies the saved result and returns the document that is actually visible,
  // so callers release previews against what remains on screen.
  const applySavedVersion = useCallback(
    (
      version: {
        id: string
        revision: number
        title: string
        content_text: string
        content_json: unknown
      },
      atRevision: number,
    ): { json: JSONContent; text: string } | null => {
      const verified = {
        json: version.content_json as JSONContent,
        text: version.content_text,
      }
      if (revision.current === atRevision) {
        appliedVersion.current = versionSignature(version)
        setContent(verified)
        setDirty(false)
        return verified
      }
      const current = editorRef.current?.getDocument()
      if (!current) return null
      const merged = {
        json: replaceKnownArticleTempImages(current.json, uploadedRef.current),
        text: current.text,
      }
      setContent(merged)
      return merged
    },
    [],
  )
  const canEdit = query.data?.capabilities.includes('article.edit') ?? false
  // Keep the mobile save dock inside the editor: it stops at the article end
  // instead of floating over the permissions section below.
  useEffect(() => {
    if (!isMobile || !canEdit || activeDrawer) return
    const article = articleRef.current
    const dock = saveDockRef.current
    if (!article || !dock) return
    // The element may have just mounted; make sure no stale clamp remains.
    appliedDockOffsetRef.current = 0
    dock.classList.remove(clampedClass)
    dock.style.removeProperty('--dock-offset')
    let frame = 0
    const update = () => {
      cancelAnimationFrame(frame)
      frame = requestAnimationFrame(() => {
        const dockElement = saveDockRef.current
        const articleElement = articleRef.current
        if (!dockElement || !articleElement) return
        const { clamped, offset } = computeDockClamp({
          appliedOffset: appliedDockOffsetRef.current,
          dockBottom: dockElement.getBoundingClientRect().bottom,
          editorBottom: articleElement.getBoundingClientRect().bottom,
        })
        if (!clamped) {
          if (
            appliedDockOffsetRef.current === 0 &&
            !dockElement.classList.contains(clampedClass)
          ) {
            return
          }
          appliedDockOffsetRef.current = 0
          dockElement.classList.remove(clampedClass)
          dockElement.style.removeProperty('--dock-offset')
          return
        }
        if (Math.abs(offset - appliedDockOffsetRef.current) <= 1) return
        appliedDockOffsetRef.current = offset
        dockElement.classList.add(clampedClass)
        dockElement.style.setProperty('--dock-offset', `${offset}px`)
      })
    }
    update()
    window.addEventListener('scroll', update, { passive: true })
    window.addEventListener('resize', update)
    window.visualViewport?.addEventListener('resize', update)
    window.visualViewport?.addEventListener('scroll', update)
    const observer =
      typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(update)
    observer?.observe(article)
    // Later sections can grow after their queries settle and change where the
    // editor ends, so recompute when the document height changes too.
    if (document.body) observer?.observe(document.body)
    return () => {
      cancelAnimationFrame(frame)
      window.removeEventListener('scroll', update)
      window.removeEventListener('resize', update)
      window.visualViewport?.removeEventListener('resize', update)
      window.visualViewport?.removeEventListener('scroll', update)
      observer?.disconnect()
    }
  }, [activeDrawer, canEdit, isMobile])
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
  const editable = detail.capabilities.includes('article.edit')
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
    revision.current += 1
    setContent({
      json: replaceKnownArticleTempImages(applied.json, uploadedRef.current),
      text: applied.text,
    })
    setDirty(true)
    return 'applied'
  }
  const leave = () =>
    void navigate({ to: '/articles', search: emptyArticleSearch() })
  const mutate = async (
    operation: () => Promise<unknown>,
    message: string,
    shouldLeave = false,
  ) => {
    try {
      await operation()
      toast.success(message)
      if (shouldLeave) leave()
      else await query.refetch()
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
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
    setTitle(result.version.title)
    setDirty(false)
    base.current = {
      revision: result.version.revision,
      versionId: result.version.id,
    }
    await query.refetch().catch(() => undefined)
    if (result.article.slug !== articleSlug) {
      await navigate({
        to: '/articles/$articleSlug',
        params: { articleSlug: result.article.slug },
        replace: true,
      })
    }
  }
  const saveCurrent = async () => {
    const atRevision = revision.current
    const source = { json: content.json, text: content.text }
    const baseAtStart = base.current ?? {
      revision: detail.version.revision,
      versionId: detail.version.id,
    }
    let resolved = await resolveContent(source)
    let snapshot = {
      title,
      content_json: resolved.json,
      content_text: resolved.text,
    }
    if (
      !dirty &&
      snapshot.title === detail.version.title &&
      jsonEquals(snapshot.content_json, detail.version.content_json) &&
      snapshot.content_text === detail.version.content_text
    )
      return
    let result: ArticleMutationResult
    try {
      result = await update.mutateAsync({
        base: baseAtStart,
        input: snapshot,
      })
    } catch (error) {
      if (
        !(error instanceof ApiError) ||
        error.code !== 'article_file_not_ready'
      ) {
        throw error
      }
      if (!(await recoverExpiredInlineImages(source))) throw error
      resolved = await resolveContent(source)
      snapshot = {
        title,
        content_json: resolved.json,
        content_text: resolved.text,
      }
      result = await update.mutateAsync({
        base: baseAtStart,
        input: snapshot,
      })
    }
    if (!isDraftConfirmed(result, snapshot)) {
      throw new ApiError({
        code: 'draft_not_confirmed',
        message: 'the saved draft does not match the submitted content',
        status: 409,
      })
    }
    base.current = {
      revision: result.version.revision,
      versionId: result.version.id,
    }
    const { data } = await query.refetch()
    if (!data || !isDraftReadBack(data, snapshot)) {
      throw new ApiError({
        code: 'draft_not_confirmed',
        message: 'the saved draft was not returned by the following read',
        status: 409,
      })
    }
    const visible = applySavedVersion(data.version, atRevision)
    if (visible) releaseImages(source.json, visible.json)
  }
  const publishCurrent = async () => {
    const atRevision = revision.current
    const source = { json: content.json, text: content.text }
    const baseAtStart = base.current ?? {
      revision: detail.version.revision,
      versionId: detail.version.id,
    }
    let resolved = await resolveContent(source)
    const changed =
      dirty ||
      title !== detail.version.title ||
      resolved.text !== detail.version.content_text ||
      !jsonEquals(resolved.json, detail.version.content_json)
    let snapshot =
      editable && changed
        ? { title, content_json: resolved.json, content_text: resolved.text }
        : undefined
    let result: ArticleMutationResult
    try {
      result = await publish.mutateAsync(
        snapshot ? { base: baseAtStart, input: snapshot } : undefined,
      )
    } catch (error) {
      if (
        !snapshot ||
        !(error instanceof ApiError) ||
        error.code !== 'article_file_not_ready'
      ) {
        throw error
      }
      if (!(await recoverExpiredInlineImages(source))) throw error
      resolved = await resolveContent(source)
      snapshot = {
        title,
        content_json: resolved.json,
        content_text: resolved.text,
      }
      result = await publish.mutateAsync({ base: baseAtStart, input: snapshot })
    }
    if (!isPublishConfirmed(result, snapshot)) {
      throw new ApiError({
        code: 'publish_not_confirmed',
        message: 'the published version does not match the submitted content',
        status: 409,
      })
    }
    base.current = {
      revision: result.version.revision,
      versionId: result.version.id,
    }
    const { data } = await query.refetch()
    if (!data || !isPublishReadBack(data, snapshot)) {
      throw new ApiError({
        code: 'publish_not_confirmed',
        message: 'the published version was not returned by the following read',
        status: 409,
      })
    }
    if (snapshot) {
      const visible = applySavedVersion(data.version, atRevision)
      if (visible) releaseImages(source.json, visible.json)
    }
  }
  const crumbs = [
    {
      label: t('articles.list.title'),
      to: '/articles',
      search: emptyArticleSearch(),
    },
    ...detail.section_path.map((section) => ({
      label: section.name,
      to: '/articles',
      search: { ...emptyArticleSearch(), sectionId: section.id },
    })),
    { label: detail.version.title },
  ]
  const saveButton = editable ? (
    <Button
      disabled={busy}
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
      <PageHeader
        title={title || detail.version.title}
        description={t('articles.detail.description', {
          type: detail.article_type.name,
          level: detail.article_level.name || '—',
          status: t(`articles.status.${detail.version.status}`),
        })}
        actions={
          <div className={styles.headerActions}>
            <ArticleActions
              articleId={detail.article.id}
              capabilities={detail.capabilities}
              currentOwnerId={detail.owner.user_id}
              currentOwnerName={detail.owner.display_name}
              hasDraft={Boolean(detail.article.draft_version_id) || dirty}
              markdown={markdown}
              slug={detail.article.slug}
              title={title || detail.version.title}
              onAttachFile={
                editable
                  ? () => resourcesRef.current?.focusAttachments()
                  : undefined
              }
              onAttachLink={
                editable ? () => resourcesRef.current?.focusLinks() : undefined
              }
              onPublish={() =>
                submit(publishCurrent, t('articles.feedback.published'))
              }
              onArchive={() =>
                mutate(
                  () => archive.mutateAsync(),
                  t('articles.feedback.archived'),
                  true,
                )
              }
              onDelete={() =>
                mutate(
                  () => remove.mutateAsync(),
                  t('articles.feedback.deleted'),
                  true,
                )
              }
              onImport={
                editable && !busy ? () => setImportOpen(true) : undefined
              }
              onOwnerUpdated={() => query.refetch()}
              onRename={editable ? () => setRenameOpen(true) : undefined}
              renameDisabledReason={
                dirty ? t('articles.rename.saveContentFirst') : undefined
              }
            />
          </div>
        }
      />
      <article ref={articleRef} className={styles.article}>
        {editable ? (
          <InputText
            className={styles.titleInput}
            value={title}
            disabled={busy}
            onChange={(event) => {
              revision.current += 1
              setTitle(event.target.value)
              setDirty(true)
            }}
            aria-label={t('articles.form.title')}
          />
        ) : null}
        <RichTextEditor
          ref={editorRef}
          label={t('articles.form.content')}
          editable={editable && !busy}
          imageAdapter={imageAdapter}
          onImageFile={busy ? undefined : onImageFile}
          variant={editable ? 'editor' : 'reader'}
          content={content.json}
          footer={isMobile ? undefined : (saveButton ?? undefined)}
          onMarkdownChange={setMarkdown}
          onChange={(value) => {
            revision.current += 1
            // Confirmed images keep their file id even when an editor update
            // still carries the temporary node, so saving and publishing always
            // reference the same confirmed file.
            setContent({
              json: replaceKnownArticleTempImages(
                value.json,
                uploadedRef.current,
              ),
              text: value.text,
            })
            setDirty(true)
          }}
        />
      </article>
      <ArticleResources
        ref={resourcesRef}
        articleId={detail.article.id}
        canEdit={editable}
        maxAttachmentBytes={detail.attachment_max_bytes}
      />
      <ArticleIdentityEditor
        articleId={detail.article.id}
        baseMetadataRevision={detail.article.metadata_revision ?? 0}
        baseRevision={detail.version.revision}
        baseVersionId={detail.version.id}
        contentDirty={dirty}
        currentSlug={detail.article.slug}
        currentTitle={detail.version.title}
        open={renameOpen}
        onClose={() => setRenameOpen(false)}
        onSaved={handleIdentitySaved}
      />
      {detail.capabilities.includes('article.manage_permissions') ? (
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

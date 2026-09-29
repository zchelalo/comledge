import { useNavigate, useParams } from '@tanstack/react-router'
import type { JSONContent } from '@tiptap/react'
import { Save } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Breadcrumbs } from '@/components/molecules/breadcrumbs'
import { PageHeader } from '@/components/molecules/page-header'
import { RichTextEditor } from '@/components/organisms/rich-text-editor'
import { Namespace } from '@/i18n/namespace'
import {
  useArchiveArticleMutation,
  useArticleQuery,
  useDeleteArticleMutation,
  usePublishArticleMutation,
  useUpdateArticleMutation,
} from '@/modules/article/application/articles'
import { ArticleActions } from '@/modules/article/presentation/components/article-actions'
import {
  CatalogACLEditor,
  emptyCatalogACLDraft,
} from '@/modules/article/presentation/components/catalog-acl-editor'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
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

export function ArticleDetailPage() {
  const { t } = useTranslation(Namespace.Article)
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
  const appliedVersion = useRef('')
  const base = useRef<{ revision: number; versionId: string } | null>(null)
  const revision = useRef(0)
  useEffect(() => {
    if (!query.data || dirty) return
    const version = query.data.version
    const signature = `${version.id}:${version.revision}:${version.title}:${version.content_text}:${JSON.stringify(version.content_json)}`
    if (appliedVersion.current === signature) return
    appliedVersion.current = signature
    base.current = { revision: version.revision, versionId: version.id }
    setTitle(version.title)
    setContent({
      json: version.content_json as JSONContent,
      text: version.content_text,
    })
  }, [dirty, query.data])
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
  const emptySearch = {
    articleLevelId: undefined,
    articleTypeId: undefined,
    collection: undefined,
    cursor: undefined,
    inContent: false,
    limit: 10,
    q: undefined,
    sectionId: undefined,
  }
  const leave = () => void navigate({ to: '/articles', search: emptySearch })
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
  const saveCurrent = async () => {
    const snapshot = {
      title,
      content_json: content.json,
      content_text: content.text,
    }
    if (
      !dirty &&
      snapshot.title === detail.version.title &&
      jsonEquals(snapshot.content_json, detail.version.content_json) &&
      snapshot.content_text === detail.version.content_text
    )
      return
    const atRevision = revision.current
    const result = await update.mutateAsync({
      base: base.current ?? {
        revision: detail.version.revision,
        versionId: detail.version.id,
      },
      input: snapshot,
    })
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
    if (revision.current === atRevision) setDirty(false)
  }
  const publishCurrent = async () => {
    const atRevision = revision.current
    const changed =
      dirty ||
      title !== detail.version.title ||
      content.text !== detail.version.content_text ||
      !jsonEquals(content.json, detail.version.content_json)
    const snapshot =
      editable && changed
        ? { title, content_json: content.json, content_text: content.text }
        : undefined
    const result = await publish.mutateAsync(
      snapshot
        ? {
            base: base.current ?? {
              revision: detail.version.revision,
              versionId: detail.version.id,
            },
            input: snapshot,
          }
        : undefined,
    )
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
    if (revision.current === atRevision) setDirty(false)
  }
  const crumbs = [
    { label: t('articles.list.title'), to: '/articles', search: emptySearch },
    ...detail.section_path.map((section) => ({
      label: section.name,
      to: '/articles',
      search: { ...emptySearch, sectionId: section.id },
    })),
    { label: detail.version.title },
  ]
  return (
    <main className={styles.root}>
      <Breadcrumbs label={t('articles.breadcrumbs')} items={crumbs} />
      <PageHeader
        title={detail.version.title}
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
              hasDraft={Boolean(detail.article.draft_version_id) || dirty}
              markdown={markdown}
              slug={detail.article.slug}
              title={title || detail.version.title}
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
              onOwnerUpdated={() => query.refetch()}
            />
          </div>
        }
      />
      <article className={styles.article}>
        {editable ? (
          <InputText
            className={styles.titleInput}
            value={title}
            onChange={(event) => {
              revision.current += 1
              setTitle(event.target.value)
              setDirty(true)
            }}
            aria-label={t('articles.form.title')}
          />
        ) : null}
        <RichTextEditor
          label={t('articles.form.content')}
          editable={editable}
          variant={editable ? 'editor' : 'reader'}
          content={content.json}
          footer={
            editable ? (
              <Button
                disabled={busy}
                onClick={() =>
                  void submit(saveCurrent, t('articles.feedback.updated'))
                }
              >
                <Save />
                {t('articles.actions.save')}
              </Button>
            ) : undefined
          }
          onMarkdownChange={setMarkdown}
          onChange={(value) => {
            revision.current += 1
            setContent(value)
            setDirty(true)
          }}
        />
      </article>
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
    </main>
  )
}

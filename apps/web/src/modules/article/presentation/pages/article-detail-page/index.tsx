import { useNavigate, useParams } from '@tanstack/react-router'
import type { JSONContent } from '@tiptap/react'
import { Save } from 'lucide-react'
import { useEffect, useState } from 'react'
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
  const [markdown, setMarkdown] = useState('')
  useEffect(() => {
    if (!query.data || dirty) return
    setTitle(query.data.version.title)
    setContent({
      json: query.data.version.content_json as JSONContent,
      text: query.data.version.content_text,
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
    limit: 20,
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
  const saveCurrent = async () => {
    const serverJSON = JSON.stringify(detail.version.content_json)
    const localJSON = JSON.stringify(content.json)
    if (
      title === detail.version.title &&
      localJSON === serverJSON &&
      content.text === detail.version.content_text
    )
      return
    await update.mutateAsync({
      title,
      content_json: content.json,
      content_text: content.text,
    })
    setDirty(false)
  }
  const publishCurrent = async () => {
    await saveCurrent()
    await publish.mutateAsync()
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
                mutate(publishCurrent, t('articles.feedback.published'))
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
              setTitle(event.target.value)
              setDirty(true)
            }}
            aria-label={t('articles.form.title')}
          />
        ) : null}
        <RichTextEditor
          label={t('articles.form.content')}
          editable={editable}
          content={content.json}
          footer={
            editable ? (
              <Button
                disabled={update.isPending}
                onClick={() =>
                  void mutate(saveCurrent, t('articles.feedback.updated'))
                }
              >
                <Save />
                {t('articles.actions.save')}
              </Button>
            ) : undefined
          }
          onMarkdownChange={setMarkdown}
          onChange={(value) => {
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

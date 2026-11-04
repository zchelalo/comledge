import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import { Dialog } from '@/components/molecules/dialog'
import { Namespace } from '@/i18n/namespace'
import { useRenameArticleMutation } from '@/modules/article/application/articles'
import type { ArticleMutationResult } from '@/modules/article/domain/types'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-identity-editor.module.css'

const uuidPattern =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export function ArticleIdentityEditor({
  articleId,
  baseMetadataRevision,
  baseRevision,
  baseVersionId,
  contentDirty,
  currentSlug,
  currentTitle,
  onClose,
  onSaved,
  open,
}: {
  articleId: string
  baseMetadataRevision: number
  baseRevision: number
  baseVersionId: string
  contentDirty: boolean
  currentSlug: string
  currentTitle: string
  onClose: () => void
  onSaved: (result: ArticleMutationResult) => Promise<void> | void
  open: boolean
}) {
  const { t } = useTranslation(Namespace.Article)
  const mutation = useRenameArticleMutation(articleId)
  const [title, setTitle] = useState(currentTitle)
  const [slug, setSlug] = useState(currentSlug)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!open) return
    setTitle(currentTitle)
    setSlug(currentSlug)
    setError(null)
  }, [currentSlug, currentTitle, open])

  const save = async () => {
    const nextTitle = title.trim()
    const nextSlug = slug.trim()
    if (!nextTitle || nextTitle.length > 200) {
      setError(t('articles.rename.invalidTitle'))
      return
    }
    if (
      !nextSlug ||
      nextSlug.length > 100 ||
      nextSlug.toLowerCase() === 'new' ||
      /[/?#]/.test(nextSlug) ||
      uuidPattern.test(nextSlug)
    ) {
      setError(t('articles.rename.invalidSlug'))
      return
    }
    setError(null)
    try {
      const result = await mutation.mutateAsync({
        base_metadata_revision: baseMetadataRevision,
        base_revision: baseRevision,
        base_version_id: baseVersionId,
        slug: nextSlug,
        title: nextTitle,
      })
      await onSaved(result)
      toast.success(t('articles.rename.saved'))
    } catch (saveError) {
      setError(t(articleErrorMessageKey(saveError)))
    }
  }

  return (
    <Dialog
      open={open}
      onClose={() => {
        if (!mutation.isPending) onClose()
      }}
      title={t('articles.rename.title')}
      description={t('articles.rename.description')}
      dismissible={!mutation.isPending}
    >
      <div className={styles.form}>
        <div className={styles.field}>
          <Label htmlFor='article-identity-title'>
            {t('articles.rename.titleLabel')}
          </Label>
          <InputText
            id='article-identity-title'
            disabled={mutation.isPending || contentDirty}
            maxLength={200}
            value={title}
            onChange={(event) => setTitle(event.target.value)}
          />
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-identity-slug'>
            {t('articles.rename.slugLabel')}
          </Label>
          <InputText
            id='article-identity-slug'
            disabled={mutation.isPending || contentDirty}
            maxLength={100}
            value={slug}
            onChange={(event) => setSlug(event.target.value)}
          />
          <Text className={styles.hint} typographySize='small'>
            {t('articles.rename.urlPreview', {
              slug: slug.trim() || currentSlug,
            })}
          </Text>
          <Text className={styles.hint} typographySize='small'>
            {t('articles.rename.oldLinks')}
          </Text>
        </div>
        {contentDirty ? (
          <Text className={styles.warning} role='alert'>
            {t('articles.rename.saveContentFirst')}
          </Text>
        ) : null}
        {error ? (
          <Text className={styles.error} role='alert'>
            {error}
          </Text>
        ) : null}
      </div>
      <div className={styles.actions}>
        <Button
          appearance='outlined'
          disabled={mutation.isPending}
          onClick={onClose}
        >
          {t('articles.actions.cancel')}
        </Button>
        <Button
          disabled={mutation.isPending || contentDirty}
          onClick={() => void save()}
        >
          {t('articles.rename.save')}
        </Button>
      </div>
    </Dialog>
  )
}

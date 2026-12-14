import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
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

const identitySchema = z.object({
  slug: z
    .string()
    .trim()
    .min(1)
    .max(100)
    .refine((value) => value.toLowerCase() !== 'new')
    .refine((value) => !/[/?#]/.test(value))
    .refine((value) => !uuidPattern.test(value)),
  title: z.string().trim().min(1).max(200),
})

type IdentityInput = z.infer<typeof identitySchema>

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
  const [error, setError] = useState<string | null>(null)
  const form = useForm<IdentityInput>({
    defaultValues: { slug: currentSlug, title: currentTitle },
    resolver: zodResolver(identitySchema),
  })

  useEffect(() => {
    if (!open) return
    form.reset({ slug: currentSlug, title: currentTitle })
    setError(null)
  }, [currentSlug, currentTitle, form, open])

  const submit = async (values: IdentityInput) => {
    setError(null)
    try {
      const result = await mutation.mutateAsync({
        baseMetadataRevision: baseMetadataRevision,
        baseRevision: baseRevision,
        baseVersionId: baseVersionId,
        slug: values.slug,
        title: values.title,
      })
      await onSaved(result)
      toast.success(t('articles.rename.saved'))
    } catch (saveError) {
      setError(t(articleErrorMessageKey(saveError)))
    }
  }

  const slug = form.watch('slug')
  const fieldError = form.formState.errors.title
    ? t('articles.rename.invalidTitle')
    : form.formState.errors.slug
      ? t('articles.rename.invalidSlug')
      : null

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
      <form
        className={styles.form}
        onSubmit={form.handleSubmit(submit)}
        noValidate
      >
        <div className={styles.field}>
          <Label htmlFor='article-identity-title'>
            {t('articles.rename.titleLabel')}
          </Label>
          <InputText
            id='article-identity-title'
            disabled={mutation.isPending || contentDirty}
            error={Boolean(form.formState.errors.title)}
            maxLength={200}
            {...form.register('title')}
          />
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-identity-slug'>
            {t('articles.rename.slugLabel')}
          </Label>
          <InputText
            id='article-identity-slug'
            disabled={mutation.isPending || contentDirty}
            error={Boolean(form.formState.errors.slug)}
            maxLength={100}
            {...form.register('slug')}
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
        {(error ?? fieldError) ? (
          <Text className={styles.error} role='alert'>
            {error ?? fieldError}
          </Text>
        ) : null}
        <div className={styles.actions}>
          <Button
            appearance='outlined'
            type='button'
            disabled={mutation.isPending}
            onClick={onClose}
          >
            {t('articles.actions.cancel')}
          </Button>
          <Button
            type='submit'
            disabled={mutation.isPending || contentDirty}
            variant='default'
          >
            {t('articles.rename.save')}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

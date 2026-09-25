import { zodResolver } from '@hookform/resolvers/zod'
import type { JSONContent } from '@tiptap/react'
import { Controller, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Select } from '@/components/molecules/select'
import { RichTextEditor } from '@/components/organisms/rich-text-editor'
import { Namespace } from '@/i18n/namespace'
import { useArticleOptions } from '@/modules/article/application/articles'
import type { ArticleInput } from '@/modules/article/domain/types'
import styles from './article-form.module.css'

const schema = z.object({
  title: z.string().trim().min(1).max(200),
  slug: z
    .string()
    .trim()
    .min(1)
    .max(100)
    .refine((value) => value.toLowerCase() !== 'new')
    .refine((value) => !/[/?#]/.test(value)),
  article_type_id: z.string().min(1),
  article_level_id: z.string().min(1),
  section_id: z.string().nullable(),
  content_json: z.unknown(),
  content_text: z.string(),
})

const empty: ArticleInput = {
  title: '',
  slug: '',
  article_type_id: '',
  article_level_id: '',
  section_id: null,
  content_json: { type: 'doc', content: [] },
  content_text: '',
}

export function ArticleForm({
  onSubmit,
  pending,
}: {
  onSubmit: (value: ArticleInput) => Promise<void>
  pending: boolean
}) {
  const { t } = useTranslation(Namespace.Article)
  const { levels, sections, types } = useArticleOptions()
  const form = useForm<ArticleInput>({
    defaultValues: empty,
    resolver: zodResolver(schema),
  })
  return (
    <form className={styles.root} onSubmit={form.handleSubmit(onSubmit)}>
      <div className={styles.grid}>
        <div className={styles.field}>
          <Label htmlFor='article-title'>{t('articles.form.title')}</Label>
          <InputText
            id='article-title'
            error={Boolean(form.formState.errors.title)}
            {...form.register('title')}
          />
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-slug'>{t('articles.form.slug')}</Label>
          <InputText
            id='article-slug'
            error={Boolean(form.formState.errors.slug)}
            {...form.register('slug')}
          />
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-type'>{t('articles.form.type')}</Label>
          <Controller
            control={form.control}
            name='article_type_id'
            render={({ field }) => (
              <Select
                id='article-type'
                aria-label={t('articles.form.type')}
                value={field.value}
                onChange={field.onChange}
                placeholder={t('articles.form.select')}
                options={(types.data?.articleTypes ?? []).map((item) => ({
                  label: item.name,
                  value: item.id,
                }))}
              />
            )}
          />
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-level'>{t('articles.form.level')}</Label>
          <Controller
            control={form.control}
            name='article_level_id'
            render={({ field }) => (
              <Select
                id='article-level'
                aria-label={t('articles.form.level')}
                value={field.value}
                onChange={field.onChange}
                placeholder={t('articles.form.select')}
                options={(levels.data?.articleLevels ?? []).map((item) => ({
                  label: item.name,
                  value: item.id,
                }))}
              />
            )}
          />
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-section'>{t('articles.form.section')}</Label>
          <Controller
            control={form.control}
            name='section_id'
            render={({ field }) => (
              <Select
                id='article-section'
                aria-label={t('articles.form.section')}
                value={field.value ?? ''}
                onChange={(value) => field.onChange(value || null)}
                placeholder={t('articles.form.noSection')}
                options={[
                  { label: t('articles.form.noSection'), value: '' },
                  ...(sections.data?.sections ?? []).map((item) => ({
                    label: item.name,
                    value: item.id,
                  })),
                ]}
              />
            )}
          />
        </div>
      </div>
      <Controller
        control={form.control}
        name='content_json'
        render={({ field }) => (
          <RichTextEditor
            label={t('articles.form.content')}
            content={field.value as JSONContent}
            onChange={(value) => {
              field.onChange(value.json)
              form.setValue('content_text', value.text)
            }}
          />
        )}
      />
      <div className={styles.actions}>
        <Button type='submit' disabled={pending}>
          {t('articles.actions.create')}
        </Button>
      </div>
    </form>
  )
}

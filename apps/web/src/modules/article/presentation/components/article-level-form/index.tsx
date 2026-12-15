import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import { Namespace } from '@/i18n/namespace'
import type { ArticleLevelInput } from '@/modules/article/domain/types'
import styles from './article-level-form.module.css'

const schema = z.object({
  key: z
    .string()
    .trim()
    .min(1)
    .max(50)
    .regex(/^[A-Za-z0-9._-]+$/)
    .refine((value) => value.toLowerCase() !== 'new'),
  name: z.string().trim().min(1).max(100),
  description: z.string().trim(),
  sortOrder: z.number().int(),
})

export const emptyArticleLevel: ArticleLevelInput = {
  key: '',
  name: '',
  description: '',
  sortOrder: 0,
}

export function ArticleLevelForm({
  defaultValues = emptyArticleLevel,
  formId,
  hideSubmit = false,
  onSubmit,
  pending = false,
}: {
  defaultValues?: ArticleLevelInput
  formId: string
  hideSubmit?: boolean
  onSubmit: (values: ArticleLevelInput) => Promise<void>
  pending?: boolean
}) {
  const { t } = useTranslation(Namespace.Article)
  const form = useForm<ArticleLevelInput>({
    defaultValues,
    resolver: zodResolver(schema),
  })
  useEffect(() => form.reset(defaultValues), [defaultValues, form])

  return (
    <form
      id={formId}
      className={styles.root}
      noValidate
      onSubmit={form.handleSubmit(onSubmit)}
    >
      <div className={styles.field}>
        <Label htmlFor={`${formId}-key`} typographyWeight='medium'>
          {t('articleLevels.form.key')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId}-key`}
          maxLength={50}
          error={Boolean(form.formState.errors.key)}
          {...form.register('key')}
        />
      </div>
      <div className={styles.field}>
        <Label htmlFor={`${formId}-name`} typographyWeight='medium'>
          {t('articleLevels.form.name')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId}-name`}
          maxLength={100}
          error={Boolean(form.formState.errors.name)}
          {...form.register('name')}
        />
      </div>
      <div className={styles.field}>
        <Label htmlFor={`${formId}-sort`} typographyWeight='medium'>
          {t('articleLevels.form.sortOrder')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId}-sort`}
          type='number'
          error={Boolean(form.formState.errors.sortOrder)}
          {...form.register('sortOrder', { valueAsNumber: true })}
        />
      </div>
      <div className={styles.fieldWide}>
        <Label htmlFor={`${formId}-description`} typographyWeight='medium'>
          {t('articleLevels.form.description')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId}-description`}
          {...form.register('description')}
        />
      </div>
      {Object.keys(form.formState.errors).length > 0 ? (
        <Text className={styles.error} role='alert' typographySize='small'>
          {t('form.validation')}
        </Text>
      ) : null}
      {!hideSubmit ? (
        <div className={styles.actions}>
          <Button type='submit' variant='default' disabled={pending}>
            {t('articleLevels.actions.save')}
          </Button>
        </div>
      ) : null}
    </form>
  )
}

import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import { CheckboxField } from '@/components/molecules/checkbox-field'
import { Namespace } from '@/i18n/namespace'
import type { ArticleTypeInput } from '@/modules/article/domain/types'
import styles from './article-type-form.module.css'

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
  ownerCanEdit: z.boolean(),
  ownerCanManagePermissions: z.boolean(),
  requiresPublication: z.boolean(),
})

export const emptyArticleType: ArticleTypeInput = {
  key: '',
  name: '',
  description: '',
  ownerCanEdit: true,
  ownerCanManagePermissions: true,
  requiresPublication: true,
}

export function ArticleTypeForm({
  defaultValues = emptyArticleType,
  formId,
  hideSubmit = false,
  onSubmit,
  pending = false,
}: {
  defaultValues?: ArticleTypeInput
  formId: string
  hideSubmit?: boolean
  onSubmit: (values: ArticleTypeInput) => Promise<void>
  pending?: boolean
}) {
  const { t } = useTranslation(Namespace.Article)
  const form = useForm<ArticleTypeInput>({
    defaultValues,
    resolver: zodResolver(schema),
  })
  useEffect(() => form.reset(defaultValues), [defaultValues, form])

  return (
    <form
      id={formId}
      className={styles.root}
      onSubmit={form.handleSubmit(onSubmit)}
    >
      <div className={styles.field}>
        <Label htmlFor={`${formId}-key`} typographyWeight='medium'>
          {t('articleTypes.form.key')}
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
          {t('articleTypes.form.name')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId}-name`}
          maxLength={100}
          error={Boolean(form.formState.errors.name)}
          {...form.register('name')}
        />
      </div>
      <div className={styles.fieldWide}>
        <Label htmlFor={`${formId}-description`} typographyWeight='medium'>
          {t('articleTypes.form.description')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId}-description`}
          {...form.register('description')}
        />
      </div>
      <fieldset className={styles.flags}>
        <legend>{t('articleTypes.form.behavior')}</legend>
        <CheckboxField
          disabled={pending}
          id={`${formId}-owner-edit`}
          label={t('articleTypes.form.ownerCanEdit')}
          description={t('articleTypes.form.ownerCanEditHelp')}
          {...form.register('ownerCanEdit')}
        />
        <CheckboxField
          disabled={pending}
          id={`${formId}-owner-permissions`}
          label={t('articleTypes.form.ownerCanManagePermissions')}
          description={t('articleTypes.form.ownerCanManagePermissionsHelp')}
          {...form.register('ownerCanManagePermissions')}
        />
        <CheckboxField
          disabled={pending}
          id={`${formId}-requires-publication`}
          label={t('articleTypes.form.requiresPublication')}
          description={t('articleTypes.form.requiresPublicationHelp')}
          {...form.register('requiresPublication')}
        />
      </fieldset>
      {Object.keys(form.formState.errors).length > 0 ? (
        <Text className={styles.error} role='alert' typographySize='small'>
          {t('form.validation')}
        </Text>
      ) : null}
      {!hideSubmit ? (
        <div className={styles.actions}>
          <Button type='submit' variant='default' disabled={pending}>
            {t('articleTypes.actions.save')}
          </Button>
        </div>
      ) : null}
    </form>
  )
}

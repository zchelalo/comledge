import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useMemo } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import { Select } from '@/components/molecules/select'
import { Namespace } from '@/i18n/namespace'
import {
  useSectionDetailQuery,
  useSectionsQuery,
} from '@/modules/article/application/sections'
import type { SectionInput } from '@/modules/article/domain/types'
import styles from './section-form.module.css'

const schema = z.object({
  parent_id: z.string().nullable(),
  name: z.string().trim().min(1).max(100),
  slug: z
    .string()
    .trim()
    .min(1)
    .max(100)
    .refine((value) => value.toLowerCase() !== 'new')
    .refine((value) => !/[/?#]/.test(value)),
  description: z.string().trim(),
  sort_order: z.number().int(),
})

const empty: SectionInput = {
  parent_id: null,
  name: '',
  slug: '',
  description: '',
  sort_order: 0,
}

export function SectionForm({
  defaultValues = empty,
  excludeSectionId,
  formId,
  hideSubmit = false,
  onSubmit,
  pending = false,
  submitLabel,
}: {
  defaultValues?: SectionInput
  excludeSectionId?: string
  formId: string
  hideSubmit?: boolean
  onSubmit: (values: SectionInput) => Promise<void>
  pending?: boolean
  submitLabel?: string
}) {
  const { t } = useTranslation(Namespace.Article)
  const form = useForm<SectionInput>({
    defaultValues,
    resolver: zodResolver(schema),
  })
  const sections = useSectionsQuery({ limit: 100, scope: 'all' })
  const currentParentId = defaultValues.parent_id ?? ''
  const currentParent = useSectionDetailQuery(currentParentId)

  useEffect(() => form.reset(defaultValues), [defaultValues, form])

  const parentOptions = useMemo(() => {
    const values = (sections.data?.sections ?? []).filter(
      (section) => section.id !== excludeSectionId,
    )
    if (
      currentParentId &&
      !values.some((section) => section.id === currentParentId)
    ) {
      values.unshift(
        currentParent.data ?? {
          id: currentParentId,
          parent_id: null,
          name: currentParentId,
          slug: currentParentId,
          description: '',
          sort_order: 0,
          has_children: false,
          created_by: '',
          created_at: '',
          updated_at: '',
        },
      )
    }
    return [
      { label: t('sections.form.noParent'), value: '' },
      ...values.map((section) => ({
        label: section.name,
        value: section.id,
      })),
    ]
  }, [
    currentParent.data,
    currentParentId,
    excludeSectionId,
    sections.data?.sections,
    t,
  ])

  const parentId = form.watch('parent_id') ?? ''

  return (
    <form
      id={formId}
      className={styles.root}
      onSubmit={form.handleSubmit(onSubmit)}
    >
      <div className={styles.field}>
        <Label htmlFor={`${formId}-name`} typographyWeight='medium'>
          {t('sections.form.name')}
        </Label>
        <InputText
          id={`${formId}-name`}
          maxLength={100}
          error={Boolean(form.formState.errors.name)}
          {...form.register('name')}
        />
      </div>
      <div className={styles.field}>
        <Label htmlFor={`${formId}-slug`} typographyWeight='medium'>
          {t('sections.form.slug')}
        </Label>
        <InputText
          id={`${formId}-slug`}
          maxLength={100}
          error={Boolean(form.formState.errors.slug)}
          {...form.register('slug')}
        />
      </div>
      <div className={styles.field}>
        <Label htmlFor={`${formId}-sort-order`} typographyWeight='medium'>
          {t('sections.form.sortOrder')}
        </Label>
        <InputText
          id={`${formId}-sort-order`}
          type='number'
          error={Boolean(form.formState.errors.sort_order)}
          {...form.register('sort_order', { valueAsNumber: true })}
        />
      </div>
      <div className={styles.field}>
        <Label htmlFor={`${formId}-parent`} typographyWeight='medium'>
          {t('sections.form.parent')}
        </Label>
        <Select
          id={`${formId}-parent`}
          aria-label={t('sections.form.parent')}
          disabled={sections.isLoading}
          options={parentOptions}
          value={parentId}
          onChange={(value) =>
            form.setValue('parent_id', value || null, {
              shouldDirty: true,
              shouldValidate: true,
            })
          }
        />
      </div>
      <div className={styles.fieldWide}>
        <Label htmlFor={`${formId}-description`} typographyWeight='medium'>
          {t('sections.form.description')}
        </Label>
        <InputText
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
            {submitLabel}
          </Button>
        </div>
      ) : null}
    </form>
  )
}

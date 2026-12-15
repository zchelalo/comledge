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
  useSectionSelectOptions,
} from '@/modules/article/application/sections'
import type { SectionInput } from '@/modules/article/domain/types'
import styles from './section-form.module.css'

const schema = z.object({
  parentId: z.string().nullable(),
  name: z.string().trim().min(1).max(100),
  slug: z
    .string()
    .trim()
    .min(1)
    .max(100)
    .refine((value) => value.toLowerCase() !== 'new')
    .refine((value) => !/[/?#]/.test(value)),
  description: z.string().trim(),
  sortOrder: z.number().int(),
})

const empty: SectionInput = {
  parentId: null,
  name: '',
  slug: '',
  description: '',
  sortOrder: 0,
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
  const sections = useSectionSelectOptions()
  const currentParentId = defaultValues.parentId ?? ''
  const currentParent = useSectionDetailQuery(currentParentId)

  useEffect(() => form.reset(defaultValues), [defaultValues, form])

  const parentOptions = useMemo(() => {
    const values = sections.options.filter(
      (option) => option.value !== excludeSectionId,
    )
    const options = [
      { label: t('sections.form.noParent'), value: '', local: true },
      ...values,
    ]
    if (
      currentParentId &&
      !options.some((option) => option.value === currentParentId)
    ) {
      options.push({
        label: currentParent.data?.name ?? currentParentId,
        local: true,
        value: currentParentId,
      })
    }
    return options
  }, [
    currentParent.data?.name,
    currentParentId,
    excludeSectionId,
    sections.options,
    t,
  ])

  const parentId = form.watch('parentId') ?? ''
  const selectedParentLabel =
    sections.labelFor(parentId) ??
    (parentId === currentParentId ? currentParent.data?.name : undefined) ??
    parentId

  return (
    <form
      id={formId}
      className={styles.root}
      noValidate
      onSubmit={form.handleSubmit(onSubmit)}
    >
      <div className={styles.field}>
        <Label htmlFor={`${formId}-name`} typographyWeight='medium'>
          {t('sections.form.name')}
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
        <Label htmlFor={`${formId}-slug`} typographyWeight='medium'>
          {t('sections.form.slug')}
        </Label>
        <InputText
          disabled={pending}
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
          disabled={pending}
          id={`${formId}-sort-order`}
          type='number'
          error={Boolean(form.formState.errors.sortOrder)}
          {...form.register('sortOrder', { valueAsNumber: true })}
        />
      </div>
      <div className={styles.field}>
        <Label htmlFor={`${formId}-parent`} typographyWeight='medium'>
          {t('sections.form.parent')}
        </Label>
        <Select
          disabled={pending}
          id={`${formId}-parent`}
          aria-label={t('sections.form.parent')}
          placeholder={t('sections.form.noParent')}
          options={parentOptions}
          selectedLabel={selectedParentLabel}
          searchable
          searchPlaceholder={t('sections.form.searchParent')}
          searchValue={sections.searchInput}
          onSearchChange={sections.setSearchInput}
          hasMore={sections.hasMore}
          isLoading={sections.isLoading}
          isLoadingMore={sections.isFetchingNextPage}
          isError={sections.isError}
          onRetry={() => void sections.refetch()}
          onLoadMore={sections.loadMore}
          emptyLabel={t('articles.select.empty')}
          loadingLabel={t('articles.select.loading')}
          errorLabel={t('articles.select.error')}
          retryLabel={t('articles.select.retry')}
          value={parentId}
          onChange={(value) =>
            form.setValue('parentId', value || null, {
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
            {submitLabel}
          </Button>
        </div>
      ) : null}
    </form>
  )
}

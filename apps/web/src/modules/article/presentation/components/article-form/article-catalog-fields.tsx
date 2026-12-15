import type { TFunction } from 'i18next'
import type { FieldErrors } from 'react-hook-form'
import { type Control, Controller } from 'react-hook-form'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import type { SelectOption } from '@/components/molecules/select/types'
import type { ArticleInput } from '@/modules/article/domain/types'
import { ArticleOptionSelect } from '@/modules/article/presentation/components/article-form/article-option-select'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'

export function ArticleCatalogFields({
  control,
  disabled,
  errorClassName,
  errors,
  fieldClassName,
  levels,
  sections,
  setValue,
  t,
  types,
}: {
  control: Control<ArticleInput>
  disabled: boolean
  errorClassName: string
  errors: FieldErrors<ArticleInput>
  fieldClassName: string
  levels: SelectOptionsController
  sections: SelectOptionsController
  setValue: (name: 'articleLevelId', value: string) => void
  t: TFunction
  types: SelectOptionsController
}) {
  const sectionOptions: SelectOption[] = [
    { label: t('articles.form.noSection'), local: true, value: '' },
    ...sections.options,
  ]

  return (
    <>
      <div className={fieldClassName}>
        <Label htmlFor='article-type'>{t('articles.form.type')}</Label>
        <Controller
          control={control}
          name='articleTypeId'
          render={({ field }) => (
            <ArticleOptionSelect
              id='article-type'
              describedBy={
                errors.articleTypeId ? 'article-type-error' : undefined
              }
              disabled={disabled}
              error={Boolean(errors.articleTypeId)}
              label={t('articles.form.type')}
              placeholder={t('articles.form.select')}
              searchPlaceholder={t('articles.select.searchType')}
              state={types}
              value={field.value}
              onChange={(value) => {
                field.onChange(value)
                setValue('articleLevelId', '')
              }}
              options={types.options}
            />
          )}
        />
        {errors.articleTypeId ? (
          <Text
            id='article-type-error'
            className={errorClassName}
            role='alert'
            typographySize='small'
          >
            {t('articles.form.typeRequired')}
          </Text>
        ) : null}
      </div>
      <div className={fieldClassName}>
        <Label htmlFor='article-level'>{t('articles.form.level')}</Label>
        <Controller
          control={control}
          name='articleLevelId'
          render={({ field }) => (
            <ArticleOptionSelect
              id='article-level'
              describedBy={
                errors.articleLevelId ? 'article-level-error' : undefined
              }
              disabled={disabled}
              error={Boolean(errors.articleLevelId)}
              label={t('articles.form.level')}
              placeholder={t('articles.form.select')}
              searchPlaceholder={t('articles.select.searchLevel')}
              state={levels}
              value={field.value}
              onChange={field.onChange}
              options={levels.options}
            />
          )}
        />
        {errors.articleLevelId ? (
          <Text
            id='article-level-error'
            className={errorClassName}
            role='alert'
            typographySize='small'
          >
            {t('articles.form.levelRequired')}
          </Text>
        ) : null}
      </div>
      <div className={fieldClassName}>
        <Label htmlFor='article-section'>{t('articles.form.section')}</Label>
        <Controller
          control={control}
          name='sectionId'
          render={({ field }) => (
            <ArticleOptionSelect
              id='article-section'
              disabled={disabled}
              label={t('articles.form.section')}
              placeholder={t('articles.form.noSection')}
              searchPlaceholder={t('articles.select.searchSection')}
              state={sections}
              value={field.value ?? ''}
              onChange={(value) => field.onChange(value || null)}
              options={sectionOptions}
            />
          )}
        />
      </div>
    </>
  )
}

import { zodResolver } from '@hookform/resolvers/zod'
import type { JSONContent } from '@tiptap/react'
import { FileUp } from 'lucide-react'
import { type ChangeEvent, useRef, useState } from 'react'
import { Controller, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import { Dialog } from '@/components/molecules/dialog'
import { Select } from '@/components/molecules/select'
import type { SelectOption } from '@/components/molecules/select/types'
import {
  type MarkdownParseResult,
  RichTextEditor,
  type RichTextEditorHandle,
} from '@/components/organisms/rich-text-editor'
import { Namespace } from '@/i18n/namespace'
import {
  useArticleSectionSelectOptions,
  useCreatableArticleLevelSelectOptions,
  useCreatableArticleTypeSelectOptions,
} from '@/modules/article/application/articles'
import type { ArticleInput } from '@/modules/article/domain/types'
import {
  MarkdownImportError,
  type MarkdownImportFailure,
  type PreparedMarkdownImport,
  prepareMarkdownImport,
} from '@/modules/article/presentation/utils/markdown-import'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'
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

function ArticleOptionSelect({
  id,
  label,
  onChange,
  options,
  placeholder,
  searchPlaceholder,
  state,
  value,
}: {
  id: string
  label: string
  onChange: (value: string) => void
  options: SelectOption[]
  placeholder: string
  searchPlaceholder: string
  state: SelectOptionsController
  value: string
}) {
  const { t } = useTranslation(Namespace.Article)
  return (
    <Select
      id={id}
      aria-label={label}
      placeholder={placeholder}
      value={value}
      onChange={onChange}
      options={options}
      selectedLabel={state.labelFor(value)}
      searchable
      searchPlaceholder={searchPlaceholder}
      searchValue={state.searchInput}
      onSearchChange={state.setSearchInput}
      hasMore={state.hasMore}
      isLoading={state.isLoading}
      isLoadingMore={state.isFetchingNextPage}
      isError={state.isError}
      onRetry={() => void state.refetch()}
      onLoadMore={state.loadMore}
      emptyLabel={t('articles.select.empty')}
      loadingLabel={t('articles.select.loading')}
      errorLabel={t('articles.select.error')}
      retryLabel={t('articles.select.retry')}
    />
  )
}

export function ArticleForm({
  availabilityConfirmed,
  onSubmit,
  pending,
}: {
  availabilityConfirmed: boolean
  onSubmit: (value: ArticleInput) => Promise<void>
  pending: boolean
}) {
  const { t } = useTranslation(Namespace.Article)
  const form = useForm<ArticleInput>({
    defaultValues: empty,
    resolver: zodResolver(schema),
  })
  const editorRef = useRef<RichTextEditorHandle>(null)
  const fileRef = useRef<HTMLInputElement>(null)
  const [importFailure, setImportFailure] =
    useState<MarkdownImportFailure | null>(null)
  const [pendingImport, setPendingImport] =
    useState<PreparedMarkdownImport | null>(null)
  const typeId = form.watch('article_type_id')
  const levelId = form.watch('article_level_id')
  const types = useCreatableArticleTypeSelectOptions()
  const levels = useCreatableArticleLevelSelectOptions(typeId || undefined)
  const sections = useArticleSectionSelectOptions()
  const canSubmit =
    availabilityConfirmed &&
    !types.isError &&
    !levels.isError &&
    !types.isLoading &&
    !levels.isLoading &&
    !pending &&
    Boolean(typeId) &&
    Boolean(levelId)
  const submit = form.handleSubmit((value) => {
    if (!canSubmit) return
    return onSubmit(value)
  })

  const applyImport = (value: PreparedMarkdownImport) => {
    const applied = editorRef.current?.setDocument(value.body)
    setPendingImport(null)
    if (!applied) {
      setImportFailure({ key: 'articles.import.convertFailed' })
      return
    }
    form.setValue('title', value.title)
    form.setValue('slug', value.slug)
    form.setValue('content_json', applied.json)
    form.setValue('content_text', applied.text)
    setImportFailure(null)
  }

  const hasDraftContent = () => {
    const values = form.getValues()
    return (
      values.title.trim() !== '' ||
      values.slug.trim() !== '' ||
      values.content_text.trim() !== ''
    )
  }

  const importFile = async (file: File) => {
    setImportFailure(null)
    try {
      const prepared = await prepareMarkdownImport(
        file,
        (markdown): MarkdownParseResult =>
          editorRef.current?.parseMarkdown(markdown) ?? { status: 'failed' },
      )
      if (hasDraftContent()) {
        setPendingImport(prepared)
        return
      }
      applyImport(prepared)
    } catch (error) {
      setImportFailure(
        error instanceof MarkdownImportError
          ? error.failure
          : { key: 'articles.import.unreadable' },
      )
    }
  }

  const selectFile = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (file) void importFile(file)
  }

  return (
    <form className={styles.root} onSubmit={submit}>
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
              <ArticleOptionSelect
                id='article-type'
                label={t('articles.form.type')}
                placeholder={t('articles.form.select')}
                searchPlaceholder={t('articles.select.searchType')}
                state={types}
                value={field.value}
                onChange={(value) => {
                  field.onChange(value)
                  form.setValue('article_level_id', '')
                }}
                options={types.options}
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
              <ArticleOptionSelect
                id='article-level'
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
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-section'>{t('articles.form.section')}</Label>
          <Controller
            control={form.control}
            name='section_id'
            render={({ field }) => (
              <ArticleOptionSelect
                id='article-section'
                label={t('articles.form.section')}
                placeholder={t('articles.form.noSection')}
                searchPlaceholder={t('articles.select.searchSection')}
                state={sections}
                value={field.value ?? ''}
                onChange={(value) => field.onChange(value || null)}
                options={[
                  {
                    label: t('articles.form.noSection'),
                    value: '',
                    local: true,
                  },
                  ...sections.options,
                ]}
              />
            )}
          />
        </div>
      </div>
      <div className={styles.import}>
        <Button
          appearance='outlined'
          type='button'
          onClick={() => fileRef.current?.click()}
        >
          <FileUp size={16} aria-hidden='true' />
          {t('articles.import.action')}
        </Button>
        <Text className={styles.importHint}>{t('articles.import.scope')}</Text>
        <input
          ref={fileRef}
          hidden
          type='file'
          accept='.md,.markdown,text/markdown'
          onChange={selectFile}
        />
      </div>
      {importFailure ? (
        <div className={styles.importError} role='alert'>
          <Text>{t(importFailure.key, importFailure.options)}</Text>
        </div>
      ) : null}
      <Controller
        control={form.control}
        name='content_json'
        render={({ field }) => (
          <RichTextEditor
            ref={editorRef}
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
        <Button type='submit' disabled={!canSubmit}>
          {t('articles.actions.create')}
        </Button>
      </div>
      <Dialog
        open={pendingImport !== null}
        onClose={() => setPendingImport(null)}
        title={t('articles.import.confirmTitle')}
        description={t('articles.import.confirmDescription')}
      >
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            type='button'
            onClick={() => setPendingImport(null)}
          >
            {t('articles.actions.cancel')}
          </Button>
          <Button
            type='button'
            onClick={() => {
              if (pendingImport) applyImport(pendingImport)
            }}
          >
            {t('articles.import.confirmAction')}
          </Button>
        </div>
      </Dialog>
    </form>
  )
}

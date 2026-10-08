import { zodResolver } from '@hookform/resolvers/zod'
import type { JSONContent } from '@tiptap/react'
import { FileUp } from 'lucide-react'
import {
  type ChangeEvent,
  forwardRef,
  useCallback,
  useEffect,
  useImperativeHandle,
  useMemo,
  useRef,
  useState,
} from 'react'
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
  disabled = false,
  id,
  label,
  onChange,
  options,
  placeholder,
  searchPlaceholder,
  state,
  value,
}: {
  disabled?: boolean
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
      disabled={disabled}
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

export type PendingArticleImage = {
  file: File
  tempId: string
}

export type ArticleSubmissionSnapshot = {
  document: { json: JSONContent; text: string }
  outgoing: { json: JSONContent; text: string }
  images: PendingArticleImage[]
}

export type ArticleFormHandle = {
  openImport: () => void
  prepareSubmission: () => ArticleSubmissionSnapshot | null
  clearPendingImages: () => void
  // Restores a previously submitted draft into the form without local files,
  // used to let the person correct a rejected attempt after a reload.
  hydrate: (input: ArticleInput) => void
}

export function resolveArticleSubmission(
  snapshot: ArticleSubmissionSnapshot,
  fileIdByTempId: Record<string, string>,
): { json: JSONContent; text: string } | null {
  const json = replaceTempImages(snapshot.document.json, fileIdByTempId)
  if (!json) return null
  return { json, text: snapshot.document.text }
}

export function collectArticleTempIds(node: JSONContent): Set<string> {
  return collectTempIds(node, new Set<string>())
}

export function collectArticleFileIds(node: JSONContent): Set<string> {
  const ids = new Set<string>()
  const visit = (current: JSONContent) => {
    if (current.type === 'image' && current.attrs?.file_id) {
      ids.add(current.attrs.file_id as string)
    }
    for (const child of current.content ?? []) visit(child)
  }
  visit(node)
  return ids
}

export function replaceArticleTempImages(
  node: JSONContent,
  fileIdByTempId: Record<string, string>,
): JSONContent | null {
  return replaceTempImages(node, fileIdByTempId)
}

// Replaces only the temporary image nodes that already have a confirmed file,
// leaving any newer, still-local image untouched. Used to merge the saved
// result into an editor that kept changing while the request was in flight.
export function replaceKnownArticleTempImages(
  node: JSONContent,
  fileIdByTempId: Record<string, string>,
): JSONContent {
  if (node.type === 'image' && node.attrs?.temp_id) {
    const fileId = fileIdByTempId[node.attrs.temp_id as string]
    if (!fileId) return node
    return {
      ...node,
      attrs: { ...node.attrs, file_id: fileId, temp_id: null },
    }
  }
  if (!node.content) return node
  return {
    ...node,
    content: node.content.map((child) =>
      replaceKnownArticleTempImages(child, fileIdByTempId),
    ),
  }
}

function collectTempIds(node: JSONContent, ids: Set<string>): Set<string> {
  if (node.type === 'image' && node.attrs?.temp_id) {
    ids.add(node.attrs.temp_id as string)
  }
  for (const child of node.content ?? []) collectTempIds(child, ids)
  return ids
}

function stripTempImages(node: JSONContent): JSONContent | null {
  if (node.type === 'image' && node.attrs?.temp_id) return null
  if (!node.content) return node
  return {
    ...node,
    content: node.content
      .map(stripTempImages)
      .filter((child): child is JSONContent => child !== null),
  }
}

function replaceTempImages(
  node: JSONContent,
  fileIdByTempId: Record<string, string>,
): JSONContent | null {
  if (node.type === 'image' && node.attrs?.temp_id) {
    const fileId = fileIdByTempId[node.attrs.temp_id as string]
    if (!fileId) return null
    return {
      ...node,
      attrs: { ...node.attrs, file_id: fileId, temp_id: null },
    }
  }
  if (!node.content) return node
  const content: JSONContent[] = []
  for (const child of node.content) {
    const resolved = replaceTempImages(child, fileIdByTempId)
    if (!resolved) return null
    content.push(resolved)
  }
  return { ...node, content }
}

export const ArticleForm = forwardRef<
  ArticleFormHandle,
  {
    availabilityConfirmed: boolean
    locked?: boolean
    onSubmit: (value: ArticleInput) => Promise<void>
    onRetry?: () => void
    pending: boolean
    retrying?: boolean
  }
>(function ArticleForm(
  {
    availabilityConfirmed,
    locked = false,
    onSubmit,
    onRetry,
    pending,
    retrying = false,
  },
  ref,
) {
  const { t } = useTranslation(Namespace.Article)
  const form = useForm<ArticleInput>({
    defaultValues: empty,
    resolver: zodResolver(schema),
  })
  const editorRef = useRef<RichTextEditorHandle>(null)
  const fileRef = useRef<HTMLInputElement>(null)
  const importAttempt = useRef(0)
  const lockedRef = useRef(false)
  const pendingImagesRef = useRef(
    new Map<string, { file: File; url: string }>(),
  )
  const [importOpen, setImportOpen] = useState(false)
  const [importFailure, setImportFailure] =
    useState<MarkdownImportFailure | null>(null)
  const [saving, setSaving] = useState(false)
  lockedRef.current = locked || saving
  const [previews, setPreviews] = useState<Record<string, string>>({})
  const resolveImage = useCallback(async () => '', [])
  const imageAdapter = useMemo(
    () => ({ previews, resolve: resolveImage }),
    [previews, resolveImage],
  )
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
    !saving &&
    Boolean(typeId) &&
    Boolean(levelId)
  const canRetry = Boolean(onRetry) && !pending && !saving
  useEffect(
    () => () => {
      importAttempt.current += 1
      for (const value of pendingImagesRef.current.values()) {
        URL.revokeObjectURL(value.url)
      }
      pendingImagesRef.current.clear()
    },
    [],
  )
  const clearPendingImages = useCallback(() => {
    for (const value of pendingImagesRef.current.values()) {
      URL.revokeObjectURL(value.url)
    }
    pendingImagesRef.current.clear()
    setPreviews({})
  }, [])
  useImperativeHandle(
    ref,
    () => ({
      clearPendingImages,
      hydrate: (input) => {
        clearPendingImages()
        form.reset(input)
      },
      openImport: () => {
        if (lockedRef.current) return
        importAttempt.current += 1
        setImportFailure(null)
        setImportOpen(true)
      },
      prepareSubmission: () => {
        const document = editorRef.current?.getDocument()
        if (!document) return null
        const present = collectTempIds(document.json, new Set<string>())
        return {
          document,
          images: Array.from(pendingImagesRef.current, ([tempId, value]) => ({
            file: value.file,
            tempId,
          })).filter((image) => present.has(image.tempId)),
          outgoing: {
            json: stripTempImages(document.json) ?? {
              type: 'doc',
              content: [],
            },
            text: document.text,
          },
        }
      },
    }),
    [clearPendingImages, form.reset],
  )
  const selectArticleImage = async (
    file: File,
    meta: { alt: string; decorative: boolean },
  ) => {
    const tempId = crypto.randomUUID()
    const url = URL.createObjectURL(file)
    pendingImagesRef.current.set(tempId, { file, url })
    setPreviews((current) => ({ ...current, [tempId]: url }))
    return {
      alt: meta.alt,
      decorative: meta.decorative,
      previewUrl: url,
      tempId,
    }
  }
  const submit = form.handleSubmit(async (value) => {
    if (!canSubmit) return
    const snapshot = editorRef.current?.getDocument()
    const cleaned = snapshot
      ? (stripTempImages(snapshot.json) ?? { type: 'doc', content: [] })
      : value.content_json
    setSaving(true)
    try {
      await onSubmit({ ...value, content_json: cleaned })
    } finally {
      setSaving(false)
    }
  })

  const applyImport = (value: PreparedMarkdownImport) => {
    const useProposedTitle = form.getValues('title').trim() === ''
    const applied = editorRef.current?.appendDocument(
      useProposedTitle ? value.documentWithoutTitle : value.document,
    )
    if (!applied) {
      setImportFailure({ key: 'articles.import.convertFailed' })
      return
    }
    importAttempt.current += 1
    if (useProposedTitle) form.setValue('title', value.title)
    if (form.getValues('slug').trim() === '') form.setValue('slug', value.slug)
    form.setValue('content_json', applied.json)
    form.setValue('content_text', applied.text)
    setImportFailure(null)
    setImportOpen(false)
  }

  const importFile = async (file: File) => {
    if (lockedRef.current) return
    const attempt = ++importAttempt.current
    setImportFailure(null)
    try {
      const prepared = await prepareMarkdownImport(
        file,
        (markdown): MarkdownParseResult =>
          editorRef.current?.parseMarkdown(markdown) ?? { status: 'failed' },
      )
      if (importAttempt.current !== attempt) return
      applyImport(prepared)
    } catch (error) {
      if (importAttempt.current !== attempt) return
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

  const closeImport = () => {
    importAttempt.current += 1
    setImportOpen(false)
    setImportFailure(null)
  }

  return (
    <form className={styles.root} onSubmit={submit}>
      <div className={styles.grid}>
        <div className={styles.field}>
          <Label htmlFor='article-title'>{t('articles.form.title')}</Label>
          <InputText
            id='article-title'
            error={Boolean(form.formState.errors.title)}
            disabled={locked || saving}
            {...form.register('title')}
          />
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-slug'>{t('articles.form.slug')}</Label>
          <InputText
            id='article-slug'
            error={Boolean(form.formState.errors.slug)}
            disabled={locked || saving}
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
                disabled={locked || saving}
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
                disabled={locked || saving}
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
                disabled={locked || saving}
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
      <Controller
        control={form.control}
        name='content_json'
        render={({ field }) => (
          <RichTextEditor
            ref={editorRef}
            editable={!saving && !locked}
            imageAdapter={imageAdapter}
            label={t('articles.form.content')}
            content={field.value as JSONContent}
            onChange={(value) => {
              field.onChange(value.json)
              form.setValue('content_text', value.text)
            }}
            onImageFile={saving || locked ? undefined : selectArticleImage}
          />
        )}
      />
      <div className={styles.actions}>
        {retrying ? (
          <Button
            type='button'
            disabled={!canRetry}
            onClick={() => onRetry?.()}
          >
            {t('articles.create.retry')}
          </Button>
        ) : (
          <Button type='submit' disabled={!canSubmit}>
            {t('articles.actions.create')}
          </Button>
        )}
      </div>
      <input
        ref={fileRef}
        hidden
        type='file'
        accept='.md,.markdown,text/markdown'
        onChange={selectFile}
      />
      <Dialog
        open={importOpen}
        onClose={closeImport}
        title={t('articles.import.title')}
        description={t('articles.import.scope')}
      >
        {importFailure ? (
          <div className={styles.importError} role='alert'>
            <Text>{t(importFailure.key, importFailure.options)}</Text>
          </div>
        ) : null}
        <div className={styles.dialogActions}>
          <Button appearance='outlined' type='button' onClick={closeImport}>
            {t('articles.actions.cancel')}
          </Button>
          <Button type='button' onClick={() => fileRef.current?.click()}>
            <FileUp size={16} aria-hidden='true' />
            {t('articles.import.selectFile')}
          </Button>
        </div>
      </Dialog>
    </form>
  )
})

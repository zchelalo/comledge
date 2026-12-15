import { zodResolver } from '@hookform/resolvers/zod'
import type { JSONContent } from '@tiptap/react'
import {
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
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import {
  RichTextEditor,
  type RichTextEditorHandle,
} from '@/components/organisms/rich-text-editor'
import { Namespace } from '@/i18n/namespace'
import {
  useArticleSectionSelectOptions,
  useCreatableArticleLevelSelectOptions,
  useCreatableArticleTypeSelectOptions,
} from '@/modules/article/application/article-options'
import type { ArticleInput } from '@/modules/article/domain/types'
import {
  collectTempIds,
  stripTempImages,
} from '@/modules/article/presentation/components/article-form/document'
import {
  MarkdownImportDialog,
  type MarkdownImportOutcome,
} from '@/modules/article/presentation/components/markdown-import-dialog'
import type { PreparedMarkdownImport } from '@/modules/article/presentation/utils/markdown-import'
import { ArticleCatalogFields } from './article-catalog-fields'
import styles from './article-form.module.css'
import { empty, schema } from './article-form-schema'
import type { ArticleFormHandle } from './types'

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
  const errors = form.formState.errors
  const editorRef = useRef<RichTextEditorHandle>(null)
  const lockedRef = useRef(false)
  const pendingImagesRef = useRef(
    new Map<string, { file: File; url: string }>(),
  )
  const [importOpen, setImportOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  lockedRef.current = locked || saving
  const [previews, setPreviews] = useState<Record<string, string>>({})
  const resolveImage = useCallback(async () => '', [])
  const imageAdapter = useMemo(
    () => ({ previews, resolve: resolveImage }),
    [previews, resolveImage],
  )
  const typeId = form.watch('articleTypeId')
  const levelId = form.watch('articleLevelId')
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
      : value.contentJson
    setSaving(true)
    try {
      await onSubmit({ ...value, contentJson: cleaned })
    } finally {
      setSaving(false)
    }
  })

  const applyImport = (
    value: PreparedMarkdownImport,
  ): MarkdownImportOutcome => {
    if (lockedRef.current) return 'cancelled'
    const useProposedTitle = form.getValues('title').trim() === ''
    const applied = editorRef.current?.appendDocument(
      useProposedTitle ? value.documentWithoutTitle : value.document,
    )
    if (!applied) return 'failed'
    if (useProposedTitle) form.setValue('title', value.title)
    if (form.getValues('slug').trim() === '') form.setValue('slug', value.slug)
    form.setValue('contentJson', applied.json)
    form.setValue('contentText', applied.text)
    return 'applied'
  }

  return (
    <form className={styles.root} noValidate onSubmit={submit}>
      <div className={styles.grid}>
        <div className={styles.field}>
          <Label htmlFor='article-title'>{t('articles.form.title')}</Label>
          <InputText
            id='article-title'
            aria-describedby={errors.title ? 'article-title-error' : undefined}
            error={Boolean(errors.title)}
            disabled={locked || saving}
            {...form.register('title')}
          />
          {errors.title ? (
            <Text
              id='article-title-error'
              className={styles.error}
              role='alert'
              typographySize='small'
            >
              {t('articles.form.titleInvalid')}
            </Text>
          ) : null}
        </div>
        <div className={styles.field}>
          <Label htmlFor='article-slug'>{t('articles.form.slug')}</Label>
          <InputText
            id='article-slug'
            aria-describedby={errors.slug ? 'article-slug-error' : undefined}
            error={Boolean(errors.slug)}
            disabled={locked || saving}
            {...form.register('slug')}
          />
          {errors.slug ? (
            <Text
              id='article-slug-error'
              className={styles.error}
              role='alert'
              typographySize='small'
            >
              {t('articles.form.slugInvalid')}
            </Text>
          ) : null}
        </div>
        <ArticleCatalogFields
          control={form.control}
          disabled={locked || saving}
          errorClassName={styles.error}
          errors={errors}
          fieldClassName={styles.field}
          levels={levels}
          sections={sections}
          setValue={form.setValue}
          t={t}
          types={types}
        />
      </div>
      <Controller
        control={form.control}
        name='contentJson'
        render={({ field }) => (
          <RichTextEditor
            ref={editorRef}
            editable={!saving && !locked}
            imageAdapter={imageAdapter}
            label={t('articles.form.content')}
            content={field.value as JSONContent}
            onChange={(value) => {
              field.onChange(value.json)
              form.setValue('contentText', value.text)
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
      <MarkdownImportDialog
        open={importOpen}
        resetKey='create'
        onClose={() => setImportOpen(false)}
        onImport={applyImport}
        parseMarkdown={(markdown) =>
          editorRef.current?.parseMarkdown(markdown) ?? { status: 'failed' }
        }
      />
    </form>
  )
})

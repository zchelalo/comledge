import { zodResolver } from '@hookform/resolvers/zod'
import { Plus } from 'lucide-react'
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
import type { ArticleExternalLinkInput } from '@/modules/article/domain/types'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-resources.module.css'

const linkSchema = z.object({
  label: z.string().trim().min(1).max(200),
  url: z
    .string()
    .trim()
    .min(1)
    .max(2048)
    .refine((value) => isHttpsUrl(value)),
})

type LinkInput = z.infer<typeof linkSchema>

// The API still validates and normalizes the URL; this keeps the message local
// and catches malformed values that start with https://.
function isHttpsUrl(value: string) {
  try {
    return new URL(value).protocol === 'https:'
  } catch {
    return false
  }
}

const emptyLink: LinkInput = { label: '', url: '' }

export function ArticleLinkForm({
  headingId,
  onClose,
  onCreate,
  open,
  pending,
}: {
  headingId: string
  onClose: () => void
  onCreate: (input: ArticleExternalLinkInput) => Promise<unknown>
  open: boolean
  pending: boolean
}) {
  const { t } = useTranslation(Namespace.Article)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const form = useForm<LinkInput>({
    defaultValues: emptyLink,
    resolver: zodResolver(linkSchema),
  })

  useEffect(() => {
    if (!open) return
    form.reset(emptyLink)
    setSubmitError(null)
    const timer = window.setTimeout(() => {
      document.getElementById(`${headingId}-link-label`)?.focus()
    }, 0)
    return () => window.clearTimeout(timer)
  }, [form, headingId, open])

  const submit = async (values: LinkInput) => {
    setSubmitError(null)
    try {
      await onCreate({ label: values.label, url: values.url })
      form.reset(emptyLink)
      onClose()
      toast.success(t('articles.resources.links.created'))
    } catch (error) {
      setSubmitError(t(articleErrorMessageKey(error)))
    }
  }

  const fieldError = form.formState.errors.label
    ? t('articles.resources.links.invalidLabel')
    : form.formState.errors.url
      ? t('articles.resources.links.invalidUrl')
      : null

  return (
    <Dialog
      open={open}
      onClose={() => {
        if (!pending) onClose()
      }}
      title={t('articles.resources.links.dialogTitle')}
      dismissible={!pending}
    >
      <form
        className={styles.form}
        noValidate
        onSubmit={form.handleSubmit(submit)}
      >
        <div className={styles.field}>
          <Label htmlFor={`${headingId}-link-label`}>
            {t('articles.resources.links.label')}
          </Label>
          <InputText
            id={`${headingId}-link-label`}
            disabled={pending}
            error={Boolean(form.formState.errors.label)}
            maxLength={200}
            placeholder={t('articles.resources.links.labelPlaceholder')}
            {...form.register('label')}
          />
        </div>
        <div className={styles.field}>
          <Label htmlFor={`${headingId}-link-url`}>
            {t('articles.resources.links.url')}
          </Label>
          <InputText
            id={`${headingId}-link-url`}
            disabled={pending}
            error={Boolean(form.formState.errors.url)}
            maxLength={2048}
            placeholder={t('articles.resources.links.urlPlaceholder')}
            type='url'
            {...form.register('url')}
          />
        </div>
        {(submitError ?? fieldError) ? (
          <div className={styles.error} role='alert'>
            <Text>{submitError ?? fieldError}</Text>
          </div>
        ) : null}
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={pending}
            onClick={onClose}
            type='button'
          >
            {t('articles.actions.cancel')}
          </Button>
          <Button type='submit' disabled={pending}>
            <Plus size={16} aria-hidden='true' />
            {t('articles.resources.links.add')}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

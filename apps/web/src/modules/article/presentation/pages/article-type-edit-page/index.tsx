import { useNavigate, useParams } from '@tanstack/react-router'
import { ArrowLeft, Trash2 } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Dialog } from '@/components/molecules/dialog'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import {
  useArticleTypeQuery,
  useDeleteArticleTypeMutation,
  useUpdateArticleTypeMutation,
} from '@/modules/article/application/catalogs'
import type { ArticleTypeInput } from '@/modules/article/domain/types'
import { ArticleTypeForm } from '@/modules/article/presentation/components/article-type-form'
import { CatalogACLEditor } from '@/modules/article/presentation/components/catalog-acl-editor'
import { emptyCatalogACLDraft } from '@/modules/article/presentation/components/catalog-acl-editor/types'
import { catalogErrorMessageKey } from '@/modules/article/presentation/utils/catalog-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-type-edit-page.module.css'

export function ArticleTypeEditPage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const { typeKey = '' } = useParams({ strict: false }) as { typeKey?: string }
  const query = useArticleTypeQuery(typeKey)
  const id = query.data?.id ?? ''
  const update = useUpdateArticleTypeMutation(id)
  const remove = useDeleteArticleTypeMutation()
  const [confirm, setConfirm] = useState(false)
  const [confirmationName, setConfirmationName] = useState('')
  const [draft, setDraft] = useState(emptyCatalogACLDraft)
  const values = useMemo<ArticleTypeInput | undefined>(
    () =>
      query.data
        ? {
            key: query.data.key,
            name: query.data.name,
            description: query.data.description,
            ownerCanEdit: query.data.ownerCanEdit,
            ownerCanManagePermissions: query.data.ownerCanManagePermissions,
            requiresPublication: query.data.requiresPublication,
          }
        : undefined,
    [query.data],
  )
  const back = () =>
    void navigate({
      to: '/article-types',
      search: { cursor: undefined, limit: 20, q: undefined },
    })
  const save = async (input: ArticleTypeInput) => {
    try {
      await update.mutateAsync(input)
      toast.success(t('articleTypes.feedback.updated'))
      if (input.key !== typeKey)
        void navigate({
          params: { typeKey: input.key },
          replace: true,
          to: '/article-types/$typeKey',
        })
    } catch (error) {
      toast.error(t(catalogErrorMessageKey(error, 'articleTypes')))
    }
  }
  const deleteItem = async () => {
    try {
      await remove.mutateAsync(id)
      toast.success(t('articleTypes.feedback.deleted'))
      back()
    } catch (error) {
      toast.error(t(catalogErrorMessageKey(error, 'articleTypes')))
    }
  }
  if (query.isError)
    return (
      <main className={styles.root}>
        <Text role='alert'>{t('articleTypes.feedback.loadFailed')}</Text>
        <Button onClick={back}>{t('articleTypes.actions.back')}</Button>
      </main>
    )
  if (query.isLoading || !query.data || !values)
    return (
      <main className={styles.root}>
        <Text>{t('articleTypes.edit.loading')}</Text>
      </main>
    )
  return (
    <main className={styles.root}>
      <button
        type='button'
        className={styles.back}
        disabled={update.isPending || remove.isPending}
        onClick={back}
      >
        <ArrowLeft /> {t('articleTypes.actions.back')}
      </button>
      <PageHeader
        title={query.data.name}
        description={t('articleTypes.edit.description', {
          key: query.data.key,
        })}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <div className={styles.heading}>
            <Title variant='h2' typographySize='extraLarge'>
              {t('articleTypes.form.title')}
            </Title>
            <Text>{t('articleTypes.form.help')}</Text>
          </div>
          <ArticleTypeForm
            defaultValues={values}
            formId='edit-article-type'
            onSubmit={save}
            pending={update.isPending}
          />
        </section>
        <section className={styles.section}>
          <CatalogACLEditor
            catalogId={id}
            draft={draft}
            kind='article-types'
            onDraftChange={setDraft}
            scope='article_type'
          />
        </section>
        <section className={styles.danger}>
          <div className={styles.dangerContent}>
            <div className={styles.heading}>
              <Title variant='h2' typographySize='large'>
                {t('articleTypes.security.title')}
              </Title>
              <Text>{t('articleTypes.security.description')}</Text>
            </div>
            <div className={styles.securityActions}>
              <Button
                appearance='outlined'
                variant='danger'
                onClick={() => setConfirm(true)}
              >
                <Trash2 /> {t('articleTypes.actions.delete')}
              </Button>
            </div>
          </div>
        </section>
      </div>
      <Dialog
        dismissible={!remove.isPending}
        open={confirm}
        onClose={() => {
          setConfirm(false)
          setConfirmationName('')
        }}
        title={t('articleTypes.confirm.delete.title')}
        description={t('articleTypes.confirm.delete.description', {
          name: query.data.name,
        })}
      >
        <div className={styles.confirmName}>
          <Text>{t('articleTypes.confirm.delete.namePrompt')}</Text>
          <InputText
            disabled={remove.isPending}
            value={confirmationName}
            onChange={(event) => setConfirmationName(event.target.value)}
            placeholder={query.data.name}
            aria-label={t('articleTypes.confirm.delete.nameLabel')}
          />
        </div>
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={remove.isPending}
            onClick={() => {
              setConfirm(false)
              setConfirmationName('')
            }}
          >
            {t('articleTypes.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={remove.isPending || confirmationName !== query.data.name}
            onClick={() => void deleteItem()}
          >
            {t('articleTypes.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </main>
  )
}

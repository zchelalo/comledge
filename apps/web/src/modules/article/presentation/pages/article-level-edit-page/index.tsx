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
  useArticleLevelQuery,
  useDeleteArticleLevelMutation,
  useUpdateArticleLevelMutation,
} from '@/modules/article/application/catalogs'
import type { ArticleLevelInput } from '@/modules/article/domain/types'
import { ArticleLevelForm } from '@/modules/article/presentation/components/article-level-form'
import { CatalogACLEditor } from '@/modules/article/presentation/components/catalog-acl-editor'
import { emptyCatalogACLDraft } from '@/modules/article/presentation/components/catalog-acl-editor/types'
import { catalogErrorMessageKey } from '@/modules/article/presentation/utils/catalog-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-level-edit-page.module.css'

export function ArticleLevelEditPage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const { levelKey = '' } = useParams({ strict: false }) as {
    levelKey?: string
  }
  const query = useArticleLevelQuery(levelKey)
  const id = query.data?.id ?? ''
  const update = useUpdateArticleLevelMutation(id)
  const remove = useDeleteArticleLevelMutation()
  const [confirm, setConfirm] = useState(false)
  const [confirmationName, setConfirmationName] = useState('')
  const [draft, setDraft] = useState(emptyCatalogACLDraft)
  const values = useMemo<ArticleLevelInput | undefined>(
    () =>
      query.data
        ? {
            key: query.data.key,
            name: query.data.name,
            description: query.data.description,
            sortOrder: query.data.sortOrder,
          }
        : undefined,
    [query.data],
  )
  const back = () =>
    void navigate({
      to: '/article-levels',
      search: { cursor: undefined, limit: 20, q: undefined },
    })
  const save = async (input: ArticleLevelInput) => {
    try {
      await update.mutateAsync(input)
      toast.success(t('articleLevels.feedback.updated'))
      if (input.key !== levelKey)
        void navigate({
          params: { levelKey: input.key },
          replace: true,
          to: '/article-levels/$levelKey',
        })
    } catch (error) {
      toast.error(t(catalogErrorMessageKey(error, 'articleLevels')))
    }
  }
  const deleteItem = async () => {
    try {
      await remove.mutateAsync(id)
      toast.success(t('articleLevels.feedback.deleted'))
      back()
    } catch (error) {
      toast.error(t(catalogErrorMessageKey(error, 'articleLevels')))
    }
  }
  if (query.isError)
    return (
      <main className={styles.root}>
        <Text role='alert'>{t('articleLevels.feedback.loadFailed')}</Text>
        <Button onClick={back}>{t('articleLevels.actions.back')}</Button>
      </main>
    )
  if (query.isLoading || !query.data || !values)
    return (
      <main className={styles.root}>
        <Text>{t('articleLevels.edit.loading')}</Text>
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
        <ArrowLeft /> {t('articleLevels.actions.back')}
      </button>
      <PageHeader
        title={query.data.name}
        description={t('articleLevels.edit.description', {
          key: query.data.key,
        })}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <div className={styles.heading}>
            <Title variant='h2' typographySize='extraLarge'>
              {t('articleLevels.form.title')}
            </Title>
            <Text>{t('articleLevels.form.help')}</Text>
          </div>
          <ArticleLevelForm
            defaultValues={values}
            formId='edit-article-level'
            onSubmit={save}
            pending={update.isPending}
          />
        </section>
        <section className={styles.section}>
          <CatalogACLEditor
            catalogId={id}
            draft={draft}
            kind='article-levels'
            onDraftChange={setDraft}
            scope='article_level'
          />
        </section>
        <section className={styles.danger}>
          <div className={styles.dangerContent}>
            <div className={styles.heading}>
              <Title variant='h2' typographySize='large'>
                {t('articleLevels.security.title')}
              </Title>
              <Text>{t('articleLevels.security.description')}</Text>
            </div>
            <div className={styles.securityActions}>
              <Button
                appearance='outlined'
                variant='danger'
                onClick={() => setConfirm(true)}
              >
                <Trash2 /> {t('articleLevels.actions.delete')}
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
        title={t('articleLevels.confirm.delete.title')}
        description={t('articleLevels.confirm.delete.description', {
          name: query.data.name,
        })}
      >
        <div className={styles.confirmName}>
          <Text>{t('articleLevels.confirm.delete.namePrompt')}</Text>
          <InputText
            disabled={remove.isPending}
            value={confirmationName}
            onChange={(event) => setConfirmationName(event.target.value)}
            placeholder={query.data.name}
            aria-label={t('articleLevels.confirm.delete.nameLabel')}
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
            {t('articleLevels.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={remove.isPending || confirmationName !== query.data.name}
            onClick={() => void deleteItem()}
          >
            {t('articleLevels.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </main>
  )
}

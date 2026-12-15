import { useNavigate } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Title } from '@/components/atoms/title'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import {
  useCreateArticleTypeMutation,
  useSaveCatalogACLPermissions,
} from '@/modules/article/application/catalogs'
import type { ArticleTypeInput } from '@/modules/article/domain/types'
import { ArticleTypeForm } from '@/modules/article/presentation/components/article-type-form'
import { CatalogACLEditor } from '@/modules/article/presentation/components/catalog-acl-editor'
import { emptyCatalogACLDraft } from '@/modules/article/presentation/components/catalog-acl-editor/types'
import { buildCatalogACLBatches } from '@/modules/article/presentation/utils/catalog-acl-save'
import { catalogErrorMessageKey } from '@/modules/article/presentation/utils/catalog-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-type-create-page.module.css'

export function ArticleTypeCreatePage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const create = useCreateArticleTypeMutation()
  const saveACL = useSaveCatalogACLPermissions('article-types')
  const [draft, setDraft] = useState(emptyCatalogACLDraft)
  const [submitting, setSubmitting] = useState(false)
  const back = () =>
    void navigate({
      to: '/article-types',
      search: { cursor: undefined, limit: 20, q: undefined },
    })
  const submit = async (input: ArticleTypeInput) => {
    let created: { id: string; key: string } | undefined
    setSubmitting(true)
    try {
      created = await create.mutateAsync(input)
      const batches = buildCatalogACLBatches(draft)
      if (batches.length > 0) {
        await saveACL.mutateAsync({ batches, id: created.id })
      }
      toast.success(t('articleTypes.feedback.created'))
      void navigate({
        params: { typeKey: created.key },
        replace: true,
        to: '/article-types/$typeKey',
      })
    } catch (error) {
      if (created) {
        toast.error(t('catalogAcl.partialFailure'))
        void navigate({
          params: { typeKey: created.key },
          replace: true,
          to: '/article-types/$typeKey',
        })
      } else toast.error(t(catalogErrorMessageKey(error, 'articleTypes')))
    } finally {
      setSubmitting(false)
    }
  }
  return (
    <main className={styles.root}>
      <button
        type='button'
        className={styles.back}
        disabled={submitting}
        onClick={back}
      >
        <ArrowLeft /> {t('articleTypes.actions.back')}
      </button>
      <PageHeader
        title={t('articleTypes.create.title')}
        description={t('articleTypes.create.description')}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <Title variant='h2' typographySize='extraLarge'>
            {t('articleTypes.form.title')}
          </Title>
          <ArticleTypeForm
            formId='create-article-type'
            hideSubmit
            onSubmit={submit}
            pending={submitting}
          />
        </section>
        <section className={styles.section} inert={submitting || undefined}>
          <CatalogACLEditor
            draft={draft}
            kind='article-types'
            onDraftChange={setDraft}
            scope='article_type'
          />
        </section>
        <footer className={styles.footer}>
          <Button appearance='outlined' disabled={submitting} onClick={back}>
            {t('articleTypes.actions.cancel')}
          </Button>
          <Button
            form='create-article-type'
            type='submit'
            disabled={submitting}
          >
            {t('articleTypes.actions.create')}
          </Button>
        </footer>
      </div>
    </main>
  )
}

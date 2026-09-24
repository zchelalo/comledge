import { useNavigate } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Title } from '@/components/atoms/title'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import { articleApi } from '@/modules/article/adapters/http'
import { useCreateArticleTypeMutation } from '@/modules/article/application/catalogs'
import type { ArticleTypeInput } from '@/modules/article/domain/types'
import { ArticleTypeForm } from '@/modules/article/presentation/components/article-type-form'
import {
  type CatalogACLDraft,
  CatalogACLEditor,
  emptyCatalogACLDraft,
} from '@/modules/article/presentation/components/catalog-acl-editor'
import { catalogErrorMessageKey } from '@/modules/article/presentation/utils/catalog-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-type-create-page.module.css'

async function saveDraft(id: string, draft: CatalogACLDraft) {
  for (const principalKind of ['users', 'roles'] as const) {
    for (const [principalId, effects] of Object.entries(draft[principalKind])) {
      const grants = Object.entries(effects)
        .filter((entry): entry is [string, 'allow' | 'deny'] =>
          Boolean(entry[1]),
        )
        .map(([permission_id, effect]) => ({ permission_id, effect }))
      for (let index = 0; index < grants.length; index += 32) {
        await articleApi.setCatalogPermissions(
          'article-types',
          id,
          principalKind,
          principalId,
          grants.slice(index, index + 32),
        )
      }
    }
  }
}

export function ArticleTypeCreatePage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const create = useCreateArticleTypeMutation()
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
      await saveDraft(created.id, draft)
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
      <button type='button' className={styles.back} onClick={back}>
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
          />
        </section>
        <section className={styles.section}>
          <CatalogACLEditor
            draft={draft}
            kind='article-types'
            onDraftChange={setDraft}
            scope='article_type'
          />
        </section>
        <footer className={styles.footer}>
          <Button appearance='outlined' onClick={back}>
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

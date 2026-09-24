import { useNavigate } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Title } from '@/components/atoms/title'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import { articleApi } from '@/modules/article/adapters/http'
import { useCreateArticleLevelMutation } from '@/modules/article/application/catalogs'
import type { ArticleLevelInput } from '@/modules/article/domain/types'
import { ArticleLevelForm } from '@/modules/article/presentation/components/article-level-form'
import {
  type CatalogACLDraft,
  CatalogACLEditor,
  emptyCatalogACLDraft,
} from '@/modules/article/presentation/components/catalog-acl-editor'
import { catalogErrorMessageKey } from '@/modules/article/presentation/utils/catalog-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-level-create-page.module.css'

async function saveDraft(id: string, draft: CatalogACLDraft) {
  for (const principalKind of ['users', 'roles'] as const) {
    for (const [principalId, effects] of Object.entries(draft[principalKind])) {
      const grants = Object.entries(effects)
        .filter((entry): entry is [string, 'allow' | 'deny'] =>
          Boolean(entry[1]),
        )
        .map(([permission_id, effect]) => ({ permission_id, effect }))
      for (let index = 0; index < grants.length; index += 32)
        await articleApi.setCatalogPermissions(
          'article-levels',
          id,
          principalKind,
          principalId,
          grants.slice(index, index + 32),
        )
    }
  }
}

export function ArticleLevelCreatePage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const create = useCreateArticleLevelMutation()
  const [draft, setDraft] = useState(emptyCatalogACLDraft)
  const [submitting, setSubmitting] = useState(false)
  const back = () =>
    void navigate({
      to: '/article-levels',
      search: { cursor: undefined, limit: 20, q: undefined },
    })
  const submit = async (input: ArticleLevelInput) => {
    let created: { id: string; key: string } | undefined
    setSubmitting(true)
    try {
      created = await create.mutateAsync(input)
      await saveDraft(created.id, draft)
      toast.success(t('articleLevels.feedback.created'))
      void navigate({
        params: { levelKey: created.key },
        replace: true,
        to: '/article-levels/$levelKey',
      })
    } catch (error) {
      if (created) {
        toast.error(t('catalogAcl.partialFailure'))
        void navigate({
          params: { levelKey: created.key },
          replace: true,
          to: '/article-levels/$levelKey',
        })
      } else toast.error(t(catalogErrorMessageKey(error, 'articleLevels')))
    } finally {
      setSubmitting(false)
    }
  }
  return (
    <main className={styles.root}>
      <button type='button' className={styles.back} onClick={back}>
        <ArrowLeft /> {t('articleLevels.actions.back')}
      </button>
      <PageHeader
        title={t('articleLevels.create.title')}
        description={t('articleLevels.create.description')}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <Title variant='h2' typographySize='extraLarge'>
            {t('articleLevels.form.title')}
          </Title>
          <ArticleLevelForm
            formId='create-article-level'
            hideSubmit
            onSubmit={submit}
          />
        </section>
        <section className={styles.section}>
          <CatalogACLEditor
            draft={draft}
            kind='article-levels'
            onDraftChange={setDraft}
            scope='article_level'
          />
        </section>
        <footer className={styles.footer}>
          <Button appearance='outlined' onClick={back}>
            {t('articleLevels.actions.cancel')}
          </Button>
          <Button
            form='create-article-level'
            type='submit'
            disabled={submitting}
          >
            {t('articleLevels.actions.create')}
          </Button>
        </footer>
      </div>
    </main>
  )
}

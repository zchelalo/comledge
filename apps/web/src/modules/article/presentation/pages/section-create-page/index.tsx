import { useNavigate, useRouterState } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Title } from '@/components/atoms/title'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import { useCreateSectionMutation } from '@/modules/article/application/sections'
import type { SectionInput } from '@/modules/article/domain/types'
import { SectionForm } from '@/modules/article/presentation/components/section-form'
import { sectionErrorMessageKey } from '@/modules/article/presentation/utils/section-errors'
import { toast } from '@/shared/utils/toast'
import styles from './section-create-page.module.css'

export function SectionCreatePage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const parent = useRouterState({
    select: (state) => (state.location.search as { parent?: string }).parent,
  })
  const create = useCreateSectionMutation()
  const defaultValues = useMemo<SectionInput>(
    () => ({
      parentId: parent ?? null,
      name: '',
      slug: '',
      description: '',
      sortOrder: 0,
    }),
    [parent],
  )
  const back = () =>
    void navigate({
      to: '/sections',
      search: { cursor: undefined, limit: 20, q: undefined },
    })
  const submit = async (input: SectionInput) => {
    try {
      const section = await create.mutateAsync(input)
      void navigate({
        params: { sectionSlug: section.slug },
        replace: true,
        to: '/sections/$sectionSlug',
      })
    } catch (error) {
      toast.error(t(sectionErrorMessageKey(error)))
    }
  }

  return (
    <main className={styles.root}>
      <button
        type='button'
        className={styles.back}
        disabled={create.isPending}
        onClick={back}
      >
        <ArrowLeft /> {t('sections.actions.back')}
      </button>
      <PageHeader
        title={t('sections.create.title')}
        description={t('sections.create.description')}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <Title variant='h2' typographySize='extraLarge'>
            {t('sections.form.title')}
          </Title>
          <SectionForm
            defaultValues={defaultValues}
            formId='create-section'
            hideSubmit
            onSubmit={submit}
            pending={create.isPending}
          />
        </section>
        <footer className={styles.footer}>
          <Button
            appearance='outlined'
            disabled={create.isPending}
            onClick={back}
          >
            {t('sections.actions.cancel')}
          </Button>
          <Button
            form='create-section'
            type='submit'
            disabled={create.isPending}
          >
            {t('sections.actions.create')}
          </Button>
        </footer>
      </div>
    </main>
  )
}

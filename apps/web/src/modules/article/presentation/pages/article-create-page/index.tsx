import { useNavigate } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import {
  useCreatableArticleTypeSelectOptions,
  useCreateArticleMutation,
} from '@/modules/article/application/articles'
import type { ArticleInput } from '@/modules/article/domain/types'
import { ArticleForm } from '@/modules/article/presentation/components/article-form'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'
import { toast } from '@/shared/utils/toast'
import styles from './article-create-page.module.css'

export function ArticleCreatePage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const create = useCreateArticleMutation()
  const types = useCreatableArticleTypeSelectOptions()
  const [hasOpenedForm, setHasOpenedForm] = useState(false)

  const available =
    !types.isLoading && !types.isError && types.options.length > 0
  const unavailable =
    !types.isLoading && !types.isError && types.options.length === 0

  useEffect(() => {
    if (available) setHasOpenedForm(true)
  }, [available])

  useEffect(() => {
    // Only deny entry before the form is open. Once editing started, a failed
    // or empty refresh keeps the draft mounted instead of redirecting.
    if (!hasOpenedForm && unavailable) {
      void navigate({
        to: '/articles',
        search: emptyArticleSearch(),
        replace: true,
      })
    }
  }, [hasOpenedForm, navigate, unavailable])

  const save = async (input: ArticleInput) => {
    try {
      const article = await create.mutateAsync(input)
      toast.success(t('articles.feedback.created'))
      void navigate({
        to: '/articles/$articleSlug',
        params: { articleSlug: article.slug },
      })
    } catch (error) {
      toast.error(t(articleErrorMessageKey(error)))
    }
  }

  if (!hasOpenedForm && types.isLoading) {
    return (
      <main className={styles.root}>
        <PageHeader
          title={t('articles.create.title')}
          description={t('articles.create.description')}
        />
        <section className={styles.content}>
          <Text>{t('articles.select.loading')}</Text>
        </section>
      </main>
    )
  }
  if (!hasOpenedForm && types.isError) {
    return (
      <main className={styles.root}>
        <PageHeader
          title={t('articles.create.title')}
          description={t('articles.create.description')}
        />
        <section className={styles.content}>
          <Text>{t('articles.select.error')}</Text>
          <Button appearance='outlined' onClick={() => void types.refetch()}>
            {t('articles.select.retry')}
          </Button>
        </section>
      </main>
    )
  }
  if (!hasOpenedForm && unavailable) {
    return null
  }
  return (
    <main className={styles.root}>
      <PageHeader
        title={t('articles.create.title')}
        description={t('articles.create.description')}
      />
      <section className={styles.content}>
        {types.isError ? (
          <div className={styles.notice} role='alert'>
            <Text>{t('articles.create.availabilityError')}</Text>
            <Button appearance='outlined' onClick={() => void types.refetch()}>
              {t('articles.select.retry')}
            </Button>
          </div>
        ) : null}
        {unavailable ? (
          <div className={styles.notice} role='status'>
            <Text>{t('articles.create.availabilityEmpty')}</Text>
          </div>
        ) : null}
        <ArticleForm
          onSubmit={save}
          pending={create.isPending}
          availabilityConfirmed={available}
        />
      </section>
    </main>
  )
}

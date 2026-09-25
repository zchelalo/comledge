import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import { useCreateArticleMutation } from '@/modules/article/application/articles'
import type { ArticleInput } from '@/modules/article/domain/types'
import { ArticleForm } from '@/modules/article/presentation/components/article-form'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { toast } from '@/shared/utils/toast'
import styles from './article-create-page.module.css'

export function ArticleCreatePage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const create = useCreateArticleMutation()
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
  return (
    <main className={styles.root}>
      <PageHeader
        title={t('articles.create.title')}
        description={t('articles.create.description')}
      />
      <section className={styles.content}>
        <ArticleForm onSubmit={save} pending={create.isPending} />
      </section>
    </main>
  )
}

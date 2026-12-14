import { useNavigate } from '@tanstack/react-router'
import { FileUp } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { PageHeader } from '@/components/molecules/page-header'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'
import { Namespace } from '@/i18n/namespace'
import { useCreatableArticleTypeSelectOptions } from '@/modules/article/application/article-options'
import { ArticleForm } from '@/modules/article/presentation/components/article-form'
import type { ArticleFormHandle } from '@/modules/article/presentation/components/article-form/types'
import { SectionsButton } from '@/modules/article/presentation/components/sections-button'
import { CreateAttemptNotices } from '@/modules/article/presentation/pages/article-create-page/create-attempt-notices'
import { useCreateArticleAttempt } from '@/modules/article/presentation/pages/article-create-page/use-create-article-attempt'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'
import { useCurrentUserQuery } from '@/modules/user/application/current-user'
import styles from './article-create-page.module.css'

export function ArticleCreatePage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const types = useCreatableArticleTypeSelectOptions()
  const currentUser = useCurrentUserQuery()
  const formRef = useRef<ArticleFormHandle>(null)
  const [hasOpenedForm, setHasOpenedForm] = useState(false)
  const {
    cleanupWarning,
    inFlight,
    leavePartial,
    manualCheck,
    partial,
    pending,
    recovered,
    resultUnavailable,
    runSave,
    save,
    uncertain,
  } = useCreateArticleAttempt({
    actorId: currentUser.data?.id,
    formRef,
  })

  const available =
    !types.isLoading && !types.isError && types.options.length > 0
  const unavailable =
    !types.isLoading && !types.isError && types.options.length === 0
  const locked =
    partial !== null ||
    uncertain ||
    resultUnavailable ||
    manualCheck ||
    recovered
  const checkArticles = () =>
    void navigate({
      to: '/articles',
      search: emptyArticleSearch(),
    })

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

  if (!hasOpenedForm && types.isLoading) {
    return (
      <main className={styles.root}>
        <PageHeader
          title={t('articles.create.title')}
          description={t('articles.create.description')}
          actions={
            <div className={styles.headerActions}>
              <SectionsButton />
            </div>
          }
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
          actions={
            <div className={styles.headerActions}>
              <SectionsButton />
            </div>
          }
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
        actions={
          <div className={styles.headerActions}>
            <SectionsButton />
            <RowActionsMenu label={t('articles.actions.more')}>
              <button
                type='button'
                role='menuitem'
                disabled={locked || inFlight}
                onClick={() => formRef.current?.openImport()}
              >
                <FileUp /> {t('articles.import.action')}
              </button>
            </RowActionsMenu>
          </div>
        }
      />
      <section className={styles.content}>
        <CreateAttemptNotices
          cleanupWarning={cleanupWarning}
          inFlight={inFlight}
          manualCheck={manualCheck}
          onCheckArticles={checkArticles}
          onLeavePartial={() => void leavePartial()}
          partial={partial}
          recovered={recovered}
          resultUnavailable={resultUnavailable}
          uncertain={uncertain}
        />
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
          ref={formRef}
          onSubmit={save}
          onRetry={() => void runSave()}
          pending={pending || inFlight}
          availabilityConfirmed={available}
          locked={locked}
          retrying={locked}
        />
      </section>
    </main>
  )
}

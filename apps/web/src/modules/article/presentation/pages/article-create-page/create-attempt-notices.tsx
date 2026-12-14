import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Namespace } from '@/i18n/namespace'
import styles from '@/modules/article/presentation/pages/article-create-page/article-create-page.module.css'

export function CreateAttemptNotices({
  cleanupWarning,
  inFlight,
  manualCheck,
  onCheckArticles,
  onLeavePartial,
  partial,
  recovered,
  resultUnavailable,
  uncertain,
}: {
  cleanupWarning: boolean
  inFlight: boolean
  manualCheck: boolean
  onCheckArticles: () => void
  onLeavePartial: () => void
  partial: { id: string; slug: string } | null
  recovered: boolean
  resultUnavailable: boolean
  uncertain: boolean
}) {
  const { t } = useTranslation(Namespace.Article)
  return (
    <>
      {partial ? (
        <div className={styles.notice} role='alert'>
          <Text>{t('articles.create.partial')}</Text>
          <Button
            appearance='outlined'
            disabled={inFlight}
            onClick={onLeavePartial}
          >
            {t('articles.create.continueWithoutImages')}
          </Button>
        </div>
      ) : null}
      {uncertain ? (
        <div className={styles.notice} role='alert'>
          <Text>{t('articles.create.uncertain')}</Text>
        </div>
      ) : null}
      {resultUnavailable ? (
        <div className={styles.notice} role='alert'>
          <Text>{t('articles.create.resultUnavailable')}</Text>
          <Button
            appearance='outlined'
            disabled={inFlight}
            onClick={onCheckArticles}
          >
            {t('articles.create.resultUnavailableAction')}
          </Button>
        </div>
      ) : null}
      {manualCheck ? (
        <div className={styles.notice} role='alert'>
          <Text>{t('articles.create.manualCheck')}</Text>
          <Button
            appearance='outlined'
            disabled={inFlight}
            onClick={onCheckArticles}
          >
            {t('articles.create.manualCheckAction')}
          </Button>
        </div>
      ) : null}
      {recovered ? (
        <div className={styles.notice} role='alert'>
          <Text>{t('articles.create.recovered')}</Text>
        </div>
      ) : null}
      {cleanupWarning ? (
        <div className={styles.notice} role='alert'>
          <Text>{t('articles.create.cleanupFailed')}</Text>
        </div>
      ) : null}
    </>
  )
}

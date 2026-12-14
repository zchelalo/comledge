import { ExternalLink, Plus, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import type { ArticleExternalLink } from '@/modules/article/domain/types'
import styles from '@/modules/article/presentation/components/article-resources/article-resources.module.css'

function linkHost(value: string) {
  try {
    return new URL(value).host
  } catch {
    return value
  }
}

type LinksQuery = {
  fetchNextPage: () => Promise<unknown>
  hasNextPage?: boolean
  isError: boolean
  isFetchingNextPage: boolean
  isLoading: boolean
  refetch: () => Promise<unknown>
}

export function LinksPanel({
  canEdit,
  externalLinks,
  headingId,
  linkAddRef,
  links,
  onAttach,
  onDeleteLink,
  sectionRef,
}: {
  canEdit: boolean
  externalLinks: ArticleExternalLink[]
  headingId: string
  linkAddRef: React.RefObject<HTMLButtonElement | null>
  links: LinksQuery
  onAttach: () => void
  onDeleteLink: (link: ArticleExternalLink) => void
  sectionRef: React.RefObject<HTMLElement | null>
}) {
  const { t } = useTranslation(Namespace.Article)
  return (
    <section
      ref={sectionRef}
      className={styles.panel}
      aria-labelledby={`${headingId}-links`}
    >
      <div className={styles.panelHeader}>
        <Title id={`${headingId}-links`} variant='h3' typographySize='large'>
          {t('articles.resources.links.title')}
        </Title>
        {canEdit ? (
          <Button
            ref={linkAddRef}
            className={styles.addButton}
            variant='ghost'
            aria-label={t('articles.resources.links.attach')}
            title={t('articles.resources.links.attach')}
            onClick={onAttach}
          >
            <Plus aria-hidden='true' />
          </Button>
        ) : null}
      </div>
      {links.isLoading ? (
        <Text className={styles.empty}>{t('articles.resources.loading')}</Text>
      ) : links.isError ? (
        <div className={styles.error} role='alert'>
          <Text>{t('articles.resources.loadError')}</Text>
          <Button appearance='outlined' onClick={() => void links.refetch()}>
            {t('articles.resources.retry')}
          </Button>
        </div>
      ) : externalLinks.length === 0 ? (
        <Text className={styles.empty}>
          {t('articles.resources.links.empty')}
        </Text>
      ) : (
        <ul className={styles.list}>
          {externalLinks.map((link) => (
            <li key={link.id} className={styles.item}>
              <div className={styles.itemMain}>
                <span className={styles.icon}>
                  <ExternalLink aria-hidden='true' />
                </span>
                <div className={styles.itemText}>
                  <a
                    className={styles.link}
                    href={link.url}
                    target='_blank'
                    rel='noopener noreferrer'
                    aria-label={t('articles.resources.links.open', {
                      name: link.label,
                    })}
                  >
                    {link.label}
                  </a>
                  <Text className={styles.meta} typographySize='small'>
                    {linkHost(link.url)}
                  </Text>
                </div>
              </div>
              {canEdit ? (
                <div className={styles.itemActions}>
                  <button
                    type='button'
                    className={styles.iconButton}
                    aria-label={t('articles.resources.links.delete', {
                      name: link.label,
                    })}
                    title={t('articles.resources.links.delete', {
                      name: link.label,
                    })}
                    onClick={() => onDeleteLink(link)}
                  >
                    <Trash2 aria-hidden='true' />
                  </button>
                </div>
              ) : null}
            </li>
          ))}
        </ul>
      )}
      {links.hasNextPage ? (
        <Button
          appearance='outlined'
          disabled={links.isFetchingNextPage}
          onClick={() => void links.fetchNextPage()}
        >
          {t('articles.resources.loadMore')}
        </Button>
      ) : null}
    </section>
  )
}

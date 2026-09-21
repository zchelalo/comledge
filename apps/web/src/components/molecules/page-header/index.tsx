import type { ReactNode } from 'react'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import styles from '@/components/molecules/page-header/page-header.module.css'

export function PageHeader({
  actions,
  description,
  title,
}: {
  actions?: ReactNode
  description: string
  title: string
}) {
  return (
    <header className={styles.root}>
      <div className={styles.copy}>
        <div className={styles.marker} aria-hidden='true' />
        <Title typographySize='extraLarge3' typographyWeight='bold'>
          {title}
        </Title>
        <Text className={styles.description}>{description}</Text>
      </div>
      {actions ? <div className={styles.actions}>{actions}</div> : null}
    </header>
  )
}

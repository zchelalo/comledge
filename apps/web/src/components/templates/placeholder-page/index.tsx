import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import styles from '@/components/templates/placeholder-page/placeholder-page.module.css'

export function PlaceholderPage({
  description,
  title,
}: {
  description: string
  title: string
}) {
  return (
    <main className={styles.root}>
      <div className={styles.marker} aria-hidden='true' />
      <Title typographySize='extraLarge3' typographyWeight='bold'>
        {title}
      </Title>
      <Text className={styles.description} typographySize='large'>
        {description}
      </Text>
    </main>
  )
}

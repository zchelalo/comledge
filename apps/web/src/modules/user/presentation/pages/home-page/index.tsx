import { useTranslation } from 'react-i18next'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import { useCurrentUserQuery } from '@/modules/user/application/current-user'
import type { User } from '@/modules/user/domain/types'
import styles from '@/modules/user/presentation/pages/home-page/home-page.module.css'

export function getUserDisplayName(
  user: Pick<User, 'display_name' | 'email'> | undefined,
) {
  return user?.display_name.trim() || user?.email || ''
}

export function HomePage() {
  const { t } = useTranslation(Namespace.Common)
  const { data } = useCurrentUserQuery()
  const displayName = getUserDisplayName(data)

  return (
    <main className={styles.root}>
      <Title typographySize='extraLarge3' typographyWeight='bold'>
        {t('welcomeTitle', { name: displayName })}
      </Title>
      <Text typographySize='large' className={styles.description}>
        {t('welcomeDescription')}
      </Text>
    </main>
  )
}

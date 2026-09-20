import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Box } from '@/components/atoms/box'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import styles from '@/components/templates/auth-layout/auth-layout.module.css'
import { Namespace } from '@/i18n/namespace'

export function AuthLayout({
  title,
  description,
  children,
}: {
  title: string
  description: string
  children: ReactNode
}) {
  const { t } = useTranslation(Namespace.Common)

  return (
    <Box variant='main' className={styles.root}>
      <Box variant='section' className={styles.content}>
        <Box className={styles.hero}>
          <div className={styles.heroBrand}>
            <span className={styles.brandDot} aria-hidden='true' />
            <Text variant='span' typographyWeight='medium'>
              {t('appName')}
            </Text>
          </div>
          <div className={styles.heroCopy}>
            <Title typographySize='extraLarge4' typographyWeight='bold'>
              {title}
            </Title>
            <Text typographySize='large'>{description}</Text>
          </div>
          <div className={styles.heroRule} aria-hidden='true' />
        </Box>
        <Box controlSurface='onSurface' className={styles.formPanel}>
          <div className={styles.mobileBrand}>
            <span className={styles.brandDot} aria-hidden='true' />
            <Text variant='span' typographyWeight='medium'>
              {t('appName')}
            </Text>
          </div>
          <div className={styles.formContent}>{children}</div>
        </Box>
      </Box>
    </Box>
  )
}

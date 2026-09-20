import styles from '@/components/atoms/control-surface/control-surface.module.css'

export type ControlSurface = 'onBackground' | 'onSurface' | 'onTinted'

const classBySurface = {
  onBackground: styles.onBackground,
  onSurface: styles.onSurface,
  onTinted: styles.onTinted,
} as const

export function controlSurfaceClassName(surface?: ControlSurface) {
  return surface ? classBySurface[surface] : undefined
}

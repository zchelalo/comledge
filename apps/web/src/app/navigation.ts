import {
  FileText,
  FolderTree,
  House,
  Layers3,
  type LucideIcon,
  Shapes,
  ShieldCheck,
  Users,
} from 'lucide-react'
import { Capability, hasCapability } from '@/modules/user/domain/capabilities'

export type NavigationItemDefinition = {
  capability?: Capability
  icon: LucideIcon
  labelKey: string
  to: string
}

export type NavigationGroupDefinition = {
  labelKey: string
  items: readonly NavigationItemDefinition[]
}

export const navigationGroups = [
  {
    labelKey: 'navigationMain',
    items: [
      { icon: House, labelKey: 'home', to: '/' },
      { icon: FileText, labelKey: 'articles', to: '/articles' },
    ],
  },
  {
    labelKey: 'navigationAdministration',
    items: [
      {
        capability: Capability.UserManage,
        icon: Users,
        labelKey: 'users',
        to: '/users',
      },
      {
        capability: Capability.RoleManage,
        icon: ShieldCheck,
        labelKey: 'roles',
        to: '/roles',
      },
      {
        capability: Capability.SectionManage,
        icon: FolderTree,
        labelKey: 'sections',
        to: '/sections',
      },
      {
        capability: Capability.ArticleTypeManage,
        icon: Shapes,
        labelKey: 'articleTypes',
        to: '/article-types',
      },
      {
        capability: Capability.ArticleLevelManage,
        icon: Layers3,
        labelKey: 'articleLevels',
        to: '/article-levels',
      },
    ],
  },
] as const satisfies readonly NavigationGroupDefinition[]

export function filterNavigation(
  groups: readonly NavigationGroupDefinition[],
  capabilities: readonly string[] | undefined,
) {
  return groups
    .map((group) => ({
      ...group,
      items: group.items.filter(
        (item) =>
          !item.capability || hasCapability(capabilities, item.capability),
      ),
    }))
    .filter((group) => group.items.length > 0)
}

export function isNavigationItemActive(pathname: string, to: string) {
  if (to === '/') return pathname === '/'
  return pathname === to || pathname.startsWith(`${to}/`)
}

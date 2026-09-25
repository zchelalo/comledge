import { Link } from '@tanstack/react-router'
import { ChevronRight } from 'lucide-react'
import styles from './breadcrumbs.module.css'

export type BreadcrumbItem = {
  label: string
  to?: string
  search?: Record<string, unknown>
}

export function Breadcrumbs({
  items,
  label,
}: {
  items: BreadcrumbItem[]
  label: string
}) {
  return (
    <nav className={styles.root} aria-label={label}>
      <ol>
        {items.map((item, index) => (
          <li key={`${item.label}-${index.toString()}`}>
            {index > 0 ? <ChevronRight aria-hidden='true' /> : null}
            {item.to ? (
              <Link to={item.to} search={item.search}>
                {item.label}
              </Link>
            ) : (
              <span aria-current='page'>{item.label}</span>
            )}
          </li>
        ))}
      </ol>
    </nav>
  )
}

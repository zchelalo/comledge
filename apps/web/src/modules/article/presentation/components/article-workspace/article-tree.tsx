import { Link } from '@tanstack/react-router'
import { ChevronDown, ChevronRight } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Namespace } from '@/i18n/namespace'
import type { Section } from '@/modules/article/domain/types'
import { ArticlePages } from '@/modules/article/presentation/components/article-workspace/article-tree-results'
import styles from '@/modules/article/presentation/components/article-workspace/article-workspace.module.css'
import {
  type ArticleSearch,
  emptyArticleSearch,
} from '@/modules/article/presentation/utils/article-search'

export function SectionNode({
  section,
  sectionsByParent,
  activeSections,
  activeSectionId,
  activeSlug,
  activeTitle,
  articleTypeId,
  articleLevelId,
  onNavigate,
}: {
  section: Section
  sectionsByParent: Map<string, Section[]>
  activeSections: Set<string>
  activeSectionId?: string
  activeSlug?: string
  activeTitle?: string
  articleTypeId?: string
  articleLevelId?: string
  onNavigate: () => void
}) {
  const [expanded, setExpanded] = useState(false)
  const [loadArticles, setLoadArticles] = useState(false)
  useEffect(() => {
    if (activeSections.has(section.id)) setExpanded(true)
  }, [activeSections, section.id])
  const nested = sectionsByParent.get(section.id) ?? []
  return (
    <div className={styles.node}>
      <TreeSectionRow
        active={section.id === activeSectionId}
        expanded={expanded}
        label={section.name}
        search={{
          ...emptyArticleSearch(),
          sectionId: section.id,
          articleTypeId,
          articleLevelId,
        }}
        onNavigate={onNavigate}
        onToggle={() => {
          if (!expanded) setLoadArticles(true)
          setExpanded((value) => !value)
        }}
      />
      {expanded ? (
        <div className={styles.children}>
          {nested.map((child) => (
            <SectionNode
              key={child.id}
              section={child}
              sectionsByParent={sectionsByParent}
              activeSections={activeSections}
              activeSectionId={activeSectionId}
              activeSlug={activeSlug}
              activeTitle={activeTitle}
              articleTypeId={articleTypeId}
              articleLevelId={articleLevelId}
              onNavigate={onNavigate}
            />
          ))}
          {loadArticles || section.id === activeSectionId ? (
            <ArticlePages
              sectionId={section.id}
              activeSlug={activeSlug}
              activeTitle={
                section.id === activeSectionId ? activeTitle : undefined
              }
              articleTypeId={articleTypeId}
              articleLevelId={articleLevelId}
              onNavigate={onNavigate}
            />
          ) : null}
        </div>
      ) : null}
    </div>
  )
}

export function ArticleBranch({
  label,
  sectionId,
  initiallyExpanded = false,
  active = false,
  activeSlug,
  activeTitle,
  articleTypeId,
  articleLevelId,
  onNavigate,
}: {
  label: string
  sectionId: string
  initiallyExpanded?: boolean
  active?: boolean
  activeSlug?: string
  activeTitle?: string
  articleTypeId?: string
  articleLevelId?: string
  onNavigate: () => void
}) {
  const [expanded, setExpanded] = useState(initiallyExpanded)
  useEffect(() => {
    if (initiallyExpanded) setExpanded(true)
  }, [initiallyExpanded])
  return (
    <div className={styles.node}>
      <TreeSectionRow
        active={active}
        expanded={expanded}
        label={label}
        search={{
          ...emptyArticleSearch(),
          sectionId,
          articleTypeId,
          articleLevelId,
        }}
        onNavigate={() => {
          setExpanded(true)
          onNavigate()
        }}
        onToggle={() => setExpanded((value) => !value)}
      />
      {expanded ? (
        <div className={styles.children}>
          <ArticlePages
            sectionId={sectionId}
            activeSlug={activeSlug}
            activeTitle={activeTitle}
            articleTypeId={articleTypeId}
            articleLevelId={articleLevelId}
            onNavigate={onNavigate}
          />
        </div>
      ) : null}
    </div>
  )
}

function TreeSectionRow({
  active,
  expanded,
  label,
  onNavigate,
  onToggle,
  search,
}: {
  active: boolean
  expanded: boolean
  label: string
  onNavigate: () => void
  onToggle: () => void
  search: ArticleSearch
}) {
  const { t } = useTranslation(Namespace.Article)
  return (
    <div className={styles.sectionRow}>
      <button
        className={styles.expandButton}
        type='button'
        aria-expanded={expanded}
        aria-label={t(
          expanded
            ? 'articles.workspace.collapse'
            : 'articles.workspace.expand',
          { name: label },
        )}
        onClick={onToggle}
      >
        {expanded ? <ChevronDown /> : <ChevronRight />}
      </button>
      <Link
        className={styles.sectionLink}
        to='/articles'
        search={search}
        aria-current={active ? 'page' : undefined}
        onClick={onNavigate}
      >
        {label}
      </Link>
    </div>
  )
}

import { useNavigate } from '@tanstack/react-router'
import { ChevronDown, ChevronRight } from 'lucide-react'
import { useEffect, useState } from 'react'
import type { Section } from '@/modules/article/domain/types'
import { ArticlePages } from '@/modules/article/presentation/components/article-workspace/article-tree-results'
import styles from '@/modules/article/presentation/components/article-workspace/article-workspace.module.css'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'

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
  const navigate = useNavigate()
  const [expanded, setExpanded] = useState(false)
  const [loadArticles, setLoadArticles] = useState(false)
  useEffect(() => {
    if (activeSections.has(section.id)) setExpanded(true)
  }, [activeSections, section.id])
  const nested = sectionsByParent.get(section.id) ?? []
  return (
    <div className={styles.node}>
      <TreeSectionRow
        expanded={expanded}
        label={section.name}
        onToggle={() => {
          if (!expanded) setLoadArticles(true)
          setExpanded((value) => !value)
        }}
        onSelect={() => {
          setExpanded(true)
          setLoadArticles(true)
          onNavigate()
          void navigate({
            to: '/articles',
            search: {
              ...emptyArticleSearch(),
              sectionId: section.id,
              articleTypeId,
              articleLevelId,
            },
          })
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
  activeSlug,
  activeTitle,
  articleTypeId,
  articleLevelId,
  onNavigate,
}: {
  label: string
  sectionId: string
  initiallyExpanded?: boolean
  activeSlug?: string
  activeTitle?: string
  articleTypeId?: string
  articleLevelId?: string
  onNavigate: () => void
}) {
  const [expanded, setExpanded] = useState(initiallyExpanded)
  const navigate = useNavigate()
  useEffect(() => {
    if (initiallyExpanded) setExpanded(true)
  }, [initiallyExpanded])
  return (
    <div className={styles.node}>
      <TreeSectionRow
        expanded={expanded}
        label={label}
        onToggle={() => setExpanded((value) => !value)}
        onSelect={() => {
          setExpanded(true)
          onNavigate()
          void navigate({
            to: '/articles',
            search: {
              ...emptyArticleSearch(),
              sectionId,
              articleTypeId,
              articleLevelId,
            },
          })
        }}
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
  expanded,
  label,
  onSelect,
  onToggle,
}: {
  expanded: boolean
  label: string
  onSelect: () => void
  onToggle: () => void
}) {
  return (
    <div className={styles.sectionRow}>
      <button
        className={styles.expandButton}
        type='button'
        aria-expanded={expanded}
        aria-label={label}
        onClick={onToggle}
      >
        {expanded ? <ChevronDown /> : <ChevronRight />}
      </button>
      <button className={styles.sectionLink} type='button' onClick={onSelect}>
        {label}
      </button>
    </div>
  )
}

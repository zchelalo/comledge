import type { JSONContent } from '@tiptap/react'
import type { MarkdownParseResult } from '@/components/organisms/rich-text-editor'
import { getAppLanguage } from '@/i18n'
import { formatFileSize } from '@/modules/article/presentation/utils/attachments'

export const markdownImportMaxBytes = 2 * 1024 * 1024

export type MarkdownImportFailure = {
  key: string
  options?: Record<string, string | number>
}

export class MarkdownImportError extends Error {
  readonly failure: MarkdownImportFailure

  constructor(failure: MarkdownImportFailure) {
    super(failure.key)
    this.name = 'MarkdownImportError'
    this.failure = failure
  }
}

export type PreparedMarkdownImport = {
  title: string
  slug: string
  document: JSONContent
  documentWithoutTitle: JSONContent
}

const uuidPattern =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export function hasMarkdownExtension(filename: string): boolean {
  return /\.(md|markdown)$/i.test(filename)
}

export function markdownHasFrontmatter(markdown: string): boolean {
  return /^\uFEFF?---[ \t]*\r?\n[\s\S]*?\r?\n(?:---|\.\.\.)[ \t]*(?:\r?\n|$)/.test(
    markdown,
  )
}

export function titleFromFilename(filename: string): string {
  return filename
    .replace(/\.[^./\\]*$/, '')
    .replace(/[_-]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

export function slugFromFilename(filename: string): string {
  const slug = titleFromFilename(filename)
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 100)
    .replace(/-+$/g, '')
  if (!slug || slug === 'new' || uuidPattern.test(slug)) return ''
  return slug
}

export function formatBytes(bytes: number): string {
  return formatFileSize(bytes, getAppLanguage())
}

export function extractLeadingTitle(json: JSONContent): {
  json: JSONContent
  title: string
} {
  const content = Array.isArray(json.content) ? json.content : []
  const first = content[0]
  if (first?.type !== 'heading' || first.attrs?.level !== 1) {
    return { json, title: '' }
  }
  const title = nodeText(first).trim()
  if (!title) return { json, title: '' }
  return { json: { ...json, content: content.slice(1) }, title }
}

export async function readMarkdownFile(file: File): Promise<string> {
  if (!hasMarkdownExtension(file.name)) {
    throw new MarkdownImportError({ key: 'articles.import.invalidType' })
  }
  if (file.size > markdownImportMaxBytes) {
    throw new MarkdownImportError({
      key: 'articles.import.tooLarge',
      options: { size: formatBytes(markdownImportMaxBytes) },
    })
  }
  let markdown: string
  try {
    markdown = await readFileText(file)
  } catch {
    throw new MarkdownImportError({ key: 'articles.import.unreadable' })
  }
  if (markdown.includes('\uFFFD')) {
    throw new MarkdownImportError({ key: 'articles.import.unreadable' })
  }
  if (!markdown.trim()) {
    throw new MarkdownImportError({ key: 'articles.import.empty' })
  }
  return markdown
}

export async function prepareMarkdownImport(
  file: File,
  parseMarkdown: (markdown: string) => MarkdownParseResult,
): Promise<PreparedMarkdownImport> {
  const markdown = await readMarkdownFile(file)
  if (markdownHasFrontmatter(markdown)) {
    throw new MarkdownImportError({ key: 'articles.import.frontmatter' })
  }
  const result = parseMarkdown(markdown)
  if (result.status === 'images') {
    throw new MarkdownImportError({ key: 'articles.import.images' })
  }
  if (result.status === 'failed') {
    throw new MarkdownImportError({ key: 'articles.import.convertFailed' })
  }
  const { json: documentWithoutTitle, title: headingTitle } =
    extractLeadingTitle(result.document)
  return {
    document: result.document,
    documentWithoutTitle,
    slug: slugFromFilename(file.name),
    title: headingTitle || titleFromFilename(file.name),
  }
}

function readFileText(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () =>
      resolve(typeof reader.result === 'string' ? reader.result : '')
    reader.onerror = () => reject(reader.error ?? new Error('read failed'))
    reader.readAsText(file)
  })
}

function nodeText(node: JSONContent): string {
  if (typeof node.text === 'string') return node.text
  return (node.content ?? []).map(nodeText).join('')
}

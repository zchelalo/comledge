import { readArticleExport } from '@/modules/article/application/articles'
import { resolveArticleFileUrl } from '@/modules/article/application/files'
import type { ServerArticleExportFormat } from '@/modules/article/domain/types'

// Browser-only downloads live in the presentation layer. The application layer
// supplies the payload or the URL; nothing here talks to the API.

function clickDownload(href: string, filename?: string) {
  const anchor = document.createElement('a')
  anchor.href = href
  anchor.rel = 'noopener noreferrer'
  if (filename) anchor.download = filename
  anchor.click()
}

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  try {
    clickDownload(url, filename)
  } finally {
    URL.revokeObjectURL(url)
  }
}

export async function downloadArticle(
  id: string,
  format: ServerArticleExportFormat,
) {
  const { blob, filename } = await readArticleExport(id, format)
  downloadBlob(blob, filename)
}

export function downloadMarkdownArticle(
  slug: string,
  title: string,
  markdown: string,
) {
  const content = `# ${title}\n\n${markdown}`.trimEnd()
  downloadBlob(
    new Blob([content], { type: 'text/markdown;charset=utf-8' }),
    `${slug}.md`,
  )
}

export async function downloadArticleAttachment(
  articleId: string,
  fileId: string,
) {
  clickDownload(await resolveArticleFileUrl(articleId, fileId))
}

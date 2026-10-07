import { describe, expect, it } from 'vitest'
import {
  extractLeadingTitle,
  hasMarkdownExtension,
  MarkdownImportError,
  markdownHasFrontmatter,
  prepareMarkdownImport,
  readMarkdownFile,
  slugFromFilename,
  titleFromFilename,
} from '@/modules/article/presentation/utils/markdown-import'

function markdownFile(name: string, content: string) {
  return new File([content], name, { type: 'text/markdown' })
}

describe('markdown import helpers', () => {
  it('accepts only markdown extensions', () => {
    expect(hasMarkdownExtension('guide.md')).toBe(true)
    expect(hasMarkdownExtension('guide.MARKDOWN')).toBe(true)
    expect(hasMarkdownExtension('guide.txt')).toBe(false)
    expect(hasMarkdownExtension('guide')).toBe(false)
  })

  it('detects frontmatter only when it opens the document', () => {
    expect(markdownHasFrontmatter('---\ntitle: Hi\n---\nBody')).toBe(true)
    expect(markdownHasFrontmatter('\uFEFF---\ntitle: Hi\n---\nBody')).toBe(true)
    expect(markdownHasFrontmatter('# Title\n\n---\nBody')).toBe(false)
  })

  it('derives title and slug from a filename', () => {
    expect(titleFromFilename('my-guide_v2.md')).toBe('my guide v2')
    expect(slugFromFilename('My Guide_v2.md')).toBe('my-guide-v2')
    expect(slugFromFilename('acción.md')).toBe('accion')
    expect(slugFromFilename('.md')).toBe('')
    expect(slugFromFilename('new.md')).toBe('')
  })

  it('promotes a leading H1 to the title and removes it from the body', () => {
    const parsed = {
      type: 'doc',
      content: [
        {
          type: 'heading',
          attrs: { level: 1 },
          content: [{ type: 'text', text: 'Imported title' }],
        },
        { type: 'paragraph', content: [{ type: 'text', text: 'Body' }] },
      ],
    }
    const result = extractLeadingTitle(parsed)
    expect(result.title).toBe('Imported title')
    expect(result.json.content).toHaveLength(1)
    expect(result.json.content?.[0]?.type).toBe('paragraph')
  })

  it('keeps the document when there is no leading H1', () => {
    const parsed = {
      type: 'doc',
      content: [
        {
          type: 'heading',
          attrs: { level: 2 },
          content: [{ type: 'text', text: 'Section' }],
        },
      ],
    }
    const result = extractLeadingTitle(parsed)
    expect(result.title).toBe('')
    expect(result.json).toBe(parsed)
  })

  it('rejects a file that is not valid UTF-8', async () => {
    const file = new File([new Uint8Array([0x80])], 'guide.md', {
      type: 'text/markdown',
    })
    await expect(readMarkdownFile(file)).rejects.toMatchObject({
      failure: { key: 'articles.import.unreadable' },
    })
  })

  it('rejects a non markdown file before reading', async () => {
    await expect(
      readMarkdownFile(markdownFile('guide.txt', 'Body')),
    ).rejects.toBeInstanceOf(MarkdownImportError)
  })

  it('builds the import from the filename and the parsed document', async () => {
    const prepared = await prepareMarkdownImport(
      markdownFile('Guide_v1.md', '# Title\n\nBody'),
      () => ({
        status: 'ok',
        document: {
          type: 'doc',
          content: [
            {
              type: 'heading',
              attrs: { level: 1 },
              content: [{ type: 'text', text: 'Title' }],
            },
            { type: 'paragraph', content: [{ type: 'text', text: 'Body' }] },
          ],
        },
      }),
    )
    expect(prepared.title).toBe('Title')
    expect(prepared.slug).toBe('guide-v1')
    expect(prepared.document.content).toHaveLength(2)
    expect(prepared.documentWithoutTitle.content).toHaveLength(1)
  })

  it('rejects frontmatter before parsing', async () => {
    await expect(
      prepareMarkdownImport(
        markdownFile('guide.md', '---\ntitle: Hi\n---\nBody'),
        () => ({ status: 'ok', document: { type: 'doc', content: [] } }),
      ),
    ).rejects.toMatchObject({ failure: { key: 'articles.import.frontmatter' } })
  })

  it('surfaces parser image and conversion outcomes', async () => {
    await expect(
      prepareMarkdownImport(markdownFile('guide.md', 'Body'), () => ({
        status: 'images',
      })),
    ).rejects.toMatchObject({ failure: { key: 'articles.import.images' } })
    await expect(
      prepareMarkdownImport(markdownFile('guide.md', 'Body'), () => ({
        status: 'failed',
      })),
    ).rejects.toMatchObject({
      failure: { key: 'articles.import.convertFailed' },
    })
  })
})

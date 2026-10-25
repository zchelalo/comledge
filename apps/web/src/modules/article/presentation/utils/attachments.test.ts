import { describe, expect, it } from 'vitest'
import {
  ARTICLE_ATTACHMENT_MAX_BYTES,
  attachmentMimeType,
  formatFileSize,
  validateAttachment,
} from '@/modules/article/presentation/utils/attachments'

function file(name: string, type: string, size: number) {
  return new File([new Uint8Array(size)], name, { type })
}

describe('article attachments', () => {
  it('accepts a document at the exact limit', () => {
    expect(
      validateAttachment(
        file('report.pdf', 'application/pdf', ARTICLE_ATTACHMENT_MAX_BYTES),
      ),
    ).toBeNull()
  })

  it('rejects an oversized, empty, or active file', () => {
    expect(
      validateAttachment(
        file('report.pdf', 'application/pdf', ARTICLE_ATTACHMENT_MAX_BYTES + 1),
      ),
    ).toBe('tooLarge')
    expect(validateAttachment(file('empty.pdf', 'application/pdf', 0))).toBe(
      'empty',
    )
    expect(validateAttachment(file('page.html', 'text/html', 10))).toBe('type')
  })

  it('derives a mime type when the browser omits it', () => {
    expect(attachmentMimeType(file('notes.docx', '', 10))).toBe(
      'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    )
    expect(
      attachmentMimeType(file('data.csv', 'application/octet-stream', 10)),
    ).toBe('text/csv')
  })

  it('formats bytes in a readable unit', () => {
    expect(formatFileSize(1024, 'en')).toBe('1 KB')
    expect(formatFileSize(25 * 1024 * 1024, 'en')).toBe('25 MB')
  })
})

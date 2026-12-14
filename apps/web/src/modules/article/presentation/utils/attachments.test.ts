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

  it('rejects an oversized or empty file', () => {
    expect(
      validateAttachment(
        file('report.pdf', 'application/pdf', ARTICLE_ATTACHMENT_MAX_BYTES + 1),
      ),
    ).toBe('tooLarge')
    expect(validateAttachment(file('empty.pdf', 'application/pdf', 0))).toBe(
      'empty',
    )
  })

  it('accepts any file type, including archives, scripts, and html', () => {
    expect(
      validateAttachment(file('bundle.zip', 'application/zip', 10)),
    ).toBeNull()
    expect(validateAttachment(file('deploy.ps1', '', 10))).toBeNull()
    expect(
      validateAttachment(file('run.sh', 'application/x-sh', 10)),
    ).toBeNull()
    expect(validateAttachment(file('LICENSE', '', 10))).toBeNull()
    expect(validateAttachment(file('page.html', 'text/html', 10))).toBeNull()
  })

  it('derives a mime type when the browser omits it', () => {
    expect(attachmentMimeType(file('notes.docx', '', 10))).toBe(
      'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    )
    expect(
      attachmentMimeType(file('data.csv', 'application/octet-stream', 10)),
    ).toBe('text/csv')
    expect(
      attachmentMimeType(file('notes.txt', 'Text/Plain; Charset=UTF-8', 10)),
    ).toBe('text/plain')
  })

  it('falls back to a generic binary type for unknown files', () => {
    expect(attachmentMimeType(file('bundle.zip', '', 10))).toBe(
      'application/octet-stream',
    )
    expect(attachmentMimeType(file('deploy.ps1', '', 10))).toBe(
      'application/octet-stream',
    )
    expect(attachmentMimeType(file('LICENSE', '', 10))).toBe(
      'application/octet-stream',
    )
    expect(attachmentMimeType(file('notes.constructor', '', 10))).toBe(
      'application/octet-stream',
    )
  })

  it('formats bytes in a readable unit', () => {
    expect(formatFileSize(1024, 'en')).toBe('1 kB')
    expect(formatFileSize(25 * 1024 * 1024, 'en')).toBe('25 MB')
    expect(formatFileSize(25 * 1024 * 1024, 'es')).toBe('25 MB')
    expect(formatFileSize(12, 'en')).toBe('12 byte')
  })
})

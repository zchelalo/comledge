export const ARTICLE_ATTACHMENT_MAX_BYTES = 25 * 1024 * 1024

export type AttachmentFailure = 'empty' | 'tooLarge'

export function validateAttachment(
  file: File,
  maxBytes = ARTICLE_ATTACHMENT_MAX_BYTES,
): AttachmentFailure | null {
  if (file.size <= 0) return 'empty'
  if (file.size > maxBytes) return 'tooLarge'
  return null
}

// Units are localized through Intl so the suffix follows the active language
// instead of a hardcoded English abbreviation. The 1024 base is intentional.
export function formatFileSize(bytes: number, locale: string) {
  const units = [
    { divisor: 1024 * 1024, unit: 'megabyte' as const, digits: 1 },
    { divisor: 1024, unit: 'kilobyte' as const, digits: 0 },
    { divisor: 1, unit: 'byte' as const, digits: 0 },
  ]
  const selected =
    units.find((candidate) => bytes / candidate.divisor >= 1) ??
    units[units.length - 1]
  return new Intl.NumberFormat(locale, {
    maximumFractionDigits: selected.digits,
    style: 'unit',
    unit: selected.unit,
    unitDisplay: 'short',
  }).format(bytes / selected.divisor)
}

export const ARTICLE_ATTACHMENT_MAX_LABEL = '25 MB'

export function attachmentMaxLabel(bytes: number, locale: string) {
  return formatFileSize(bytes, locale)
}

const extensionMimeTypes = new Map<string, string>([
  ['csv', 'text/csv'],
  ['doc', 'application/msword'],
  [
    'docx',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  ],
  ['gif', 'image/gif'],
  ['jpeg', 'image/jpeg'],
  ['jpg', 'image/jpeg'],
  ['md', 'text/markdown'],
  ['markdown', 'text/markdown'],
  ['odp', 'application/vnd.oasis.opendocument.presentation'],
  ['ods', 'application/vnd.oasis.opendocument.spreadsheet'],
  ['odt', 'application/vnd.oasis.opendocument.text'],
  ['pdf', 'application/pdf'],
  ['png', 'image/png'],
  ['ppt', 'application/vnd.ms-powerpoint'],
  [
    'pptx',
    'application/vnd.openxmlformats-officedocument.presentationml.presentation',
  ],
  ['txt', 'text/plain'],
  ['webp', 'image/webp'],
  ['xls', 'application/vnd.ms-excel'],
  ['xlsx', 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'],
])

// Any file can be attached, including archives, scripts, and files without an
// extension. Browsers leave File.type empty for many of them, so the upload
// still needs one media type that matches the presigned URL and the metadata.
export function attachmentMimeType(file: File) {
  const type = file.type.split(';')[0]?.trim().toLowerCase() ?? ''
  if (type && type !== 'application/octet-stream') return type
  const extension = file.name.split('.').pop()?.toLowerCase() ?? ''
  return extensionMimeTypes.get(extension) ?? 'application/octet-stream'
}

import {
  FileImage,
  FileSpreadsheet,
  FileText,
  Presentation,
} from 'lucide-react'

export function FileIcon({ mimeType }: { mimeType: string }) {
  if (mimeType.startsWith('image/')) return <FileImage aria-hidden='true' />
  if (mimeType.includes('spreadsheet') || mimeType.includes('excel')) {
    return <FileSpreadsheet aria-hidden='true' />
  }
  if (mimeType.includes('presentation') || mimeType.includes('powerpoint')) {
    return <Presentation aria-hidden='true' />
  }
  return <FileText aria-hidden='true' />
}

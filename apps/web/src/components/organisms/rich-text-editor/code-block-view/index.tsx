import {
  NodeViewContent,
  NodeViewWrapper,
  type ReactNodeViewProps,
} from '@tiptap/react'
import { Check, Copy } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Select } from '@/components/molecules/select'
import type { SelectOption } from '@/components/molecules/select/types'
import styles from '@/components/organisms/rich-text-editor/code-block-view/code-block-view.module.css'
import { Namespace } from '@/i18n/namespace'
import { toast } from '@/shared/utils/toast'

export const codeBlockLanguages = [
  '',
  'js',
  'ts',
  'cs',
  'json',
  'bash',
  'python',
  'go',
  'sql',
  'html',
  'css',
] as const

// Display names for languages whose stored identifier is not the familiar name.
// `csharp` and `c#` are highlight.js aliases for the same grammar.
const languageLabels: Record<string, string> = {
  cs: 'C#',
  csharp: 'C#',
  'c#': 'C#',
}

export function CodeBlockView({
  editor,
  node,
  updateAttributes,
}: ReactNodeViewProps) {
  const { t } = useTranslation(Namespace.Common)
  const language = (node.attrs.language as string | null) ?? ''
  const values =
    language && !(codeBlockLanguages as readonly string[]).includes(language)
      ? [...codeBlockLanguages, language]
      : [...codeBlockLanguages]
  const labelFor = (value: string) => {
    if (value === '') return t('editorCodeLanguagePlain')
    return languageLabels[value] ?? value
  }
  const options: SelectOption[] = values.map((value) => ({
    label: labelFor(value),
    value,
  }))
  const [copied, setCopied] = useState(false)
  const timer = useRef<number | undefined>(undefined)

  useEffect(() => () => window.clearTimeout(timer.current), [])

  const copy = useCallback(async () => {
    try {
      await navigator.clipboard.writeText(node.textContent)
      setCopied(true)
      window.clearTimeout(timer.current)
      timer.current = window.setTimeout(() => setCopied(false), 2000)
    } catch {
      window.clearTimeout(timer.current)
      setCopied(false)
      toast.error(t('editorCodeCopyFailed'))
    }
  }, [node, t])

  return (
    <NodeViewWrapper className={styles.root}>
      <div className={styles.header} contentEditable={false}>
        <span className={styles.label}>{t('editorCodeLanguage')}</span>
        {editor.isEditable ? (
          <Select
            aria-label={t('editorCodeLanguage')}
            className={styles.select}
            options={options}
            value={language}
            onChange={(value) => updateAttributes({ language: value || null })}
          />
        ) : (
          <span className={styles.language}>{labelFor(language)}</span>
        )}
        <button
          className={styles.copy}
          type='button'
          aria-label={copied ? t('editorCodeCopied') : t('editorCodeCopy')}
          title={copied ? t('editorCodeCopied') : t('editorCodeCopy')}
          onClick={() => void copy()}
        >
          {copied ? (
            <Check size={16} aria-hidden='true' />
          ) : (
            <Copy size={16} aria-hidden='true' />
          )}
          <span className={styles.copyLabel}>
            {copied ? t('editorCodeCopied') : t('editorCodeCopy')}
          </span>
        </button>
      </div>
      <pre className={styles.pre}>
        <NodeViewContent<'code'>
          as='code'
          className={language ? `language-${language}` : undefined}
          spellCheck={false}
        />
      </pre>
    </NodeViewWrapper>
  )
}

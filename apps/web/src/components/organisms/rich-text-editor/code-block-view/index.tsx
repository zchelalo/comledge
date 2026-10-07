import {
  NodeViewContent,
  NodeViewWrapper,
  type ReactNodeViewProps,
} from '@tiptap/react'
import { useTranslation } from 'react-i18next'
import { Select } from '@/components/molecules/select'
import type { SelectOption } from '@/components/molecules/select/types'
import styles from '@/components/organisms/rich-text-editor/code-block-view/code-block-view.module.css'
import { Namespace } from '@/i18n/namespace'

export const codeBlockLanguages = [
  '',
  'js',
  'ts',
  'json',
  'bash',
  'python',
  'go',
  'sql',
  'html',
  'css',
] as const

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
  const options: SelectOption[] = values.map((value) => ({
    label: value === '' ? t('editorCodeLanguagePlain') : value,
    value,
  }))

  return (
    <NodeViewWrapper className={styles.root}>
      {editor.isEditable ? (
        <div className={styles.header} contentEditable={false}>
          <span className={styles.label}>{t('editorCodeLanguage')}</span>
          <Select
            aria-label={t('editorCodeLanguage')}
            className={styles.select}
            options={options}
            value={language}
            onChange={(value) => updateAttributes({ language: value || null })}
          />
        </div>
      ) : null}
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

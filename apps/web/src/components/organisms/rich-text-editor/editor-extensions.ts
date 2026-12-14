import CodeBlockLowlight from '@tiptap/extension-code-block-lowlight'
import Highlight from '@tiptap/extension-highlight'
import { Table } from '@tiptap/extension-table'
import TableCell from '@tiptap/extension-table-cell'
import TableHeader from '@tiptap/extension-table-header'
import TableRow from '@tiptap/extension-table-row'
import TaskItem from '@tiptap/extension-task-item'
import TaskList from '@tiptap/extension-task-list'
import { Markdown } from '@tiptap/markdown'
import { ReactNodeViewRenderer } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import bash from 'highlight.js/lib/languages/bash'
import csharp from 'highlight.js/lib/languages/csharp'
import css from 'highlight.js/lib/languages/css'
import go from 'highlight.js/lib/languages/go'
import javascript from 'highlight.js/lib/languages/javascript'
import json from 'highlight.js/lib/languages/json'
import plaintext from 'highlight.js/lib/languages/plaintext'
import python from 'highlight.js/lib/languages/python'
import sql from 'highlight.js/lib/languages/sql'
import typescript from 'highlight.js/lib/languages/typescript'
import xml from 'highlight.js/lib/languages/xml'
import { createLowlight } from 'lowlight'
import { ArticleImage } from '@/components/organisms/rich-text-editor/article-image'
import { CodeBlockView } from '@/components/organisms/rich-text-editor/code-block-view'

// Only the grammars the language selector offers, to keep the bundle small.
const lowlight = createLowlight({
  bash,
  csharp,
  css,
  go,
  javascript,
  json,
  plaintext,
  python,
  sql,
  typescript,
  xml,
})
// Empty or unknown languages must not trigger lowlight's automatic detection.
lowlight.highlightAuto = (value) => lowlight.highlight('plaintext', value)

const CodeBlock = CodeBlockLowlight.extend({
  addNodeView() {
    return ReactNodeViewRenderer(CodeBlockView)
  },
}).configure({ lowlight })

// A fresh list per editor keeps Tiptap from sharing configured extension
// instances between mounts, matching the previous inline declaration.
export function createEditorExtensions() {
  return [
    StarterKit.configure({
      codeBlock: false,
      heading: { levels: [1, 2, 3] },
    }),
    CodeBlock,
    ArticleImage,
    Highlight,
    TaskList,
    TaskItem.configure({ nested: false }),
    Table.configure({ resizable: true }),
    TableRow,
    TableHeader,
    TableCell,
    Markdown.configure({ markedOptions: { gfm: true } }),
  ]
}

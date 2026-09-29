import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import '@/i18n'
import { RichTextEditor } from '@/components/organisms/rich-text-editor'

const empty = { type: 'doc', content: [] }
const loaded = {
  type: 'doc',
  content: [{ type: 'paragraph', content: [{ type: 'text', text: 'test' }] }],
}

describe('RichTextEditor hydration', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  it('renders content that arrives after the first render', async () => {
    await act(async () => {
      root.render(<RichTextEditor content={empty} label='content' />)
    })
    await act(async () => {
      root.render(<RichTextEditor content={loaded} label='content' />)
    })
    const tiptap = container.querySelector('.tiptap')
    expect(tiptap?.textContent).toContain('test')
  })
})

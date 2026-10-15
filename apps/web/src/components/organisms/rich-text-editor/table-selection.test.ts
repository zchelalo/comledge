import { type Node as PMNode, Schema } from '@tiptap/pm/model'
import { EditorState, type Selection, TextSelection } from '@tiptap/pm/state'
import { CellSelection, TableMap, tableNodes } from '@tiptap/pm/tables'
import { describe, expect, it } from 'vitest'
import { getTableSelectionState } from '@/components/organisms/rich-text-editor/table-selection'

const schema = new Schema({
  nodes: {
    doc: { content: 'block+' },
    paragraph: { content: 'inline*', group: 'block', toDOM: () => ['p', 0] },
    text: { group: 'inline' },
    ...tableNodes({
      cellAttributes: {},
      cellContent: 'paragraph+',
      tableGroup: 'block',
    }),
  },
})

type CellSpec = { colspan?: number; rowspan?: number; text?: string }
type RowSpec = { cells: CellSpec[]; header?: boolean }

function cellNode(type: 'table_cell' | 'table_header', cell: CellSpec) {
  return {
    type,
    attrs: {
      colwidth: null,
      colspan: cell.colspan ?? 1,
      rowspan: cell.rowspan ?? 1,
    },
    content: [
      {
        type: 'paragraph',
        content: cell.text ? [{ type: 'text', text: cell.text }] : [],
      },
    ],
  }
}

function tableDocument(rows: RowSpec[]) {
  return {
    type: 'doc',
    content: [
      {
        type: 'table',
        content: rows.map((row) => ({
          type: 'table_row',
          content: row.cells.map((cell) =>
            cellNode(row.header ? 'table_header' : 'table_cell', cell),
          ),
        })),
      },
    ],
  }
}

// The table is the only block, so it starts at 0 and a cell's position is the
// table map offset plus one.
function cellPosition(table: PMNode, row: number, column: number) {
  const map = TableMap.get(table)
  return 1 + map.map[column + row * map.width]
}

function stateWith(
  document: ReturnType<typeof tableDocument>,
  select: (doc: PMNode, table: PMNode) => Selection,
) {
  const doc = schema.nodeFromJSON(document)
  const table = doc.firstChild as PMNode
  return EditorState.create({
    doc,
    schema,
    selection: select(doc, table),
  })
}

function textIn(row: number, column: number) {
  return (doc: PMNode, table: PMNode) =>
    TextSelection.near(doc.resolve(cellPosition(table, row, column) + 1))
}

function cellsBetween(anchor: [number, number], head: [number, number]) {
  return (doc: PMNode, table: PMNode) =>
    CellSelection.create(
      doc,
      cellPosition(table, anchor[0], anchor[1]),
      cellPosition(table, head[0], head[1]),
    )
}

const twoByTwo = tableDocument([
  { cells: [{ text: 'A' }, { text: 'B' }], header: true },
  { cells: [{ text: 'C' }, { text: 'D' }] },
])
const mergedHeader = tableDocument([
  { cells: [{ colspan: 2, text: 'Título' }], header: true },
  { cells: [{ text: 'A' }, { text: 'B' }] },
])
const singleRowSpan = tableDocument([
  { cells: [{ colspan: 2, text: 'Título' }], header: true },
])

describe('getTableSelectionState', () => {
  it('enables both removals for a cursor in an ordinary cell', () => {
    const state = stateWith(twoByTwo, textIn(1, 0))
    expect(getTableSelectionState(state)).toEqual({
      canRemoveColumn: true,
      canRemoveRow: true,
      inTable: true,
    })
  })

  it('disables column removal when a merged header covers every column', () => {
    const state = stateWith(singleRowSpan, textIn(0, 0))
    expect(getTableSelectionState(state)).toEqual({
      canRemoveColumn: false,
      canRemoveRow: false,
      inTable: true,
    })
  })

  it('enables column removal for a body cell beside a merged header', () => {
    const state = stateWith(mergedHeader, textIn(1, 0))
    expect(getTableSelectionState(state)).toEqual({
      canRemoveColumn: true,
      canRemoveRow: true,
      inTable: true,
    })
  })

  it('handles a multi-cell selection that spans the whole table', () => {
    const state = stateWith(mergedHeader, cellsBetween([0, 0], [1, 1]))
    expect(getTableSelectionState(state)).toEqual({
      canRemoveColumn: false,
      canRemoveRow: false,
      inTable: true,
    })
  })

  it('keeps column removal for a cell selection covering every row', () => {
    const state = stateWith(twoByTwo, cellsBetween([0, 0], [1, 0]))
    expect(getTableSelectionState(state)).toEqual({
      canRemoveColumn: true,
      canRemoveRow: false,
      inTable: true,
    })
  })

  it('disables column removal for a cell selection covering every column', () => {
    const state = stateWith(twoByTwo, cellsBetween([1, 0], [1, 1]))
    expect(getTableSelectionState(state)).toEqual({
      canRemoveColumn: false,
      canRemoveRow: true,
      inTable: true,
    })
  })

  it('reports nothing outside a table', () => {
    const doc = schema.nodeFromJSON({
      type: 'doc',
      content: [
        { type: 'paragraph', content: [{ type: 'text', text: 'Texto' }] },
      ],
    })
    const state = EditorState.create({ doc, schema })
    expect(getTableSelectionState(state)).toEqual({
      canRemoveColumn: false,
      canRemoveRow: false,
      inTable: false,
    })
  })
})

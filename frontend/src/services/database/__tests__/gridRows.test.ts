import { expect, test } from 'vitest'
import { gridColumnsOf, gridRowsOf, gridWidths, resultColumnsOf, resultRowsOf } from '../gridRows'
import { noEdits, withAddedCell, withAddedRow, withCell, withDeletion } from '../tableEdits'
import { cell, orderRows, ordersShape } from './databaseFixtures'

const shape = ordersShape()
const rows = orderRows()
const [first = [], second = []] = rows
const unsorted = { column: '', comparison: 'is', value: '', sortBy: '', descending: false } as const

test('a row shows what was typed in it, and what waits for it', () => {
  let edits = withCell(noEdits(), shape, first, 'status', cell('paid'))
  edits = withDeletion(edits, shape, second, true)
  const shown = gridRowsOf(shape, rows, edits)
  expect(shown.map(({ state }) => state)).toEqual(['plain', 'deleted', 'plain'])
  expect(shown[0]?.cells[2]).toEqual({ text: 'paid', note: '', isEdited: true, isCut: false })
  expect(shown[1]?.cells[3]?.note).toBe('null')
})

test('a new row is on top, and says what the server fills in', () => {
  const edits = withAddedCell(withAddedRow(noEdits(), 'new-1'), 'new-1', 'status', cell('paid'))
  const [added] = gridRowsOf(shape, rows, edits)
  expect(added?.state).toBe('added')
  expect(added?.cells.map(({ note, text }) => note || text)).toEqual([
    'new',
    'default',
    'paid',
    'default',
  ])
})

test('rows without a key are told by their place', () => {
  const shown = gridRowsOf(ordersShape({ key: [] }), rows, noEdits())
  expect(shown.map(({ key }) => key)).toEqual(['row-0', 'row-1', 'row-2'])
  expect(resultRowsOf(rows).map(({ key }) => key)).toEqual(['row-0', 'row-1', 'row-2'])
})

test('a heading has a short type, the order and whether it leads somewhere', () => {
  const columns = gridColumnsOf(shape, { ...unsorted, sortBy: 'status', descending: true })
  expect(columns.map(({ type }) => type)).toEqual(['int', 'int', 'enum', 'varchar(80)'])
  expect(columns.map(({ order }) => order)).toEqual(['none', 'none', 'descending', 'none'])
  expect(columns.map(({ isLink }) => isLink)).toEqual([false, true, false, false])
  expect(columns.map(({ isNumber }) => isNumber)).toEqual([true, true, false, false])
})

test('a column is as wide as its longest value, within limits', () => {
  const columns = resultColumnsOf([
    { name: 'n', kind: 'number' },
    { name: 'some_name', kind: 'text' },
    { name: 'long', kind: 'text' },
  ])
  const shown = resultRowsOf([[cell('1'), cell('x'), cell('y'.repeat(90))]])
  expect(gridWidths(columns, shown)).toEqual([7, 11, 42])
})

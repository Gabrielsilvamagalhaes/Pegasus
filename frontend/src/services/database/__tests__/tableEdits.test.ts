import { expect, test } from 'vitest'
import {
  changeCount,
  changesOf,
  noEdits,
  refreshedEdits,
  rowKeyOf,
  withAddedCell,
  withAddedRow,
  withCell,
  withDeletion,
  withoutAddedRow,
  withoutEditedRow,
} from '../tableEdits'
import { cell, orderRows, ordersShape } from './databaseFixtures'

const shape = ordersShape()
const [first = [], second = []] = orderRows()

test('the primary key tells a row from the others', () => {
  expect(rowKeyOf(shape, first)).toBe('["1"]')
  expect(rowKeyOf(ordersShape({ key: ['status', 'id'] }), first)).toBe('["pending","1"]')
  expect(rowKeyOf(ordersShape({ key: [] }), first)).toBe('')
})

test('a changed cell is an update with what the user saw', () => {
  const edits = withCell(noEdits(), shape, first, 'status', cell('paid'))
  expect(changeCount(edits)).toBe(1)
  expect(changesOf(edits, shape)).toEqual([
    {
      kind: 'update',
      key: [{ column: 'id', ...cell('1') }],
      before: [{ column: 'status', ...cell('pending') }],
      after: [{ column: 'status', ...cell('paid') }],
    },
  ])
})

test('typing what is there takes a change back', () => {
  const edits = withCell(noEdits(), shape, first, 'status', cell('paid'))
  expect(withCell(edits, shape, first, 'status', cell('pending'))).toEqual(noEdits())
})

test('an empty text is not NULL', () => {
  const edits = withCell(noEdits(), shape, second, 'note', cell(''))
  expect(changesOf(edits, shape)[0]?.before).toEqual([{ column: 'note', ...cell(null) }])
  expect(changeCount(edits)).toBe(1)
})

test('a row kept after all has its typed cells again', () => {
  const typed = withCell(noEdits(), shape, first, 'note', cell('x'))
  const deleted = withDeletion(typed, shape, first, true)
  expect(changesOf(deleted, shape).map(({ kind }) => kind)).toEqual(['delete'])
  expect(withDeletion(deleted, shape, first, false)).toEqual(typed)
})

test('updates go before deletions, and the oldest new row before the others', () => {
  let edits = withDeletion(noEdits(), shape, first, true)
  edits = withCell(edits, shape, second, 'status', cell('shipped'))
  edits = withAddedRow(withAddedRow(edits, 'new-1'), 'new-2')
  edits = withAddedCell(edits, 'new-1', 'status', cell('paid'))
  const changes = changesOf(edits, shape)
  expect(changes.map(({ kind }) => kind)).toEqual(['update', 'delete', 'insert', 'insert'])
  expect(changes.map(({ after }) => after.length)).toEqual([1, 0, 1, 0])
  expect(changeCount(withoutAddedRow(edits, 'new-2'))).toBe(3)
})

test('rows that were read again keep what the user typed, over what is there now', () => {
  const edits = withCell(noEdits(), shape, first, 'status', cell('paid'))
  const now = [...first.slice(0, 2), cell('shipped'), cell('x')]
  const refreshed = refreshedEdits(edits, shape, [now])
  expect(changesOf(refreshed, shape)[0]?.before).toEqual([{ column: 'status', ...cell('shipped') }])
  const alike = [...first.slice(0, 2), cell('paid'), cell('x')]
  expect(refreshedEdits(edits, shape, [alike])).toEqual(noEdits())
})

test('a row that is gone takes its change with it', () => {
  const edits = withCell(noEdits(), shape, first, 'status', cell('paid'))
  expect(withoutEditedRow(edits, '["1"]')).toEqual(noEdits())
})

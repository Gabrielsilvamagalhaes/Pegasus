import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  cell,
  column,
  connection,
  ordersShape,
} from '../../../services/database/__tests__/databaseFixtures'
import { changeCount, rowKeyOf } from '../../../services/database/tableEdits'
import { useTableEditing } from '../useTableEditing'
import { openedDatabase } from './openedDatabase'

const note = 3

async function openedEditing(isReadOnly = false) {
  const { openOrders } = await openedDatabase([connection()])
  const table = await openOrders()
  const place = (index: number, at = note) => ({
    row: rowKeyOf(ordersShape(), table.rows[index] ?? []),
    column: at,
  })
  return { table, place, editing: useTableEditing(table, () => isReadOnly) }
}

describe('useTableEditing', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('takes no changes while read only, in a view, and without a primary key', async () => {
    const { editing, place, table } = await openedEditing(true)
    expect(editing.canEdit.value).toBe(false)
    expect(editing.canType(place(0))).toBe(false)

    const free = useTableEditing(table, () => false)
    expect(free.canEdit.value).toBe(true)
    table.shape = ordersShape({ key: [] })
    expect(free.canEdit.value).toBe(false)
    Object.assign(table, { shape: ordersShape(), isView: true })
    expect(free.canEdit.value).toBe(false)
  })

  it('keeps a typed value until it is what was there', async () => {
    const { editing, place, table } = await openedEditing()

    editing.write(place(0), 'Mine')
    expect(changeCount(table.edits)).toBe(1)
    editing.write(place(0), 'Note 1')

    expect(changeCount(table.edits)).toBe(0)
  })

  it('offers NULL where the column takes it and the cell has a value', async () => {
    const { editing, place, table } = await openedEditing()
    table.picked = place(0, 2)
    expect(editing.canSetNull.value).toBe(false)
    table.picked = place(0)
    expect(editing.canSetNull.value).toBe(true)

    editing.setNull()

    expect(editing.canSetNull.value).toBe(false)
    expect(table.edits.rows[place(0).row]?.cells.note?.isNull).toBe(true)
  })

  it('marks a row for deletion, where nothing can be typed, and keeps it again', async () => {
    const { editing, place, table } = await openedEditing()
    table.picked = place(1)

    editing.toggleDeletion()
    expect(editing.pickedRow.value).toBe('deleted')
    expect(editing.canType(place(1))).toBe(false)
    editing.toggleDeletion()

    expect(editing.pickedRow.value).toBe('plain')
    expect(changeCount(table.edits)).toBe(0)
  })

  it('adds a row, picks its first cell to fill in, and takes it away again', async () => {
    const { editing, table } = await openedEditing()

    editing.addRow()
    expect(table.picked).toEqual({ row: 'new-1', column: 1 })
    expect(editing.pickedRow.value).toBe('added')
    editing.write({ row: 'new-1', column: 1 }, '7')
    expect(table.edits.added[0]?.cells.customer_id?.text).toBe('7')
    editing.toggleDeletion()

    expect(table.edits.added).toHaveLength(0)
    expect(table.picked).toBeNull()
  })

  it('takes no text for a computed column, or for a value that is cut', async () => {
    const { editing, place, table } = await openedEditing()
    const [id, customer, status] = ordersShape().columns
    if (!id || !customer || !status) throw new Error('orders has fewer than 3 columns')
    const total = column('total', { isGenerated: true })
    table.shape = ordersShape({ columns: [id, customer, status, total] })
    expect(editing.canType(place(0))).toBe(false)

    table.shape = ordersShape()
    table.rows = [[cell('1'), cell('7'), cell('paid'), cell('A long', true)]]
    expect(editing.canType(place(0))).toBe(false)
  })
})

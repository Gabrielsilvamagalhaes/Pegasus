import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  cell,
  connection,
  databaseError,
  orderRows,
  ordersShape,
} from '../../../services/database/__tests__/databaseFixtures'
import { withCell } from '../../../services/database/tableEdits'
import { everyRow, isFiltered, sentSelection, useTableRows } from '../useTableRows'
import { openedDatabase } from './openedDatabase'

async function openedOrders() {
  const opened = await openedDatabase([connection()])
  return { ...opened, table: await opened.openOrders(), rows: useTableRows(opened.service) }
}

describe('useTableRows', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('reads what the table is made of once, and counts its rows', async () => {
    const { link, table, rows, service } = await openedOrders()
    expect(table).toMatchObject({ total: 3, hasMore: false, isLoading: false })

    await rows.read(link, table)

    expect(service.given('shape')).toHaveLength(1)
    expect(service.given('rows')).toHaveLength(2)
  })

  it('turns pages without counting again', async () => {
    const { link, table, rows, service } = await openedOrders()
    service.rowsFound = orderRows(150)

    await rows.turnTo(link, table, 100)

    expect(table.rows).toHaveLength(50)
    expect(service.given('countRows')).toHaveLength(1)
  })

  it('starts on the first page when other rows are chosen', async () => {
    const { link, table, rows } = await openedOrders()
    table.offset = 100

    await rows.select(link, table, { column: 'status', value: 'paid' })

    expect(table).toMatchObject({ offset: 0, total: 1 })
    expect(table.rows).toHaveLength(1)
  })

  it('never lets a late answer replace a newer one', async () => {
    const { link, table, rows, service } = await openedOrders()
    const release = service.hold('rows')
    const late = rows.select(link, table, { column: 'status', value: 'paid' })
    const last = rows.select(link, table, { column: 'status', value: 'pending' })
    release()
    await Promise.all([late, last])

    expect(table.rows).toHaveLength(2)
    expect(table.total).toBe(2)
  })

  it('works without a number of rows', async () => {
    const { link, table, rows, service } = await openedOrders()
    service.errors.countRows = databaseError('too_slow')

    await rows.read(link, table)

    expect(table).toMatchObject({ total: -1, failure: null })
  })

  it('keeps the rows on screen when the connection is lost while they load again', async () => {
    const { link, table, rows, service } = await openedOrders()
    service.errors.shape = databaseError('connection_lost')

    await rows.readAgain(link, table)

    expect(link.state).toBe('lost')
    expect(table.rows).toHaveLength(3)
    expect(table.shape).not.toBeNull()
  })

  it('drops the changes of rows that are gone, and says how many', async () => {
    const { link, table, rows, service } = await openedOrders()
    for (const cells of table.rows.slice(0, 2)) {
      table.edits = withCell(table.edits, ordersShape(), cells, 'note', cell('Mine'))
    }
    service.rowsFound = orderRows().slice(1)

    expect(await rows.readAgain(link, table)).toBe(1)
    await flushPromises()

    expect(Object.keys(table.edits.rows)).toHaveLength(1)
  })

  it('counts an empty value as no filter yet, except for NULL', () => {
    const typed = { ...everyRow(), column: 'note' }

    expect(isFiltered(typed)).toBe(false)
    expect(sentSelection(typed).column).toBe('')
    expect(isFiltered({ ...typed, comparison: 'is_null' })).toBe(true)
  })
})

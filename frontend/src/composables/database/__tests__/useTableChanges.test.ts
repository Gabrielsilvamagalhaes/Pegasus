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
import { changeCount, withCell } from '../../../services/database/tableEdits'
import { useTableChanges } from '../useTableChanges'
import { useTableRows } from '../useTableRows'
import { inDatabases, openedDatabase } from './openedDatabase'

async function openedChanges() {
  const opened = await openedDatabase([connection()])
  const { link, service } = opened
  const table = await opened.openOrders()
  table.edits = withCell(table.edits, ordersShape(), table.rows[0] ?? [], 'note', cell('Mine'))
  const rows = useTableRows(service)
  const { made: changes } = inDatabases(service, () =>
    useTableChanges({ service, link, table, rows }),
  )
  return { link, service, table, changes }
}

describe('useTableChanges', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('shows what would run in one transaction', async () => {
    const { changes } = await openedChanges()

    await changes.review()

    expect(changes.isReviewing.value).toBe(true)
    expect(changes.script.value).toBe('START TRANSACTION;\nUPDATE orders;\nCOMMIT;')
  })

  it('promises no transaction where the table has none', async () => {
    const { changes, table } = await openedChanges()
    table.shape = ordersShape({ hasTransactions: false })

    await changes.review()

    expect(changes.script.value).toBe('UPDATE orders;')
  })

  it('applies the changes, says so and reads the rows again', async () => {
    const { changes, link, service, table } = await openedChanges()
    await changes.review()

    await changes.apply()
    await flushPromises()

    expect(service.given('apply')).toHaveLength(1)
    expect(changeCount(table.edits)).toBe(0)
    expect(changes.isReviewing.value).toBe(false)
    expect(link.notice).toBe('1 change applied.')
    expect(service.given('rows')).toHaveLength(2)
  })

  it('keeps every change when applying fails', async () => {
    const { changes, service, table } = await openedChanges()
    service.errors.apply = databaseError('row_changed', { row: '1', table: 'orders' })
    await changes.review()

    await changes.apply()

    expect(changeCount(table.edits)).toBe(1)
    expect(changes.failure.value?.code).toBe('database.row_changed')
    expect(changes.isReviewing.value).toBe(true)
  })

  it('applies once, however often it is asked', async () => {
    const { changes, service } = await openedChanges()
    const release = service.hold('apply')

    void changes.apply()
    void changes.apply()
    release()
    await flushPromises()

    expect(service.given('apply')).toHaveLength(1)
  })

  it('says how many changed rows are gone after loading again', async () => {
    const { changes, link, service, table } = await openedChanges()
    service.rowsFound = orderRows().slice(1)

    await changes.loadAgain()

    expect(link.notice).toContain('1 row with a change is gone')
    expect(changeCount(table.edits)).toBe(0)
  })

  it('discards what waits', async () => {
    const { changes, table } = await openedChanges()

    changes.discard()

    expect(changeCount(table.edits)).toBe(0)
  })
})

import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection } from '../../../services/database/__tests__/databaseFixtures'
import { openedDatabase, ordersRef } from './openedDatabase'

describe('useDatabaseDocuments', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('opens a table once', async () => {
    const { link, documents, openOrders, openQuery } = await openedDatabase([connection()])
    const table = await openOrders()
    openQuery()

    documents.showTable(link, ordersRef)

    expect(link.documents).toHaveLength(2)
    expect(link.shownId).toBe(table.id)
  })

  it('shows the rows that a link leads to, also in a table that is open', async () => {
    const { link, documents, openOrders } = await openedDatabase([connection()])
    const table = await openOrders()
    table.part = 'structure'

    documents.showTable(link, ordersRef, { column: 'id', value: '2' })
    await flushPromises()

    expect(table.part).toBe('rows')
    expect(table.rows.map(([id]) => id?.text)).toEqual(['2'])
  })

  it('knows a view from the list of tables', async () => {
    const { link, documents } = await openedDatabase([connection()])

    documents.showTable(link, { database: 'shop', name: 'paid' })

    expect(link.documents[0]).toMatchObject({ isView: true })
  })

  it('numbers queries, and runs them where the user is', async () => {
    const { openQuery } = await openedDatabase([connection()])

    expect(openQuery()).toMatchObject({ number: 1, database: 'shop' })
    expect(openQuery()).toMatchObject({ number: 2, database: 'shop' })
  })

  it('shows the neighbour of what is closed, and frees a query in the backend', async () => {
    const { link, documents, openOrders, openQuery, service } = await openedDatabase([connection()])
    const table = await openOrders()
    const query = openQuery()

    documents.close(link, query)
    expect(link.shownId).toBe(table.id)
    documents.close(link, table)

    expect(link.shownId).toBe('')
    expect(service.given('closeTab')).toEqual([['c-1', query.id]])
  })
})

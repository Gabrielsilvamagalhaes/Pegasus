import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection } from '../../../services/database/__tests__/databaseFixtures'
import { savedQuery } from '../../../services/database/__tests__/FakeQueryBookService'
import { withAddedRow } from '../../../services/database/tableEdits'
import { useQueryBookStore } from '../../../stores/database/useQueryBookStore'
import { useDatabaseLeaving } from '../useDatabaseLeaving'
import { inDatabases, openedDatabase } from './openedDatabase'

async function openedLeaving() {
  const opened = await openedDatabase([connection()])
  const table = await opened.openOrders()
  const { made: leaving } = inDatabases(opened.service, () => useDatabaseLeaving(opened.service))
  const change = () => {
    table.edits = withAddedRow(table.edits, 'new-1')
  }
  return { ...opened, table, leaving, change }
}

describe('useDatabaseLeaving', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('closes a table without changes at once', async () => {
    const { leaving, link, store, table } = await openedLeaving()

    leaving.closeDocument(link, table)

    expect(link.documents).toHaveLength(0)
    expect(store.leaving).toBeNull()
  })

  it('asks before the changes of a table are lost', async () => {
    const { change, leaving, link, store, table } = await openedLeaving()
    change()

    leaving.closeDocument(link, table)
    expect(link.documents).toHaveLength(1)
    expect(store.leaving?.document).toBe(table)
    leaving.confirm()

    expect(link.documents).toHaveLength(0)
    expect(store.leaving).toBeNull()
  })

  it('asks before a saved query loses its changes, and the connection too', async () => {
    const { documents, leaving, link, service, store } = await openedLeaving()
    const book = useQueryBookStore()
    book.saved = { 'c-1': { items: [savedQuery()], failure: null } }
    documents.openQuery(link, { text: 'SELECT 2', database: 'shop', savedId: 's-1' })
    const query = link.documents.at(-1)
    if (query?.kind !== 'query') throw new Error('no query was opened')

    leaving.closeDocument(link, query)
    expect(book.question).toMatchObject({ kind: 'leave' })
    leaving.disconnect('c-1')
    expect(store.leaving).toEqual({ link, document: null })
    expect(service.given('disconnect')).toHaveLength(0)

    query.text = 'SELECT 1'
    leaving.closeDocument(link, query)
    expect(link.documents).not.toContain(query)
  })

  it('asks before a connection takes changes with it', async () => {
    const { change, leaving, service, store } = await openedLeaving()
    change()

    leaving.disconnect('c-1')
    expect(service.given('disconnect')).toHaveLength(0)
    leaving.confirm()

    expect(service.given('disconnect')).toEqual([['c-1']])
    expect(store.links).toEqual({})
  })
})

import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { useQueryRuns } from '../useQueryRuns'
import { openedDatabase } from './openedDatabase'

async function openedQuery() {
  const opened = await openedDatabase([connection()])
  const runs = useQueryRuns(opened.service, opened.links)
  return { ...opened, query: opened.openQuery(), runs }
}

describe('useQueryRuns', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('runs a text in the database of its tab', async () => {
    const { link, query, runs, service } = await openedQuery()

    await runs.run(link, query, 'SELECT 1')

    const sent = { text: 'SELECT 1', database: 'shop', limit: 0, onlyLast: false }
    expect(service.given('run')).toEqual([['c-1', query.id, { ...sent, isConfirmed: false }]])
    expect(query).toMatchObject({ ran: 'SELECT 1', isRunning: false, failure: null })
    expect(query.result?.rows).toHaveLength(1)
  })

  it('runs nothing for a blank text, or while a query runs', async () => {
    const { link, query, runs, service } = await openedQuery()
    const release = service.hold('run')

    await runs.run(link, query, '  ')
    void runs.run(link, query, 'SELECT 1')
    void runs.run(link, query, 'SELECT 2')
    release()
    await flushPromises()

    expect(service.given('run')).toHaveLength(1)
  })

  it('asks before a query reaches every row, and runs it once confirmed', async () => {
    const { link, query, runs, service } = await openedQuery()
    const params = { verb: 'DELETE', table: 'orders', rows: '3' }
    service.errors.run = databaseError('every_row', params)
    await runs.run(link, query, 'DELETE FROM orders')
    expect(query.question).toMatchObject({ verb: 'delete', table: 'orders', rows: '3' })
    delete service.errors.run

    await runs.confirm(link, query)

    expect(query.question).toBeNull()
    expect(service.given('run').at(-1)?.[2]).toMatchObject({ isConfirmed: true })
  })

  it('reads the tables again after a statement that may have changed them', async () => {
    const { link, query, runs, service } = await openedQuery()
    service.result = { ...service.result, canRepeat: false }

    await runs.run(link, query, 'CREATE TABLE a (id int)')

    expect(service.given('tables')).toHaveLength(2)
  })

  it('reads more rows with the last statement alone', async () => {
    const { link, query, runs, service } = await openedQuery()
    await runs.run(link, query, 'SELECT 1')

    await runs.loadMore(link, query)

    expect(service.given('run').at(-1)?.[2]).toMatchObject({ limit: 1001, onlyLast: true })
  })

  it('keeps why a query failed, and why it could not be stopped', async () => {
    const { link, query, runs, service } = await openedQuery()
    service.errors.run = databaseError('refused')
    await runs.run(link, query, 'SELEC 1')
    expect(query).toMatchObject({ result: null, failure: { code: 'database.refused' } })
    service.errors.stop = databaseError('connection_lost')

    await runs.stop(link, query)

    expect(link.state).toBe('lost')
  })
})

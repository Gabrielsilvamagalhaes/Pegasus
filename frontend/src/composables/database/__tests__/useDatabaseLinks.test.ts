import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../../stores/tabs/useViewTabStore'
import { useTableRows } from '../useTableRows'
import { openedDatabase } from './openedDatabase'

describe('useDatabaseLinks', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('shows the connection in a tab, and the tables of the only database', async () => {
    const { link, service } = await openedDatabase([connection()])

    expect(link.state).toBe('open')
    expect(link.server?.version).toBe('8.4.3')
    expect(link.expanded).toEqual(['shop'])
    expect(link.lists.shop?.tables.map(({ name }) => name)).toEqual(['customers', 'orders', 'paid'])
    expect(useViewTabStore().views).toHaveLength(1)
    expect(service.given('connect')).toEqual([['c-1', null, false]])
  })

  it('unfolds the database of the settings among several', async () => {
    const { link, links, service, store } = await openedDatabase([connection()])
    store.put(connection({ database: 'logs' }))
    service.opened = { ...service.opened, databases: ['logs', 'shop'] }
    links.disconnect(link.id)

    await links.connect('c-1')

    expect(store.linkOf('c-1').expanded).toEqual(['logs'])
  })

  it('keeps why it could not connect', async () => {
    const { link, links, service } = await openedDatabase([connection()])
    service.errors.connect = databaseError('login_refused')

    await links.connect('c-1', 'typed', true)

    expect(link.state).toBe('failed')
    expect(link.failure?.code).toBe('database.login_refused')
    expect(link.wasTyped).toBe(true)
  })

  it('ignores the answer of an attempt that was given up', async () => {
    const { links, service, store } = await openedDatabase([connection()])
    links.disconnect('c-1')
    const release = service.hold('connect')
    const attempt = links.connect('c-1')
    links.cancel(store.linkOf('c-1'))
    release()
    await attempt

    expect(store.links['c-1']).toBeUndefined()
    expect(useTabStore().activeViewId).toBeNull()
  })

  it('keeps the changes on screen when connecting again is given up', async () => {
    const { link, links, openOrders, service } = await openedDatabase([connection()])
    await openOrders()
    service.hold('connect')
    void links.connect('c-1')

    links.cancel(link)

    expect(link.state).toBe('lost')
    expect(link.documents).toHaveLength(1)
  })

  it('reads the tables that failed again once it is connected again', async () => {
    const { link, links, openOrders, service } = await openedDatabase([connection()])
    const table = await openOrders()
    service.errors.rows = databaseError('connection_lost')
    await useTableRows(service).read(link, table)
    expect(link.state).toBe('lost')
    delete service.errors.rows

    await links.connect('c-1')
    await flushPromises()

    expect(table.failure).toBeNull()
    expect(table.rows).toHaveLength(3)
  })

  it('says why the tables of a database do not show', async () => {
    const { link, links, service } = await openedDatabase([connection()])
    service.errors.tables = databaseError('refused', { message: 'No' })

    await links.loadTables(link, 'shop')

    expect(link.lists.shop).toMatchObject({ isLoading: false, failure: { detail: 'refused' } })
    expect(link.lists.shop?.tables).toHaveLength(3)
  })

  it('folds a database and reads its tables when it unfolds', async () => {
    const { link, links, service } = await openedDatabase([connection()])

    links.toggleDatabase(link, 'shop')
    expect(link.expanded).toEqual([])
    links.toggleDatabase(link, 'shop')

    expect(link.expanded).toEqual(['shop'])
    expect(service.given('tables')).toHaveLength(2)
  })

  it('changes read only for good, or says why not', async () => {
    const { link, links, service, store } = await openedDatabase([connection()])

    await links.setReadOnly(link, true)
    expect(store.find('c-1')?.readOnly).toBe(true)
    service.errors.setReadOnly = databaseError('not_found')
    await links.setReadOnly(link, false)

    expect(store.find('c-1')?.readOnly).toBe(true)
    expect(link.notice).toBe('This connection is not saved any more.')
  })
})

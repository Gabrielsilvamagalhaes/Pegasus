import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { connection, databaseError } from '../../../services/database/__tests__/databaseFixtures'
import { FakeDatabaseService } from '../../../services/database/__tests__/FakeDatabaseService'
import { useDatabaseStore } from '../useDatabaseStore'

describe('useDatabaseStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('reads the saved connections, or keeps why it could not', async () => {
    const store = useDatabaseStore()
    const service = new FakeDatabaseService([connection()])

    await store.load(service)
    expect(store.find('c-1')?.name).toBe('storefront')
    service.errors.list = databaseError('unknown')
    await store.load(service)

    expect(store.failure?.code).toBe('database.unknown')
    expect(store.connections).toHaveLength(1)
  })

  it('keeps the list by name, with each connection once', () => {
    const store = useDatabaseStore()
    store.put(connection())
    store.put(connection({ id: 'c-2', name: 'analytics' }))

    store.put(connection({ name: 'a shop' }))
    expect(store.connections.map(({ name }) => name)).toEqual(['a shop', 'analytics'])
    store.forget('c-2')

    expect(store.find('c-2')).toBeNull()
  })

  it('makes one link for a connection, until it is dropped', () => {
    const store = useDatabaseStore()

    const link = store.linkOf('c-1')
    expect(store.linkOf('c-1')).toBe(link)
    store.dropLink('c-1')

    expect(store.links).toEqual({})
  })
})

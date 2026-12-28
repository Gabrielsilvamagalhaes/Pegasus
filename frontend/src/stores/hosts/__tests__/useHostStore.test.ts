import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { useHostStore } from '../useHostStore'

beforeEach(() => setActivePinia(createPinia()))

async function loadedStore() {
  const service = new FakeHostService(savedHosts())
  const store = useHostStore()
  await store.load(service)
  return { service, store }
}

const names = (hosts: { name: string }[]) => hosts.map((host) => host.name)

test('filters by name, tag and target', async () => {
  const { store } = await loadedStore()
  store.filter = ' WEB '
  expect(names(store.visibleHosts)).toEqual(['web-1'])
  store.filter = 'prod'
  expect(names(store.visibleHosts)).toEqual(['db-1', 'web-1'])
})

test('saving creates or updates and reloads', async () => {
  const { store, service } = await loadedStore()
  const details = { name: 'new', address: 'x', port: 22, user: 'u', tags: [] }
  const created = await store.save(service, null, details)
  expect(names(store.hosts)).toEqual(['db-1', 'web-1', 'new'])
  store.requestConnect(created)
  await store.save(service, created.id, { ...details, port: 2200 })
  expect(store.requested?.port).toBe(2200)
  expect(store.hosts).toHaveLength(3)
})

test('removing forgets the selection', async () => {
  const { store, service } = await loadedStore()
  const [database] = store.hosts
  if (!database) throw new Error('fixture is empty')
  store.requestConnect(database)
  store.openEditor(database)
  await store.remove(service, database.id)
  expect(store.requested).toBeNull()
  expect(store.editing).toBeNull()
  expect(names(store.visibleHosts)).toEqual(['web-1'])
})

test('failures are kept for the list, and thrown for the form', async () => {
  const { store, service } = await loadedStore()
  service.error = new Error('x', { cause: { code: 'hosts.storage', detail: 'disk full' } })
  await store.remove(service, 'a')
  expect(store.failure?.code).toBe('hosts.storage')
  await store.load(service)
  expect(store.failure?.detail).toBe('disk full')
  expect(store.hosts).toHaveLength(2)
  await expect(store.save(service, 'a', savedHosts()[0] as never)).rejects.toBe(service.error)
})

test('asking to connect closes the editor', async () => {
  const { store } = await loadedStore()
  const [database] = store.hosts
  if (!database) throw new Error('fixture is empty')
  store.openEditor(null)
  store.requestConnect(database)
  expect(store.editing).toBeNull()
})

import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { DeferredTerminalService } from '../../../components/hosts/__tests__/DeferredTerminalService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useHostSession } from '../useHostSession'

beforeEach(() => setActivePinia(createPinia()))

function hostPair() {
  const [first, second] = savedHosts()
  if (!first || !second) throw new Error('fixture needs two hosts')
  return { first, second, store: useHostStore(), tabs: useTabStore() }
}

test('connects to the requested host in a tab and forgets the request', async () => {
  const { first, store, tabs } = hostPair()
  const service = new FakeTerminalService()
  const host = useHostSession(service)
  store.requestConnect(first)
  await host.connectWith('s3cret')
  expect(service.logins).toMatchObject([{ address: '10.0.0.1', user: 'root', password: 's3cret' }])
  expect(tabs.activeTab).toMatchObject({ sessionId: 'fake-session', hostId: first.id })
  expect(host.requested.value).toBeNull()
})

test('does nothing without a requested host', async () => {
  const service = new FakeTerminalService()
  await useHostSession(service).connectWith('s3cret')
  expect(service.logins).toEqual([])
})

test('connects several hosts at once without stealing the screen', async () => {
  const { first, second, store, tabs } = hostPair()
  const service = new DeferredTerminalService()
  const host = useHostSession(service)
  store.requestConnect(first)
  const one = host.connectWith('one')
  expect(host.connecting.value).toBe(true)
  store.requestConnect(second)
  expect(host.connecting.value).toBe(false)
  const two = host.connectWith('two')
  service.succeed()
  await one
  expect(tabs.tabs).toHaveLength(1)
  expect(tabs.activeTabId).toBeNull()
  expect(host.requested.value).toEqual(second)
  service.succeed()
  await two
  expect(tabs.activeTab?.hostId).toBe(second.id)
})

test('does not connect the same request twice', async () => {
  const { first, store } = hostPair()
  const service = new DeferredTerminalService()
  const host = useHostSession(service)
  store.requestConnect(first)
  void host.connectWith('one')
  await host.connectWith('one')
  expect(service.logins).toHaveLength(1)
})

test('shows a failure only on the host it belongs to', async () => {
  const { first, second, store } = hostPair()
  const service = new DeferredTerminalService()
  const host = useHostSession(service)
  store.requestConnect(first)
  const pending = host.connectWith('one')
  store.requestConnect(second)
  service.fail('terminal.unreachable')
  await pending
  expect(host.failure.value).toBeNull()
  store.requestConnect(first)
  await flushPromises()
  expect(host.failure.value?.code).toBe('terminal.unreachable')
  store.requestConnect(second)
  await flushPromises()
  store.requestConnect(first)
  expect(host.failure.value).toBeNull()
})

test('picking a tab puts the prompt away', async () => {
  const { first, store, tabs } = hostPair()
  const host = useHostSession(new FakeTerminalService())
  store.requestConnect(first)
  tabs.activate('tab-9')
  await flushPromises()
  expect(host.requested.value).toBeNull()
})

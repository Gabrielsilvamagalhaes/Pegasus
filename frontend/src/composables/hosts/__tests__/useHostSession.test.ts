import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { DeferredTerminalService } from '../../../components/hosts/__tests__/DeferredTerminalService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useHostSession } from '../useHostSession'

beforeEach(() => setActivePinia(createPinia()))

function hostPair() {
  const [first, second] = savedHosts()
  if (!first || !second) throw new Error('fixture needs two hosts')
  return { first, second, store: useHostStore() }
}

test('connects to the requested host and then forgets the request', async () => {
  const { first, store } = hostPair()
  const service = new FakeTerminalService()
  const host = useHostSession(service)
  store.requestConnect(first)
  await host.connectWith('s3cret')
  expect(service.logins).toMatchObject([{ address: '10.0.0.1', user: 'root', password: 's3cret' }])
  expect(host.session.value?.id).toBe('fake-session')
  expect(host.requested.value).toBeNull()
})

test('does nothing without a requested host', async () => {
  const service = new FakeTerminalService()
  await useHostSession(service).connectWith('s3cret')
  expect(service.logins).toEqual([])
})

test('tells the host on screen apart from the one connecting', async () => {
  const { first, second, store } = hostPair()
  const service = new DeferredTerminalService()
  const host = useHostSession(service)
  store.requestConnect(first)
  const pending = host.connectWith('one')
  expect(host.connecting.value).toBe(true)
  store.requestConnect(second)
  expect(host.connecting.value).toBe(false)
  expect(host.waitingFor.value).toBe('db-1')
  await host.connectWith('two')
  expect(service.logins).toHaveLength(1)
  service.succeed()
  await pending
  expect(host.waitingFor.value).toBeNull()
  expect(host.requested.value).toEqual(second)
})

test('shows a failure only on the host it belongs to', async () => {
  const { first, second, store } = hostPair()
  const service = new DeferredTerminalService()
  const host = useHostSession(service)
  store.requestConnect(first)
  const pending = host.connectWith('one')
  service.fail('terminal.unreachable')
  await pending
  expect(host.failure.value?.code).toBe('terminal.unreachable')
  store.requestConnect(second)
  await flushPromises()
  expect(host.failure.value).toBeNull()
})

import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import {
  FakeCredentialService,
  questionFixture,
} from '../../../services/credentials/__tests__/FakeCredentialService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useCredentialStore } from '../../../stores/credentials/useCredentialStore'
import { useHostAttemptStore } from '../../../stores/hosts/useHostAttemptStore'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useSplitStore } from '../../../stores/tabs/useSplitStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useHostSession } from '../useHostSession'

beforeEach(() => setActivePinia(createPinia()))

function hostPair() {
  const [first, second] = savedHosts()
  if (!first || !second) throw new Error('fixture needs two hosts')
  const service = new FakeCredentialService()
  const terminal = new FakeTerminalService()
  const host = useHostSession(terminal, service)
  return { first, second, service, terminal, host, store: useHostStore(), tabs: useTabStore() }
}

test('a click connects in a tab, by ID and without a password', async () => {
  const { first, service, host, store, tabs } = hostPair()
  store.requestConnect(first)
  expect(service.opened).toEqual([first.id])
  expect(host.connecting.value).toBe(true)
  service.succeed(first.id)
  await flushPromises()
  expect(tabs.activeTab).toMatchObject({
    sessionId: 'fake-session',
    hostId: first.id,
    label: 'db-1',
    address: '10.0.0.1',
    user: 'root',
  })
  expect(host.requested.value).toBeNull()
})

test('a host opens in the new pane that waits for it', async () => {
  const { first, service, terminal, store, tabs } = hostPair()
  const split = useSplitStore()
  tabs.activate(tabs.adopt(terminal, liveSession('a')))
  split.openNewPane()
  await flushPromises()
  store.requestConnect(first)
  service.succeed(first.id)
  await flushPromises()
  expect(tabs.activeTab?.hostId).toBe(first.id)
  expect(split.boxes.panes.size).toBe(2)
})

test('connects several hosts at once without stealing the screen', async () => {
  const { first, second, service, host, store, tabs } = hostPair()
  store.requestConnect(first)
  store.requestConnect(second)
  service.succeed(first.id)
  await flushPromises()
  expect(tabs.tabs).toHaveLength(1)
  expect(tabs.activeTabId).toBeNull()
  expect(host.requested.value).toEqual(second)
  service.succeed(second.id)
  await flushPromises()
  expect(tabs.activeTab?.hostId).toBe(second.id)
})

test('clicking a host that is connecting does not connect it twice', () => {
  const { first, service, store } = hostPair()
  store.requestConnect(first)
  store.requestConnect(first)
  expect(service.opened).toEqual([first.id])
})

test('a failure is shown on its host only, and a click or a retry connects again', async () => {
  const { first, second, service, host, store } = hostPair()
  store.requestConnect(first)
  store.requestConnect(second)
  service.fail(first.id, 'terminal.unreachable')
  await flushPromises()
  expect(host.failure.value).toBeNull()
  service.fail(second.id, 'terminal.unreachable')
  await flushPromises()
  expect(host.failure.value?.code).toBe('terminal.unreachable')
  store.requestConnect(second)
  expect(host.failure.value).toBeNull()
  service.fail(second.id, 'terminal.unreachable')
  await flushPromises()
  host.retry()
  expect(service.opened).toEqual([first.id, second.id, second.id, second.id])
})

test('cancelling the password question leaves no failure behind', async () => {
  const { first, service, host, store } = hostPair()
  store.requestConnect(first)
  service.fail(first.id, 'credentials.cancelled')
  await flushPromises()
  expect(host.requested.value).toBeNull()
  expect(host.failure.value).toBeNull()
})

test('leaving a host gives up on its question, but never on one of the agent', async () => {
  const { first, second, service, store, tabs } = hostPair()
  const credentials = useCredentialStore()
  store.requestConnect(first)
  credentials.ask({ ...questionFixture(), takesFocus: true })
  await flushPromises()
  store.requestConnect(second)
  await flushPromises()
  expect(service.dismissed).toEqual(['q1'])
  credentials.settle('q1')
  credentials.ask({
    ...questionFixture({ questionId: 'q2', hostId: second.id, opener: 'agent' }),
    takesFocus: true,
  })
  tabs.activate('tab-9')
  await flushPromises()
  expect(store.requested).toBeNull()
  expect(service.dismissed).toEqual(['q1'])
})

test('a card keeps its own progress and covers nothing', async () => {
  const { first, second, service, host, store } = hostPair()
  const attempts = useHostAttemptStore()
  store.requestConnect(first, 'card')
  store.requestConnect(second, 'card')
  expect(host.requested.value).toBeNull()
  expect([attempts.isConnecting(first.id), attempts.isConnecting(second.id)]).toEqual([true, true])
  service.fail(first.id, 'terminal.unreachable')
  await flushPromises()
  expect(attempts.failureOf(first.id)?.code).toBe('terminal.unreachable')
  store.requestConnect(second, 'card')
  await flushPromises()
  expect(attempts.failureOf(first.id)?.code).toBe('terminal.unreachable')
})

test('the session of a card shows itself only to who still waits for it', async () => {
  const { first, second, service, store, tabs } = hostPair()
  store.requestConnect(first, 'card')
  service.succeed(first.id)
  await flushPromises()
  expect(tabs.activeTab?.hostId).toBe(first.id)
  tabs.showNewConnection()
  store.requestConnect(second, 'card')
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'x' }))
  service.succeed(second.id)
  await flushPromises()
  expect(tabs.tabs).toHaveLength(2)
  expect(tabs.activeTab).toBeNull()
  expect(store.requested).toBeNull()
})

test('leaving the cards forgets why their connections failed', async () => {
  const { first, service, store, tabs } = hostPair()
  const attempts = useHostAttemptStore()
  store.requestConnect(first, 'card')
  service.fail(first.id, 'terminal.unreachable')
  await flushPromises()
  tabs.showNewConnection()
  await flushPromises()
  expect(attempts.failureOf(first.id)).toBeNull()
})

test('a cancelled card goes back to rest', async () => {
  const { first, service, store, tabs } = hostPair()
  const attempts = useHostAttemptStore()
  store.requestConnect(first, 'card')
  attempts.cancel(first.id)
  await flushPromises()
  expect([attempts.isConnecting(first.id), attempts.failureOf(first.id)]).toEqual([false, null])
  service.succeed(first.id)
  await flushPromises()
  expect(tabs.tabs).toEqual([])
  expect(store.requested).toBeNull()
})

test('cancelling one card keeps why another failed, and a panel takes its failure along', async () => {
  const { first, second, service, store } = hostPair()
  const attempts = useHostAttemptStore()
  store.requestConnect(first, 'card')
  service.fail(first.id, 'terminal.unreachable')
  await flushPromises()
  store.requestConnect(second, 'card')
  await flushPromises()
  attempts.cancel(second.id)
  await flushPromises()
  expect(attempts.failureOf(first.id)?.code).toBe('terminal.unreachable')
  store.requestConnect(second)
  service.fail(second.id, 'terminal.unreachable')
  await flushPromises()
  store.dismissRequest()
  await flushPromises()
  expect(attempts.failureOf(second.id)).toBeNull()
})

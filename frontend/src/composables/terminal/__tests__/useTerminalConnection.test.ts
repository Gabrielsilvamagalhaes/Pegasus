import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { PasswordLogin } from '../../../types/terminal/terminal'
import { useOpenSessionTab } from '../../tabs/useOpenSessionTab'
import { useTerminalConnection } from '../useTerminalConnection'

beforeEach(() => setActivePinia(createPinia()))

const login: PasswordLogin = {
  address: 'host',
  port: 22,
  user: 'root',
  password: 's3cret',
  size: { columns: 80, rows: 24 },
}

function connectionOver(service: FakeTerminalService) {
  return useTerminalConnection(useOpenSessionTab(service))
}

test('opens a tab, shows it and keeps no password', async () => {
  const connection = connectionOver(new FakeTerminalService())
  const pending = connection.connect(login)
  expect(connection.connecting.value).toBe(true)
  await pending
  const tabs = useTabStore()
  expect(connection.connecting.value).toBe(false)
  expect(tabs.activeTab?.sessionId).toBe('fake-session')
  expect(JSON.stringify(tabs.tabs)).not.toContain('s3cret')
})

test('leaves the user on a tab picked while connecting', async () => {
  const tabs = useTabStore()
  const connection = connectionOver(new FakeTerminalService())
  const pending = connection.connect(login)
  tabs.activate('elsewhere')
  await pending
  expect(tabs.activeTabId).toBe('elsewhere')
})

test.each(['keydown', 'click'])('shows no tab after the user did something (%s)', async (name) => {
  const connection = connectionOver(new FakeTerminalService())
  const pending = connection.connect(login)
  window.dispatchEvent(new Event(name))
  await pending
  expect(useTabStore().tabs).toHaveLength(1)
  expect(useTabStore().activeTabId).toBeNull()
})

test('shows no tab while something covers the workspace', async () => {
  const tabs = useTabStore()
  const connection = connectionOver(new FakeTerminalService())
  const pending = connection.connect(login)
  tabs.covered = true
  await pending
  expect(tabs.activeTabId).toBeNull()
})

test('exposes why connecting failed and clears it on the next try', async () => {
  const service = new FakeTerminalService()
  const connection = connectionOver(service)
  const cause = { code: 'terminal.auth_rejected', detail: 'refused', params: {} }
  service.openError = new Error('x', { cause })
  await connection.connect(login)
  expect(connection.failure.value).toEqual(cause)
  expect(useTabStore().tabs).toEqual([])
  service.openError = null
  await connection.connect(login)
  expect(connection.failure.value).toBeNull()
})

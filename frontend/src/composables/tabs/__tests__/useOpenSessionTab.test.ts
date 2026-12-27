import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useOpenSessionTab } from '../useOpenSessionTab'

beforeEach(() => setActivePinia(createPinia()))

const login = {
  address: '10.0.0.1',
  port: 22,
  user: 'root',
  password: 's3cret',
  size: { columns: 80, rows: 24 },
  hostId: 'a',
  label: 'db-1',
}

test('opens one independent session per call, even for the same host', async () => {
  const open = useOpenSessionTab(new FakeTerminalService())
  const first = await open(login)
  const second = await open(login)
  expect(first).not.toBe(second)
  expect(useTabStore().tabs).toMatchObject([
    { sessionId: 'fake-session', hostId: 'a', label: 'db-1', opener: 'user' },
    { sessionId: 'fake-session-2', hostId: 'a' },
  ])
})

test('reuses the tab it is asked to replace', async () => {
  const open = useOpenSessionTab(new FakeTerminalService())
  const first = await open(login)
  expect(await open(login, first)).toBe(first)
  expect(useTabStore().tabs).toMatchObject([{ tabId: first, sessionId: 'fake-session-2' }])
})

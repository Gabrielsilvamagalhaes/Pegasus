import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useMonitoredSession } from '../useMonitoredSession'

beforeEach(() => setActivePinia(createPinia()))

test('reads over the oldest live tab of the server, then over the next one', () => {
  const terminal = new FakeTerminalService()
  const tabs = useTabStore()
  tabs.adopt(terminal, liveSession('other', { address: '10.0.0.9' }))
  tabs.adopt(terminal, liveSession('a'))
  tabs.adopt(terminal, liveSession('b'))
  const server = { name: 'web-1', address: '10.0.0.1', port: 22, user: 'root' }
  const { sessionId, endedTab } = useMonitoredSession(() => server)
  expect([sessionId.value, endedTab.value]).toEqual(['a', null])
  terminal.end('exited', 'a')
  expect([sessionId.value, endedTab.value?.sessionId]).toEqual(['b', 'a'])
  terminal.end('exited', 'b')
  expect(sessionId.value).toBeNull()
})

import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useDockerTab } from '../useDockerTab'

beforeEach(() => setActivePinia(createPinia()))

test('goes over to another session of the same server when the one in front ends', () => {
  const terminal = new FakeTerminalService()
  const tabs = useTabStore()
  const tab = useDockerTab()
  expect(tab.value).toBeNull()
  tabs.adopt(terminal, liveSession('other', { address: '10.9.9.9' }))
  tabs.adopt(terminal, liveSession('login'))
  tabs.activate(tabs.adopt(terminal, liveSession('shell')))
  expect(tab.value?.sessionId).toBe('shell')
  terminal.end('exited', 'shell')
  expect(tab.value?.sessionId).toBe('login')
  terminal.end('exited', 'login')
  expect(tab.value).toBeNull()
})

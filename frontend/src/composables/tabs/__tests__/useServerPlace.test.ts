import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useReconnectStore } from '../../../stores/reconnect/useReconnectStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { SessionTab } from '../../../types/tabs/tab'
import { useServerPlace } from '../useServerPlace'

beforeEach(() => setActivePinia(createPinia()))

test('tells a tab that waits for its connection from one that ended, and from none', () => {
  const tabs = useTabStore()
  const { place, host } = useServerPlace()
  expect([place.value, host.value]).toEqual(['none', ''])
  tabs.activate(tabs.adopt(new FakeTerminalService(), liveSession('s-web', { label: 'web-1' })))
  const tab = tabs.tabs[0] as SessionTab
  tab.endReason = 'exited'
  expect([place.value, host.value]).toEqual(['ended', 'web-1'])
  useReconnectStore().start(tab.tabId)
  expect(place.value).toBe('connecting')
  const gone = {
    tabId: 'x',
    sessionId: 's-x',
    hostId: 'h-db',
    label: 'db-1',
    address: '10.0.0.8',
    port: 22,
    user: 'deploy',
  }
  tabs.activate(tabs.addWaiting({ ...gone, directory: '', isPrivate: false }))
  expect([place.value, host.value]).toEqual(['waiting', 'db-1'])
})

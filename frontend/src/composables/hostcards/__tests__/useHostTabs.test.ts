import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { LiveSession } from '../../../types/terminal/terminal'
import { useHostTabs } from '../useHostTabs'

beforeEach(() => setActivePinia(createPinia()))

function openTabs(...sessions: Partial<LiveSession>[]) {
  const service = new FakeTerminalService()
  const store = useTabStore()
  const target = { address: '10.0.0.1', port: 22, user: 'root' }
  const plain: LiveSession = { ...target, sessionId: '', hostId: 'a', label: '', opener: 'user' }
  sessions.forEach((session, at) => {
    store.adopt(service, { ...plain, sessionId: `s${at}`, ...session })
  })
  return { service, store }
}

test('counts the terminals that the user has open on the host', () => {
  const docker = { kind: 'docker-shell', name: 'web' } as const
  openTabs({}, { hostId: 'b' }, { opener: 'agent' }, { program: docker }, {})
  expect(useHostTabs(() => 'a').tabs.value.map((tab) => tab.sessionId)).toEqual(['s0', 's4'])
})

test('leads to the one opened last', () => {
  const { store } = openTabs({}, {})
  useHostTabs(() => 'a').showLast()
  expect(store.activeTab?.sessionId).toBe('s1')
})

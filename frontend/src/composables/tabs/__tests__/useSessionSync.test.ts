import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useSessionSync } from '../useSessionSync'

beforeEach(() => setActivePinia(createPinia()))

test('shows the sessions already open and those opened later, until disposed', async () => {
  const service = new FakeTerminalService()
  service.live = [liveSession('a')]
  const scope = effectScope()
  scope.run(() => useSessionSync(service))
  await flushPromises()
  service.announce(liveSession('b', { opener: 'agent' }))
  const tabs = useTabStore()
  expect(tabs.tabs.map((tab) => `${tab.sessionId} ${tab.opener}`)).toEqual(['a user', 'b agent'])
  expect(tabs.activeTabId).toBeNull()
  scope.stop()
  service.announce(liveSession('c'))
  expect(tabs.tabs).toHaveLength(2)
})

test('makes no tab of a session that takes the place of one', async () => {
  const service = new FakeTerminalService()
  service.live = [liveSession('a')]
  const scope = effectScope()
  scope.run(() => useSessionSync(service))
  await flushPromises()
  service.announce(liveSession('b', { replaces: 'a' }))
  service.announce(liveSession('c', { replaces: 'closed' }))
  expect(useTabStore().tabs.map(({ sessionId }) => sessionId)).toEqual(['a', 'c'])
  scope.stop()
})
